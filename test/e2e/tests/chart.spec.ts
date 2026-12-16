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
