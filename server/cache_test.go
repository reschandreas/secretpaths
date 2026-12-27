package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/maypok86/otter/v2"
	"secretpaths/models"
)

// fakeVault serves the few endpoints the caching code needs.
type fakeVault struct {
	mu           sync.Mutex
	secrets      []string
	policies     []string
	failKV       bool
	failPolicies bool
}

func (f *fakeVault) set(change func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	change()
}

func (f *fakeVault) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var data any
	switch {
	case strings.HasPrefix(r.URL.Path, "/v1/secret/metadata") && !f.failKV:
		data = map[string]any{"keys": f.secrets}
	case strings.TrimSuffix(r.URL.Path, "/") == "/v1/sys/policies/acl" && !f.failPolicies:
		data = map[string]any{"keys": f.policies}
	case strings.HasPrefix(r.URL.Path, "/v1/sys/policies/acl/") && !f.failPolicies:
		data = map[string]any{"policy": `path "*" { capabilities = ["read"] }`}
	default:
		// 403 rather than 5xx so the client does not retry.
		w.WriteHeader(http.StatusForbidden)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
}

func setup(t *testing.T) (*fakeVault, *otter.Cache[string, any]) {
	t.Helper()
	fake := &fakeVault{secrets: []string{"one", "two"}, policies: []string{"a", "b"}}
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)
	t.Setenv("KUBERNETES_ROLE", "")
	t.Setenv("APPROLE_ROLE_ID", "")
	t.Setenv("VAULT_KV_ENGINE", "secret")
	t.Setenv("VAULT_ADDR", server.URL)
	t.Setenv("VAULT_TOKEN", "test")
	return fake, otter.Must(&otter.Options[string, any]{MaximumSize: 10_000})
}

func call(cache *otter.Cache[string, any], handler gin.HandlerFunc) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	c.Set("cache", cache)
	handler(c)
}

func get(t *testing.T, cache *otter.Cache[string, any], key string) any {
	t.Helper()
	value, ok := cache.GetIfPresent(key)
	if !ok {
		t.Fatalf("%q is not cached", key)
	}
	return value
}

func TestUpdateCachesRefreshesPaths(t *testing.T) {
	_, cache := setup(t)
	cache.Set("paths", []models.Secret{{Path: "/stale"}})

	call(cache, UpdateCaches)

	got := get(t, cache, "paths").([]models.Secret)
	want := []models.Secret{{Path: "/one"}, {Path: "/two"}}
	if !slices.Equal(got, want) {
		t.Fatalf("paths = %v, want %v", got, want)
	}
}

func TestUpdateCachesKeepsDataWhenListingSecretsFails(t *testing.T) {
	fake, cache := setup(t)
	call(cache, UpdateCaches)
	cache.Set("paths", []models.Secret{{Path: "/good"}})

	fake.set(func() { fake.failKV = true })
	call(cache, UpdateCaches)

	if got := get(t, cache, "paths").([]models.Secret); len(got) != 1 {
		t.Errorf("paths = %v, want previous value", got)
	}
	if got := get(t, cache, "annotatedSecrets").([]models.AnnotatedSecret); len(got) != 2 {
		t.Errorf("annotatedSecrets = %v, want previous value", got)
	}
	if got := get(t, cache, "compressed-graph").(models.CompressedGraphEntry); len(got.Children) != 2 {
		t.Errorf("compressed-graph = %v, want previous value", got)
	}
}

func TestCompressedGraphDoesNotCacheFailure(t *testing.T) {
	fake, cache := setup(t)
	fake.set(func() { fake.failKV = true })

	call(cache, compressedGraph)

	if got, ok := cache.GetIfPresent("compressed-graph"); ok {
		t.Fatalf("cached failed graph: %v", got)
	}
}

func TestAnnotateSecretsFailsWhenListingPoliciesFails(t *testing.T) {
	fake, cache := setup(t)
	if _, err := annotateSecrets(context.Background(), cache); err != nil {
		t.Fatal(err)
	}

	fake.set(func() { fake.failPolicies = true })
	if _, err := annotateSecrets(context.Background(), cache); err == nil {
		t.Error("expected an error")
	}

	got := get(t, cache, "annotatedSecrets").([]models.AnnotatedSecret)
	if len(got) != 2 || len(got[0].Policies) != 2 {
		t.Errorf("annotatedSecrets = %v, want previous value", got)
	}
}

func TestAnnotateSecretsDropsRemovedPolicy(t *testing.T) {
	fake, cache := setup(t)
	if _, err := annotateSecrets(context.Background(), cache); err != nil {
		t.Fatal(err)
	}

	fake.set(func() { fake.policies = []string{"a"} })
	if _, err := annotateSecrets(context.Background(), cache); err != nil {
		t.Fatal(err)
	}

	if got := get(t, cache, "/one").([]string); !slices.Equal(got, []string{"a"}) {
		t.Fatalf("policies of /one = %v, want [a]", got)
	}
}

// Meaningful only with -race.
func TestAnnotateSecretsConcurrent(t *testing.T) {
	fake, cache := setup(t)
	fake.set(func() {
		fake.secrets = nil
		for i := range 100 {
			fake.secrets = append(fake.secrets, fmt.Sprintf("secret-%d", i))
		}
	})
	if _, err := annotateSecrets(context.Background(), cache); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 5 {
				if _, err := annotateSecrets(context.Background(), cache); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
}
