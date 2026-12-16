import { test, expect, Page } from '../fixtures';

/**
 * Fields in columns narrower than their labels and values. Each case is laid
 * out as the form views render it, against the built stylesheet.
 */
const longLabel = 'I agree to the terms, the conditions and the conditions of the terms';

/** Two equal columns, 600px in all, each holding a field. */
function columns(...fields: string[]): string {
  return `<!doctype html><html lang="en"><head>
    <link rel="stylesheet" href="/static/assets/css/ir-theme.css">
    <link rel="stylesheet" href="/static/assets/css/iridium.css">
    </head><body><form class="ir-form" style="width: 600px">
    <div data-grid class="grid-cols-2">${fields.map((field, i) => `<div data-grid-item data-part="column-${i}">${field}</div>`).join('')}</div>
    </form></body></html>`;
}

const label = (text: string, description = '') => `<div class="ir-field-label-row">
    <label class="ir-field-label" data-part="label"><span class="ir-field-label-inner">${text}
      <span class="ir-required-icon" data-part="required"><svg width="12" height="12"></svg></span></span></label>
    ${description ? `<span class="ir-field-description" data-part="description">${description}</span>` : ''}</div>`;

async function layout(page: Page, markup: string): Promise<Record<string, DOMRect>> {
  await page.setContent(markup);
  return page.evaluate(() => {
    const parts: Record<string, DOMRect> = {};
    document.querySelectorAll<HTMLElement>('[data-part]').forEach(element => {
      parts[element.dataset.part!] = element.getBoundingClientRect();
    });
    return parts;
  });
}

test.beforeEach(async ({ page }) => {
  await page.setViewportSize({ width: 1000, height: 700 });
  await page.goto('/test/city');
});

// A native select is as wide as its longest option, and nothing held it to
// its column: it covered the field beside it, or ran off the page.
test('a native select with a long option stays in its column', async ({ page }) => {
  const parts = await layout(page, columns(
    `<div class="ir-field-wrapper">${label('Plan')}<select class="ir-select" data-part="select"><option>${longLabel}, and then some more</option></select></div>`,
    'Next',
  ));
  expect(parts.select.right).toBeLessThanOrEqual(parts['column-0'].right + 1);

  const short = await layout(page, columns('<div class="ir-field-wrapper"><select class="ir-select" data-part="select"><option>Yes</option></select></div>'));
  expect(short.select.width, 'one with short options stays small').toBeLessThan(100);
});

// A label never wrapped: it was printed over the next column's label, and on
// a phone its end could not be read at all.
test('a long label wraps inside its column', async ({ page }) => {
  const parts = await layout(page, columns(`<div class="ir-field-wrapper">${label(longLabel)}</div>`, 'Next'));
  expect(parts.label.right).toBeLessThanOrEqual(parts['column-0'].right + 1);
  expect(parts.required.right, 'with its asterisk').toBeLessThanOrEqual(parts['column-0'].right + 1);
  expect(parts.label.height, 'over several lines').toBeGreaterThan(30);

  const word = await layout(page, columns(`<div class="ir-field-wrapper">${label('Donaudampfschifffahrtselektrizitätenhauptbetriebswerk')}</div>`));
  expect(word.label.right, 'one long word breaks').toBeLessThanOrEqual(word['column-0'].right + 1);
});

