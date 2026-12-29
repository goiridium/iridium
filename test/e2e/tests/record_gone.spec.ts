import { test, expect } from '../fixtures';

// It said "Page not found" over the page the person was on, and the row stayed
// in the table, to be tried again.
test('acting on a row that was deleted in another tab says so, and the row goes', async ({ page, context }) => {
  const table = '/test/city/paged-actions';
  await page.goto(table);
  const row = page.locator('tbody tr', { hasText: 'Auckland' });
  await expect(row).toHaveCount(1);

  const other = await context.newPage();
  await other.goto(table);
  const deleted = other.locator('tbody tr', { hasText: 'Auckland' });
  await deleted.getByRole('checkbox').check();
  await other.getByRole('button', { name: 'Delete selected', exact: true }).click();
  await expect(deleted).toHaveCount(0);

  await expect(row).toHaveCount(1);
  await row.getByRole('button', { name: 'Inspect' }).click();
  await expect(page.locator('.ir-toast-item')).toContainText('This record no longer exists. It may have been deleted.');
  await expect(row).toHaveCount(0);
});
