import { defineConfig, devices } from '@playwright/test';

export default defineConfig({
	testDir: './e2e',
	fullyParallel: true,
	forbidOnly: !!process.env.CI,
	retries: process.env.CI ? 2 : 0,
	workers: 1,
	reporter: 'html',
	use: {
		baseURL: 'http://localhost:5173',
		trace: 'on-first-retry'
	},
	webServer: [
		{
			command: 'node e2e/stub-backend.js',
			url: 'http://localhost:8081/v1/info',
			// Never reuse: a real backend would change the screenshot.
			reuseExistingServer: false
		},
		{
			command: 'npm run dev',
			url: 'http://localhost:5173',
			reuseExistingServer: !process.env.CI,
			timeout: 120_000
		}
	],
	projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }]
});
