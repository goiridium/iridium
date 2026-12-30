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

// Text is larger on a phone, and the select's padding left it less than a
// line: Chromium cut the tails off letters such as g and y.
test('a native select has room for its text on a phone', async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 700 });
  await page.setContent(columns('<select class="ir-select"><option>Any category</option></select>'));
  const { room, line } = await page.locator('select').evaluate(select => {
    const style = getComputedStyle(select);
    return { room: select.clientHeight - parseFloat(style.paddingTop) - parseFloat(style.paddingBottom), line: parseFloat(style.lineHeight) };
  });
  expect(room).toBeGreaterThanOrEqual(line);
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

// Radio and checkbox options broke wherever the line ended: "withi" on one
// line and "n" on the next.
test('an option\'s text wraps between words', async ({ page }) => {
  const text = 'Standard delivery within five business days, or an international subscription';
  const word = 'Donaudampfschifffahrtselektrizitätenhauptbetriebswerk';
  const option = (content: string) => `<label class="ir-radio-row"><input type="radio"><span class="ir-radio-text">
    <span class="ir-radio-label-text">${content}</span><span class="ir-radio-description">${content}</span></span></label>`;
  await page.setContent(columns(`<fieldset class="ir-radio-fieldset">${option(text)}${option(word)}</fieldset>`));

  const { broken, words, lines, overflow } = await page.evaluate(() => {
    const broken: string[] = [];
    let words = 0;
    const texts = [...document.querySelectorAll('.ir-radio-label-text, .ir-radio-description')];
    for (const element of texts.slice(0, 2)) {
      const node = element.firstChild as Text;
      for (const match of node.data.matchAll(/\S+/g)) {
        const range = document.createRange();
        range.setStart(node, match.index!);
        range.setEnd(node, match.index! + match[0].length);
        words++;
        if (range.getClientRects().length > 1) broken.push(match[0]);
      }
    }
    const column = document.querySelector('[data-part="column-0"]')!.getBoundingClientRect();
    return {
      broken,
      words,
      lines: texts[0].getBoundingClientRect().height / 20,
      overflow: Math.max(...texts.map(element => element.getBoundingClientRect().right)) - column.right,
    };
  });
  expect(words).toBe(20);
  expect(lines, 'the text takes more than one line').toBeGreaterThan(1.5);
  expect(broken, 'words cut in two').toEqual([]);
  expect(overflow, 'a word wider than the column still breaks').toBeLessThanOrEqual(1);
});

// A fieldset without a border only groups its fields: they, and the legend it
// was given, start and end where the fields around it do.
test('a fieldset without a border lines up with the fields around it', async ({ page }) => {
  const parts = await layout(page, columns(`<div data-part="outside">Name</div>
    <fieldset data-fieldset data-borderless><legend class="ir-fieldset-legend"><span data-part="legend">Address</span></legend>
      <div data-grid class="grid-cols-1"><div data-grid-item data-part="inside">City</div></div></fieldset>`));
  expect(parts.inside.left).toBe(parts.outside.left);
  expect(parts.inside.right).toBe(parts.outside.right);
  expect(parts.legend.left, 'its legend').toBe(parts.outside.left);
});

// A copyable value and a key-value table are as wide as their longest word:
// the value was printed over the next columns, and the table ran off the page.
test('a displayed value with a long word stays in its column', async ({ page }) => {
  const word = 'Donaudampfschifffahrtselektrizitätenhauptbetriebswerkbauunterbeamtengesellschaft';
  const copy = await layout(page, columns(`<div class="ir-display"><div class="ir-display-value">
    <button type="button" class="ir-display-copy" data-part="value">${word}<span class="ir-display-copy-icon"><svg width="12" height="12"></svg></span></button></div></div>`, 'Next'));
  expect(copy.value.right).toBeLessThanOrEqual(copy['column-0'].right + 1);

  const pairs = await layout(page, columns(`<div class="ir-display"><div class="ir-display-value"><table class="ir-display-key-value" data-part="table">
    <thead><tr><th>Key</th><th>Value</th></tr></thead>
    <tbody><tr><th data-part="key">${word}</th><td data-part="value">${word}</td></tr></tbody></table></div></div>`, 'Next'));
  expect(pairs.table.right).toBeLessThanOrEqual(pairs['column-0'].right + 1);
  expect(pairs.key.width, 'the key keeps a share of the table').toBeGreaterThan(70);
  expect(pairs.value.width, 'and so does its value').toBeGreaterThan(70);

  const short = await layout(page, columns(`<div class="ir-display"><div class="ir-display-value"><table class="ir-display-key-value">
    <thead><tr><th>Key</th><th>Value</th></tr></thead>
    <tbody><tr><th><span data-part="key">Manufacturer</span></th><td>${longLabel}</td></tr></tbody></table></div></div>`, 'Next'));
  expect(short.key.height, 'a sentence leaves the key beside it whole').toBeLessThan(20);
});

// The circle was centred on the whole option, so beside a wrapped one, or one
// with a description, it sat lines below where the text starts.
test('a radio option has its circle on the first line of its text', async ({ page }) => {
  const option = (text: string, description = '') => `<label class="ir-radio-row"><input type="radio"><span class="ir-radio-text">
    <span class="ir-radio-label-text">${text}</span>${description && `<span class="ir-radio-description">${description}</span>`}</span></label>`;
  await page.setContent(columns(`<fieldset class="ir-radio-fieldset">
    ${option('Yes')}${option(longLabel)}${option('Monthly', longLabel)}</fieldset>`));
  const distances = await page.evaluate(() => [...document.querySelectorAll('.ir-radio-row')].map(row => {
    const centre = ({ top, height }: DOMRect) => top + height / 2;
    const text = document.createRange();
    text.selectNodeContents(row.querySelector('.ir-radio-label-text')!);
    return Math.abs(centre(row.querySelector('input')!.getBoundingClientRect()) - centre(text.getClientRects()[0]));
  }));
  for (const distance of distances) {
    expect(distance).toBeLessThan(2);
  }
});
