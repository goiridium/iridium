import { test, expect, type Page } from '../fixtures';

/**
 * RevealTopBar collapses a desktop's top bar until it's wanted. Only a pointer
 * near the top of the page brought it out: it was hidden outright, so Tab
 * passed its controls by, and a touch screen never showed it.
 */
const OPEN = 57;
const barHeight = (page: Page) =>
  page.locator('.ir-nav-header').evaluate(bar => bar.getBoundingClientRect().height);
const focusInBar = (page: Page) =>
  page.evaluate(() => !!document.activeElement?.closest('.ir-nav-header'));

async function openPage(page: Page) {
  await page.goto('/test/city?reveal');
  await expect(page.locator('table tbody tr[data-row-id]').first()).toBeVisible();
}

test.describe('Revealable top bar', () => {
  test('Tab brings the bar out as it reaches its controls, and leaves it collapsed behind it', async ({ page }) => {
    await openPage(page);
    expect(await barHeight(page)).toBe(0);

    await page.locator('[data-sidebar] a[href]').last().focus();
    await expect(async () => {
      await page.keyboard.press('Tab');
      expect(await focusInBar(page)).toBe(true);
    }).toPass({ timeout: 5000 });
    await expect.poll(() => barHeight(page)).toBe(OPEN);
    await expect(page.locator('.ir-nav-header :focus')).toBeInViewport({ ratio: 1 });

    await expect(async () => {
      await page.keyboard.press('Tab');
      expect(await focusInBar(page)).toBe(false);
    }).toPass({ timeout: 5000 });
    await expect.poll(() => barHeight(page)).toBe(0);

    // And back into it.
    await page.keyboard.press('Shift+Tab');
    expect(await focusInBar(page)).toBe(true);
    await expect.poll(() => barHeight(page)).toBe(OPEN);
  });

  test('a pointer near the top brings the bar out until it leaves', async ({ page }) => {
    await openPage(page);
    await page.mouse.move(700, 4);
    await expect.poll(() => barHeight(page)).toBe(OPEN);
    // The server's own page header is above the bar, which stays out under the
    // pointer all the same.
    const theme = page.locator('.ir-nav-header-right button').first();
    await theme.hover();
    await expect(page.locator('.ir-nav-header')).not.toHaveAttribute('data-top-bar-collapsed');
    // A control clicked in the bar doesn't hold it open.
    await theme.click();
    await page.mouse.move(700, 400);
    await expect.poll(() => barHeight(page)).toBe(0);
    expect(await focusInBar(page)).toBe(false);
  });

  test.describe('on a touch screen wider than a phone', () => {
    test.use({ viewport: { width: 1080, height: 810 }, hasTouch: true, isMobile: true });

    test('the bar stays out', async ({ page }) => {
      await openPage(page);
      expect(await page.evaluate(() => matchMedia('(hover: none)').matches)).toBe(true);
      await expect.poll(() => barHeight(page)).toBe(OPEN);
    });
  });
});
