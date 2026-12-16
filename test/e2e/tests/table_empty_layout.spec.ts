import { test, expect, Page } from '../fixtures';

/**
 * A table with more columns than fit scrolls sideways. Its empty message was
 * centred in the full width of the columns, so on a phone a table without
 * records showed its headings and then nothing, and a long message ran on in
 * a single line.
 */
async function message(page: Page, { width, columns, text, density = '' }: { width: number; columns: number; text: string; density?: string }) {
  const cells = (tag: string) => Array.from({ length: columns }, (_, i) => `<${tag} style="min-width: 110px">Column ${i}</${tag}>`).join('');
  await page.setContent(`<!doctype html><html><head>
    <link rel="stylesheet" href="/static/assets/css/ir-theme.css">
    <link rel="stylesheet" href="/static/assets/css/iridium.css">
    </head><body><div style="width: ${width}px"><div class="ir-table-container"${density && ` data-density="${density}"`}><div class="ir-table-scroll-wrapper">
    <table class="ir-table"><thead><tr>${cells('th')}</tr></thead>
    <tbody><tr class="ir-table-empty-row"><td colspan="${columns}" class="ir-table-empty-cell"><div class="ir-table-empty-message">${text}</div></td></tr></tbody></table>
    </div></div></div></body></html>`);
  const measure = () => page.evaluate(() => {
    const scroller = document.querySelector('.ir-table-scroll-wrapper')!;
    const table = scroller.getBoundingClientRect();
    const range = document.createRange();
    range.selectNodeContents(document.querySelector('.ir-table-empty-message')!);
    const text = range.getBoundingClientRect();
    return { left: text.left - table.left, right: table.right - text.right, columns: scroller.scrollWidth, room: scroller.clientWidth };
  });
  const before = await measure();
  await page.evaluate(() => { document.querySelector('.ir-table-scroll-wrapper')!.scrollLeft = 200; });
  return { before, scrolled: await measure() };
}

test.beforeEach(async ({ page }) => {
  await page.goto('/test/city');
});

test('the empty message is centred in the part of a wide table on screen', async ({ page }) => {
  for (const text of ['No records found', 'There is nothing here yet. Add the first record, or change the filters above to see the ones they hide.']) {
    const { before, scrolled } = await message(page, { width: 340, columns: 12, text });
    expect(before.columns, 'the columns scroll').toBeGreaterThan(before.room);
    expect(before.left, 'the message starts on screen').toBeGreaterThan(0);
    expect(Math.abs(before.left - before.right), 'it is centred').toBeLessThan(2);
    expect(scrolled, 'it stays there as the columns scroll').toEqual(before);
  }
});

test('the empty message doesn\'t widen a table that fits', async ({ page }) => {
  for (const density of ['', 'compact', 'mini']) {
    const { before } = await message(page, { width: 700, columns: 3, text: 'No records found', density });
    expect(before.columns, `${density || 'default'} density`).toBe(before.room);
    expect(Math.abs(before.left - before.right), 'it is centred').toBeLessThan(2);
  }
});
