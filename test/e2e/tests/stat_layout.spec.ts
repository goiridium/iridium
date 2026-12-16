import { test, expect, Page } from '../fixtures';

/** A stats widget, laid out as stat_widget.templ renders it. */
function stats(width: number, values: string[]): string {
  return `<!doctype html><html><head>
    <link rel="stylesheet" href="/static/assets/css/ir-theme.css">
    <link rel="stylesheet" href="/static/assets/css/iridium.css">
    </head><body class="p-6"><div data-part="row" style="width: ${width}px"><div class="ir-stat-widgets">
    ${values.map(value => `<div class="ir-stat-widget"><div class="ir-stat-widget-header">
      <div><p class="ir-stat-widget-title" dir="auto">Revenue</p><p class="ir-stat-widget-description" dir="auto">${value}</p></div>
      <div class="ir-stat-widget-icon"><svg width="24" height="24"></svg></div>
    </div></div>`).join('')}
    </div></div></body></html>`;
}

async function layout(page: Page, width: number, values: string[]) {
  await page.setContent(stats(width, values));
  return page.evaluate(() => {
    const row = document.querySelector('[data-part="row"]')!.getBoundingClientRect();
    return {
      right: row.right,
      cards: [...document.querySelectorAll('.ir-stat-widget')].map(card => {
        const text = document.createRange();
        text.selectNodeContents(card.querySelector('.ir-stat-widget-description')!);
        const box = card.getBoundingClientRect();
        return { left: box.left, right: box.right, top: box.top, width: box.width, text: text.getBoundingClientRect().right };
      }),
    };
  });
}

test.beforeEach(async ({ page }) => {
  await page.setViewportSize({ width: 1400, height: 800 });
  await page.goto('/test/city');
});

// The row never wrapped, so on a tablet four amounts of money ran out of it,
// under the next widget or off the screen.
test('stats whose numbers do not fit on a row wrap onto another', async ({ page }) => {
  const { right, cards } = await layout(page, 700, Array(4).fill('CA$1,234,567.89'));
  for (const card of cards) {
    expect(card.right).toBeLessThanOrEqual(right + 1);
    expect(card.text, 'the number stays in its card').toBeLessThanOrEqual(card.right);
  }
  expect(cards[3].top).toBeGreaterThan(cards[0].top);
});

test('stats that fit share one row equally', async ({ page }) => {
  const { cards } = await layout(page, 1000, ['12', '1,234', '98.5%', '7']);
  for (const card of cards) {
    expect(card.top).toBe(cards[0].top);
    expect(Math.abs(card.width - cards[0].width)).toBeLessThan(1);
  }
});

test('a number wider than its widget breaks inside its card', async ({ page }) => {
  const { right, cards } = await layout(page, 150, ['$999,999,999,999.99']);
  expect(cards[0].right).toBeLessThanOrEqual(right + 1);
  expect(cards[0].text).toBeLessThanOrEqual(cards[0].right);
});
