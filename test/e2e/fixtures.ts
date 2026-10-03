/**
 * Shared Playwright entry point for the E2E specs. Import `test` and `expect`
 * from here instead of '@playwright/test'.
 *
 * Every test starts from the seeded server state: the auto fixture below calls
 * POST /e2e/reset first, so a spec that edits or creates records can never
 * change what a later spec sees.
 *
 * Every test also fails when a page in its browser context throws an uncaught
 * error or reports a Content-Security-Policy violation, even if its own
 * assertions passed. A test that causes one on purpose lists it with
 * `test.use({ allowedPageProblems: [/pattern/] })`.
 */
import { test as base, expect } from '@playwright/test';

export * from '@playwright/test';

type Fixtures = {
  resetServerState: void;
  allowedPageProblems: RegExp[];
  failOnPageProblems: void;
};

export const test = base.extend<Fixtures>({
  resetServerState: [
    async ({ request }, use) => {
      const response = await request.post('/e2e/reset');
      expect(response.status(), 'POST /e2e/reset should restore the seed data').toBe(204);
      await use();
    },
    { auto: true },
  ],

  allowedPageProblems: [[], { option: true }],

  failOnPageProblems: [
    async ({ context, allowedPageProblems }, use, testInfo) => {
      const problems: string[] = [];
      const record = (problem: string) => {
        if (!allowedPageProblems.some(pattern => pattern.test(problem))) problems.push(problem);
      };

      context.on('weberror', error => record(`page error: ${error.error().stack || error.error().message}`));
      await context.exposeBinding('__e2eReportViolation', (_source, violation: string) => record(`CSP violation: ${violation}`));
      await context.addInitScript(() => {
        document.addEventListener('securitypolicyviolation', event => {
          const where = event.sourceFile ? ` at ${event.sourceFile}:${event.lineNumber}` : '';
          (window as any).__e2eReportViolation?.(`${event.violatedDirective} ${event.blockedURI || 'inline'}${where}`);
        });
      });

      await use();

      if (problems.length === 0) return;
      if (testInfo.status !== 'passed') {
        // The test already failed; keep its own error first.
        await testInfo.attach('page problems', { body: problems.join('\n') });
        return;
      }
      throw new Error(`The page reported problems the test did not expect:\n${problems.join('\n')}`);
    },
    { auto: true },
  ],
});
