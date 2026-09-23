import { defineConfig, devices } from '@playwright/test';

/**
 * Playwright E2E test configuration for Iridium.
 *
 * Tests spin up the Go test server (basic_app) and run against it.
 * Start the server with: go run ./test/e2e/server/main.go
 * Then run tests with:   npx playwright test
 *
 * Or run both together:  npx playwright test  (webServer config handles startup)
 */
export default defineConfig({
  testDir: './test/e2e',
  testMatch: '**/*.spec.ts',

  /* Maximum time one test can run */
  timeout: 30_000,

  /* Fail fast in CI */
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  // Use 1 worker: the E2E server uses an in-memory SQLite DB which does not
  // support concurrent writes from multiple Playwright workers.
  workers: 1,

  /* Reporter */
  reporter: [
    ['list'],
    ['html', { outputFolder: 'test/e2e/report', open: 'never' }],
  ],

  use: {
    /* Base URL for all tests */
    baseURL: 'http://localhost:18787',

    /* Collect traces on first retry */
    trace: 'on-first-retry',

    /* Screenshots on failure */
    screenshot: 'only-on-failure',
  },

  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
    },
    {
      name: 'firefox',
      testMatch: ['**/form.spec.ts', '**/live_latency.spec.ts', '**/live_widgets.spec.ts'],
      use: { ...devices['Desktop Firefox'] },
    },
    {
      name: 'webkit',
      testMatch: ['**/form.spec.ts', '**/live_latency.spec.ts', '**/live_widgets.spec.ts'],
      use: { ...devices['Desktop Safari'] },
    },
  ],

  /* Start the Go test server before running tests */
  webServer: {
    command: 'go run ./test/e2e/server/main.go',
    env: { GOWORK: 'off' },
    url: 'http://localhost:18787/test/city',
    reuseExistingServer: false,
    stdout: 'pipe',
    stderr: 'pipe',
    timeout: 60_000,
  },
});
