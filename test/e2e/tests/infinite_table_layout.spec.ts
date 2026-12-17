import { test, expect, Locator, Page } from '../fixtures';

/**
 * The size of an infinitely scrolling table and the handle that resizes it.
 * In these tables only the smaller cities have a button, which makes their
 * rows taller, and the first city isn't one of them.
 *
 * The table was sized as if every row were as tall as the first. Its last row
 * was cut off by the table's edge, with nothing to show that the table
 * scrolled. The handle lay over the table's bottom corner, where it took the
 * clicks meant for the last row's button.
 */

const TABLE_URL = '/test/city/infinite-rows';
const BOTTOM_BAR_URL = '/test/city/infinite-rows-bar';
// Edmonton's five cities, of which only the last has a button.
const FIVE_ROWS = '?filter[Region]=Edmonton';

async function gotoTable(page: Page, url: string, rowCount: number) {
  await page.goto(url);
  await expect(page.locator('tbody tr[data-row-id]')).toHaveCount(rowCount);
  await expect(page.locator('.ir-table-scroll-wrapper')).toHaveAttribute('style', /height:/);
}

const tableHeight = async (page: Page) => (await page.locator('.ir-table-scroll-wrapper').boundingBox())!.height;

// Drags the resize handle, and returns the table's new height.
async function resizeBy(page: Page, distance: number) {
  const handle = page.locator('.ir-table-infinite-resize-handle, .ir-table-infinite-footer-resize-handle');
  await handle.scrollIntoViewIfNeeded();
  const height = await tableHeight(page) + distance;
  const box = (await handle.boundingBox())!;
  const x = box.x + box.width / 2;
  const y = box.y + box.height / 2;
  await page.mouse.move(x, y);
  await page.mouse.down();
  await page.mouse.move(x, y + distance, { steps: 5 });
  await page.mouse.up();
  await expect.poll(() => tableHeight(page), 'the table follows the handle').toBeCloseTo(height, 0);
  return height;
}

// What lies over the lower half of a button, where a click would miss it.
async function coveredBy(button: Locator) {
  return button.evaluate(button => {
    const { left, right, top, bottom } = button.getBoundingClientRect();
    const others = new Set<string>();
    for (let x = left + 4; x < right; x += 4) {
      for (let y = (top + bottom) / 2; y < bottom; y += 4) {
        const hit = document.elementFromPoint(x, y);
        if (!button.contains(hit)) others.add((hit?.closest('[class]')?.getAttribute('class') ?? 'nothing').split(' ')[0]);
      }
    }
    return [...others];
  });
}

// Where the rows end, and how much of the table is out of sight below its edge.
async function measureTable(page: Page) {
  return page.locator('.ir-table-scroll-wrapper').evaluate(wrapper => {
    const rows = Array.from(wrapper.querySelectorAll('tbody tr[data-row-id]'));
    const edge = wrapper.getBoundingClientRect().top + wrapper.clientHeight;
    return {
      rowHeights: rows.map(row => row.getBoundingClientRect().height),
      // The room left below each row; negative for a row the edge cuts off.
      roomBelow: rows.map(row => edge - row.getBoundingClientRect().bottom),
      hidden: wrapper.scrollHeight - wrapper.clientHeight,
    };
  });
}

test.describe('Infinite table height', () => {
  for (const { name, url } of [
    { name: 'a short table', url: TABLE_URL },
    { name: 'a short table with a bottom bar', url: BOTTOM_BAR_URL },
  ]) {
    test(`${name} shows the whole of a last row taller than its first`, async ({ page }) => {
      await gotoTable(page, url + FIVE_ROWS, 5);

      const table = await measureTable(page);
      expect(table.rowHeights[4], 'the last row is taller than the first').toBeGreaterThan(table.rowHeights[0] + 5);
      expect(table.roomBelow[4], 'the last row is cut off').toBeGreaterThanOrEqual(0);
      expect(table.hidden, 'the table scrolls though all its rows should show').toBeLessThanOrEqual(0);
    });
  }

  test('a long table shows ten whole rows', async ({ page }) => {
    await gotoTable(page, TABLE_URL, 15);

    const { rowHeights, roomBelow } = await measureTable(page);
    expect(new Set(rowHeights.slice(0, 10).map(Math.round)).size, 'the rows differ in height').toBeGreaterThan(1);
    expect(roomBelow[9], 'the tenth row is cut off').toBeGreaterThanOrEqual(0);
    expect(roomBelow[9], 'the table is taller than ten rows').toBeLessThan(4);
  });
});

test.describe('Infinite table resize handle', () => {
  const lastButton = (page: Page) => page.locator('tbody tr[data-row-id]').last().getByRole('button', { name: 'Inspect' });

  test("the last row's button takes a click at its right end", async ({ page }) => {
    await gotoTable(page, TABLE_URL + FIVE_ROWS, 5);

    const button = lastButton(page);
    const { width, height } = (await button.boundingBox())!;
    const [response] = await Promise.all([
      page.waitForResponse(response => 'x-iridium-e2e-inspected' in response.headers(), { timeout: 5_000 }),
      button.click({ position: { x: width - 10, y: height - 14 }, timeout: 5_000 }),
    ]);
    expect(response.headers()['x-iridium-e2e-inspected']).toBe('5');
  });

  test("the last row's button can be reached at the end of the scroll", async ({ page }) => {
    await gotoTable(page, TABLE_URL, 15);
    // Short enough to scroll as far as the back-to-top button needs to show.
    await resizeBy(page, -160);

    await page.locator('.ir-table-scroll-wrapper').evaluate(wrapper => { wrapper.scrollTop = wrapper.scrollHeight; });
    await expect(page.locator('.ir-table-infinite-scroll-top')).toHaveCSS('opacity', '0.8');
    // The back-to-top button can still overlap its top edge, so this looks at
    // the lower half.
    expect(await coveredBy(lastButton(page))).toEqual([]);
  });

  for (const { name, url } of [
    { name: 'the strip below the rows', url: TABLE_URL },
    { name: "the bottom bar's handle", url: BOTTOM_BAR_URL },
  ]) {
    test(`${name} resizes the table, which keeps that height on the next visit`, async ({ page }) => {
      await gotoTable(page, url, 15);
      await expect(page.getByRole('button', { name: 'Resize table' })).toHaveCount(1);

      const height = await resizeBy(page, -100);
      await gotoTable(page, url, 15);
      expect(await tableHeight(page)).toBeCloseTo(height, 0);
    });
  }
});

test.describe('Infinite table resize handle on a touch screen', () => {
  test.use({ hasTouch: true, isMobile: true, viewport: { width: 393, height: 727 } });

  // A swipe that starts on the handle resizes the table; beside it, it scrolls
  // the page.
  test('the handle fits a finger and leaves the rest of the strip to swipes', async ({ page }) => {
    await gotoTable(page, TABLE_URL, 15);

    const table = (await page.locator('.ir-table-scroll-wrapper').boundingBox())!;
    const handle = (await page.getByRole('button', { name: 'Resize table' }).boundingBox())!;
    expect(handle.y, 'the handle covers the rows').toBeGreaterThanOrEqual(table.y + table.height);
    expect(handle.height).toBeGreaterThanOrEqual(24);
    expect(handle.width).toBeGreaterThanOrEqual(24);
    expect(handle.width).toBeLessThan(table.width / 4);
  });
});
