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
  // The blocked script is the point of this test.
  test.use({ allowedPageProblems: [/^CSP violation: script-src\S* http:\/\/127\.0\.0\.2/] });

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

test.describe('CSP - styles', () => {
  // style-src had no nonce: ApexCharts' own stylesheet was blocked and the
  // chart's tooltip and legend lost their layout.
  test('a chart keeps its own stylesheet under the policy', async ({ page }) => {
    await recordViolations(page);
    await page.goto('/test/city/chart');
    await expect(page.locator('.apexcharts-canvas').first()).toBeVisible();
    await expect.poll(() => page.locator('.apexcharts-tooltip').first().evaluate(el => getComputedStyle(el).position)).toBe('absolute');
    expect((await violations(page)).filter(entry => entry.startsWith('style-src'))).toEqual([]);
  });
});

test.describe('E2E guard - page problems fail the test', () => {
  // Each test's own steps pass; the shared fixture must fail it.
  test('an uncaught page error', async ({ page }) => {
    test.fail();
    await page.goto('/test/city');
    await Promise.all([
      page.waitForEvent('pageerror'),
      page.evaluate(() => { setTimeout(() => { throw new Error('guard check'); }); }),
    ]);
    await page.evaluate(() => 0);
  });

  test('a CSP violation', async ({ page }) => {
    test.fail();
    await page.goto('/test/city');
    await page.evaluate(() => new Promise<void>(resolve => {
      document.addEventListener('securitypolicyviolation', () => resolve(), { once: true });
      const script = document.createElement('script');
      script.textContent = 'window.__guardRan = true';
      document.body.append(script);
    }));
    await page.evaluate(() => 0);
  });
});
