import { test, expect, type Page } from '../fixtures';

/**
 * A script an app registers (asset.Register) follows Iridium's own in the
 * page's head, and adds the Alpine components the app's views use. Alpine
 * waits for it, whether it is a module, deferred or plain, but not for long:
 * the panel stays hidden until Alpine starts. Runs in WebKit as well.
 */

type Loading = 'module' | 'defer' | 'plain';

const tag = { module: ' type="module"', defer: ' defer', plain: '' };

const counter = `{
  count: 0,
  bump() { this.count++; },
  label() { return 'Clicked ' + this.count + ' times'; },
}`;
const onInit = `document.addEventListener('alpine:init', () => window.Alpine.data('appCounter', () => (${counter})));`;
const asItRuns = `window.Alpine.data('appCounter', () => (${counter}));`;

const appCounter = `<div id="app-counter" x-data="appCounter">
  <button type="button" @click="bump()" x-text="label()"></button>
</div>`;

// Opens the page with the script in its head and the markup in its content,
// as the app's own script and view would put them there.
async function openWithScript(page: Page, loading: Loading, script: string, options: { after?: number; markup?: string; path?: string } = {}) {
  const path = options.path ?? '/test/city/shortcuts';
  await page.route('**/app-script.js', async route => {
    if (options.after === Infinity) return;
    await new Promise(resolve => setTimeout(resolve, options.after ?? 0));
    await route.fulfill({ contentType: 'text/javascript', body: script });
  });
  await page.route(`**${path}`, async route => {
    const response = await route.fetch();
    const { 'content-encoding': _, 'content-length': __, ...headers } = response.headers();
    const text = await response.text();
    const nonce = text.match(/<script type="module"[^>]*nonce="([^"]+)"/)![1];
    const body = text
      .replace('</head>', `<script${tag[loading]} src="/app-script.js" nonce="${nonce}"></script></head>`)
      .replace(/<div id="content"[^>]*>/, opening => opening + (options.markup ?? appCounter).replaceAll('NONCE', nonce));
    await route.fulfill({ response, headers, body });
  });
  await page.goto(path, { waitUntil: 'commit' });
}

const button = (page: Page) => page.locator('#app-counter button');

async function expectCounterWorks(page: Page) {
  await expect(button(page)).toHaveText('Clicked 0 times');
  await button(page).click();
  await expect(button(page)).toHaveText('Clicked 1 times');
}

// Only Alpine gives a bulk action the address it posts to, so htmx can set it
// up only once Alpine has started.
async function expectBulkActionRuns(page: Page) {
  await page.locator('tbody tr input[type="checkbox"]').first().click();
  await Promise.all([
    page.waitForResponse(response => response.headers()['x-iridium-e2e-shortcut'] === 'archive-1'),
    page.getByRole('button', { name: 'Archive' }).click(),
  ]);
}

test.describe("an app's own script", () => {
  for (const loading of ['module', 'defer', 'plain'] as const) {
    test(`${loading}: adds a component on alpine:init`, async ({ page }) => {
      await openWithScript(page, loading, onInit);
      await expectCounterWorks(page);
    });
  }

  for (const loading of ['module', 'defer'] as const) {
    test(`${loading}: adds a component as it runs`, async ({ page }) => {
      await openWithScript(page, loading, asItRuns);
      await expectCounterWorks(page);
    });
  }

  test('that is slow is waited for, and the panel works once it has come', async ({ page }) => {
    await openWithScript(page, 'defer', onInit, { after: 1200 });
    await expectCounterWorks(page);
    await expectBulkActionRuns(page);
  });

  test('that never comes does not keep the panel hidden', async ({ page }) => {
    await openWithScript(page, 'module', onInit, { after: Infinity, markup: '' });
    await expect(page.locator('table tbody tr').first()).toBeVisible({ timeout: 8_000 });
    await expectBulkActionRuns(page);
  });

  test('that is slow does not leave what htmx loads meanwhile without its component', async ({ page }) => {
    await page.route('**/app-fragment', route => route.fulfill({
      contentType: 'text/html',
      body: '<button type="button" @click="bump()" x-text="label()"></button>',
    }));
    await openWithScript(page, 'defer', onInit, {
      after: 1200,
      markup: '<div id="app-counter" x-data="appCounter"><div hx-get="/app-fragment" hx-trigger="load" hx-nonce="NONCE"></div></div>',
    });
    await expectCounterWorks(page);
  });

  test('that is slow does not leave a chart drawn while the panel is hidden', async ({ page }) => {
    await page.addInitScript(() => {
      const widths = (window as any).__widths = new Set<number>();
      const look = () => {
        const canvas = document.querySelector('[x-data="iridium_chart"] canvas');
        if (canvas) widths.add(canvas.clientWidth);
        requestAnimationFrame(look);
      };
      requestAnimationFrame(look);
    });
    await openWithScript(page, 'defer', onInit, { after: 1200, markup: '', path: '/test/city/chart' });
    await expect(page.locator('[x-data="iridium_chart"] canvas')).toBeVisible();
    expect(await page.evaluate(() => Math.min(...(window as any).__widths))).toBeGreaterThan(0);
  });
});
