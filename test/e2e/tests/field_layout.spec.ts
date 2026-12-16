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
