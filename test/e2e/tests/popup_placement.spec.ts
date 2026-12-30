import { test, expect, Locator, Page } from '../fixtures';

/**
 * Popups placed beside a trigger with x-anchor (static/js/utils/anchor.js).
 *
 * In a short window, such as a phone on its side or a page zoomed to 400%, a
 * select's list or the filter panel can have no room above or below its
 * trigger. It ran off the window's edge, its first or last lines out of
 * reach.
 */

// Opens what the trigger controls, with the trigger in the middle of the
// window, and waits until the popup has settled.
async function openInTheMiddle(trigger: Locator, popup: Locator) {
  await expect(trigger).toBeVisible();
  await trigger.evaluate(element => element.scrollIntoView({ block: 'center' }));
  await trigger.click();
  await expect(popup).toBeVisible();
  await popup.evaluate(element => Promise.all(element.getAnimations({ subtree: true }).map(animation => animation.finished.catch(() => {}))));
}

async function expectWhole(page: Page, popup: Locator) {
  const { width, height } = page.viewportSize()!;
  await expect.poll(async () => {
    const box = (await popup.boundingBox())!;
    return box.x >= 0 && box.y >= 0 && box.x + box.width <= width && box.y + box.height <= height
      ? 'whole'
      : `from ${box.x},${box.y} to ${box.x + box.width},${box.y + box.height} in ${width}x${height}`;
  }).toBe('whole');
}

for (const [width, height] of [[320, 256], [667, 320], [844, 390]]) {
  test(`a select's list shows whole in a ${width} by ${height} window`, async ({ page }) => {
    await page.setViewportSize({ width, height });
    await page.goto('/test/city/single-line-select');
    await page.waitForLoadState('load');
    const popup = page.locator('#Tags-popover');
    await openInTheMiddle(page.locator('#Tags-trigger [data-select-actions] > svg'), popup);
    await expectWhole(page, popup);
  });
}

test('a table\'s filters show whole in a 320 by 256 window', async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 256 });
  await page.goto('/test/city/two-tables');
  await page.waitForLoadState('load');
  const filters = page.locator('.ir-filter-popover').first();
  const popup = filters.locator('.ir-filter-popover-content');
  await openInTheMiddle(filters.locator('.ir-filter-popover-trigger'), popup);
  await expectWhole(page, popup);
});

// The popup opened upwards, and the page's top bar covered its title and Reset.
test('a table\'s filters keep clear of the top bar in a short window', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 560 });
  await page.goto('/test/city/date-filter');
  await page.waitForLoadState('load');
  const popup = page.locator('.ir-filter-popover-content', { hasText: 'Reset' });
  await page.locator('button[aria-label="Filters"]').click();
  await expect(popup).toBeVisible();
  await popup.evaluate(element => Promise.all(element.getAnimations({ subtree: true }).map(animation => animation.finished.catch(() => {}))));
  await expectWhole(page, popup);
  const bar = (await page.locator('.ir-nav-header').boundingBox())!;
  expect((await popup.boundingBox())!.y).toBeGreaterThanOrEqual(bar.y + bar.height);
});

// Over its trigger to show whole, the list still belongs to it: it goes out
// of view with the trigger instead of staying behind over the page.
test('a list over its trigger scrolls away with it', async ({ page }) => {
  await page.setViewportSize({ width: 667, height: 320 });
  await page.goto('/test/city/single-line-select');
  await page.waitForLoadState('load');
  const trigger = page.locator('#Tags-trigger');
  const popup = page.locator('#Tags-popover');
  await openInTheMiddle(trigger.locator('[data-select-actions] > svg'), popup);
  await trigger.evaluate(element => {
    // Room to scroll the field out of the window.
    element.closest('form')!.style.paddingBottom = '100vh';
    let area = element.parentElement!;
    while (area !== document.documentElement && !/auto|scroll/.test(getComputedStyle(area).overflowY)) area = area.parentElement!;
    area.scrollTop += element.getBoundingClientRect().bottom + 40;
  });
  await expect.poll(async () => {
    if (!(await popup.isVisible())) return 'closed';
    const [list, field] = [(await popup.boundingBox())!, (await trigger.boundingBox())!];
    const end = field.y + field.height;
    if (end > 0) return 'the field is still in view';
    return list.y >= end && list.y - end < 10 ? 'beside it' : `the list is at ${list.y}, the field ends at ${end}`;
  }).toMatch(/^(closed|beside it)$/);
});
