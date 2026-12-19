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

  // The first field was focused a frame before the opening dialog was showing,
  // so focus stayed on the page behind: Tab walked through that, and Enter
  // pressed whatever had opened the modal.
  test('an opened modal takes the focus and keeps it', async ({ page }) => {
    await gotoModalTable(page);
    await page.locator('table tbody tr').first().click();

    await expect(page.locator('.ir-modal-dialog input[name="Name"]')).toBeFocused();
    for (let i = 0; i < 12; i++) {
      await page.keyboard.press(i < 6 ? 'Tab' : 'Shift+Tab');
      expect(await page.evaluate(() => Boolean(document.activeElement?.closest('.ir-modal-dialog')))).toBe(true);
    }
  });

  // Back replaced the page under an open modal and left the modal open over
  // the page Back reached.
  test('Back closes a modal with the page it was opened on', async ({ page }) => {
    await page.goto('/test/city');
    await page.locator('[data-sidebar] a[href="/test/city/modal"]').first().click();
    await expect(page).toHaveURL(/\/test\/city\/modal$/);
    await page.waitForSelector('table tbody tr', { state: 'visible' });
    await page.locator('table tbody tr').first().click();
    const modal = page.locator('#global-modal');
    await expect(modal).toHaveClass(/pointer-events-auto/);
    await expect(modal.locator('input[name="Name"]')).toBeVisible();

    await page.evaluate(() => history.back());
    await expect(page).toHaveURL(/\/test\/city$/);
    await expect(page.getByRole('heading', { name: 'Cities', exact: true })).toBeVisible();
    await expect(modal).not.toHaveClass(/pointer-events-auto/);
    await expect(modal.locator('input[name="Name"]')).toHaveCount(0);
  });

  // The dialog had no name, so a screen reader announced only "dialog".
  test('a modal is named by its title', async ({ page }) => {
    await gotoModalTable(page);
    await page.locator('table tbody tr').first().click();
    await expect(page.getByRole('dialog', { name: 'Preview city' })).toBeVisible();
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

  test('a text selection dragged out of the modal does not close it', async ({ page }) => {
    await gotoModalTable(page);
    await page.locator('table tbody tr').first().click();

    const modal = page.locator('#global-modal');
    const dialog = modal.locator('.ir-modal-dialog');
    await expect(modal.locator('input[name="Name"]')).toBeVisible();

    // A click's target is the nearest element holding both ends of the press,
    // so releasing past the dialog's edge used to click the overlay.
    const label = dialog.locator('label').first();
    const box = (await label.boundingBox())!;
    const dialogBox = (await dialog.boundingBox())!;
    const outside = { x: dialogBox.x / 2, y: box.y + box.height / 2 };
    expect(outside.x).toBeGreaterThan(4);
    await page.mouse.move(box.x + box.width - 2, outside.y);
    await page.mouse.down();
    await page.mouse.move(outside.x, outside.y, { steps: 10 });
    await page.mouse.up();

    await page.waitForTimeout(300);
    await expect(modal).toHaveClass(/pointer-events-auto/);
    await expect(dialog).toBeVisible();

    // A deliberate click outside still closes it.
    await page.mouse.click(outside.x, outside.y);
    await expect(modal).toHaveClass(/pointer-events-none/);
    await expect(dialog).toBeHidden();
  });
});
