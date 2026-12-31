import { defineConfig, devices } from '@playwright/test';

/**
 * Playwright E2E test configuration for Iridium.
 *
 * Global setup builds the Go test server (basic_app) once, and every worker
 * starts its own copy on a free port with its own in-memory database (see
 * test/e2e/fixtures.ts), so specs run in parallel without sharing state.
 *
 * To test a server that is already running instead:
 *   E2E_SERVER_URL=http://localhost:18787 npx playwright test --workers=1
 */
export default defineConfig({
  testDir: './test/e2e',
  testMatch: '**/*.spec.ts',

  /* Maximum time one test can run */
  timeout: 30_000,

  /* Fail fast in CI */
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  // Playwright's default: half the CPU cores. Each worker has its own server.

  /* Reporter */
  reporter: [
    ['list'],
    ['html', { outputFolder: 'test/e2e/report', open: 'never' }],
  ],

  globalSetup: './test/e2e/global-setup.ts',

  use: {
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
      testMatch: ['**/form.spec.ts', '**/live_latency.spec.ts', '**/live_widgets.spec.ts', '**/table_column_widths.spec.ts'],
      use: { ...devices['Desktop Firefox'] },
    },
    {
      name: 'webkit',
      testMatch: ['**/alpine_morph.spec.ts', '**/app_scripts.spec.ts', '**/form.spec.ts', '**/fresh_form.spec.ts', '**/infinite_scrollbar.spec.ts', '**/key_value.spec.ts', '**/live_latency.spec.ts', '**/live_opening.spec.ts', '**/live_widgets.spec.ts', '**/menu_keys.spec.ts', '**/modal_form.spec.ts', '**/nav_orientation.spec.ts', '**/new_build.spec.ts', '**/table_column_widths.spec.ts', '**/table_selection.spec.ts'],
      use: { ...devices['Desktop Safari'] },
    },
  ],

});
