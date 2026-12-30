import { test, expect, Page } from '../fixtures';

/**
 * A table's data columns share its width. Before, each data column was as
 * wide as its content and a spacer column took the rest, so a wide table kept
 * its columns in a block on the left and gave its row actions most of the
 * room.
 *
 * A column the user resizes keeps that width and the columns nobody resized
 * take up the difference. Script never gives the table a width: a refresh
 * holds the columns where they were, and the hold goes when the table's own
 * width changes.
 *
 * The browser's table layout does the sharing, so these run in every engine.
 */

const URL = '/test/city/column-widths';

type Layout = {
  wrapper: number;
  table: number;
  columns: Record<string, number>;
  spacer: number;
  actions: number;
  firstRow: string;
};

async function gotoWidths(page: Page, query = '') {
  await page.goto(URL + query);
  await page.waitForSelector('table.ir-table tbody tr', { state: 'visible' });
}

async function layout(page: Page): Promise<Layout> {
  return page.locator('[data-table-root]').evaluate(root => {
    const table = root.querySelector('table.ir-table')!;
    const width = (element: Element | null) => element ? element.getBoundingClientRect().width : 0;
    const columns: Record<string, number> = {};
    table.querySelectorAll<HTMLElement>('thead th[data-col-key]').forEach(th => {
      columns[th.dataset.colKey!] = width(th);
    });
    return {
      wrapper: (table.parentElement as HTMLElement).clientWidth,
      table: width(table),
      columns,
      spacer: width(table.querySelector('thead th.ir-table-spacer-cell')),
      actions: width(table.querySelector('thead th:last-child')),
      firstRow: table.querySelector('tbody td[data-col-key="Name"]')?.textContent?.trim() ?? '',
    };
  });
}

function sum(values: number[]): number {
  return values.reduce((total, value) => total + value, 0);
}

test.use({ viewport: { width: 1280, height: 720 } });

test('data columns share the table\'s width and the actions column fits its button', async ({ page }) => {
  await gotoWidths(page);
  const at = await layout(page);

  expect(at.table, 'the table is as wide as its wrapper').toBeCloseTo(at.wrapper, 0);
  expect(at.spacer, 'the spacer takes nothing while a column is free to grow').toBeLessThan(0.5);
  expect(sum(Object.values(at.columns)) + at.actions, 'the data and the actions fill the table')
    .toBeGreaterThan(at.table - 1);
  // A city's name is under 100px wide: the column has taken its share.
  expect(at.columns.Name).toBeGreaterThan(250);
  expect(at.actions, 'the actions column is as wide as its button').toBeLessThan(120);
});

for (const density of ['compact', 'mini']) {
  test(`a ${density} table's spacer takes nothing while a column is free to grow`, async ({ page }) => {
    // The dense densities pad every cell, the spacer's included unless its
    // own rule outranks theirs, and a padded spacer takes a share.
    await page.goto(`${URL}-${density}`);
    await page.waitForSelector('table.ir-table tbody tr', { state: 'visible' });
    const at = await layout(page);

    expect(at.table).toBeCloseTo(at.wrapper, 0);
    expect(at.spacer).toBeLessThan(0.5);
  });
}

