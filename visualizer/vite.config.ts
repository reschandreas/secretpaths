import adapter from '@sveltejs/adapter-node';
import { sveltekit } from '@sveltejs/kit/vite';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';
import { defineConfig } from 'vitest/config';

export default defineConfig({
	plugins: [
		sveltekit({
			preprocess: [vitePreprocess()],
			adapter: adapter()
		})
	],
	css: {
		// Skeleton emits `::file-selector-button:disabled`, which browsers ignore but Lightning CSS rejects.
		lightningcss: { errorRecovery: true }
	},
	test: {
		include: ['src/**/*.test.ts']
	},
	server: {
		proxy: {
			'/v1': 'http://localhost:8081'
		}
	}
});
