import { test, expect, Page } from '../fixtures';
import { ringCutBy } from '../support/focus_ring';

/**
 * A tab strip wider than its container wrapped onto more rows, centred, and
 * read as several strips: on a phone the demo's activity log showed four of
 * its kinds on one row and "Team" alone under them. A strip now stays on one
 * row and scrolls sideways, with a shadow at an end that has more tabs
 * beyond it. A tab filter above a table, now as wide as its row of tabs, may
 * still be narrower than that, so it never widens the page.
 */

const labels = ['Orders', 'Shipping', 'Stock', 'Catalogue', 'Team'];

function markup(width: number, aboveTable = false): string {
  const tabs = labels.map((label, i) => `<button type="button" role="tab" aria-selected="${i === 0}"><span>${label}</span></button>`).join('');
  const strip = `<div class="ir-tabs"><nav role="tablist" aria-orientation="horizontal">${tabs}</nav></div>`;
  const body = aboveTable
    ? `<div class="ir-table-pinned-filters"><div class="ir-field-wrapper">${strip}</div></div>`
    : strip;
  return `<!doctype html><html><head>
    <link rel="stylesheet" href="/static/assets/css/ir-theme.css">
    <link rel="stylesheet" href="/static/assets/css/iridium.css">
    </head><body class="p-6"><div id="box" style="width: ${width}px">${body}</div></body></html>`;
}

async function strip(page: Page, width: number, aboveTable = false) {
  await page.setContent(markup(width, aboveTable));
  return page.evaluate(() => {
    const list = document.querySelector('[role="tablist"]')!;
    const tabs = [...list.querySelectorAll('[role="tab"]')].map(tab => tab.getBoundingClientRect());
    const box = list.getBoundingClientRect();
    return {
      rows: new Set(tabs.map(tab => Math.round(tab.top))).size,
      scrolls: list.scrollWidth > list.clientWidth,
      width: box.width,
      room: document.getElementById('box')!.getBoundingClientRect().width,
      firstTabLeft: tabs[0].left - box.left,
      tabsWidth: tabs[tabs.length - 1].right - tabs[0].left,
    };
  });
}

test.beforeEach(async ({ page }) => {
  await page.setViewportSize({ width: 1200, height: 800 });
  await page.goto('/test/city');
});

test('a strip wider than its container stays on one row and scrolls', async ({ page }) => {
  const result = await strip(page, 300);
  expect(result.rows, 'the tabs are on one row').toBe(1);
  expect(result.scrolls, 'the strip scrolls sideways').toBe(true);
  expect(result.width).toBeLessThanOrEqual(result.room);
  expect(result.firstTabLeft, 'the first tab is not cut off').toBeGreaterThanOrEqual(0);
});

test('a strip that fits keeps to the width of its tabs', async ({ page }) => {
  const result = await strip(page, 900);
  expect(result.rows).toBe(1);
  expect(result.scrolls).toBe(false);
  expect(result.width - result.tabsWidth, 'only the pill\'s padding and border around the tabs').toBeLessThan(8);
});

test('a tab filter above a table scrolls rather than widening its row', async ({ page }) => {
  const result = await strip(page, 300, true);
  expect(result.rows).toBe(1);
  expect(result.scrolls).toBe(true);
  expect(result.width, 'the filter stays inside its row').toBeLessThanOrEqual(result.room);
});

// The strip clips what is drawn outside it, and its border took a pixel of the
// ring a focused tab draws 3px wide.
test("a focused tab's ring fits inside the strip, which is no taller for it", async ({ page }) => {
  await strip(page, 900);
  const first = page.getByRole('tab').first();
  expect(await ringCutBy(first, 3)).toEqual([]);
  const [list, tab] = [await page.getByRole('tablist').boundingBox(), await first.boundingBox()];
  expect(list!.height - tab!.height).toBe(6);
});

// The strips kept their choice in the scope around them, so a tab chosen in
// one was chosen in the other too.
test('each strip of tab buttons keeps its own choice', async ({ page }) => {
  await page.goto('/test/city/tab-buttons');
  const strip = (index: number) => page.getByRole('tablist').nth(index);
  const chosen = (index: number) => strip(index).getByRole('tab', { selected: true });

  await strip(0).getByRole('tab', { name: 'Week' }).click();
  await expect(chosen(0)).toHaveText(['Week']);
  await expect(chosen(1)).toHaveCount(0);

  await strip(1).getByRole('tab', { name: 'Day' }).click();
  await expect(chosen(1)).toHaveText(['Day']);
  await expect(chosen(0)).toHaveText(['Week']);
});
