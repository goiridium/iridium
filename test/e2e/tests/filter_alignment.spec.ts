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
    const filters = `<div class="${place}">
        <div class="ir-field-wrapper"><div class="ir-select"><button class="ir-select-trigger single"><span data-select-content></span></button></div></div>
      </div>`;
    await page.setContent(`<!doctype html><html><head>
      <link rel="stylesheet" href="/static/assets/css/ir-theme.css">
      <link rel="stylesheet" href="/static/assets/css/iridium.css">
      </head><body class="p-6"><div class="ir-table-container">
        ${place === 'ir-table-topbar-filters' ? `<div class="ir-table-topbar">${filters}</div>` : filters}
      </div></body></html>`);
    expect((await page.locator('.ir-select-trigger').boundingBox())!.width).toBeGreaterThanOrEqual(128);
  });
}

// Filters above a table have equal columns, the same on every row, whatever
// they hold. A tab filter keeps to the width of its tabs, on a row of its own.
test('filters above a table are as wide as each other', async ({ page }) => {
  await page.goto('/test/city');
  const field = (control: string, label = '') => `<div class="ir-field-wrapper" data-filter>
    ${label ? `<div class="ir-field-label-row"><label class="ir-field-label">${label}</label></div>` : ''}${control}</div>`;
  const select = (value: string) => `<div class="ir-select"><button class="ir-select-trigger single"><span data-select-content>${value}</span></button></div>`;
  const tab = (label: string) => `<button type="button" role="tab"><span>${label}</span></button>`;
  await page.setContent(`<!doctype html><html><head>
    <link rel="stylesheet" href="/static/assets/css/ir-theme.css">
    <link rel="stylesheet" href="/static/assets/css/iridium.css">
    </head><body class="p-6"><div id="box" style="width: 900px"><div class="ir-table-pinned-filters">
      <div class="ir-field-wrapper" data-tabs><div class="ir-tabs"><nav role="tablist" aria-orientation="horizontal">${tab('All')}${tab('Open')}</nav></div></div>
      ${field('<input class="ir-input" type="text">')}
      ${field(select(''))}
      ${field(select('A value longer than its column has any room for, by far'), 'Region')}
      ${field('<div class="ir-field-wrapper-inline"><label class="ir-field-label">Paid</label><input class="ir-input" type="checkbox" role="switch"></div>')}
      ${field('<input class="ir-input" type="text">', 'The last day the order may leave the warehouse')}
    </div></div></body></html>`);

  const boxes = () => page.locator('[data-filter]').evaluateAll(filters => filters.map(filter => {
    const { left, bottom, width } = filter.getBoundingClientRect();
    return { left: Math.round(left), bottom: Math.round(bottom), width: Math.round(width) };
  }));
  const wide = await boxes();
  expect(new Set(wide.map(box => box.width)).size, `widths ${wide.map(box => box.width)}`).toBe(1);
  expect(wide[0].width).toBeGreaterThanOrEqual(224);
  // Three to a row at this width, so the second row's line up with the first's.
  expect(wide[3].left).toBe(wide[0].left);
  expect(new Set(wide.slice(0, 3).map(box => box.bottom)).size, 'controls line up on their lower edge').toBe(1);

  const tabs = (await page.locator('[data-tabs]').boundingBox())!;
  expect(tabs.width, 'as wide as its tabs').toBeLessThan(200);
  expect(tabs.y + tabs.height).toBeLessThanOrEqual((await page.locator('[data-filter]').first().boundingBox())!.y);

  await page.locator('#box').evaluate(box => { box.style.width = '320px'; });
  expect(new Set((await boxes()).map(box => box.width)), 'the whole row on a phone').toEqual(new Set([320]));
});
