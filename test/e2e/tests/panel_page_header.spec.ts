import { test, expect } from '../fixtures';

/**
 * A panel page's header put the heading and the actions side by side, both
 * free to shrink. A description longer than its line squeezed the actions to
 * a narrow column, which wrapped its buttons onto two rows, left-aligned, so
 * the first row stopped short of the right edge. The actions now keep their
 * width, up to half the header, and sit against the right edge; the
 * description wraps instead.
 */

const description =
  'Send alarms and heartbeats to the notifier, which delivers them by email, Slack, Teams, webhook or PagerDuty. ' +
  'The notifier chooses who receives each one. Save, then use Test connection, Test routes and Send test.';

function markup(labels: string[], title = 'Notifications', width = 1200): string {
  const buttons = labels.map((l) => `<button type="button" class="ir-btn-secondary">${l}</button>`).join('');
  return `<!doctype html><html><head>
    <link rel="stylesheet" href="/static/assets/css/ir-theme.css">
    <link rel="stylesheet" href="/static/assets/css/iridium.css">
    </head><body>
    <div style="width: ${width}px">
      <header class="ir-panel-page-header" data-has-heading>
        <div class="ir-panel-page-header-content">
          <h1 class="ir-panel-page-title">${title}</h1>
          <p class="ir-panel-page-description">${description}</p>
        </div>
        <div class="ir-panel-page-actions">${buttons}</div>
      </header>
    </div>
    </body></html>`;
}

async function layout(page: import('@playwright/test').Page, labels: string[], title?: string, width?: number) {
  await page.setContent(markup(labels, title, width));
  return page.evaluate(() => {
    const box = (e: Element) => e.getBoundingClientRect().toJSON() as DOMRect;
    const text = document.createRange();
    text.selectNodeContents(document.querySelector('.ir-panel-page-title')!);
    return {
      title: text.getBoundingClientRect().toJSON() as DOMRect,
      header: box(document.querySelector('.ir-panel-page-header')!),
      content: box(document.querySelector('.ir-panel-page-header-content')!),
      buttons: [...document.querySelectorAll('.ir-panel-page-actions > button')].map(box),
    };
  });
}

test.beforeEach(async ({ page }) => {
  await page.setViewportSize({ width: 1400, height: 800 });
  await page.goto('/test/city');
});

test('a long description leaves the actions on one row at the right edge', async ({ page }) => {
  const { header, content, buttons } = await layout(page, ['Test connection', 'Test routes', 'Send test']);
  for (const b of buttons) {
    expect(Math.abs(b.top - buttons[0].top), 'every action is on the first row').toBeLessThan(1);
  }
  expect(Math.abs(buttons[2].right - header.right), 'the last action ends at the right edge').toBeLessThan(1);
  expect(content.right, 'the description stays left of the actions').toBeLessThanOrEqual(buttons[0].left);
});

// A title with no spaces, such as a file's name on its edit page, ran under
// the actions and off the screen.
test('a title wider than the page breaks beside the actions', async ({ page }) => {
  const { title, buttons } = await layout(page, ['Download', 'Send'], 'quarterly_report_final_v2_reviewed_by_finance_'.repeat(3) + '.xlsx');
  expect(title.right).toBeLessThanOrEqual(buttons[0].left);
});

test('an action too long for its line wraps its own label', async ({ page }) => {
  const label = 'Export every notification to a spreadsheet';
  await page.setViewportSize({ width: 320, height: 640 });
  const phone = await layout(page, ['Mute', label], undefined, 280);
  expect(phone.buttons[1].right, 'on a phone').toBeLessThanOrEqual(phone.header.right + 1);

  await page.setViewportSize({ width: 1400, height: 800 });
  const half = await layout(page, ['Mute', label], undefined, 500);
  expect(half.buttons[1].left, 'beside the title').toBeGreaterThanOrEqual(half.content.right);
  expect(half.buttons[1].right).toBeLessThanOrEqual(half.header.right + 1);
  expect(half.buttons[0].height, 'a short one keeps its height').toBe(36);
});

test('actions wider than half the header wrap, each row against the right edge', async ({ page }) => {
  const labels = ['Test connection', 'Test routes', 'Send test', 'Mute', 'Export settings', 'Import settings', 'Reset'];
  const { header, content, buttons } = await layout(page, labels);
  const rows = new Map<number, DOMRect[]>();
  for (const b of buttons) rows.set(Math.round(b.top), [...(rows.get(Math.round(b.top)) ?? []), b]);
  expect(rows.size, 'the actions wrap').toBeGreaterThan(1);
  for (const row of rows.values()) {
    expect(Math.abs(row[row.length - 1].right - header.right), 'each row ends at the right edge').toBeLessThan(1);
  }
  expect(content.width, 'the description keeps half the header').toBeGreaterThanOrEqual(header.width / 2 - 16);
});
