import { test, expect, Page } from '../fixtures';

/**
 * Every row of a table with selectable rows, row actions and an actions menu
 * keeps its own Alpine components: the selection box (global_table_row_check)
 * and the actions menu (tableRowActionMenu) must evaluate in their own scope
 * after the first load, an infinite-scroll page, a sort, a filter and a live
 * refresh. The shared fixture fails a test on an uncaught error; Alpine also
 * logs an "Alpine Expression Error" before it throws.
 */

const pages = [
  { name: 'infinite', url: '/test/city/infinite-actions', infinite: true },
  { name: 'paged', url: '/test/city/paged-actions', infinite: false },
];

function watchAlpineErrors(page: Page) {
  const errors: string[] = [];
  page.on('console', message => {
    const text = message.text();
    if (/Alpine (Expression Error|Warning)|is not defined|Undefined variable/.test(text)) errors.push(text);
  });
  return errors;
}

async function gotoTable(page: Page, url: string) {
  await page.goto(url);
  await page.waitForFunction(() => (window as any).Alpine !== undefined && (window as any).htmx !== undefined);
  await expect(page.locator('table tbody tr[data-row-id]').first()).toBeVisible();
}

const rows = (page: Page) => page.locator('table tbody tr[data-row-id]');

// Every row's own action posts for that row, with the table's state.
async function expectOwnActions(page: Page, label: string, state = '') {
  const actions = await rows(page).evaluateAll(trs => trs.map(tr => ({
    row: (tr as HTMLElement).dataset.rowId,
    address: tr.querySelector('.ir-table-row-actions [hx-post]')?.getAttribute('hx-post'),
  })));
  for (const { row, address } of actions) {
    expect(address, `${label}: row ${row}'s own action`).toMatch(new RegExp(`/actions/${row}/inspect\\?.*${state}`));
  }
}

// The first and last rows' boxes follow the selection, and every row has its
// own menu state.
async function expectRowsWork(page: Page, label: string) {
  for (const row of [rows(page).first(), rows(page).last()]) {
    const box = row.locator('[data-table-select-row]');
    await box.check();
    await expect(box, `${label}: a row's box`).toBeChecked();
    await box.uncheck();
    await expect(box).not.toBeChecked();
  }
  const menus = await rows(page).evaluateAll(trs => trs.map(tr => typeof (window as any).Alpine.$data(tr)?.menuRendered));
  expect(menus.every(type => type === 'boolean'), `${label}: every row has its menu state`).toBe(true);
}

const tableId = (page: Page) => page.locator('[data-table-config]').first()
  .evaluate(el => JSON.parse(el.getAttribute('data-table-config') || '{}').feid as string);

async function liveRefresh(page: Page) {
  const feid = await tableId(page);
  const refreshed = page.waitForResponse(response => response.url().includes('table/row'));
  await page.evaluate(id => window.dispatchEvent(new CustomEvent(`sync-${id}`)), feid);
  await refreshed;
}

async function filterRegion(page: Page, region: string) {
  const filtered = page.waitForResponse(response => response.url().includes('table/data'));
  await page.locator('input[name="Region"]').fill(region);
  await filtered;
}

