import { inflateSync } from 'node:zlib';
import { test, expect, type Locator, type Page } from '../fixtures';

/**
 * The panel is held to the window's height and scrolls inside itself. On paper
 * nothing scrolls: a long page printed as one sheet, cut off where the screen
 * ended, beside the navigation.
 */
test('printing a panel page takes all of it, without the navigation', async ({ page }) => {
  await page.setViewportSize({ width: 1200, height: 400 });
  await page.goto('/test/city');
  await expect(page.locator('[data-sidebar] nav')).toBeVisible();
  await expect(page.locator('#content tbody tr').last()).not.toBeInViewport();

  await page.emulateMedia({ media: 'print' });
  const { printed, lastRow } = await page.evaluate(() => ({
    printed: document.documentElement.scrollHeight,
    lastRow: [...document.querySelectorAll('#content tbody tr')].pop()!.getBoundingClientRect().bottom,
  }));
  expect(lastRow).toBeGreaterThan(400);
  expect(printed).toBeGreaterThanOrEqual(lastRow);
  await expect(page.locator('[data-sidebar] nav')).toBeHidden();
});

// Prints with a link put first in each part, and reads the links from the PDF:
// the sheet each is on, and its place in points from the sheet's bottom.
async function printMarked(page: Page, parts: Record<string, Locator>) {
  for (const [name, part] of Object.entries(parts)) {
    await part.evaluate((element, name) => {
      const link = document.createElement('a');
      link.href = `https://mark.test/${name}`;
      link.textContent = name;
      element.prepend(link);
    }, name);
  }
  const pdf = (await page.pdf({ format: 'A5', landscape: true })).toString('latin1');
  const objects = new Map(Array.from(pdf.matchAll(/(\d+) 0 obj\s*([\s\S]*?)endobj/g), match => [match[1], match[2]]));
  const sheets = [...objects.values()].filter(object => /^<<\/Type \/Page\b/.test(object));
  return sheets.flatMap((object, sheet) => {
    const links = /\/Annots \[([^\]]*)\]/.exec(object)?.[1].match(/\d+(?= 0 R)/g) ?? [];
    return links.map(id => {
      const link = objects.get(id)!;
      const [, bottom, , top] = /\/Rect \[([^\]]*)\]/.exec(link)![1].split(' ').map(Number);
      return { name: /mark\.test\/(\w+)/.exec(link)?.[1], sheet, top, bottom };
    });
  });
}

// Every sheet repeats the column header, so a table is taller on paper than on
// screen. Its footer was placed by the height on screen, over the last rows.
test("a table over several sheets has its footer below its last row", async ({ page }) => {
  await page.goto('/test/city?per_page=25');
  const rows = page.locator('#content tr[data-row-id]');
  await expect(rows).toHaveCount(15);
  const marks = await printMarked(page, {
    row: rows.last().locator('td').nth(1),
    footer: page.locator('.ir-table-footer'),
  });
  const [row, footer] = ['row', 'footer'].map(name => marks.find(mark => mark.name === name)!);
  expect(row.sheet, 'the table takes more than one sheet').toBeGreaterThan(0);
  expect(footer.sheet).toBeGreaterThanOrEqual(row.sheet);
  if (footer.sheet === row.sheet) expect(footer.top).toBeLessThanOrEqual(row.bottom);
});

// The browser repeats the text of a column header on every sheet, but nothing
// in a button: where a column's name sorts it, only the first sheet had it.
test('every sheet a table is on has the names of its sortable columns', async ({ page }) => {
  await page.goto('/test/city?per_page=25');
  const rows = page.locator('#content tr[data-row-id]');
  await expect(rows).toHaveCount(15);
  const marks = await printMarked(page, {
    row: rows.last().locator('td').nth(1),
    name: page.locator('th[data-col-key="Name"] button'),
  });
  const last = marks.find(mark => mark.name === 'row')!.sheet;
  expect(last, 'the table takes more than one sheet').toBeGreaterThan(0);
  expect(marks.filter(mark => mark.name === 'name').map(mark => mark.sheet))
    .toEqual(Array.from({ length: last + 1 }, (_, sheet) => sheet));
});

