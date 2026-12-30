import { test, expect, type Locator, type Page } from '../fixtures';

/**
 * While rows are selected, a bar above them counts them and offers to select
 * every row that matches the table's search and filters, whichever page it is
 * on. The selection is a list of IDs: it outlives a change of filters, and a
 * bulk action runs on exactly the rows in it.
 *
 * The bars open above the rows, so the page scrolls by as much as they push
 * the rows down: the row under the pointer stays there.
 */

const PAGED = '/test/city/paged-actions';
const INFINITE = '/test/city/infinite-actions';
const LONG = '/test/entry/long-select';

const tableRoot = (page: Page) => page.locator('[data-table-root]');
const selectionBar = (page: Page) => page.locator('[data-table-selection-bar]');
const count = (page: Page) => selectionBar(page).getByRole('status');
const selectAll = (page: Page) => selectionBar(page).getByRole('button', { name: /^Select all/ });
const removeSelections = (page: Page) => selectionBar(page).getByRole('button', { name: 'Remove selections' });
const boxes = (page: Page) => tableRoot(page).locator('[data-table-select-row]');
const boxOf = (page: Page, name: string) => tableRoot(page).locator('tr[data-row-id]', { hasText: name }).locator('[data-table-select-row]');

async function open(page: Page, url: string) {
  await page.goto(url);
  await expect(boxes(page).first()).toBeVisible();
  await expect(selectionBar(page).getByRole('button')).toHaveCount(0);
}

// Changes the region the table is filtered by, and waits for its rows.
async function filterRegion(page: Page, region: string) {
  const reloaded = page.waitForResponse(response => response.url().includes('/table/data') && response.ok());
  await page.locator('input[name="Region"]').fill(region);
  await reloaded;
  await expect.poll(() => page.evaluate(() => (window as any).Alpine.$data(document.querySelector('[data-table-root]')).tableReloadInFlight)).toBe(false);
}

// Opens a live table, once the page hears of updates: it misses earlier ones.
async function openLive(page: Page, url: string) {
  await open(page, url);
  await page.waitForFunction(() => {
    const root = document.querySelector('[x-data="global_sse"]');
    return root !== null && (window as any).Alpine?.$data?.(root)?.connected === true;
  });
}

test('select all takes the matching rows of every page, and a bulk action runs on exactly those', async ({ page }) => {
  await open(page, '/test/city?per_page=2');
  await boxOf(page, 'Auckland').check();
  await expect(count(page)).toHaveText('1 selected');
  await expect(selectAll(page)).toHaveText('Select all 15');

  await filterRegion(page, 'Kamloops');
  await expect(selectAll(page)).toHaveText('Select all 5');
  await selectAll(page).click();
  await expect(count(page)).toHaveText('6 selected');
  await expect(boxOf(page, 'Montreal')).toBeChecked();
  // Greyed, and still there: a double click must not reach its neighbour.
  await expect(selectAll(page)).toHaveAttribute('aria-disabled', 'true');

  await filterRegion(page, '');
  await expect(count(page)).toHaveText('6 selected');
  await expect(selectAll(page)).toHaveText('Select all 15');
  await expect(selectAll(page)).not.toHaveAttribute('aria-disabled', 'true');
  await expect(boxOf(page, 'Auckland')).toBeChecked();
  await expect(boxOf(page, 'Berlin')).not.toBeChecked();
  await page.locator('input[name="Region"]').blur();
  await page.keyboard.press('End');
  await expect(boxOf(page, 'Zurich')).toBeChecked();

  const verification = page.waitForResponse(response => response.url().includes('/bulk-actions/verify-selected'));
  await tableRoot(page).getByRole('button', { name: 'Verify selected', exact: true }).click();
  const response = await verification;
  expect(response.headers()['x-iridium-e2e-selected-count']).toBe('6');
  const sent: string[] = JSON.parse(new URLSearchParams(response.request().postData() ?? '').get('ids') ?? '[]');
  const names = await Promise.all(sent.map(async id => (await (await page.request.get(`/e2e/city?id=${id}`)).json()).name));
  expect(names.sort()).toEqual(['Auckland', 'Montreal', 'Ottawa', 'Toronto', 'Vancouver', 'Zurich']);
  await expect(count(page)).toHaveText('');
});

