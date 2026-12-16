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

  // The picker wrote its own reading over the stored time: without the
  // fraction of a second, and without the seconds once it was opened. A save of
  // the name alone stored that.
  test('opening a picker, then saving something else, leaves the stored time alone', async ({ page }) => {
    const stored = '2026-09-22T13:05:56.789012Z';
    const reset = await page.request.post(`/e2e/reset?founded=${stored}&inspected=${stored}`);
    expect(reset.status()).toBe(204);
    await page.goto('/test/city/1/dates');

    const form = page.locator('form.ir-form');
    const name = form.locator('input[name="Name"]');
    const calendar = page.locator('.flatpickr-calendar.open');
    for (const picker of ['Founded', 'Inspected']) {
      const display = form.locator(`input[data-name="${picker}"]`);
      await expect(display).not.toHaveValue('');
      await display.click();
      await expect(calendar).toBeVisible();
      await name.click();
      await expect(calendar).toBeHidden();
    }

    await name.fill('Only the name');
    const [save] = await Promise.all([
      page.waitForResponse(response =>
        response.url().includes('/form/action') && response.request().method() === 'POST',
      ),
      form.locator('button[type="submit"]').click(),
    ]);
    expect(save.status()).toBe(200);
    const city = await (await page.request.get('/e2e/city?id=1')).json();
    expect(city).toEqual({ name: 'Only the name', founded: stored, inspected: stored });
  });
});

test.describe('Date range picker', () => {
  const closings = {
    'a click on another field': (page: Page) => page.locator('input[name="Description"]').click(),
    'Escape': (page: Page) => page.keyboard.press('Escape'),
  };

  for (const [closing, close] of Object.entries(closings)) {
    test(`one day picked, then closed by ${closing}, is committed as a one-day range`, async ({ page }) => {
      await page.goto('/test/city/live-range');
      await page.waitForLoadState('load');

      const form = page.locator('form', { has: page.locator('input[data-name="Period"]') });
      const display = form.locator('input[data-name="Period"]');
      const submitted = form.locator('input[type="hidden"][name="Period"]');
      const description = form.locator('input[name="Description"]');

      await display.click();
      const calendar = page.locator('.flatpickr-calendar.open');
      await expect(calendar).toBeVisible();
      await calendar.locator('.flatpickr-day:not(.prevMonthDay):not(.nextMonthDay)').nth(9).click();

      // The picker used to keep one day in its hidden input without sending a
      // live request, and an outside click then emptied the visible input too.
      const live = page.waitForResponse(response => response.url().includes('/form/live'));
      await close(page);
      await expect(calendar).toBeHidden();
      expect((await live).status()).toBe(200);

      const values = await submitted.evaluateAll(inputs => inputs.map(input => (input as HTMLInputElement).value));
      expect(values).toHaveLength(2);
      expect(values[1]).toBe(values[0]);
      const day = values[0].slice(0, 10);
      await expect(description).toHaveValue(`${day},${day}`);
      await expect(display).not.toHaveValue('');
    });
  }
});
