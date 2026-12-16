import { test, expect, Locator, Page } from '../fixtures';

/**
 * Values keep their own direction, whatever the page's. A date or a phone
 * number has no right-to-left letters, so a right-to-left panel put its parts
 * in reverse ("Jan 2020 31"), and a long name in the other script lost its
 * start instead of its end.
 */

async function rightToLeft(page: Page) {
  await page.evaluate(() => { document.documentElement.dir = 'rtl'; });
}

// The characters of an element's text as painted, from left to right, without
// its spaces and those its box cuts off.
function painted(element: Locator): Promise<string> {
  return element.evaluate(el => {
    const box = el.getBoundingClientRect();
    const characters: [number, string][] = [];
    const walker = document.createTreeWalker(el, NodeFilter.SHOW_TEXT);
    for (let node = walker.nextNode() as Text | null; node; node = walker.nextNode() as Text | null) {
      for (let i = 0; i < node.data.length; i++) {
        const range = document.createRange();
        range.setStart(node, i);
        range.setEnd(node, i + 1);
        const rect = range.getBoundingClientRect();
        if (!node.data[i].trim() || rect.width === 0) continue;
        if (rect.left < box.left - 1 || rect.right > box.right + 1) continue;
        characters.push([rect.left, node.data[i]]);
      }
    }
    return characters.sort(([a], [b]) => a - b).map(([, character]) => character).join('');
  });
}

const unspaced = (text: string) => text.replace(/\s+/g, '');

test('a table cell reads in order in a right-to-left page', async ({ page }) => {
  await page.goto('/test/city');
  await rightToLeft(page);
  const cell = page.locator('tbody .ir-table-cell-content').first();
  for (const value of ['31 Jan 2020', '+1 (555) 010-0009', '-12.5%', 'C++']) {
    await cell.evaluate((el, text) => { el.textContent = text; }, value);
    expect(await painted(cell)).toBe(unspaced(value));
  }
});

test('display fields read in order in a right-to-left page', async ({ page }) => {
  await page.goto('/test/venue/1/view');
  await rightToLeft(page);
  for (const value of ['12 Jun 1998', '2,750 seats', '#1e3a8a']) {
    expect(await painted(page.locator('.ir-display-value', { hasText: value }).first())).toContain(unspaced(value));
  }
});

test('a colour\'s code reads in order in a right-to-left page', async ({ page }) => {
  await page.goto('/test/city/colour');
  await rightToLeft(page);
  const colour = page.locator('.ir-color-value').first();
  await colour.evaluate(el => { el.textContent = '#ff8800'; });
  expect(await painted(colour)).toBe('#ff8800');
});

for (const { direction, name } of [
  { direction: 'ltr', name: 'מחלקת משאבי אנוש והדרכה של החברה הגדולה בעולם כולו' },
  { direction: 'rtl', name: 'Llanfairpwllgwyngyllgogerychwyrndrobwllllantysiliogogoch' },
]) {
  test(`a name too long for its cell loses its end, not its start, in an ${direction} page`, async ({ page }) => {
    await page.goto('/test/city');
    if (direction === 'rtl') await rightToLeft(page);
    const cell = page.locator('tbody .ir-table-cell-content').first();
    await cell.evaluate((el: HTMLElement, text) => {
      el.style.width = '8rem';
      el.textContent = text;
    }, name);

    // A name in the other direction than its page: Hebrew reads from the right.
    const shown = await painted(cell);
    const read = direction === 'ltr' ? [...shown].reverse().join('') : shown;
    expect(read.length).toBeGreaterThan(3);
    expect(read.length, 'the name is cut short').toBeLessThan(unspaced(name).length);
    expect(read).toBe(unspaced(name).slice(0, read.length));
  });
}
