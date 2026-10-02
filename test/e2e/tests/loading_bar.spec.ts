import { test, expect } from '../fixtures';

// htmx 4 dispatches a request's closing events on `document` once the swap
// has removed the element that started it. The loading bar used to listen on
// the body, never saw those requests end, and stayed on after any navigation
// that replaced its own trigger.
test('the loading bar clears after a request that swaps out its own trigger', async ({ page }) => {
  await page.goto('/test/city');
  await page.waitForLoadState('load');
  await page.waitForFunction(() => (window as any).htmx !== undefined);

  // Hold the response so the bar is observably on while the request runs.
  let release: () => void = () => {};
  const held = new Promise<void>(resolve => { release = resolve; });
  await page.route(/\/test\/city\?held=1$/, async route => {
    await held;
    await route.continue();
  });

  await page.evaluate(() => {
    const button = document.createElement('button');
    button.id = 'self-replacing-trigger';
    button.setAttribute('hx-get', '/test/city?held=1');
    button.setAttribute('hx-target', '#content');
    // CSP mode only processes hx- attributes carrying the page nonce.
    button.setAttribute('hx-nonce', document.querySelector('#content')!.getAttribute('hx-nonce')!);
    button.textContent = 'Reload content';
    document.querySelector('#content')!.prepend(button);
    (window as any).htmx.process(button);
  });

  const bar = page.locator('.ir-loading-bar');
  await page.locator('#self-replacing-trigger').click();
  await expect(bar).toHaveClass(/ir-loading-bar-active/);

  release();
  await expect(page.locator('#self-replacing-trigger')).toHaveCount(0);
  await expect(bar).not.toHaveClass(/ir-loading-bar-active/);
});
