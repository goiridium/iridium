/**
 * Shared Playwright entry point for the E2E specs. Import `test` and `expect`
 * from here instead of '@playwright/test'.
 *
 * Every test starts from the seeded server state: the auto fixture below calls
 * POST /e2e/reset first, so a spec that edits or creates records can never
 * change what a later spec sees.
 */
import { test as base, expect } from '@playwright/test';

export * from '@playwright/test';

export const test = base.extend<{ resetServerState: void }>({
  resetServerState: [
    async ({ request }, use) => {
      const response = await request.post('/e2e/reset');
      expect(response.status(), 'POST /e2e/reset should restore the seed data').toBe(204);
      await use();
    },
    { auto: true },
  ],
});