for (const [size, viewport] of [['in a wide window', { width: 1280, height: 720 }], ['on a phone', { width: 390, height: 844 }], ['in a window taller than the page', { width: 1280, height: 1500 }]] as const) {
  for (const [kind, url] of [['a paged', PAGED], ['an infinite', INFINITE]] as const) {
    test(`ticking one row after another in ${kind} table ticks the rows aimed at, ${size}`, async ({ page }) => {
      await page.setViewportSize(viewport);
      await open(page, url);
      const places = await boxes(page).evaluateAll(inputs => inputs.slice(0, 4).map(input => {
        const box = input.getBoundingClientRect();
        return { x: box.x + box.width / 2, y: box.y + box.height / 2 };
      }));
      const ticked = () => boxes(page).evaluateAll(inputs => inputs.flatMap((input, row) => ((input as HTMLInputElement).checked ? [row] : [])));
      // Clicks where a row was before any bar opened, and gives the bars, and
      // the browser's own scroll anchoring, time to move something.
      const clickPlace = async (row: number, selected: number[]) => {
        await page.mouse.click(places[row].x, places[row].y);
        await page.waitForTimeout(400);
        expect(await ticked()).toEqual(selected);
      };

      await clickPlace(2, [2]);
      await clickPlace(3, [2, 3]);
      await clickPlace(1, [1, 2, 3]);
      await expect(tableRoot(page).getByText('3 selected', { exact: true })).toBeVisible();
      await clickPlace(3, [1, 2]);
      await clickPlace(2, [1]);
      await clickPlace(1, []);
      const after = (await boxes(page).nth(1).boundingBox())!;
      expect(Math.abs(after.y + after.height / 2 - places[1].y), 'the rows are back where they were').toBeLessThan(1);
    });
  }
}

// The bar opened at the top of its table, out of view for someone who ticked a
// row far below: only the row's own box showed that anything was selected.
for (const [size, viewport] of [['in a wide window', { width: 1280, height: 600 }], ['on a phone', { width: 390, height: 700 }]] as const) {
  for (const [kind, url] of [['a paged', '/test/city?per_page=25'], ['an infinite', INFINITE]] as const) {
    test(`the bar of ${kind} table shows below the top bar while the table's top is out of view, ${size}`, async ({ page }) => {
      await page.setViewportSize(viewport);
      await open(page, url);
      const main = page.locator('[data-main]');
      const topBar = page.locator('.ir-nav-header');
      const bottomOf = async (locator: Locator) => { const box = (await locator.boundingBox())!; return box.y + box.height; };
      const table = tableRoot(page).locator('.ir-table-content-wrapper');
      await main.evaluate(scroller => scroller.scrollTo({ top: scroller.scrollHeight, behavior: 'instant' }));
      expect((await table.boundingBox())!.y, 'the top of the rows is behind the top bar').toBeLessThan(await bottomOf(topBar));

      const row = boxOf(page, 'Istanbul');
      const place = (await row.boundingBox())!;
      await page.mouse.click(place.x + place.width / 2, place.y + place.height / 2);
      await expect(row).toBeChecked();
      await expect(count(page)).toHaveText('1 selected');
      expect(Math.abs((await row.boundingBox())!.y - place.y), 'the row stays under the pointer').toBeLessThan(1);
      const below = await bottomOf(topBar);
      expect(Math.abs((await selectionBar(page).boundingBox())!.y - below), 'the bar is right below the top bar').toBeLessThan(1);

      // Nothing covers it, and it covers no row that takes the focus.
      await selectAll(page).click();
      await expect(count(page)).toHaveText('15 selected');
      const behind = boxOf(page, 'Berlin');
      await main.evaluate((scroller, top) => scroller.scrollBy({ top, behavior: 'instant' }), (await behind.boundingBox())!.y - below - 10);
      const barEnd = await bottomOf(selectionBar(page));
      expect(await bottomOf(behind), 'the row is behind the bar').toBeLessThan(barEnd);
      await behind.focus();
      expect((await behind.boundingBox())!.y, 'the focused row is below the bar').toBeGreaterThanOrEqual(barEnd);

      // Back at the top of the table, the bar is above the column headers.
      await main.evaluate(scroller => scroller.scrollTo({ top: 0, behavior: 'instant' }));
      expect(await bottomOf(selectionBar(page))).toBeLessThanOrEqual((await table.boundingBox())!.y + 1);
    });
  }
}

