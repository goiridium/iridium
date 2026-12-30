import { test, expect, Page } from '../fixtures';

/** Form cards, laid out as card.templ renders them. */
type Kind = 'stacked' | 'inline' | 'aside';

const field = '<div class="ir-field-wrapper"><label class="ir-field-label">Name</label><input class="ir-input" type="text"></div>';

function card(name: string, kind: Kind, content: string, description = 'A short description'): string {
  const lateral = kind === 'stacked' ? '' : ' data-header-position="left"';
  return `<div data-form-card data-inline="${kind === 'inline'}" data-aside="${kind === 'aside'}"${lateral} data-part="${name}">
    <header data-form-card-header data-part="${name}-header"><div data-form-card-header-bar>
      <h2 data-part="${name}-title">${name}</h2><button type="button" data-form-card-toggle data-part="${name}-toggle">v</button></div>
      <p data-form-card-description data-part="${name}-description">${description}</p></header>
    ${kind === 'stacked' ? '<div data-form-card-border="true"></div>' : ''}
    <div data-form-card-content-wrapper><section data-form-card-content class="grid-cols-1" data-part="${name}-content">${content}</section></div></div>`;
}

async function layout(page: Page, width: number, body: string) {
  await page.setViewportSize({ width, height: 900 });
  await page.setContent(`<!doctype html><html><head>
    <link rel="stylesheet" href="/static/assets/css/ir-theme.css">
    <link rel="stylesheet" href="/static/assets/css/iridium.css">
    </head><body class="p-6"><form class="ir-form"><div data-grid class="grid-cols-1">${body}</div></form></body></html>`);
  return page.evaluate(() => Object.fromEntries([...document.querySelectorAll<HTMLElement>('[data-part]')].map(element => {
    const box = element.getBoundingClientRect();
    const style = getComputedStyle(element);
    return [element.dataset.part!, {
      left: box.left, right: box.right, top: box.top, bottom: box.bottom, width: box.width, height: box.height,
      padding: parseFloat(style.paddingLeft), border: parseFloat(style.borderTopWidth),
    }];
  })));
}

test.beforeEach(async ({ page }) => {
  await page.goto('/test/city');
});

// The inline and aside styles reached into the cards inside them: a stacked
// card's header took 30% of its width, with the toggle in the middle, or lost
// its padding and gained a second frame around its fields.
for (const kind of ['inline', 'aside'] as const) {
  test(`a stacked card inside an ${kind} card looks like any other`, async ({ page }) => {
    const alone = await layout(page, 1100, card('inner', 'stacked', field));
    const nested = await layout(page, 1100, card('outer', kind, card('inner', 'stacked', field)));

    expect(nested.inner.width, 'it sits beside the outer header').toBeLessThan(nested.outer.width * 0.8);
    expect(nested.inner.right - nested['inner-header'].right, 'its header spans it').toBe(alone.inner.right - alone['inner-header'].right);
    expect(nested.inner.right - nested['inner-toggle'].right, 'its toggle is at its end').toBe(alone.inner.right - alone['inner-toggle'].right);
    for (const part of ['inner-header', 'inner-content']) {
      expect(nested[part].padding, `${part}'s padding`).toBe(alone[part].padding);
      expect(nested[part].border, `${part}'s border`).toBe(alone[part].border);
    }
  });
}

// A stacked card's title and description start where its fields do, and its
// toggle ends where they end.
test('a card\'s header lines up with its fields', async ({ page }) => {
  for (const width of [375, 1100]) {
    const parts = await layout(page, width, card('Details', 'stacked', `<div data-part="field">${field}</div>`));
    expect(parts['Details-title'].left, `the title at ${width}px`).toBe(parts.field.left);
    expect(parts['Details-description'].left, `the description at ${width}px`).toBe(parts.field.left);
    expect(parts['Details-toggle'].right, `the toggle at ${width}px`).toBe(parts.field.right);
  }
});

// The toggle covered the title of a narrow card, such as one in a repeater row.
test('a card\'s toggle goes below a title it has no room beside', async ({ page }) => {
  const wide = await layout(page, 340, card('Details', 'stacked', field));
  expect(wide['Details-toggle'].top, 'there is room beside it').toBeLessThan(wide['Details-title'].bottom);

  const narrow = await layout(page, 150, card('Details', 'stacked', field));
  expect(narrow['Details-toggle'].top).toBeGreaterThanOrEqual(narrow['Details-title'].bottom);
  expect(narrow['Details-toggle'].right, 'at the end of its line').toBe(narrow.Details.right - (wide.Details.right - wide['Details-toggle'].right));
  expect(narrow['Details-title'].height, 'the title is on one line').toBe(wide['Details-title'].height);
});

// A title or description ending in a long word ran out of the card, under the
// collapse button and over the card beside it.
test('long words in a card\'s header break inside the card', async ({ page }) => {
  const word = 'Donaudampfschifffahrtselektrizitätenhauptbetriebswerkbauunterbeamtengesellschaft';
  for (const kind of ['stacked', 'inline', 'aside'] as const) {
    const parts = await layout(page, 340, card(word, kind, field, word));
    expect(parts[word].right, `${kind}: the card fits the page`).toBeLessThanOrEqual(340);
    expect(parts[`${word}-toggle`].right, `${kind}: the toggle is inside it`).toBeLessThanOrEqual(parts[word].right);
    const inside = await page.evaluate(() => {
      const text = (selector: string) => {
        const range = document.createRange();
        range.selectNodeContents(document.querySelector(selector)!);
        return range.getBoundingClientRect();
      };
      const header = document.querySelector('[data-form-card-header]')!.getBoundingClientRect();
      return {
        title: header.right - text('h2').right,
        description: header.right - text('[data-form-card-description]').right,
        toggle: document.querySelector('[data-form-card-toggle]')!.getBoundingClientRect().top - text('h2').bottom,
      };
    });
    expect(inside.title, `${kind}: the title ends inside the header`).toBeGreaterThanOrEqual(0);
    expect(inside.description, `${kind}: and so does the description`).toBeGreaterThanOrEqual(0);
    expect(inside.toggle, `${kind}: the toggle is clear of the title`).toBeGreaterThanOrEqual(0);
  }
});
