import { test, expect } from '../fixtures';

// Two tables of cities on one page, each with a Region filter, a search box
// and a page-size select.
test.beforeEach(async ({ page }) => {
  await page.goto('/test/city/two-tables');
  await expect(page.locator('[data-table-root]')).toHaveCount(2);
});

test('a filter label focuses the select of its own table', async ({ page }) => {
  const west = page.locator('[data-table-root]').nth(1);
  await west.locator('label', { hasText: 'Region' }).click();
  await expect(west.getByRole('combobox', { name: 'Region' })).toBeFocused();
});

test('no two controls on the page share an id', async ({ page }) => {
  const repeated = await page.evaluate(() => {
    const seen = new Map<string, number>();
    for (const el of document.querySelectorAll('[id]')) seen.set(el.id, (seen.get(el.id) ?? 0) + 1);
    return [...seen].filter(([, n]) => n > 1).map(([id]) => id);
  });
  expect(repeated).toEqual([]);
});

test('the Filters and Columns buttons say whether their panels are open', async ({ page }) => {
  const west = page.locator('[data-table-root]').nth(1);
  for (const name of ['Filters', 'Toggle columns']) {
    // Found by its label, not its role: an open panel makes the rest of the
    // page inert, the button with it.
    const button = west.locator(`button[aria-label="${name}"]`);
    await expect(button).toHaveAttribute('aria-expanded', 'false');
    await button.click();
    await expect(button).toHaveAttribute('aria-expanded', 'true');
    await page.keyboard.press('Escape');
    await expect(button).toHaveAttribute('aria-expanded', 'false');
  }
});
