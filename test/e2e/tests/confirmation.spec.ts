import { test, expect } from '../fixtures';

test('a bulk confirmation names its action and counts the selected rows', async ({ page }) => {
  await page.goto('/test/city/confirmations');
  const table = page.locator('[data-table-root]');
  const rows = table.locator('[data-table-select-row]');
  const archive = table.getByRole('button', { name: 'Archive', exact: true });
  const dialog = page.getByRole('dialog', { name: 'Archive?', exact: true });

  await rows.nth(0).check();
  await archive.click();
  await expect(dialog.getByText('This applies to 1 selected row.', { exact: true })).toBeVisible();
  await dialog.getByRole('button', { name: 'Cancel', exact: true }).click();

  await rows.nth(1).check();
  await rows.nth(2).check();
  await archive.click();
  await expect(dialog.getByText('This applies to 3 selected rows.', { exact: true })).toBeVisible();
  const confirm = dialog.getByRole('button', { name: 'Archive', exact: true });
  await expect(confirm).toBeFocused();
  const answer = page.waitForResponse(response => response.url().includes('/bulk-actions/archive'));
  await confirm.click();
  expect((await answer).headers()['x-iridium-e2e-selected-count']).toBe('3');
});

test('the confirmation of an icon is named by its tooltip', async ({ page }) => {
  await page.goto('/test/city/confirmations');
  await page.locator('[data-table-root]').getByRole('button', { name: 'Remove', exact: true }).first().click();
  const dialog = page.getByRole('dialog', { name: 'Remove?', exact: true });
  await expect(dialog.getByText('Are you sure you want to continue?', { exact: true })).toBeVisible();
  await expect(dialog.getByRole('button', { name: 'Remove', exact: true })).toBeVisible();
});

// The buttons stack on a phone, where Cancel had a margin meant for the button
// beside it and was 8 pixels short.
test('the buttons of a confirmation are as wide as each other on a phone', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 760 });
  await page.goto('/test/city/confirmations');
  const table = page.locator('[data-table-root]');
  await table.locator('[data-table-select-row]').first().check();
  await table.getByRole('button', { name: 'Archive', exact: true }).click();
  const dialog = page.getByRole('dialog', { name: 'Archive?', exact: true });
  const [cancel, confirm] = await Promise.all(['Cancel', 'Archive'].map(name =>
    dialog.getByRole('button', { name, exact: true }).evaluate(button => {
      const { left, width, bottom, top } = button.getBoundingClientRect();
      return { left, width, bottom, top };
    })));
  expect(confirm.bottom).toBeLessThan(cancel.top);
  expect([cancel.left, cancel.width]).toEqual([confirm.left, confirm.width]);
});
