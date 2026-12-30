import { test, expect, Page } from '../fixtures';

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

// Some text was sized in pixels too: on a phone everything typed into a field,
// and at any width the bell's count, a toast's title, a repeater row's number,
// and the count and the title of a field's errors.
for (const { name, path, width, show } of [
  { name: 'a phone\'s form', path: '/test/city/create-another', width: 390 },
  { name: 'a repeater', path: '/test/city/repeater', width: 1280 },
  {
    name: "a field's errors, a toast and the bell",
    path: '/test/city/many-errors',
    width: 1280,
    show: async (page: Page) => {
      await page.locator('input[name="Name"]').fill('ab1');
      await page.locator('form button[type="submit"]').click();
      await expect(page.locator('input[name="Name"][aria-invalid="true"]')).toBeFocused();
      await page.locator('.ir-validation-badge').focus();
      await expect(page.locator('.ir-validation-popover')).toBeVisible();
      await page.evaluate(() => window.dispatchEvent(new CustomEvent('notify', { detail: { type: 'success', message: 'Saved', description: 'Calgary' } })));
      await expect(page.locator('.ir-toast-message')).toBeVisible();
      await expect(page.locator('.ir-persisted-notifications-badge:visible')).toBeVisible();
    },
  },
  {
    name: "the modern sidebar's bell",
    path: '/modern/city',
    width: 1280,
    show: (page: Page) => expect(page.locator('.ir-persisted-notifications-badge:visible')).toBeVisible(),
  },
]) {
  test(`the text of ${name} grows with the browser's`, async ({ page }) => {
    await page.request.post('/e2e/persisted-notifications?title=Hello');
    await page.setViewportSize({ width, height: 900 });
    await page.goto(path);
    await expect(page.locator('[data-main] h1')).toBeVisible();
    await show?.(page);

    const kept = await page.evaluate(async () => {
      const texts = Array.from(document.querySelectorAll('body :not(svg *)')).filter(element => element.checkVisibility() &&
        (element.matches('input, select, textarea') || Array.from(element.childNodes).some(node => node.nodeType === Node.TEXT_NODE && node.textContent!.trim() !== '')));
      const size = (element: Element) => parseFloat(getComputedStyle(element).fontSize);
      const before = texts.map(size);
      document.documentElement.style.fontSize = '200%';
      await new Promise(resolve => setTimeout(resolve, 500));
      return texts.flatMap((element, i) => (Math.abs(size(element) - before[i] * 2) < 0.5 ? [] : [`${element.outerHTML.slice(0, 80)}: ${before[i]}px`]));
    });
    expect(kept).toEqual([]);
  });
}
