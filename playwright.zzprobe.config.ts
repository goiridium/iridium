import base from '/Users/asosick/dev/iridium/iridium_forge/iridium-core/playwright.config';
import { devices } from '@playwright/test';
export default { ...base, testDir: '/Users/asosick/dev/iridium/iridium_forge/iridium-core/test/e2e', testMatch: '**/zz_probe.spec.ts', reporter: 'list',
  projects: [ { name: 'firefox', use: { ...devices['Desktop Firefox'] } }, { name: 'webkit', use: { ...devices['Desktop Safari'] } } ] };
