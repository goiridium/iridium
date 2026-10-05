import { test, expect, Page } from '../fixtures';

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

  test('a disabled date picker is submitted exactly as the server rendered it', async ({ page }) => {
    // City 1 has a founding time of day; the date-only picker shows its date.
    const reset = await page.request.post('/e2e/reset?founded=2026-09-22T13:05:56Z');
    expect(reset.status()).toBe(204);
    await gotoModalTable(page);
    await page.locator('table tbody tr').first().click();

    const modal = page.locator('#global-modal');
    const form = modal.locator('form');
    await expect(form.locator('input[name="Name"]')).toBeVisible();

    // The picker used to replace its hidden input once hydrated, dropping
    // `disabled`. The server then rejected the submit as an edit to a
    // non-editable field.
    const founded = form.locator('input[type="hidden"][name="Founded"]');
    await expect(founded).toHaveCount(1);
    await expect(founded).toBeDisabled();
    await expect(founded).toHaveValue('2026-09-22T00:00:00.000');

    await form.locator('input[name="Name"]').fill('Disabled date kept');
    const [response] = await Promise.all([
      page.waitForResponse(request =>
        request.url().includes('/form/action') && request.request().method() === 'POST',
      ),
      form.locator('button[type="submit"]').click(),
    ]);

    expect(response.status()).toBe(200);
    await expect(modal.locator('input[name="Name"]')).toHaveValue('Disabled date kept');
    // The save changed the name and left the disabled field's stored time
    // exactly as it was, time of day included.
    const stored = await (await page.request.get('/e2e/city?id=1')).json();
    expect(stored).toMatchObject({ name: 'Disabled date kept', founded: '2026-09-22T13:05:56Z' });
  });
});
