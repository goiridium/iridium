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
      left: box.left, right: box.right, width: box.width, height: box.height,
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
