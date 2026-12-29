import { test, expect, type Page } from '../fixtures';
import { ringCutBy } from '../support/focus_ring';

/**
 * The browser scrolls a control that Tab reaches just into view, flush with
 * the edge of the area that scrolls, which cut off the ring the control draws
 * outside itself. One that already shows in part at the side it leaves where
 * it is, so its end was cut off too. Each area that scrolls leaves room for a
 * ring, and brings the whole control into view. The windows here are sized so
 * that the next control shows in part, where the browser scrolls least.
 */

// Presses a key a number of times and gives, for each control it reached
// inside the area, what cuts off its ring.
async function cutOnTheWay(page: Page, key: string, times: number, area: string, ring: number) {
  const cut: string[] = [];
  for (let i = 0; i < times; i++) {
    await page.keyboard.press(key);
    const control = page.locator(`${area} :focus`);
    if (await control.count() === 0) continue;
    const by = await ringCutBy(control, ring);
    if (by.length > 0) cut.push(`${await control.innerText()}: ${by.join(', ')}`);
  }
  return cut;
}

test.describe('A control Tab scrolls into view keeps its focus ring', () => {
  test('in the main area, above its bottom edge and below the top bar', async ({ page }) => {
    await page.setViewportSize({ width: 1200, height: 440 });
    await page.goto('/test/city/row-menu');
    await page.getByRole('button', { name: 'Row actions' }).first().focus();
    const down = await cutOnTheWay(page, 'Tab', 7, '[data-main]', 3);

    const up: string[] = [];
    for (let i = 0; i < 12; i++) {
      await page.keyboard.press('Shift+Tab');
      const below = await page.locator('[data-main] :focus').evaluate(control =>
        control.closest('.ir-nav-header') ? 99 : control.getBoundingClientRect().top - document.querySelector('.ir-nav-header')!.getBoundingClientRect().bottom);
      if (below < 3) up.push(`press ${i}: ${below}px below the bar`);
    }
    expect({ down, up }).toEqual({ down: [], up: [] });
  });

  test("in the sidebar's links", async ({ page }) => {
    await page.setViewportSize({ width: 1200, height: 440 });
    await page.goto('/test/city');
    await page.locator('[data-sidebar-section] a').first().focus();
    const down = await cutOnTheWay(page, 'Tab', 14, '[data-sidebar-section]', 2);
    const up = await cutOnTheWay(page, 'Shift+Tab', 12, '[data-sidebar-section]', 2);
    expect({ down, up }).toEqual({ down: [], up: [] });
  });

  test('in a table that scrolls sideways', async ({ page }) => {
    await page.setViewportSize({ width: 375, height: 800 });
    await page.goto('/test/city/row-colours');
    await page.locator('tbody tr[data-row-id]').first().getByRole('button', { name: 'Open' }).focus();
    expect(await cutOnTheWay(page, 'Tab', 2, '.ir-table-scroll-wrapper', 3)).toEqual([]);
  });

  test('in a strip of tabs that scrolls sideways', async ({ page }) => {
    await page.setViewportSize({ width: 280, height: 800 });
    await page.goto('/test/city/tabs/filtered');
    await page.getByRole('tab', { name: 'Edmonton' }).focus();
    const forward = await cutOnTheWay(page, 'ArrowRight', 2, '[role="tablist"]', 3);
    const back = await cutOnTheWay(page, 'ArrowLeft', 2, '[role="tablist"]', 3);
    expect({ forward, back }).toEqual({ forward: [], back: [] });
  });

  test("in a table's list of active filters", async ({ page }) => {
    await page.setViewportSize({ width: 640, height: 800 });
    await page.goto('/test/city');
    await page.locator('input[name="Region"]').fill('Edmonton');
    const chips = page.locator('.ir-active-filter-badge');
    await expect(chips).toHaveCount(1);
    await page.locator('.ir-table th', { hasText: 'Name' }).first().click();
    await expect(chips).toHaveCount(2);
    await page.locator('[data-table-search]').first().fill('e');
    await expect(chips).toHaveCount(3);
    await chips.first().focus();
    const forward = await cutOnTheWay(page, 'Tab', 2, '.ir-active-filters-list', 3);
    const back = await cutOnTheWay(page, 'Shift+Tab', 2, '.ir-active-filters-list', 3);
    expect({ forward, back }).toEqual({ forward: [], back: [] });
  });
});
