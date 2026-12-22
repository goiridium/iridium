import { test, expect } from '../fixtures';

// Redrawn in other colours, or gone with its page, a chart was not stopped: it
// went on drawing, on a canvas it no longer had ("Cannot read properties of
// null"), and was never freed.
test('a chart stops drawing when it is replaced', async ({ page }) => {
  await page.goto('/test/city/chart');
  await expect(page.locator('[x-data="iridium_chart"] canvas')).toBeVisible();

  const chart = await page.evaluate(async () => {
    const widget = document.querySelector('[x-data="iridium_chart"]') as any;
    const current = () => (window as any).Alpine.raw(widget._x_dataStack[0].chart);
    const replaced = current();
    let drawn = 0;
    const draw = replaced.draw;
    replaced.draw = function (...args: unknown[]) {
      drawn++;
      return draw.apply(this, args);
    };
    replaced.update(); // animates
    document.documentElement.classList.toggle('dark');
    await new Promise(resolve => setTimeout(resolve));
    const before = drawn;
    const isReplaced = current() !== replaced;
    await new Promise(resolve => setTimeout(resolve, 300));
    return { isReplaced, drawnAfterwards: drawn - before };
  });
  expect(chart).toEqual({ isReplaced: true, drawnAfterwards: 0 });
});

// Alpine started the widget when it was given its x-data, and initTree started
// it again, so every chart was made and drawn twice.
test('a chart is made once', async ({ page }) => {
  await page.goto('/test/city/chart');
  await expect(page.locator('[x-data="iridium_chart"] canvas')).toBeVisible();
  const made = await page.evaluate(() => {
    const widget = document.querySelector('[x-data="iridium_chart"]') as any;
    return Object.keys((window as any).Alpine.raw(widget._x_dataStack[0].chart).constructor.instances).length;
  });
  expect(made).toBe(1);
});

// A page that reloads its content (ctx.Reload, or an app's own polling) morphs
// it. The line that says a chart has no values gives way to the chart when the
// first ones arrive, and comes back when they go.
test('a chart is drawn when its first values arrive', async ({ page }) => {
  await page.goto('/test/city/chart');
  const card = page.locator('.ir-card', { has: page.getByRole('heading', { name: 'Arrivals' }) });
  await expect(card.getByText('No data to show')).toBeVisible();
  await expect(card.locator('canvas')).toHaveCount(0);
  const reload = (query: string) => page.evaluate(path => (window as any).htmx.ajax('GET', path, {
    target: '#content', swap: 'innerMorph',
  }), `/test/city/chart${query}`);
  const drawn = () => card.locator('[x-data="iridium_chart"]').evaluate((widget: any) =>
    Array.from((window as any).Alpine.raw(widget._x_dataStack[0].chart).data.datasets[0].data));

  await reload('?arrivals=3,5');
  await expect(card.locator('canvas')).toBeVisible();
  await expect(card.getByText('No data to show')).toHaveCount(0);
  expect(await drawn()).toEqual(['3', '5']);

  await reload('');
  await expect(card.getByText('No data to show')).toBeVisible();
  await expect(card.locator('canvas')).toHaveCount(0);

  await reload('?arrivals=0,0');
  await expect(card.locator('canvas')).toBeVisible();
  expect(await drawn()).toEqual(['0', '0']);
});
