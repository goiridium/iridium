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

test('a select\'s options and its chosen value read in order in a right-to-left page', async ({ page }) => {
  await page.goto('/test/city/inline-edit');
  await rightToLeft(page);
  const select = page.locator('tbody .ir-select').first();
  await select.locator('.ir-select-trigger').click();
  const option = page.locator('[role="option"] > span').filter({ visible: true }).first();
  for (const text of [option, select.locator('[data-select-value]')]) {
    await text.evaluate(el => { el.textContent = '+1 (555) 010-0009'; });
    expect(await painted(text)).toBe('+1(555)010-0009');
  }
});

// The table's rules aligned its cells to the left by name, so a right-to-left
// panel showed them at the far end of their column from its heading.
test('a right-to-left page lines text up on its right', async ({ page }) => {
  await page.goto('/test/city');
  await rightToLeft(page);
  const edges = await page.evaluate(() => {
    const text = (element: Element) => {
      const range = document.createRange();
      range.selectNodeContents(element);
      return range.getBoundingClientRect();
    };
    const cell = document.querySelector('tbody .ir-table-cell-content')!;
    const column = (cell.closest('td') as HTMLTableCellElement).cellIndex;
    const heading = document.querySelectorAll('thead th')[column];
    const number = document.querySelector('tbody td[data-numeric]')!;
    return {
      cell: cell.closest('td')!.getBoundingClientRect().right - text(cell).right,
      heading: heading.getBoundingClientRect().right - text(heading).right,
      number: text(number.querySelector('.ir-table-cell-content')!).left - number.getBoundingClientRect().left,
    };
  });
  expect(edges.cell, 'a cell starts at the right').toBeLessThan(20);
  expect(Math.abs(edges.cell - edges.heading)).toBeLessThan(20);
  expect(edges.number, 'a number ends at the left').toBeLessThan(20);
});

// The close button kept the right-hand corner, where the title starts.
test('a modal closes from its left in a right-to-left page', async ({ page }) => {
  await page.goto('/test/city/modal');
  await page.waitForSelector('table tbody tr', { state: 'visible' });
  await rightToLeft(page);
  await page.locator('table tbody tr').first().click();
  const dialog = page.locator('.ir-modal-dialog');
  await expect(dialog.locator('input[name="Name"]')).toBeVisible();
  const [box, close] = [await dialog.boundingBox(), await dialog.locator('.ir-modal-close-btn').boundingBox()];
  expect(close!.x - box!.x).toBeLessThan(40);
});

// The arrows kept pointing right for "next", towards the page before it.
test('the pager\'s arrows point where they lead in a right-to-left page', async ({ page }) => {
  await page.goto('/test/city');
  // Which way an arrow points, and which side of the other button it is on.
  const pager = () => page.evaluate(() => {
    const points = (button: Element) => {
      const path = button.querySelector('path') as SVGPathElement;
      const at = (length: number) => path.getPointAtLength(length).matrixTransform(path.getScreenCTM()!).x;
      return at(path.getTotalLength() / 2) < at(0) ? 'left' : 'right';
    };
    const next = document.querySelector('.paginator-btn-next')!;
    const previous = document.querySelector('.paginator-btn-prev')!;
    const nextIsLeft = next.getBoundingClientRect().left < previous.getBoundingClientRect().left;
    return { side: nextIsLeft ? 'left' : 'right', next: points(next), previous: points(previous) };
  });
  expect(await pager()).toEqual({ side: 'right', next: 'right', previous: 'left' });
  await rightToLeft(page);
  expect(await pager()).toEqual({ side: 'left', next: 'left', previous: 'right' });
});

// The close button kept the right-hand corner, where the message starts.
test('a notification closes from its left in a right-to-left page', async ({ page }) => {
  await page.goto('/test/city');
  await rightToLeft(page);
  await page.waitForFunction(() => Boolean(document.querySelector('[x-data="global_notifications"]')?.hasAttribute('data-toast-position')));
  await page.evaluate(() => window.dispatchEvent(new CustomEvent('toast-show', {
    detail: { id: 'toast-rtl', message: 'Saved', type: 'info', timeout: 30_000, dismissable: true },
  })));
  const toast = page.locator('#toast-rtl .ir-toast-content');
  await expect(toast.locator('.ir-toast-close')).toBeVisible();
  const [box, close, icon] = await Promise.all([toast, toast.locator('.ir-toast-close'), toast.locator('.ir-toast-icon')].map(part => part.boundingBox()));
  expect(close!.x - box!.x, 'the close button is at the left').toBeLessThan(24);
  expect(box!.x + box!.width - icon!.x - icon!.width, 'the icon is at the right').toBeLessThan(24);
});
