import { test, expect } from '../fixtures';

/**
 * A table's title header was a three-column grid at every width. In a narrow
 * table, or on a phone, a TitleDescription became a tall column a few words
 * wide beside the title. A narrow table now stacks the title and the
 * description; a wide one keeps them side by side, the description on the
 * right.
 */

const description = 'Priority orders are highlighted and move faster. Expedite a bench to rush its order.';

function markup(width: number): string {
  return `<!doctype html><html><head>
    <link rel="stylesheet" href="/static/assets/css/ir-theme.css">
    <link rel="stylesheet" href="/static/assets/css/iridium.css">
    </head><body>
    <div class="ir-table-container" style="width: ${width}px">
      <div class="ir-table-title-header">
        <div class="ir-table-title-left"><h3 class="ir-table-title-text">Packing benches</h3></div>
        <div class="ir-table-title-centre"></div>
        <div class="ir-table-title-right"><div class="ir-table-title-description">${description}</div></div>
      </div>
    </div>
    </body></html>`;
}

async function layout(page: import('@playwright/test').Page, width: number) {
  await page.setContent(markup(width));
  return page.evaluate(() => {
    const title = document.querySelector('.ir-table-title-text')!.getBoundingClientRect();
    const text = document.querySelector('.ir-table-title-description')!.getBoundingClientRect();
    const header = document.querySelector('.ir-table-title-header')!.getBoundingClientRect();
    return { title, text, header };
  });
}

test.beforeEach(async ({ page }) => {
  await page.setViewportSize({ width: 1400, height: 800 });
  await page.goto('/test/city');
});

test('a narrow table stacks its title and description', async ({ page }) => {
  const { title, text, header } = await layout(page, 340);
  expect(text.top, 'the description sits below the title').toBeGreaterThanOrEqual(title.bottom - 1);
  expect(text.width, 'the description uses the header width').toBeGreaterThan(header.width * 0.75);
});

test('a wide table keeps its title and description side by side', async ({ page }) => {
  const { title, text, header } = await layout(page, 1000);
  expect(Math.abs(text.top + text.height / 2 - (title.top + title.height / 2)), 'one row').toBeLessThan(12);
  expect(text.left, 'the description is right of the title').toBeGreaterThan(title.right);
  expect(Math.abs(text.right - (header.right - 16)), 'the description is right-aligned').toBeLessThan(2);
});
