import { defineConfig, devices } from '@playwright/test';

export default defineConfig({
    testDir: '/Users/asosick/dev/iridium/iridium_app/iridium-core-form-state/test/e2e',
    testMatch: '**/{form,form_layout,repeater}.spec.ts',
    timeout: 60_000,
    retries: 0,
    workers: 1,
    reporter: [['list']],
    use: {
        baseURL: 'http://localhost:18787',
        trace: 'retain-on-failure',
        screenshot: 'only-on-failure',
    },
    projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
    webServer: {
        command: 'true',
        url: 'http://localhost:18787/test/city',
        reuseExistingServer: true,
        timeout: 5_000,
    },
});
