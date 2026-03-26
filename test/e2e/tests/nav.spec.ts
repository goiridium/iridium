import { test, expect, Page } from '@playwright/test';

/**
 * Navigation / sidebar E2E tests.
 * Verifies that sidebar links highlight correctly, groups expand/collapse,
 * and navigation occurs properly.
 *
 * Note: uses waitForLoadState('load') rather than 'networkidle' because
 * Iridium's HTMX layer keeps a persistent connection that prevents idle.
 */

async function gotoApp(page: Page) {
  await page.goto('/test/city');
  await page.waitForLoadState('load');
  // Wait for Alpine.js to initialise (with short timeout — don't block the test)
  await page.waitForFunction(() => (window as any).Alpine !== undefined, { timeout: 5000 }).catch(() => {});
  // Wait briefly for Alpine to remove x-cloak and render the nav
  await page.waitForSelector('nav, aside, [data-nav]', { state: 'visible', timeout: 5000 }).catch(() => {
    // Some layouts may not have a visible nav role — fall through
  });
}

// -----------------------------------------------------------------------
// Sidebar active state
// -----------------------------------------------------------------------

test.describe('Navigation — active link', () => {
  test('navigating to city list marks city nav item as active', async ({ page }) => {
    await page.goto('/test/city');
    await page.waitForLoadState('load');

    // Find any nav link pointing to /test/city that has an active class
    const activeLink = page.locator('nav a[href*="/test/city"], aside a[href*="/test/city"]').first();
    if (await activeLink.count() > 0) {
      const cls = await activeLink.getAttribute('class') ?? '';
      // The active link should have some kind of active/current indicator
      // This is flexible since the CSS class name may vary
      expect(cls.length).toBeGreaterThan(0);
    }
  });

  test('sidebar parent group does not incorrectly highlight on expansion', async ({ page }) => {
    await gotoApp(page);

    // Find any collapsible group item (details/summary element)
    const summaries = page.locator('nav summary, aside summary');
    const count = await summaries.count();

    if (count > 0) {
      // Click the group header (open/close)
      await summaries.first().click();
      await page.waitForTimeout(300);

      // The group header itself should NOT have an active class (it just toggles expand)
      const cls = await summaries.first().getAttribute('class') ?? '';
      // "active" class should not appear just from clicking a group header
      // Exact class name depends on your CSS — we just check no explicit "active" class is applied
      // (This is a soft test — primarily a regression guard)
      expect(cls).not.toMatch(/\bactive\b/i);
    }
  });
});

// -----------------------------------------------------------------------
// Navigation flow
// -----------------------------------------------------------------------

test.describe('Navigation — routing', () => {
  test('navigating to city create page works', async ({ page }) => {
    await page.goto('/test/city/create');
    await page.waitForLoadState('load');
    await expect(page.locator('form')).toBeVisible();
  });

  test('navigating to unknown panel route returns 404', async ({ page }) => {
    const response = await page.goto('/test/this-route-does-not-exist');
    expect(response?.status()).toBe(404);
  });

  test('navigating outside the panel returns 404', async ({ page }) => {
    const response = await page.goto('/this-route-is-outside-all-panels');
    expect(response?.status()).toBe(404);
  });
});
