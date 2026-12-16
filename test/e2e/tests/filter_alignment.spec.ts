import { test, expect } from '../fixtures';

for (const width of [800, 1280]) {
  test(`compact filters align with input rows at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 720 });
    await page.goto('/test/city');
    await page.setContent(`<!doctype html><html><head>
      <link rel="stylesheet" href="/static/assets/css/ir-theme.css">
      <link rel="stylesheet" href="/static/assets/css/iridium.css">
      </head><body class="p-6">
      ${[false, true].map(stacked => `<section id="${stacked ? 'stacked' : 'inline'}" class="ir-table-container">
        <div class="ir-table-topbar"><div class="ir-table-topbar-filters">
          <div class="ir-field-wrapper">${stacked ? '<div class="ir-field-label-row"><label class="ir-field-label">Head ends</label></div>' : ''}
            <div class="ir-select"><button data-control="select" class="ir-select-trigger single">Select head end</button></div>
          </div>
          <div class="ir-field-wrapper w-24"><input data-control="text" class="ir-input" type="text"></div>
          <div class="ir-field-wrapper"><div class="ir-field-wrapper-inline">
            <label class="ir-field-label">Substituted</label><input data-control="switch" class="ir-input" type="checkbox" role="switch"><input type="hidden">
          </div></div>
          <div class="ir-field-wrapper"><div class="ir-field-wrapper-inline">
            <label class="ir-field-label">Enabled</label><input data-control="checkbox" class="ir-input" type="checkbox"><input type="hidden">
          </div></div>
        </div></div></section>`).join('')}
      </body></html>`);

    for (const id of ['inline', 'stacked']) {
      await expect.poll(async () => page.locator(`#${id}`).evaluate(section => {
        const centres = ['select', 'text', 'switch', 'checkbox'].map(control => {
          const bounds = section.querySelector(`[data-control="${control}"]`)!.getBoundingClientRect();
          return bounds.top + bounds.height / 2;
        });
        return Math.max(...centres) - Math.min(...centres);
      })).toBeLessThan(1);
    }
  });
}

// A select filter above the table took the width of its value, so one with
// nothing chosen was a 40px box around its chevron.
for (const place of ['ir-table-pinned-filters', 'ir-table-topbar-filters']) {
  test(`a select filter with nothing chosen has room for a value (${place})`, async ({ page }) => {
    await page.goto('/test/city');
    await page.setContent(`<!doctype html><html><head>
      <link rel="stylesheet" href="/static/assets/css/ir-theme.css">
      <link rel="stylesheet" href="/static/assets/css/iridium.css">
      </head><body class="p-6"><div class="ir-table-container"><div class="ir-table-topbar"><div class="${place}">
        <div class="ir-field-wrapper"><div class="ir-select"><button class="ir-select-trigger single"><span data-select-content></span></button></div></div>
      </div></div></div></body></html>`);
    expect((await page.locator('.ir-select-trigger').boundingBox())!.width).toBeGreaterThanOrEqual(128);
  });
}
