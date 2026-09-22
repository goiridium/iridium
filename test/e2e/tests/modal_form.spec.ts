import { test, expect, Page } from '@playwright/test';

const MODAL_TABLE_URL = '/test/city/modal';

async function gotoModalTable(page: Page) {
  await page.goto(MODAL_TABLE_URL);
  await page.waitForLoadState('load');
  await page.waitForSelector('table tbody tr', { state: 'visible' });
}

test.describe('Modal forms', () => {
  test('RerenderAfterSubmit keeps a submitted modal form open', async ({ page }) => {
    await gotoModalTable(page);

    const firstRow = page.locator('table tbody tr').first();
    await firstRow.click();

    const modal = page.locator('#global-modal');
    await expect(modal).toHaveClass(/pointer-events-auto/);

    const form = modal.locator('form');
    const name = form.locator('input[name="Name"]');
    await expect(name).toBeVisible();
    await name.fill('Preview updated');

    const [response] = await Promise.all([
      page.waitForResponse(request =>
        request.url().includes('/form/action') && request.request().method() === 'POST',
      ),
      form.locator('button[type="submit"]').click(),
    ]);

    expect(response.status()).toBe(200);
    await expect(modal).toHaveClass(/pointer-events-auto/);
    await expect(modal.locator('input[name="Name"]')).toHaveValue('Preview updated');
    await expect(modal.locator('[data-form-modal]')).toBeVisible();
  });
});
