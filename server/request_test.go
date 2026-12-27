package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"secretpaths/models"

	"github.com/gin-gonic/gin"
	"github.com/hashicorp/vault-client-go"
	"github.com/maypok86/otter/v2"
)

func TestGetPoliciesSkipsUnreadablePolicy(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/sys/policies/acl", "/v1/sys/policies/acl/":
			_, _ = w.Write([]byte(`{"data":{"keys":["broken","ok"]}}`))
		case "/v1/sys/policies/acl/ok":
			_, _ = w.Write([]byte(`{"data":{"name":"ok","policy":"path \"secret/*\" { capabilities = [\"read\"] }"}}`))
		default:
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"errors":["permission denied"]}`))
		}
	}))
	defer server.Close()

	client, err := vault.New(vault.WithAddress(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	policies, err := GetPolicies(context.Background(), client)
	if err != nil {
		t.Fatal(err)
	}
	if len(policies) != 1 || policies[0].Name != "ok" {
		t.Fatalf("expected only the readable policy, got %+v", policies)
	}
}

func TestGetAnnotatedSecretOnlyServesSecretPaths(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cache := otter.Must(&otter.Options[string, any]{MaximumSize: 10})
	cache.Set("annotatedSecrets", []models.AnnotatedSecret{})
	cache.Set("policies", []models.Policy{{Name: "admin"}})
	cache.Set("/app/db", []string{"admin"})

	for path, want := range map[string]int{
		"/app/db":          http.StatusOK,
		"/missing":         http.StatusNotFound,
		"policies":         http.StatusNotFound,
		"annotatedSecrets": http.StatusNotFound,
	} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/v1/annotated?path="+path, nil)
		c.Set("cache", cache)
		getAnnotatedSecret(c)
		if w.Code != want {
			t.Errorf("path %q: expected %d, got %d", path, want, w.Code)
		}
	}
}
