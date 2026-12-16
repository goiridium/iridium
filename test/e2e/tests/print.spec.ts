import { test, expect } from '../fixtures';

/**
 * The panel is held to the window's height and scrolls inside itself. On paper
 * nothing scrolls: a long page printed as one sheet, cut off where the screen
 * ended, beside the navigation.
 */
test('printing a panel page takes all of it, without the navigation', async ({ page }) => {
  await page.setViewportSize({ width: 1200, height: 400 });
  await page.goto('/test/city');
  await expect(page.locator('[data-sidebar] nav')).toBeVisible();
  await expect(page.locator('#content tbody tr').last()).not.toBeInViewport();

  await page.emulateMedia({ media: 'print' });
  const { printed, lastRow } = await page.evaluate(() => ({
    printed: document.documentElement.scrollHeight,
    lastRow: [...document.querySelectorAll('#content tbody tr')].pop()!.getBoundingClientRect().bottom,
  }));
  expect(lastRow).toBeGreaterThan(400);
  expect(printed).toBeGreaterThanOrEqual(lastRow);
  await expect(page.locator('[data-sidebar] nav')).toBeHidden();
});