// A press scrolled the row it was on into view, so a click close to the edge
// was let go over the next row, and selected nothing.
for (const edge of ['top', 'bottom'] as const) {
  test(`a click on a row that the ${edge} of the page cuts off selects it where it is`, async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 420 });
    await open(page, '/test/city/click-to-select?per_page=25');
    const main = page.locator('[data-main]');
    const row = tableRoot(page).locator('tr[data-row-id]').nth(5);
    const from = (await row.boundingBox())!;
    const [topBar, area] = [(await page.locator('.ir-nav-header').boundingBox())!, (await main.boundingBox())!];
    const line = edge === 'top' ? topBar.y + topBar.height : area.y + area.height;
    const cutOff = edge === 'top' ? from.y + 20 - line : from.y + from.height - 20 - line;
    await main.evaluate((scroller, top) => scroller.scrollBy({ top, behavior: 'instant' }), cutOff);

    const place = (await row.boundingBox())!;
    await page.mouse.click(place.x + 300, edge === 'top' ? line + 3 : line - 3, { delay: 50 });
    await expect(row.locator('[data-table-select-row]')).toBeChecked();
    expect(Math.abs((await row.boundingBox())!.y - place.y), 'the row stays under the pointer').toBeLessThan(1);
  });
}

// In Chrome a box keeps the focus once it's clicked, and the table's keys did
// nothing there.
test("the arrow keys go on from the row that was ticked", async ({ page }) => {
  await open(page, '/test/city?per_page=5');
  const rows = tableRoot(page).locator('tr[data-row-id]');
  await boxes(page).nth(2).focus();
  await page.keyboard.press('Space');
  await expect(boxes(page).nth(2)).toBeChecked();
  await page.keyboard.press('ArrowDown');
  await expect(rows.nth(3)).toBeFocused();
  await expect(count(page)).toHaveText('1 selected');

  await boxes(page).nth(2).focus();
  await page.keyboard.press('ArrowRight');
  await expect(tableRoot(page).locator('[data-current-page]').first()).toHaveAttribute('data-current-page', '2');
});

// Letting go over another row than the pressed one gives no row a click. The
// next click was taken for it, and did nothing.
test('a click after a Shift+drag over rows selects its row', async ({ page }) => {
  await open(page, '/test/city/click-to-select?per_page=25');
  const rows = tableRoot(page).locator('tr[data-row-id]');
  const middle = async (row: number) => {
    const box = (await rows.nth(row).boundingBox())!;
    return [box.x + 300, box.y + box.height / 2] as const;
  };
  await page.mouse.move(...await middle(1));
  await page.keyboard.down('Shift');
  await page.mouse.down();
  await page.mouse.move(...await middle(3), { steps: 8 });
  await page.mouse.up();
  await page.keyboard.up('Shift');
  await expect(count(page)).toHaveText('3 selected');

  await page.mouse.click(...await middle(5));
  await expect(rows.nth(5).locator('[data-table-select-row]')).toBeChecked();
  await expect(count(page)).toHaveText('4 selected');
});

