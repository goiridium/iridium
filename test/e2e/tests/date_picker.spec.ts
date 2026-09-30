import { test, expect, Page } from '../fixtures';

const READ_ONLY_PICKER_URL = '/test/city/read-only-picker';
const OCCURRENCES = ['2026-09-22T09:30:00.000', '2026-09-24T09:30:00.000'];

async function gotoReadOnlyPicker(page: Page) {
  await page.goto(READ_ONLY_PICKER_URL);
  await page.waitForLoadState('load');

  const form = page.locator('form', { has: page.locator('input[data-name="Occurrences"]') });
  const display = form.locator('input[data-name="Occurrences"]');
  const submitted = form.locator('input[type="hidden"][name="Occurrences"]');
  const submittedValues = () => submitted.evaluateAll(inputs => inputs.map(input => (input as HTMLInputElement).value));

  await expect(display).not.toHaveValue('');
  expect(await submittedValues()).toEqual(OCCURRENCES);
  return { form, display, shown: await display.inputValue(), submittedValues };
}

test.describe('Date picker', () => {
  test('a read-only picker can be browsed but submits the value the server rendered', async ({ page }) => {
    const { form, display, shown, submittedValues } = await gotoReadOnlyPicker(page);

    // The calendar still opens, and month navigation stays live.
    await display.click();
    const calendar = page.locator('.flatpickr-calendar.open');
    await expect(calendar).toBeVisible();
    const month = calendar.locator('.flatpickr-monthDropdown-months');
    await expect(month).toHaveValue('8');
    await calendar.locator('.flatpickr-next-month').click();
    await expect(month).toHaveValue('9');
    await calendar.locator('.flatpickr-prev-month').click();
    await expect(month).toHaveValue('8');

    // Toggling a day or stepping, typing and flipping the time must not change
    // the selection. Forced clicks land wherever the browser hit-tests them.
    await calendar.locator('.flatpickr-day[aria-label="September 23, 2026"]').click({ force: true });
    await calendar.locator('.flatpickr-hour').click({ force: true });
    await page.keyboard.press('ArrowUp');
    await calendar.locator('.flatpickr-minute').click({ force: true });
    await page.keyboard.type('45');
    await calendar.locator('.flatpickr-am-pm').click({ force: true });
    await display.press('Escape');
    await expect(calendar).toBeHidden();
    // Flatpickr reports time edits through a 300ms debounced change.
    await page.waitForTimeout(400);

    // Soft checks keep going so a regression still shows whether the server
    // accepts the submit.
    await expect.soft(display).toHaveValue(shown);
    expect.soft(await submittedValues()).toEqual(OCCURRENCES);

    const [response] = await Promise.all([
      page.waitForResponse(request =>
        request.url().includes('/form/action') && request.request().method() === 'POST',
      ),
      form.locator('button[type="submit"]').click(),
    ]);

    expect(response.status()).toBe(200);
    await expect(display).toHaveValue(shown);
    expect(await submittedValues()).toEqual(OCCURRENCES);
  });

  test('Backspace and Delete do not clear a read-only picker', async ({ page }) => {
    const { display, shown, submittedValues } = await gotoReadOnlyPicker(page);

    await display.click();
    const calendar = page.locator('.flatpickr-calendar.open');
    await expect(calendar).toBeVisible();
    await display.press('Backspace');
    await display.press('Delete');
    await display.press('Escape');
    await expect(calendar).toBeHidden();

    await expect(display).toHaveValue(shown);
    expect(await submittedValues()).toEqual(OCCURRENCES);
  });
});
