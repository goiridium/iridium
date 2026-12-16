import { test, expect, Page } from '../fixtures';

/**
 * Aside() puts a tab container's tabs in a column beside their panel. The
 * column was only as tall as the panel: with fifteen tabs beside one field,
 * three showed and nothing said that the rest could be scrolled to. Long
 * titles were cut at its edge, a phone kept the column and left the fields
 * 40px, and tabs inside the panel took on the column's styles, which left
 * theirs out of reach.
 */
const long = 'A section with a very long title indeed';
const names = ['General', 'Billing', long, 'Donaudampfschifffahrtselektrizitätenhauptbetriebswerk', 'Members', 'Security', 'Keys', 'Logs', 'Limits', 'Alerts'];
const field = '<div class="ir-field-wrapper" data-part="field"><label class="ir-field-label">Name</label><input class="ir-input" type="text"></div>';

function tabs(part: string, orientation: string, labels: string[], panel: string): string {
  return `<div class="ir-tabs" data-orientation="${orientation}" data-part="${part}">
    <div class="ir-tabs-nav-wrapper"><nav role="tablist" data-part="${part}-list">${labels.map((label, i) =>
      `<button type="button" role="tab" aria-selected="${i === 0}" data-part="${part}-tab-${i}"><span>${label}</span></button>`).join('')}</nav></div>
    <div class="ir-card" data-part="${part}-card"><div role="tabpanel" class="ir-tabs-content">${panel}</div></div></div>`;
}

async function layout(page: Page, width: number, body: string): Promise<Record<string, DOMRect>> {
  await page.setViewportSize({ width, height: 800 });
  await page.setContent(`<!doctype html><html><head>
    <link rel="stylesheet" href="/static/assets/css/ir-theme.css">
    <link rel="stylesheet" href="/static/assets/css/iridium.css">
    </head><body class="p-6"><form class="ir-form">${body}</form></body></html>`);
  return page.evaluate(() => Object.fromEntries([...document.querySelectorAll<HTMLElement>('[data-part]')]
    .map(element => [element.dataset.part!, element.getBoundingClientRect()])));
}

test.beforeEach(async ({ page }) => {
  await page.goto('/test/city');
});

test('an aside list shows all its tabs beside a short panel', async ({ page }) => {
  const parts = await layout(page, 1100, tabs('outer', 'aside', names, field));
  const card = parts['outer-card'];
  names.forEach((name, i) => {
    const tab = parts[`outer-tab-${i}`];
    expect(tab.bottom, `${name} is above the panel's end`).toBeLessThanOrEqual(card.bottom);
    expect(tab.right, `${name} is clear of the panel`).toBeLessThanOrEqual(card.left);
    if (i > 0) expect(tab.top, `${name} is below the one before`).toBeGreaterThanOrEqual(parts[`outer-tab-${i - 1}`].bottom);
  });
  const inside = await page.evaluate(() => [...document.querySelectorAll('[role="tab"]')].every(tab =>
    tab.firstElementChild!.getBoundingClientRect().right <= tab.getBoundingClientRect().right));
  expect(inside, 'the titles wrap inside their tabs').toBe(true);
});

test('on a phone aside tabs are a strip above their panel', async ({ page }) => {
  const parts = await layout(page, 375, tabs('outer', 'aside', names, field));
  expect(parts['outer-card'].top).toBeGreaterThanOrEqual(parts['outer-list'].bottom);
  expect(parts['outer-card'].width, 'the panel has the whole width').toBe(parts.outer.width);
  expect(parts['outer-list'].right, 'the strip scrolls in the width it has').toBeLessThanOrEqual(parts.outer.right);
  expect(parts['outer-tab-1'].top, 'on one row').toBe(parts['outer-tab-0'].top);
});

test('tabs inside an aside panel keep their own layout', async ({ page }) => {
  const parts = await layout(page, 1100, tabs('outer', 'aside', names, tabs('inner', 'horizontal', ['One', 'Two'], field)));
  expect(parts['inner-tab-1'].left, 'side by side').toBeGreaterThanOrEqual(parts['inner-tab-0'].right);
  expect(parts['inner-tab-1'].bottom, 'the second is inside its strip').toBeLessThanOrEqual(parts['inner-list'].bottom);
  expect(parts['inner-card'].top, 'above their panel').toBeGreaterThanOrEqual(parts['inner-list'].bottom);
});