test('a page prints without the room its rows took to stay in place', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 1500 });
  await open(page, PAGED);
  await boxes(page).first().check();
  await expect.poll(() => page.locator('[data-main]').evaluate(main => main.scrollTop)).toBeGreaterThan(0);

  await page.emulateMedia({ media: 'print' });
  const { content, printed } = await page.evaluate(() => ({ content: document.body.offsetHeight, printed: document.body.scrollHeight }));
  expect(printed, 'nothing reaches past the content, onto a blank sheet').toBe(content);
});

test('the bar works from the keyboard, and says each count once', async ({ page }) => {
  await open(page, PAGED);
  await count(page).evaluate(status => {
    const heard: string[] = [];
    (window as any).heard = heard;
    new MutationObserver(() => heard.push(status.textContent ?? '')).observe(status, { childList: true, characterData: true, subtree: true });
  });
  await boxes(page).nth(0).focus();
  await page.keyboard.press('Space');
  await boxes(page).nth(1).focus();
  await page.keyboard.press('Space');
  await expect(count(page)).toHaveText('2 selected');

  await selectAll(page).focus();
  await page.keyboard.press('Enter');
  await expect(count(page)).toHaveText('15 selected');
  // It has nothing left to add, and keeps focus.
  await expect(selectAll(page)).toHaveAttribute('aria-disabled', 'true');
  await expect(selectAll(page)).toBeFocused();
  await removeSelections(page).focus();
  await page.keyboard.press('Enter');
  await expect(selectionBar(page).getByRole('button')).toHaveCount(0);
  // The button is gone, so the box that selects the rows on screen has focus.
  await expect(tableRoot(page).locator('[data-table-select-all]')).toBeFocused();
  await expect(boxes(page).nth(0)).not.toBeChecked();
  expect(await page.evaluate(() => (window as any).heard)).toEqual(['1 selected', '2 selected', '15 selected', '']);
});

test('select all follows a live update, and takes no more rows than a bulk action does', async ({ page }) => {
  await openLive(page, LONG);
  await boxes(page).first().check();
  await expect(selectAll(page)).toHaveText('Select all 3,000');
  await expect(selectAll(page)).toHaveAttribute('aria-disabled', 'true');
  await expect(selectAll(page)).toHaveAccessibleDescription('Too many rows to select at once. Limit: 1,000');

  // Someone else removes 2,000 of them.
  await page.request.post('/e2e/entries?remove=1001-3000&feid=long-select-entries');
  await expect(selectAll(page)).toHaveText('Select all 1,000');
  await expect(selectAll(page)).toHaveAccessibleDescription('');
  await selectAll(page).click();
  await expect(count(page)).toHaveText('1,000 selected');

  const counted = page.waitForResponse(response => response.url().includes('/bulk-actions/count-selected'));
  await tableRoot(page).getByRole('button', { name: 'Count selected', exact: true }).click();
  expect((await counted).headers()['x-iridium-e2e-selected-count']).toBe('1000');
});

test("a live update of a paged table's rows changes what select all offers", async ({ page }) => {
  await openLive(page, PAGED);
  await filterRegion(page, 'Kamloops');
  await tableRoot(page).locator('[data-table-select-all]').check();
  await expect(count(page)).toHaveText('5 selected');
  await expect(selectAll(page)).toHaveAttribute('aria-disabled', 'true');

  // A city moves to the region: one more row matches, and it isn't selected.
  const feid = await tableRoot(page).getAttribute('id');
  await page.request.post(`/e2e/city-region?id=1&region=Kamloops&feid=${feid}`);
  await expect(selectAll(page)).toHaveText('Select all 6');
  await expect(selectAll(page)).not.toHaveAttribute('aria-disabled', 'true');
  await expect(count(page)).toHaveText('5 selected');
});