test('a click anywhere along a wide header sorts its column', async ({ page }) => {
  await gotoWidths(page);
  const header = page.locator('th[data-col-key="Name"]');
  const box = (await header.boundingBox())!;
  // The label sits at the start of the cell: click well past it.
  expect(box.width).toBeGreaterThan(250);

  const [request] = await Promise.all([
    page.waitForRequest(req => /sort(\[|%5B)/.test(req.url())),
    page.mouse.click(box.x + box.width - 40, box.y + box.height / 2),
  ]);
  expect(decodeURIComponent(request.url())).toContain('[Name]');
});

test('a resized column is exactly as wide as it was set, even narrower than its content', async ({ page }) => {
  await gotoWidths(page, '?widths_col_widths=Name%3A60');
  const at = await layout(page);

  // The cell's padding is part of the width: the content is cropped inside it.
  expect(at.columns.Name).toBeCloseTo(60, 0);
  expect(at.table).toBeCloseTo(at.wrapper, 0);
  expect(at.spacer).toBeLessThan(0.5);
});

test('once every column is sized the spacer takes what is left', async ({ page }) => {
  await gotoWidths(page, '?widths_col_widths=Name%3A220,Region%3A180,Population%3A140');
  const at = await layout(page);

  expect(at.columns.Name).toBeCloseTo(220, 0);
  expect(at.columns.Region).toBeCloseTo(180, 0);
  expect(at.columns.Population).toBeCloseTo(140, 0);
  expect(at.table).toBeCloseTo(at.wrapper, 0);
  expect(at.spacer).toBeGreaterThan(300);
});

test('a column wider than the room left scrolls the table sideways', async ({ page }) => {
  await gotoWidths(page, '?widths_col_widths=Name%3A1600');
  const at = await layout(page);

  expect(at.columns.Name).toBeCloseTo(1600, 0);
  expect(at.table).toBeGreaterThan(at.wrapper + 300);
  // The other columns are down to their content before the table scrolls.
  expect(at.columns.Region).toBeLessThan(120);
});

// A reload replaces the element that scrolls. The table went back to its first
// column, and the column the reader had just sorted by was out of sight.
test('a sort leaves a table that is scrolled sideways where it was', async ({ page }) => {
  await gotoWidths(page, '?widths_col_widths=Name%3A1600');
  const area = page.locator('.ir-table-scroll-wrapper');
  const end = await area.evaluate(element => {
    element.scrollLeft = element.scrollWidth;
    return element.scrollLeft;
  });
  expect(end, 'the table scrolls sideways').toBeGreaterThan(300);

  // The scroll position of every frame from here on.
  await page.evaluate(() => {
    const seen: number[] = [];
    (window as any).__sideways = seen;
    const tick = () => {
      const element = document.querySelector('.ir-table-scroll-wrapper');
      if (element) seen.push(Math.round(element.scrollLeft));
      requestAnimationFrame(tick);
    };
    requestAnimationFrame(tick);
  });
  const first = (await layout(page)).firstRow;
  await page.locator('th[data-col-key="Population"] [data-sort-col]').click();
  await expect.poll(async () => (await layout(page)).firstRow, 'sorted by population').not.toBe(first);
  await page.waitForTimeout(300);

  const seen = await page.evaluate(() => (window as any).__sideways as number[]);
  expect([...new Set(seen)], 'where the table was in every frame').toEqual([Math.round(end)]);
});

test('a dragged divider stays under the pointer and the other columns take up the change', async ({ page }) => {
  await gotoWidths(page);
  const before = await layout(page);

  // Region has a column to its left that nobody resized, which gives up part
  // of the change and so moves Region's own left edge.
  const divider = page.locator('th[data-col-key="Region"] .ir-table-col-resize-handle');
  const box = (await divider.boundingBox())!;
  const y = box.y + box.height / 2;
  const startX = box.x + box.width / 2;
  await page.mouse.move(startX, y);
  await page.mouse.down();
  await page.mouse.move(startX + 90, y, { steps: 9 });
  const dragged = (await divider.boundingBox())!;
  await page.mouse.up();

  expect(dragged.x + dragged.width / 2, 'the divider is under the pointer').toBeCloseTo(startX + 90, 0);

  const after = await layout(page);
  expect(after.table, 'the table still fills its wrapper').toBeCloseTo(after.wrapper, 0);
  expect(after.spacer).toBeLessThan(0.5);
  expect(after.columns.Name, 'Name gave up part of the change').toBeLessThan(before.columns.Name - 10);
  expect(after.columns.Population, 'so did Population').toBeLessThan(before.columns.Population - 10);
  expect(after.columns.Region).toBeGreaterThan(before.columns.Region + 90);

  // The width is kept in the URL and survives a reload.
  await expect(page).toHaveURL(/widths_col_widths=Region%3A\d+/);
  await page.reload();
  await page.waitForSelector('table.ir-table tbody tr', { state: 'visible' });
  const reloaded = await layout(page);
  expect(reloaded.columns.Region).toBeCloseTo(after.columns.Region, 0);
  expect(reloaded.columns.Name).toBeCloseTo(after.columns.Name, 0);
});

test('columns stay where they are across a page change, then follow the table\'s width', async ({ page }) => {
  // The second page's cities, loaded fresh, share the width differently.
  await gotoWidths(page, '?widths_page=2');
  const fresh = await layout(page);

  await gotoWidths(page);
  const first = await layout(page);
  expect(Math.abs(fresh.columns.Name - first.columns.Name), 'the two pages lay out differently on their own')
    .toBeGreaterThan(2);

  await page.locator('nav[aria-label="Pagination"]').getByRole('button', { name: 'Next' }).click();
  await expect.poll(async () => (await layout(page)).firstRow).not.toBe(first.firstRow);
  const second = await layout(page);
  for (const key of Object.keys(first.columns)) {
    expect(second.columns[key], `${key} did not move`).toBeCloseTo(first.columns[key], 0);
  }
  expect(second.table).toBeCloseTo(second.wrapper, 0);

  // The held widths were measured for the old width. A wider table shares
  // the new room, and a narrower one gives it back, instead of stopping short
  // or scrolling.
  await page.setViewportSize({ width: 1500, height: 720 });
  await expect.poll(async () => (await layout(page)).wrapper).toBeGreaterThan(second.wrapper + 100);
  await expect.poll(async () => {
    const at = await layout(page);
    return Math.abs(at.table - at.wrapper) + at.spacer;
  }).toBeLessThan(1);
  expect((await layout(page)).columns.Name).toBeGreaterThan(second.columns.Name + 20);

  await page.setViewportSize({ width: 1000, height: 720 });
  await expect.poll(async () => (await layout(page)).wrapper).toBeLessThan(second.wrapper - 100);
  await expect.poll(async () => {
    const at = await layout(page);
    return Math.abs(at.table - at.wrapper) + at.spacer;
  }).toBeLessThan(1);
});
