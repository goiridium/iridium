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

// The calendar kept its width: the weekdays' names ran together and out of it,
// and its arrows covered the month.
test("a calendar grows with the browser's text, and fits a phone", async ({ page }) => {
  await page.goto('/test/city/create-another');
  await expect(page.locator('[data-main] h1')).toBeVisible();
  const calendar = page.locator('.flatpickr-calendar.open');
  const open = async (width: number, size: string) => {
    await page.keyboard.press('Escape');
    await expect(calendar).toHaveCount(0);
    await page.setViewportSize({ width, height: 900 });
    await page.evaluate(size => { document.documentElement.style.fontSize = size; }, size);
    await page.locator('input[data-name="Founded"]').click();
    await expect(calendar).toBeVisible();
    return calendar.evaluate(element => {
      const box = element.getBoundingClientRect();
      const textOf = (part: Element) => {
        const range = document.createRange();
        range.selectNodeContents(part);
        return range.getBoundingClientRect();
      };
      const names = Array.from(element.querySelectorAll('.flatpickr-weekday')).map(textOf);
      return {
        left: box.left,
        right: box.right,
        width: box.width,
        namesApart: names.every((name, i) => i === 0 || name.left > names[i - 1].right),
        daysInside: Array.from(element.querySelectorAll('.flatpickr-day')).every(day => textOf(day).right < box.right),
      };
    });
  };

  const usual = await open(1280, '100%');
  const large = await open(1280, '200%');
  expect(large.width).toBeCloseTo(usual.width * 2, 0);
  expect(large).toMatchObject({ namesApart: true, daysInside: true });

  const phone = await open(320, '100%');
  expect(phone.width).toBe(usual.width);
  const largeOnPhone = await open(390, '200%');
  expect(largeOnPhone.daysInside).toBe(true);
  for (const [shown, width] of [[phone, 320], [largeOnPhone, 390]] as const) {
    expect(shown.left).toBeGreaterThanOrEqual(0);
    expect(shown.right).toBeLessThanOrEqual(width);
  }
});