// What a page's PDF draws, its pictures included. The rest of the file has the
// time in it.
async function drawing(page: Page) {
  const pdf = (await page.pdf()).toString('latin1');
  return Array.from(pdf.matchAll(/\/FlateDecode[^>]*>>\s*stream\r?\n([\s\S]*?)endstream/g),
    match => inflateSync(Buffer.from(match[1], 'latin1')).toString('latin1')).join('\n');
}

// What is read once it's the same twice in a row.
async function settled(read: () => Promise<string>) {
  let last = '';
  await expect.poll(async () => last === (last = await read()), 'the page has settled').toBe(true);
  return last;
}

// The colours a page prints with, in order. White isn't one: the browser prints
// a background it leaves out as white. Nor is black, which the file sets before
// each picture, the empty ones too.
async function inks(page: Page) {
  return (await drawing(page)).match(/[\d.]+ [\d.]+ [\d.]+ rg/g)!.filter(colour => !['1 1 1 rg', '0 0 0 rg'].includes(colour)).join();
}

// The browser leaves backgrounds out, and these are drawn with nothing else: a
// ticked box, a switch that was on and a colour all printed blank.
test('ticks, switches and colours show on paper', async ({ page }) => {
  const tick = (control: HTMLElement) => { (control as HTMLInputElement).checked = true; };
  const changes: [string, string, (control: HTMLElement) => void][] = [
    ['/test/city?per_page=5', '[data-table-select-row]', tick],
    ['/test/city/create-another', 'input[type="radio"]', tick],
    ['/test/city/create-another', 'input[role="switch"]', tick],
    ['/test/city/create-another', 'input[type="color"]', control => { (control as HTMLInputElement).value = '#0000ff'; }],
    ['/test/venue/1/view', '.ir-display-swatch', swatch => { swatch.style.backgroundColor = '#00ff00'; }],
  ];
  for (const [url, selector, change] of changes) {
    await page.goto(url);
    const control = page.locator('#content').locator(selector).first();
    // A ticked box has another border too, which does print.
    await control.evaluate(element => { element.style.borderColor = 'transparent'; element.style.transition = 'none'; });
    const before = await settled(() => inks(page));
    await control.evaluate(change);
    expect.soft(await inks(page) === before, `${selector} prints the same when changed`).toBe(false);
  }
});

// From the dark theme, a page printed pale grey text and no lines.
for (const [name, url] of [['a table', '/test/city?per_page=5'], ['a form', '/test/city/create-another']]) {
  test(`${name} prints the same from the dark theme as from the light one`, async ({ page }) => {
    const root = page.locator('html');
    await page.goto(url);
    await expect(root).not.toHaveClass(/\bdark\b/);
    const light = await settled(() => drawing(page));

    await page.emulateMedia({ colorScheme: 'dark' });
    await expect(root).toHaveClass(/\bdark\b/);
    expect(await settled(() => drawing(page)) === light, 'both print the same').toBe(true);
    await expect(root).toHaveClass(/\bdark\b/);
  });
}

// A chart is drawn again for the light theme, and there is no time to animate it.
test('a chart prints whole, and light, from the dark theme', async ({ page }) => {
  await page.goto('/test/city/chart');
  const chart = page.locator('canvas');
  const picture = () => chart.evaluate(canvas => (canvas as HTMLCanvasElement).toDataURL());
  await expect(chart).toBeVisible();
  const light = await settled(picture);

  await page.emulateMedia({ colorScheme: 'dark' });
  await expect(page.locator('html')).toHaveClass(/\bdark\b/);
  expect(await settled(picture) === light, 'the dark theme has other colours').toBe(false);
  await page.evaluate(() => {
    window.addEventListener('beforeprint', () => { document.title = document.querySelector('canvas')!.toDataURL(); });
  });
  await page.pdf();
  expect(await page.title() === light, 'the chart printed is the light one').toBe(true);
});
