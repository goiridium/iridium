import { test, expect, Page } from '../fixtures';

/**
 * Content-Security-Policy E2E tests. The e2e server runs in CSPMode with
 * SecurityHeadersMiddleware.
 */

async function recordViolations(page: Page) {
  await page.addInitScript(() => {
    (window as any).__violations = [];
    document.addEventListener('securitypolicyviolation', event => {
      (window as any).__violations.push(`${event.violatedDirective} ${event.blockedURI}`);
    });
  });
}

const violations = (page: Page) => page.evaluate(() => (window as any).__violations as string[]);

test.describe('CSP - scripts in swapped HTML', () => {
  // With 'strict-dynamic', htmx (a trusted script) re-creating a <script> from
  // a response made that script trusted, whatever its origin.
  test('a script from another site in a swapped fragment is not loaded', async ({ page }) => {
    await recordViolations(page);
    // Chromium reports a script the policy blocks as a request that fails
    // with "csp"; one the policy allowed fails to connect instead (nothing
    // listens on 127.0.0.2:18799).
    const offSite: string[] = [];
    page.on('requestfailed', request => {
      if (request.url().includes('127.0.0.2')) offSite.push(request.failure()?.errorText ?? '');
    });
    await page.goto('/test/city');
    await page.waitForFunction(() => (window as any).htmx !== undefined);

    await page.evaluate(() => (window as any).htmx.ajax('GET', '/e2e/script-fragment', { target: '#content', swap: 'innerHTML' }));
    await expect(page.locator('#script-fragment')).toBeVisible();
    await expect.poll(() => offSite.length).toBeGreaterThan(0);

    expect(offSite).toEqual(['csp']);
    expect((await violations(page)).some(entry => entry.includes('script-src') && entry.includes('127.0.0.2'))).toBe(true);
  });
});
