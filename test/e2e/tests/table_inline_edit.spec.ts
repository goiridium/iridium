import { test, expect, Page } from '../fixtures';

/**
 * A select column saves as its value changes. When the save failed, the cell
 * kept the new value: once the error toast had gone, the table showed
 * something that was never stored.
 */
const cell = (page: Page, city: string, column: string) =>
  page.locator('tbody tr', { hasText: city }).locator(`td:has([name="${column}"])`);

const trigger = (page: Page, city: string) => cell(page, city, 'Region').locator('.ir-select-trigger');

async function choose(page: Page, city: string, region: string) {
  await trigger(page, city).click();
  await page.locator('[role="option"]', { hasText: region }).filter({ visible: true }).click();
}

test.beforeEach(async ({ page }) => {
  await page.goto('/test/city/inline-edit');
  await expect(trigger(page, 'Auckland')).toContainText('Edmonton');
});

test('a refused inline edit puts the stored value back', async ({ page }) => {
  await choose(page, 'Auckland', 'Refused');
  await expect(page.getByText('Request error')).toBeVisible();
  await expect(trigger(page, 'Auckland')).toContainText('Edmonton');

  // The cell still works: the next choice is saved.
  const saved = page.waitForResponse(response => response.url().includes('/inline/') && response.ok());
  await choose(page, 'Auckland', 'Kamloops');
  await saved;
  await page.reload();
  await expect(trigger(page, 'Auckland')).toContainText('Kamloops');
});

test('an inline edit that never reaches the server puts the stored value back', async ({ page }) => {
  await page.route('**/inline/**', route => route.abort());
  await choose(page, 'Auckland', 'Red Deer');
  await expect(page.getByText('Request failed')).toBeVisible();
  await expect(trigger(page, 'Auckland')).toContainText('Edmonton');
});

// Each failed request added a toast of its own: a page whose requests kept
// failing (a polled table while offline) filled the corner with the same
// error, and the live region announced it each time.
test('a request that keeps failing shows one toast', async ({ page }) => {
  await page.route('**/inline/**', route => route.abort());
  await page.evaluate(() => {
    (window as any).notified = 0;
    window.addEventListener('notify', () => { (window as any).notified++; });
  });

  await choose(page, 'Auckland', 'Red Deer');
  await expect(page.getByText('Request failed')).toBeVisible();
  await choose(page, 'Auckland', 'Kamloops');
  await expect.poll(() => page.evaluate(() => (window as any).notified)).toBe(2);

  // Counted once, not retried: the first toast leaves after five seconds.
  expect(await page.locator('.ir-toast-item').count()).toBe(1);
  await expect(trigger(page, 'Auckland')).toContainText('Edmonton');
});

test('a refused edit in a native select puts the stored value back', async ({ page }) => {
  const select = cell(page, 'Auckland', 'Notes').locator('select');
  await select.selectOption('Red Deer');
  await expect(select.locator('option[selected]')).toHaveText('Red Deer');

  await select.selectOption('Refused');
  await expect(page.getByText('Request error')).toBeVisible();
  await expect(select).toHaveValue('Red Deer');
});

// A select in a cell shows no label, and had no name: a screen reader read
// "combobox, Edmonton" without saying what it chooses. The column's header
// names it, also once a save has drawn the cell again, and the table's
// per-page select is named as well.
test('the selects in a table say what they choose', async ({ page }) => {
  await expect(trigger(page, 'Auckland')).toHaveAccessibleName('Region');
  await expect(cell(page, 'Auckland', 'Notes').locator('select')).toHaveAccessibleName('Notes');
  await expect(page.locator('.ir-table-footer [role="combobox"]')).toHaveAccessibleName('Rows per page');

  const saved = page.waitForResponse(response => response.url().includes('/inline/') && response.ok());
  await choose(page, 'Auckland', 'Kamloops');
  await saved;
  await expect(trigger(page, 'Auckland')).toContainText('Kamloops');
  await expect(trigger(page, 'Auckland')).toHaveAccessibleName('Region');
});
