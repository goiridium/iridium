import { defineConfig, devices } from '@playwright/test';

// Runs against a server already listening on :18787 (see test/e2e/fixtures.ts).
process.env.E2E_SERVER_URL ??= 'http://localhost:18787';

export default defineConfig({
  testDir: './test/e2e', testMatch: '**/*.spec.ts', timeout: 30_000, retries: 0, workers: 1,
  reporter: [['list']],
  use: { baseURL: 'http://localhost:18787', screenshot: 'only-on-failure' },
  projects: [
    { name: 'chromium', use: { ...devices['Desktop Chrome'] } },
    { name: 'firefox', testMatch: ['**/form.spec.ts', '**/live_latency.spec.ts', '**/live_widgets.spec.ts'], use: { ...devices['Desktop Firefox'] } },
    { name: 'webkit', testMatch: ['**/form.spec.ts', '**/live_latency.spec.ts', '**/live_widgets.spec.ts'], use: { ...devices['Desktop Safari'] } },
  ],
  webServer: { command: 'true', url: 'http://localhost:18787/test/city', reuseExistingServer: true, timeout: 5_000 },
});
