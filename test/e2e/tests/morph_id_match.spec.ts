import { test, expect } from '../fixtures';

// htmx keeps an old element that has the new one's id without asking its
// soft-match test, so an element that gained x-data was morphed in place: the
// x-data was copied onto a node Alpine had set up without it, and Alpine
// threw an uncaught error before it ran the new x-data. The morph extension
// now replaces such an element. The fixture fails the test on any uncaught
// page error.
test('an element kept by its id is replaced when a morph gives it x-data', async ({ page }) => {
  await page.route(/\/e2e\/morph-fragment$/, route => route.fulfill({
    contentType: 'text/html',
    body: '<p id="morph-kept" x-data="{ count: 41 }"><span id="morph-count" x-text="count"></span></p>',
  }));
  await page.goto('/test/city');
  await page.waitForLoadState('load');
  await page.waitForFunction(() => (window as any).htmx !== undefined);

  await page.evaluate(() => {
    const host = document.createElement('div');
    host.id = 'morph-host';
    host.setAttribute('hx-get', '/e2e/morph-fragment');
    host.setAttribute('hx-trigger', 'click');
    host.setAttribute('hx-swap', 'innerMorph');
    // CSP mode only processes hx- attributes carrying the page nonce.
    host.setAttribute('hx-nonce', document.querySelector('#content')!.getAttribute('hx-nonce')!);
    host.innerHTML = '<p id="morph-kept">plain</p>';
    document.querySelector('#content')!.prepend(host);
    (window as any).htmx.process(host);
  });

  await page.locator('#morph-kept').click();
  await expect(page.locator('#morph-count')).toHaveText('41');
  await expect(page.locator('#morph-kept')).toHaveCount(1);
});
