import { test, expect, type Page } from '../fixtures';
import { ringCutBy } from '../support/focus_ring';

/**
 * In forced colours, as Windows high contrast uses, the browser drops every
 * shadow, and most controls draw their focus as one: a button, a select, a
 * sidebar link or a page number showed none at all. There they draw an outline
 * in its place, with room round it where something clips.
 */
test.beforeEach(({ page }) => page.emulateMedia({ forcedColors: 'active' }));

// What is wrong with the focused control's outline, or nothing.
async function fault(page: Page): Promise<string[]> {
  const control = page.locator(':focus');
  // Between the page and the browser's own controls nothing has focus.
  if (await control.count() === 0) return [];
  const { name, width, reach } = await control.evaluate(element => {
    // A sortable header's focus goes round its cell, and an upload's file
    // input, which can't be seen, has its box show it.
    const shown = element.matches('.ir-table-header-sort-icon') ? element.closest('th')!
      : element.matches('.filepond--browser') ? element.parentElement!.querySelector('.filepond--panel-root')! : element;
    const style = getComputedStyle(shown);
    const width = style.outlineStyle === 'none' ? 0 : parseFloat(style.outlineWidth);
    return { name: element.className, width, reach: width + parseFloat(style.outlineOffset) };
  });
  if (width < 2) return [`${name}: ${width}px`];
  const cut = await ringCutBy(control, Math.max(0, reach));
  return cut.length > 0 ? [`${name}: cut off by ${cut.join(', ')}`] : [];
}

for (const path of ['/test/city/select-filters', '/test/city/tabs/filtered', '/test/city/key-value', '/test/city/inline-edit']) {
  test(`every control Tab reaches on ${path} shows its focus`, async ({ page }) => {
    await page.goto(path);
    await expect(page.locator('[data-main]')).toBeVisible();
    const faults = new Set<string>();
    for (let i = 0; i < 60; i++) {
      await page.keyboard.press('Tab');
      for (const found of await fault(page)) faults.add(found);
    }
    expect([...faults]).toEqual([]);
  });
}

test("a menu's items, a select's options and a table's columns show theirs, and only the focused one", async ({ page }) => {
  const outlined = (role: string) => page.locator(`[role="${role}"]:visible`).evaluateAll(items =>
    items.filter(item => getComputedStyle(item).outlineStyle !== 'none').map(item => item === document.activeElement));

  await page.goto('/test/city/row-menu');
  await page.locator('tbody tr').first().getByRole('button', { name: 'Row actions' }).focus();
  await page.keyboard.press('Enter');
  await expect(page.locator('.ir-menu-item:focus')).toBeVisible();
  expect(await fault(page)).toEqual([]);
  expect(await outlined('menuitem')).toEqual([true]);

  await page.goto('/test/city/two-tables');
  await page.locator('.ir-select-trigger').first().focus();
  await page.keyboard.press('Enter');
  await expect(page.locator('[role="option"]:focus')).toBeVisible();
  expect(await fault(page)).toEqual([]);
  expect(await outlined('option')).toEqual([true]);
  await page.keyboard.press('Escape');

  await page.getByRole('button', { name: 'Toggle columns' }).first().press('Enter');
  const column = page.getByRole('option', { name: 'Region' });
  await expect(column).toBeVisible();
  for (let i = 0; i < 6 && !(await column.evaluate(option => option === document.activeElement)); i++) await page.keyboard.press('Tab');
  await expect(column).toBeFocused();
  expect(await fault(page)).toEqual([]);
});

// Tab comes to the file input before Browse, and nothing said so, in ordinary
// colours either.
test("an upload's box and its text show theirs", async ({ page }) => {
  await page.goto('/test/city/create');
  const box = page.locator('.filepond--root').first();
  await expect(box.locator('.filepond--label-action')).toBeVisible();
  for (const forcedColors of ['none', 'active'] as const) {
    await page.emulateMedia({ forcedColors });
    await page.getByLabel('Population').focus();
    for (const control of ['.filepond--browser', '.filepond--label-action']) {
      await page.keyboard.press('Tab');
      await expect(box.locator(control)).toBeFocused();
      expect(await fault(page), forcedColors).toEqual([]);
    }
  }
});

test("the button of an upload's file shows its", async ({ page }) => {
  await page.goto('/test/city/create');
  const box = page.locator('.filepond--root').first();
  await box.locator('.filepond--browser').setInputFiles({ name: 'lake.txt', mimeType: 'text/plain', buffer: Buffer.from('not a picture') });
  const remove = box.getByRole('button', { name: 'Remove' });
  await expect(remove).toHaveCSS('outline-style', 'none');
  await remove.focus();
  expect(await fault(page)).toEqual([]);
});

// A badge had its outline focused or not, so every badge had two frames.
test('a badge that is only read has no outline', async ({ page }) => {
  await page.goto('/test/city/row-colours');
  await expect(page.locator('.ir-badge-success').first()).toHaveCSS('outline-style', 'none');
});

// They drop a tab's background and shadow, and gave every tab the same border,
// so the current one looked like the rest.
test('only the current tab of a strip has a border', async ({ page }) => {
  for (const path of ['/test/city/tabs', '/test/city/tabs/filtered']) {
    await page.goto(path);
    await expect(page.getByRole('tablist').first()).toBeVisible();
    // The strips of closed tabs too.
    const strips = await page.locator('[role="tablist"]:has([aria-selected="true"])').evaluateAll(lists => lists.map(list => {
      const canvas = document.createElement('div');
      canvas.style.color = 'Canvas';
      list.append(canvas);
      const unseen = getComputedStyle(canvas).color;
      canvas.remove();
      return Array.from(list.querySelectorAll('[role="tab"]')).every(tab =>
        (getComputedStyle(tab).borderTopColor !== unseen) === (tab.getAttribute('aria-selected') === 'true'));
    }));
    expect(strips.length, path).toBeGreaterThan(0);
    expect(strips, path).not.toContain(false);
  }
});