test('the asterisk of a label of several lines follows its last word', async ({ page }) => {
  await page.setContent(columns(`<div class="ir-field-wrapper">${label(longLabel)}</div>`, `<div class="ir-field-wrapper">${label('Plan')}</div>`));
  const [long, short] = await page.evaluate(() => [...document.querySelectorAll('.ir-field-label')].map(element => {
    const text = document.createRange();
    text.selectNodeContents(element.querySelector('.ir-field-label-inner')!.firstChild!);
    const lines = [...text.getClientRects()].filter(line => line.width > 1);
    const last = lines[lines.length - 1];
    const asterisk = element.querySelector('.ir-required-icon')!.getBoundingClientRect();
    return {
      lines: lines.length,
      height: element.getBoundingClientRect().height,
      gap: asterisk.left - last.right,
      offCentre: Math.abs((asterisk.top + asterisk.bottom) / 2 - (last.top + last.bottom) / 2),
    };
  }));
  expect(long.lines).toBeGreaterThan(1);
  for (const { gap, offCentre } of [long, short]) {
    expect(Math.abs(gap)).toBeLessThan(6);
    expect(offCentre).toBeLessThan(1);
  }
  expect(short.height, 'and makes no line taller').toBe(20);
});

test('a short label stays on one line beside a long description', async ({ page }) => {
  const parts = await layout(page, columns(`<div class="ir-field-wrapper">${label('Date of birth', 'As it is written on the passport, with the day before the month')}</div>`));
  expect(parts.label.height).toBeLessThan(22);
  expect(parts.description.height, 'the description wraps').toBeGreaterThan(30);
  expect(parts.description.right).toBeLessThanOrEqual(parts['column-0'].right + 1);

  const both = await layout(page, columns(`<div class="ir-field-wrapper">${label(longLabel, 'Required by law')}</div>`));
  expect(both.description.right, 'a long label leaves room for it').toBeLessThanOrEqual(both['column-0'].right + 1);
  expect(both.description.left).toBeGreaterThanOrEqual(both.label.right);

  const unit = await layout(page, columns(`<div class="ir-field-wrapper">${label('Weight of the parcel and its pallet', 'kg')}</div>`));
  expect(unit.label.height, 'a short description takes no more than it needs').toBeLessThan(22);
  expect(unit.description.right).toBeLessThanOrEqual(unit['column-0'].right + 1);
});

// A repeater with three columns has some of 40px on a tablet. A short word is
// whole there, over the gap, and only a label of several words wraps.
test('a label in a narrow column wraps between its words', async ({ page }) => {
  const narrow = (text: string, description = '') => layout(page, columns(`<div class="ir-field-label-row" style="width: 40px">
    <label class="ir-field-label" data-part="label"><span class="ir-field-label-inner">${text}</span></label>
    ${description && `<span class="ir-field-description" data-part="description">${description}</span>`}</div>`));
  expect((await narrow('Quantity')).label.height).toBe(20);
  expect((await narrow('Order number')).label.height).toBe(40);

  const both = await narrow('Weight', 'in kilograms');
  expect(both.label.height).toBe(20);
  expect(both.description.height, 'the description too').toBeLessThanOrEqual(32);
});

// Beside an inline label as wide as the row the input had no width left: on a
// phone the field couldn't be filled in.
test('an inline label leaves room for its control', async ({ page }) => {
  const inline = (control: string) => columns(`<div class="ir-field-wrapper"><div class="ir-field-wrapper-inline">
    <label class="ir-field-label" data-part="label"><span class="ir-field-label-inner">${longLabel}</span></label>${control}</div></div>`);
  const text = await layout(page, inline('<div class="ir-input-wrapper" data-part="control"><input class="ir-input" type="text"></div>'));
  expect(text.control.width).toBeGreaterThan(120);
  expect(text.control.right).toBeLessThanOrEqual(text['column-0'].right + 1);

  const box = await layout(page, inline('<input type="checkbox" data-part="control">'));
  expect(box.control.right, 'a checkbox stays in its column').toBeLessThanOrEqual(box['column-0'].right + 1);
  expect(box.label.width, 'and leaves its label the rest').toBeGreaterThan(220);

  // A filter above a table is as wide as its label and its control together.
  const filter = await layout(page, inline('<div class="ir-input-wrapper" style="width: 8rem"></div>')
    .replace('class="ir-field-wrapper"', 'class="ir-field-wrapper" style="width: max-content"'));
  expect(filter.label.height, 'a label with room for all of it does not wrap').toBe(20);
});
