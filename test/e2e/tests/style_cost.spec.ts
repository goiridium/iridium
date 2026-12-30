import { test, expect } from '../fixtures';

/**
 * htmx adds a helper at the end of the page and takes it away again for every
 * swap. A rule of the shape ":last-child > *" made the browser restyle all
 * that was in the page's last element each time: with a table of 500 rows
 * there, every swap took nearly half a second.
 */
test('an element added at the end of the page restyles nothing else', async ({ page, browser }) => {
  await page.goto('/test/city');
  await page.setContent(`<!doctype html><html><head>
    <link rel="stylesheet" href="/static/assets/css/ir-theme.css">
    <link rel="stylesheet" href="/static/assets/css/iridium.css">
    </head><body><div>${'<p>A line</p>'.repeat(1000)}</div></body></html>`);
  await expect(page.locator('p')).toHaveCount(1000);

  await browser.startTracing(page, { categories: ['devtools.timeline'] });
  await page.evaluate(() => {
    const helper = document.body.appendChild(document.createElement('div'));
    void document.body.offsetHeight;
    helper.remove();
    void document.body.offsetHeight;
  });
  const trace = JSON.parse((await browser.stopTracing()).toString());
  const restyled: number[] = trace.traceEvents
    .filter((event: { name: string }) => event.name === 'UpdateLayoutTree')
    .map((event: { args: { elementCount: number } }) => event.args.elementCount);
  expect(restyled.length, 'the browser recorded its work').toBeGreaterThan(0);
  expect(Math.max(...restyled), 'elements restyled at once').toBeLessThan(50);
});