for (const { name, url, infinite } of pages) {
  test.describe(`Row components - ${name} table`, () => {
    // Every row's action has the same expression, so that an open page
    // doesn't keep one for each row it has ever shown. A refresh may give one
    // row's elements to another: the button must then act on its new row.
    test('an action acts on its own row, however the rows change', async ({ page }) => {
      await gotoTable(page, url);
      await expectOwnActions(page, 'first load');
      const expressions = await rows(page).evaluateAll(trs => trs.map(tr =>
        tr.querySelector('.ir-table-row-actions [hx-post]')?.getAttribute(':hx-post')));
      expect(new Set(expressions).size).toBe(1);

      const sorted = page.waitForResponse(response => response.url().includes('table/data'));
      await page.locator('[data-sort-col="Name"]').first().click();
      await sorted;
      await expect(rows(page).first()).toBeVisible();
      await expect.poll(() => rows(page).first().locator('.ir-table-row-actions [hx-post]').getAttribute('hx-post')).toContain('Name');
      await expectOwnActions(page, 'after sorting', 'sort%5BName%5D=');

      const ids = () => rows(page).evaluateAll(trs => trs.map(tr => (tr as HTMLElement).dataset.rowId));
      const before = await ids();
      const feid = await tableId(page);
      await filterRegion(page, 'Kamloops');
      await expect.poll(ids).not.toEqual(before);
      const filtered = await ids();
      await expectOwnActions(page, 'after filtering', 'filter%5BRegion%5D=Kamloops');

      // A city joins the rows, above some of them, and leaves them again.
      const joining = before.find(id => !filtered.includes(id))!;
      for (const region of ['Kamloops', 'Elsewhere']) {
        const refreshed = page.waitForResponse(response => response.url().includes('table/row'));
        const moved = await page.request.post(`/e2e/city-region?id=${joining}&region=${region}&feid=${encodeURIComponent(feid)}`);
        expect(moved.status()).toBe(204);
        await refreshed;
        await expect.poll(async () => (await ids()).includes(joining)).toBe(region === 'Kamloops');
        await expectOwnActions(page, `after a city moved to ${region}`, 'filter%5BRegion%5D=Kamloops');
      }

      const inspected = page.waitForResponse(response => response.url().includes('/inspect'));
      await rows(page).last().getByRole('button', { name: 'Inspect' }).click();
      expect((await inspected).headers()['x-iridium-e2e-inspected']).toBe((await ids()).at(-1));
    });

    test('every row keeps its selection box and menu through loads, sorts, filters and live refreshes', async ({ page }) => {
      const alpineErrors = watchAlpineErrors(page);
      await gotoTable(page, url);
      await expectRowsWork(page, 'first load');

      if (infinite) {
        await page.evaluate(() => window.scrollTo(0, document.body.scrollHeight));
        await expect(rows(page)).toHaveCount(15);
        await expectRowsWork(page, 'after scrolling');
      }

      const sorted = page.waitForResponse(response => response.url().includes('table/data'));
      await page.locator('[data-sort-col="Name"]').first().click();
      await sorted;
      await expect(rows(page).first()).toBeVisible();
      await expectRowsWork(page, 'after sorting');

      await filterRegion(page, 'Edmonton');
      await expect(rows(page).first()).toBeVisible();
      await expectRowsWork(page, 'after filtering');

      await liveRefresh(page);
      await expectRowsWork(page, 'after a live refresh');

      expect(alpineErrors).toEqual([]);
    });

    // A live refresh morphs the table body. When the table showed its empty
    // row, htmx kept that row for the first row of results, so Alpine never
    // set up the row's data and its selection box and menu threw
    // "rowSelected is not defined" and "menuRendered is not defined".
    test('rows that arrive by a live refresh on an empty table have their own components', async ({ page }) => {
      const alpineErrors = watchAlpineErrors(page);
      await gotoTable(page, url);
      await filterRegion(page, 'Atlantis');
      await expect(page.locator('.ir-table-empty-row')).toBeVisible();

      const feid = await tableId(page);
      const refreshed = page.waitForResponse(response => response.url().includes('table/row'));
      const moved = await page.request.post(`/e2e/city-region?id=1&region=Atlantis&feid=${encodeURIComponent(feid)}`);
      expect(moved.status()).toBe(204);
      await refreshed;

      await expect(rows(page)).toHaveCount(1);
      await expect(page.locator('.ir-table-empty-row')).toHaveCount(0);
      await expectRowsWork(page, 'the first row of results');
      expect(alpineErrors).toEqual([]);
    });
  });
}

// A row action's tooltip rendered inside its row, and the table's sticky
// header covered it: on the first row, where the tooltip opens over the
// header, only its bottom edge showed. It opens in <body>, above the header.
test('a first-row action\'s tooltip shows above the table header', async ({ page }) => {
  await gotoTable(page, '/test/city/paged-actions');
  await rows(page).first().getByRole('button', { name: 'Inspect' }).hover();
  const tooltip = page.locator('.ir-tooltip:visible', { hasText: 'Inspect this city' });
  await expect(tooltip).toBeVisible();
  const header = (await page.locator('thead th').first().boundingBox())!;
  const box = (await tooltip.boundingBox())!;
  expect(box.y).toBeLessThan(header.y + header.height);
  const onTop = await tooltip.evaluate((el: HTMLElement) => {
    // The pointer passes through a tooltip, so hit testing finds it only
    // while it is made to take the pointer.
    el.style.pointerEvents = 'auto';
    const r = el.getBoundingClientRect();
    const hit = document.elementFromPoint(r.left + r.width / 2, r.top + 4);
    el.style.pointerEvents = '';
    return !!hit && el.contains(hit);
  });
  expect(onTop).toBe(true);
});
