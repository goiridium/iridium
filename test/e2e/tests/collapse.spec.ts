import { test, expect } from '../fixtures';

/**
 * Alpine begins to shut a collapsing part two frames after it is told to. A
 * part opened again before that stayed shut for good, while its button said it
 * was open: after a double-click, or Enter held down, on a slow phone.
 */
for (const { name, url, toggle, part } of [
  { name: "a repeater's row", url: '/test/album/1/tracks', toggle: '[data-repeater-toggle]', part: '[data-repeater-collapse]' },
  { name: 'a sidebar group', url: '/test/city', toggle: '[data-sidebar] [data-has-submenu] button[aria-expanded]', part: '[data-sidebar-sublist]' },
]) {
  test(`a double-click leaves ${name} as it was`, async ({ page }) => {
    await page.goto(url);
    const button = page.locator(toggle).first();
    const content = page.locator(part).first();
    await expect(button).toHaveAttribute('aria-expanded', 'true');
    const height = () => content.evaluate(element => element.getBoundingClientRect().height);
    const open = await height();
    expect(open).toBeGreaterThan(20);

    await button.dblclick();
    await expect(button).toHaveAttribute('aria-expanded', 'true');
    await expect.poll(height).toBe(open);

    await button.click();
    await expect(content).toBeHidden();
    await button.dblclick();
    await expect(button).toHaveAttribute('aria-expanded', 'false');
    await expect(content).toBeHidden();
  });
}
