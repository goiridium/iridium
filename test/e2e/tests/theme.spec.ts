import { test, expect, Page } from '../fixtures';

/**
 * The user's theme decides how the browser draws its own controls, whatever
 * the operating system prefers. In the light theme, tick boxes, lists and
 * scroll bars were dark on a computer set to dark.
 */

// The scheme the page uses, and the colour the browser gives its own text.
const drawn = (page: Page) => page.evaluate(() => {
  const probe = document.body.appendChild(document.createElement('div'));
  probe.style.color = 'CanvasText';
  const text = getComputedStyle(probe).color;
  probe.remove();
  return { scheme: getComputedStyle(document.documentElement).colorScheme, text };
});

for (const [theme, system, text] of [
  ['light', 'dark', 'rgb(0, 0, 0)'],
  ['dark', 'light', 'rgb(255, 255, 255)'],
] as const) {
  test(`the ${theme} theme has ${theme} controls on a computer set to ${system}`, async ({ page }) => {
    await page.emulateMedia({ colorScheme: system });
    await page.addInitScript(chosen => localStorage.setItem('theme', chosen), theme);
    await page.goto('/test/city');
    await expect(page.locator('html')).toHaveClass(new RegExp(`\\b${theme}\\b`));
    expect(await drawn(page)).toEqual({ scheme: theme, text });
  });
}
