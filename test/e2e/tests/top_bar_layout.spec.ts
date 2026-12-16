import { test, expect } from '../fixtures';

/**
 * The panel's top bar holds the app's header actions, then the theme switcher
 * and the notification bell. On a phone, an action with a few words pushed the
 * bell off the screen, where nothing scrolls to it.
 */
function markup(actions: string[]): string {
  const button = (name: string, label: string, className = 'ir-btn') =>
    `<button class="${className}" data-part="${name}">${label}</button>`;
  return `<!doctype html><html><head>
    <link rel="stylesheet" href="/static/assets/css/ir-theme.css">
    <link rel="stylesheet" href="/static/assets/css/iridium.css">
    </head><body>
    <header class="ir-nav-header"><div class="ir-nav-header-actions">
      <div class="ir-nav-header-left">${button('collapser', '=', 'ir-btn-sm-ghost')}</div>
      <div class="ir-nav-header-centre"></div>
      <div class="ir-nav-header-right">
        ${actions.map((label, i) => button(`action-${i}`, label)).join('')}
        ${button('theme', 'T', 'ir-btn-ghost')}
        ${button('bell', 'B', 'ir-btn-ghost')}
      </div>
    </div></header>
    </body></html>`;
}

async function layout(page: import('@playwright/test').Page, actions: string[]) {
  await page.setContent(markup(actions));
  return page.evaluate(() => {
    const parts: Record<string, DOMRect> = {};
    document.querySelectorAll<HTMLElement>('[data-part]').forEach(element => {
      parts[element.dataset.part!] = element.getBoundingClientRect();
    });
    return { parts, header: document.querySelector('header')!.getBoundingClientRect() };
  });
}

test.beforeEach(async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 700 });
  await page.goto('/test/city');
});

test('header actions that don\'t fit on a phone leave the bell on the screen', async ({ page }) => {
  const { parts, header } = await layout(page, ['Invite', 'Export everything to a spreadsheet']);
  for (const [name, box] of Object.entries(parts)) {
    expect(box.left, `${name} starts on the screen`).toBeGreaterThanOrEqual(0);
    expect(box.right, `${name} ends on the screen`).toBeLessThanOrEqual(375);
    expect(box.bottom, `${name} sits inside the bar`).toBeLessThanOrEqual(header.bottom);
  }
});

test('a top bar whose actions fit stays one line high', async ({ page }) => {
  const { parts, header } = await layout(page, ['Invite']);
  expect(header.height).toBe(57);
  expect(Math.abs(parts['action-0'].top - parts.bell.top)).toBeLessThan(1);
});
