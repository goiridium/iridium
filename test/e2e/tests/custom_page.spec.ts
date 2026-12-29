import { test, expect } from '../fixtures';

/**
 * The plain HTML an app writes in a custom page's body gets a look from
 * Iridium's stylesheet, whose reset takes the browser's own away. What has a
 * class or a style of its own keeps it, as Iridium's components do.
 */
test('a custom page\'s plain HTML has headings, lists, links and code', async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 800 });
  await page.goto('/test/city');
  const written = `
    <h1>One</h1><h2>Two</h2><p>Text and <a href="#">a link</a></p>
    <ul><li>Item</li></ul><ol><li>Item</li></ol>
    <pre>${'a long line of code '.repeat(20)}</pre>`;
  await page.setContent(`<!doctype html><html><head>
    <link rel="stylesheet" href="/static/assets/css/ir-theme.css">
    <link rel="stylesheet" href="/static/assets/css/iridium.css">
    </head><body>
    <div class="ir-panel-page-content" data-app-content>
      <section id="plain">${written}</section>
      <div id="card" class="ir-card">${written}</div>
      <h2 id="classed" class="heading">Two</h2>
      <a id="around" href="#"><span class="ir-badge">New</span></a>
    </div>
    <div id="form" class="ir-panel-page-content">${written}</div>
    </body></html>`);

  const look = (root: string) => page.locator(root).evaluate(element => {
    const style = (selector: string) => getComputedStyle(element.querySelector(selector) ?? element);
    return {
      sizes: ['h1', 'h2', 'p'].map(tag => parseFloat(style(tag).fontSize)),
      lists: ['ul', 'ol'].map(tag => [style(tag).listStyleType, parseFloat(style(tag).paddingInlineStart) > 0]),
      link: style('a').textDecorationLine,
      pre: style('pre').overflowX,
    };
  });
  const plain = await look('#plain');
  expect(plain.sizes[0]).toBeGreaterThan(plain.sizes[1]);
  expect(plain.sizes[1]).toBeGreaterThan(plain.sizes[2]);
  expect(plain).toMatchObject({ lists: [['disc', true], ['decimal', true]], link: 'underline', pre: 'auto' });
  expect(await page.evaluate(() => document.querySelector('#plain')!.scrollWidth), 'the code scrolls in its own box').toBeLessThanOrEqual(375);

  // Outside a custom page's body, and inside a component, nothing changes.
  const reset = await look('#form');
  expect(reset).toMatchObject({ sizes: [16, 16, 16], lists: [['none', false], ['none', false]], link: 'none', pre: 'visible' });
  expect(await look('#card')).toEqual(reset);
  for (const own of ['#classed', '#around']) {
    await expect(page.locator(own)).toHaveCSS('font-size', '16px');
    await expect(page.locator(own)).toHaveCSS('text-decoration-line', 'none');
  }
});
