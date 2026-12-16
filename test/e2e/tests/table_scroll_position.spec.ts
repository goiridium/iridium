import { test, expect, Page } from '../fixtures';

/**
 * A filter, search or sort change replaces a table's rows. When the new
 * result was shorter, the page shortened under the reader and the browser
 * pulled the scroll position up, often to the top of the page, away from the
 * table they had scrolled down to. The table now keeps its height until the
 * space it holds is out of view, then gives it back.
 */

// The element the page scrolls in: the panel's main area, or the document.
async function scroller(page: Page) {
  return page.evaluate(() => {
    const main = document.querySelector('main');
    const scrolls = main && main.scrollHeight > main.clientHeight && /(auto|scroll)/.test(getComputedStyle(main).overflowY);
    return scrolls ? 'main' : 'document';
  });
}

async function scrollTop(page: Page, which: string) {
  return page.evaluate(w => Math.round((w === 'main' ? document.querySelector('main')! : document.scrollingElement!).scrollTop), which);
}

test('a search that shortens the table keeps the reader where they were', async ({ page }) => {
  await page.setViewportSize({ width: 900, height: 420 });
  await page.goto('/test/city');
  const search = page.locator('[data-table-search]').first();
  await expect(search).toBeVisible();
  const rows = page.locator('[data-table-root] tbody tr[data-row-id]');
  await expect(rows).toHaveCount(10);
  const which = await scroller(page);

  // Scroll down until the search box is at the top of the visible area, below
  // the top bar. (Behind it, the browser would scroll the box into view as it
  // takes the focus.)
  await search.evaluate((input, w) => {
    const element = w === 'main' ? document.querySelector('main')! : document.scrollingElement!;
    const top = document.querySelector('.ir-nav-header')!.getBoundingClientRect().bottom;
    element.scrollTop += input.getBoundingClientRect().top - top - 20;
  }, which);
  const before = await scrollTop(page, which);
  expect(before, 'the page scrolled down to the table').toBeGreaterThan(100);
  const searchTop = (await search.boundingBox())!.y;

  const reloaded = page.waitForResponse(response => response.url().includes('table/data') && response.status() === 200);
  await search.fill('Calgary');
  await reloaded;
  await expect(rows).toHaveCount(1);
  await page.waitForTimeout(400);

  expect(await scrollTop(page, which), 'the scroll position after the search').toBe(before);
  expect(Math.abs((await search.boundingBox())!.y - searchTop), 'the search box stays put').toBeLessThan(2);
});

test('the held space is given back once it is out of view', async ({ page }) => {
  await page.setViewportSize({ width: 900, height: 420 });
  await page.goto('/test/city');
  const search = page.locator('[data-table-search]').first();
  const root = page.locator('[data-table-root]').first();
  const which = await scroller(page);
  await search.evaluate((input, w) => {
    const element = w === 'main' ? document.querySelector('main')! : document.scrollingElement!;
    const top = w === 'main' ? element.getBoundingClientRect().top : 0;
    element.scrollTop += input.getBoundingClientRect().top - top - 20;
  }, which);

  const reloaded = page.waitForResponse(response => response.url().includes('table/data') && response.status() === 200);
  await search.fill('Calgary');
  await reloaded;
  await expect(page.locator('[data-table-root] tbody tr[data-row-id]')).toHaveCount(1);
  await expect(root).toHaveAttribute('data-held-height', '');

  // Scrolling back to the top moves the held space below the visible area.
  await page.evaluate(w => { (w === 'main' ? document.querySelector('main')! : document.scrollingElement!).scrollTop = 0; }, which);
  await expect(root).not.toHaveAttribute('data-held-height', '');
});
