import { test, expect, Page } from '../fixtures';

// An action menu is moved to the end of the page, away from its trigger, so
// Tab alone never reached it. Enter or an arrow on the trigger opens it at an
// item, the arrows, Home and End move between its items, Escape gives focus
// back to the trigger and Tab moves on from the trigger.

async function rowMenuTrigger(page: Page) {
  await page.goto('/test/city/row-menu');
  await page.waitForSelector('table tbody tr', { state: 'visible' });
  const row = page.locator('table tbody tr').first();
  test.skip(await row.getAttribute('data-row-id') !== '1', 'the first row is not city 1');
  return row.getByRole('button', { name: 'Row actions' });
}

test('a row menu opens from the keyboard at its first item and moves between its items', async ({ page }) => {
  const trigger = await rowMenuTrigger(page);
  await expect(trigger).toHaveAttribute('aria-haspopup', 'menu');
  await expect(trigger).toHaveAttribute('aria-expanded', 'false');

  await trigger.focus();
  await page.keyboard.press('Enter');
  const menu = page.locator('.ir-table-context-menu');
  await expect(menu.getByRole('button', { name: 'Pin', exact: true })).toBeFocused();
  await expect(trigger).toHaveAttribute('aria-expanded', 'true');

  await page.keyboard.press('ArrowDown');
  await expect(menu.getByRole('button', { name: 'Set status' })).toBeFocused();
  await page.keyboard.press('End');
  await expect(menu.getByRole('button', { name: 'Danger zone' })).toBeFocused();
  await page.keyboard.press('ArrowDown');
  await expect(menu.getByRole('button', { name: 'Pin', exact: true })).toBeFocused();
  await page.keyboard.press('ArrowUp');
  await expect(menu.getByRole('button', { name: 'Danger zone' })).toBeFocused();
  await page.keyboard.press('Home');
  await expect(menu.getByRole('button', { name: 'Pin', exact: true })).toBeFocused();

  await page.keyboard.press('Escape');
  await expect(menu).toHaveCount(0);
  await expect(trigger).toBeFocused();
  await expect(trigger).toHaveAttribute('aria-expanded', 'false');
});

test('the up arrow opens a row menu at its last item, and Tab leaves it as if it followed its trigger', async ({ page }) => {
  const trigger = await rowMenuTrigger(page);
  // Where Tab goes from the trigger with the menu closed.
  await trigger.focus();
  await page.keyboard.press('Tab');
  await page.evaluate(() => document.activeElement?.setAttribute('data-e2e-after-trigger', ''));

  await trigger.focus();
  await page.keyboard.press('ArrowUp');
  const menu = page.locator('.ir-table-context-menu');
  await expect(menu.getByRole('button', { name: 'Danger zone' })).toBeFocused();
  await page.keyboard.press('Tab');
  await expect(menu).toHaveCount(0);
  await expect(page.locator('[data-e2e-after-trigger]')).toBeFocused();

  await trigger.focus();
  await page.keyboard.press('ArrowDown');
  await expect(page.locator('.ir-table-context-menu').getByRole('button', { name: 'Pin', exact: true })).toBeFocused();
  await page.keyboard.press('Shift+Tab');
  await expect(page.locator('.ir-table-context-menu')).toHaveCount(0);
  await expect(trigger).toBeFocused();
});

test('the user menu opens from the keyboard at its first item', async ({ page }) => {
  await page.goto('/modern/city');
  const trigger = page.locator('.ir-menu-button').first();
  await expect(trigger).toHaveAttribute('aria-haspopup', 'menu');
  await expect(trigger).toHaveAttribute('aria-expanded', 'false');

  await trigger.focus();
  await page.keyboard.press('Enter');
  const menu = page.locator('.ir-menu-popover');
  await expect(menu.getByRole('button', { name: 'Profile' })).toBeFocused();
  await expect(trigger).toHaveAttribute('aria-expanded', 'true');

  await page.keyboard.press('Escape');
  await expect(menu).toHaveCount(0);
  await expect(trigger).toBeFocused();
  await expect(trigger).toHaveAttribute('aria-expanded', 'false');
});

test('Escape in a submenu closes the menu and gives focus back to its trigger', async ({ page }) => {
  const trigger = await rowMenuTrigger(page);
  await trigger.focus();
  await page.keyboard.press('Enter');
  const menu = page.locator('.ir-table-context-menu');
  await expect(menu.getByRole('button', { name: 'Pin', exact: true })).toBeFocused();
  await page.keyboard.press('ArrowDown');
  await expect(menu.getByRole('button', { name: 'Set status' })).toBeFocused();
  await page.keyboard.press('ArrowRight');
  await expect(menu.getByRole('button', { name: 'Draft' })).toBeFocused();

  await page.keyboard.press('Escape');
  await expect(menu).toHaveCount(0);
  await expect(trigger).toBeFocused();
});
