import { test, expect } from '../fixtures';

/**
 * Larger text, set in the browser, makes everything sized in rem grow. Icons
 * without a size of their own in the stylesheet kept their pixels: a sidebar
 * link's, a repeater row's buttons', a select's clear button's, a label's.
 */
for (const path of ['/test/city', '/test/city/repeater', '/test/city/key-value', '/test/city/clearable', '/modern/city']) {
  test(`every icon on ${path} grows with the browser's text`, async ({ page }) => {
    await page.goto(path);
    await expect(page.locator('[data-main] svg:visible').first()).toBeVisible();
    await page.evaluate(() => document.fonts.ready);

    const measured = await page.evaluate(async () => {
      const icons = Array.from(document.querySelectorAll('svg')).filter(icon => icon.checkVisibility());
      const width = (icon: SVGElement) => icon.getBoundingClientRect().width;
      const before = icons.map(width);
      document.documentElement.style.fontSize = '200%';
      await new Promise(resolve => setTimeout(resolve, 500));
      return icons.map((icon, i) => ({
        icon: icon.closest('[class], [aria-label]')?.parentElement?.className || icon.outerHTML.slice(0, 80),
        before: before[i],
        after: icon.checkVisibility() ? width(icon) : before[i] * 2,
      }));
    });
    expect(measured.length).toBeGreaterThan(5);
    expect(measured.filter(({ before, after }) => Math.abs(after - before * 2) > 0.5)).toEqual([]);
  });
}
