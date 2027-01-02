import { test, expect, Page } from '../fixtures';
import { delayFormRoutes, gotoForm, waitForIdle } from '../support/live_form';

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

// An arrow key pressed in the box asks for the calendar a tick later, open or
// not. A day picked before that closed the calendar, and it opened again.
test('a calendar stays closed once a day is picked by keys', async ({ page }) => {
  await gotoForm(page, '/test/city/create-another');
  const box = boxOf(page, 'Founded');
  await box.press('ArrowDown');
  await expect(openCalendar(page)).toBeVisible();
  // At once, as keys arrive that waited for a busy page.
  await box.evaluate(async () => {
    for (const [key, keyCode] of [['ArrowDown', 40], ['Enter', 13]] as const) {
      document.activeElement!.dispatchEvent(new KeyboardEvent('keydown', { key, keyCode, bubbles: true, cancelable: true }));
    }
    await new Promise(resolve => setTimeout(resolve, 100));
  });
  await expect(box).not.toHaveValue('');
  await expect(openCalendar(page)).toHaveCount(0);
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

const pickerOf = (page: Page, name: string) => page.locator(`[x-data="global_date_picker"]:has([data-name="${name}"])`);
const boxOf = (page: Page, name: string) => page.locator(`input[data-name="${name}"]`);
const openCalendar = (page: Page) => page.locator('.flatpickr-calendar.open');
const sentDates = (page: Page, name: string) =>
  page.locator(`input[type="hidden"][name="${name}"]`).evaluateAll(inputs => inputs.map(input => (input as HTMLInputElement).value));

// Does something that sends a live request, and waits for its answer.
async function liveUpdate(page: Page, act: () => Promise<unknown>) {
  const live = page.waitForResponse(response => response.url().includes('/form/live'));
  await act();
  expect((await live).status()).toBe(200);
  await waitForIdle(page, 'form', 0);
}

const chooseSeason = (page: Page, season: string) =>
  liveUpdate(page, () => page.locator(`label:has(input[name="Region"][value="${season}"])`).click());

test.describe('Date pickers after a live update', () => {
  test.beforeEach(({ page }) => gotoForm(page, '/test/city/live-dates'));

  // flatpickr reads its settings once, so the calendar kept the limits it
  // was loaded with.
  test('changed limits change the days on offer', async ({ page }) => {
    const day = (number: number) => openCalendar(page).locator(`.flatpickr-day[aria-label="June ${number}, 2026"]`);
    const offers = async (offered: number[], refused: number[]) => {
      await boxOf(page, 'Founded').click();
      await expect(day(15)).toHaveClass(/selected/);
      for (const number of offered) await expect(day(number)).not.toHaveClass(/flatpickr-disabled/);
      for (const number of refused) await expect(day(number)).toHaveClass(/flatpickr-disabled/);
      await page.keyboard.press('Escape');
    };

    await offers([9, 10, 20, 21], []);
    await chooseSeason(page, 'summer');
    await offers([10, 20], [9, 21]);
    await chooseSeason(page, 'any');
    await offers([9, 10, 20, 21], []);
  });

  // The morph took off the readonly that flatpickr had put on the input.
  test('nothing can be typed into the box', async ({ page }) => {
    await liveUpdate(page, () => page.locator('input[name="Name"]').fill('Harbour'));
    const box = boxOf(page, 'Founded');
    await box.focus();
    await page.keyboard.type('hello');
    await expect(box).toHaveValue('2026-06-15');
    await expect(box).toHaveAttribute('readonly');
  });

  // flatpickr drops a date outside the limits, so the box was empty while
  // the form went on sending the date.
  test('a stored date outside the limits is shown', async ({ page }) => {
    const box = boxOf(page, 'Inspected');
    await expect(box).toHaveValue('2026-06-25');
    await liveUpdate(page, () => page.locator('input[name="Name"]').fill('Harbour'));
    await expect(box).toHaveValue('2026-06-25');
    expect(await sentDates(page, 'Inspected')).toEqual(['2026-06-25T00:00:00.000']);

    await box.click();
    await openCalendar(page).locator('.flatpickr-day[aria-label="June 12, 2026"]').click();
    await expect(box).toHaveValue('2026-06-12');
  });

  // The server's date was set again, which took the calendar back to its month.
  test('an open calendar stays at the month the user went to', async ({ page }) => {
    await delayFormRoutes(page, 600, '**/form/live**');
    const live = page.waitForResponse(response => response.url().includes('/form/live'));
    await page.locator('input[name="Name"]').fill('Harbour');
    await boxOf(page, 'Founded').click();
    await openCalendar(page).locator('.flatpickr-next-month').click();
    const month = openCalendar(page).locator('.flatpickr-monthDropdown-months');
    await expect(month).toHaveValue('6');
    expect((await live).status()).toBe(200);
    await waitForIdle(page, 'form', 0);
    await expect(month).toHaveValue('6');
  });

  // A day chosen in it was shown in the disabled box, and never sent.
  test('the calendar of a picker that the answer disables closes', async ({ page }) => {
    await boxOf(page, 'Founded').click();
    await expect(openCalendar(page)).toBeVisible();
    // The season was chosen just before the calendar was opened.
    await liveUpdate(page, () => page.locator('input[name="Region"][value="closed"]').evaluate(radio => {
      (radio as HTMLInputElement).checked = true;
      radio.dispatchEvent(new Event('change', { bubbles: true }));
    }));
    await expect(boxOf(page, 'Founded')).toBeDisabled();
    await expect(openCalendar(page)).toHaveCount(0);
  });

  // flatpickr keeps these beside the input, where the morph removed them.
  test('an inline calendar stays and can be used', async ({ page }) => {
    const calendar = pickerOf(page, 'Festival').locator('.flatpickr-calendar.inline');
    await expect(calendar).toBeVisible();
    await liveUpdate(page, () => page.locator('input[name="Name"]').fill('Harbour'));
    await expect(calendar).toBeVisible();
    await calendar.locator('.flatpickr-day[aria-label="June 18, 2026"]').click();
    expect(await sentDates(page, 'Festival')).toEqual(['2026-06-18T00:00:00.000']);
  });

  test('an altInput stays, with its label, and opens the calendar', async ({ page }) => {
    const box = page.getByLabel('Anniversary');
    await expect(box).toHaveValue('June 15, 2026');
    await liveUpdate(page, () => page.locator('input[name="Name"]').fill('Harbour'));
    await expect(box).toHaveValue('June 15, 2026');
    await expect(pickerOf(page, 'Anniversary').locator('input:not([type="hidden"])')).toHaveCount(1);

    await box.click();
    await openCalendar(page).locator('.flatpickr-day[aria-label="June 18, 2026"]').click();
    await expect(box).toHaveValue('June 18, 2026');
    await pickerOf(page, 'Anniversary').locator('label').click();
    await expect(openCalendar(page)).toBeVisible();
  });
});

// Closing the clock put its own time, noon, in the empty box.
test('a time that is cleared stays cleared', async ({ page }) => {
  await gotoForm(page, '/test/city/phone-dates');
  const box = boxOf(page, 'Closing');
  await expect(box).toHaveValue('2:15 PM');
  await box.click();
  await expect(openCalendar(page).locator('.flatpickr-hour')).toBeFocused();
  await page.keyboard.press('Shift+Tab');
  await page.keyboard.press('Backspace');
  await expect(box).toHaveValue('');
  await liveUpdate(page, () => page.keyboard.press('Escape'));
  await expect(page.locator('input[name="Description"]')).toHaveValue('nothing');
  await expect(box).toHaveValue('');
  expect(await sentDates(page, 'Closing')).toEqual(['']);
});

test.describe('Typed dates', () => {
  const leavings = {
    Tab: (page: Page) => page.keyboard.press('Tab'),
    Enter: (page: Page) => page.keyboard.press('Enter'),
    'a click on another field': (page: Page) => page.locator('input[name="Description"]').click(),
    'Escape and Tab': async (page: Page) => {
      await page.keyboard.press('Escape');
      await page.keyboard.press('Tab');
    },
  };

  for (const [leaving, leave] of Object.entries(leavings)) {
    for (const [what, name, text, shown = text] of [
      ['date', 'Founded', '2026-12-24'],
      ['time', 'Closing', '07:05', '7:05 AM'],
      ['cleared time', 'Closing', ''],
    ]) {
      // The box was read without a live request. A time was replaced by the
      // one in the clock below the box.
      test(`a ${what} is sent when the box is left by ${leaving}`, async ({ page }) => {
        await gotoForm(page, '/test/city/typed-dates');
        const box = boxOf(page, name);
        await box.click();
        await expect(openCalendar(page)).toBeVisible();
        await box.fill(text);
        await liveUpdate(page, () => leave(page));
        await expect(page.locator('input[name="Description"]')).toHaveValue(text || 'nothing');
        await expect(box).toHaveValue(shown);
        await expect(openCalendar(page)).toHaveCount(0);
      });
    }
  }

  // The box follows the picker's clock, and takes either. The pm typed into
  // one that shows 14:30 was dropped: 2:30 pm was saved as 02:30.
  for (const [name, text, shown] of [
    ['Closing', '14:30', '2:30 PM'],
    ['Closing', '2:30 pm', '2:30 PM'],
    ['Opening', '14:30', '14:30'],
    ['Opening', '2:30 pm', '14:30'],
  ]) {
    test(`${text} typed into ${name} is shown as ${shown}`, async ({ page }) => {
      await gotoForm(page, '/test/city/typed-dates');
      const box = boxOf(page, name);
      await box.click();
      await box.fill(text);
      await liveUpdate(page, () => page.keyboard.press('Tab'));
      await expect(page.locator('input[name="Description"]')).toHaveValue('14:30');
      await expect(box).toHaveValue(shown);
    });
  }

  // The calendar opens a tick after the click. Tab pressed before that found
  // nothing to close, and the calendar then opened under the next field.
  test('a box left before its calendar opens leaves it closed', async ({ page }) => {
    await gotoForm(page, '/test/city/typed-dates');
    await boxOf(page, 'Founded').evaluate(async box => {
      (box as HTMLInputElement).focus();
      (box as HTMLInputElement).click();
      box.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true }));
      (document.querySelector('input[name="Description"]') as HTMLInputElement).focus();
      await new Promise(resolve => setTimeout(resolve, 100));
    });
    await expect(page.locator('input[name="Description"]')).toBeFocused();
    await expect(openCalendar(page)).toHaveCount(0);
  });

  // The answer to another field's request set the picker's old date again.
  test('a date being typed survives a live update', async ({ page }) => {
    await gotoForm(page, '/test/city/typed-dates');
    await delayFormRoutes(page, 600, '**/form/live**');
    const live = page.waitForResponse(response => response.url().includes('/form/live'));
    await boxOf(page, 'Closing').fill('07:05');
    const box = boxOf(page, 'Founded');
    await box.focus();
    await page.keyboard.type('2026-1');
    expect((await live).status()).toBe(200);
    await waitForIdle(page, 'form', 0);
    await expect(box).toBeFocused();
    await page.keyboard.type('2-24');
    await expect(box).toHaveValue('2026-12-24');
  });
});

const YEAR = new Date().getFullYear();
const problemOf = (page: Page, name: string) => pickerOf(page, name).locator('.ir-validation-message');

test.describe('Dates shown day first', () => {
  test.beforeEach(({ page }) => gotoForm(page, '/test/city/day-first-dates'));

  // flatpickr read the limits, which the server writes as 2026-06-10, in the
  // display format, d/m/Y, as 20 June: no other day was on offer, and a date
  // typed in the limits was dropped.
  test('a picker keeps its limits, and a date in them can be picked or typed', async ({ page }) => {
    const day = (number: number) => openCalendar(page).locator(`.flatpickr-day[aria-label="June ${number}, 2026"]`);
    await boxOf(page, 'Founded').click();
    await expect(day(15)).toHaveClass(/selected/);
    for (const number of [10, 16, 20]) await expect(day(number)).not.toHaveClass(/flatpickr-disabled/);
    for (const number of [9, 21]) await expect(day(number)).toHaveClass(/flatpickr-disabled/);
    await liveUpdate(page, () => day(12).click());
    await expect(page.locator('input[name="Description"]')).toHaveValue('2026-06-12');

    const box = boxOf(page, 'Founded');
    await box.click();
    await box.fill('16/06/2026');
    await liveUpdate(page, () => page.keyboard.press('Tab'));
    await expect(page.locator('input[name="Description"]')).toHaveValue('2026-06-16');
    await expect(box).toHaveValue('16/06/2026');
  });

  // flatpickr read 06/15/2026 day first as 6 March 2027 and 31/02/2026 as 3
  // March, and emptied the box, clearing the date it held, for text it couldn't
  // read or a day outside the limits. The box then went back to the date it
  // held, without a word.
  const leavings = {
    Tab: (page: Page) => page.keyboard.press('Tab'),
    Enter: (page: Page) => page.keyboard.press('Enter'),
    'a click on another field': (page: Page) => page.locator('input[name="Description"]').click(),
  };
  for (const [leaving, leave] of Object.entries(leavings)) {
    for (const [what, name, text, problem] of [
      ['a date typed month first', 'Inspected', '06/15/2026', `Type a date like 15/12/${YEAR}`],
      ['a day that does not exist', 'Inspected', '31/02/2026', `Type a date like 15/12/${YEAR}`],
      ['text that is not a date', 'Founded', 'next week', `Type a date like 15/12/${YEAR}`],
      ['a day after the last', 'Founded', '25/06/2026', 'Must be before or equal to 20/06/2026'],
      ['a time that does not exist', 'Closing', '15/06/2026 14:30 AM', `Type a date like 15/12/${YEAR} 2:30 PM`],
      ['a time before the first', 'Opening', '08:59', 'Must be after or equal to 09:00'],
      ['text that is not a time', 'Opening', 'noon', 'Type a time like 14:30'],
      ['a range with a wrong day', 'Period', '15/06/2026 to 31/06/2026', `Type dates like 15/12/${YEAR} to 18/12/${YEAR}`],
    ]) {
      test(`${what}, then ${leaving}, stays in the box with what is wrong`, async ({ page }) => {
        const box = boxOf(page, name);
        await box.click();
        await expect(openCalendar(page)).toBeVisible();
        await box.fill(text);
        await leave(page);
        await expect(openCalendar(page)).toHaveCount(0);
        await waitForIdle(page, 'form', 0);
        await expect(box).toHaveValue(text);
        await expect(problemOf(page, name)).toHaveText([problem]);
        await expect(box).toHaveAttribute('aria-invalid', 'true');
        await expect(box).toHaveAccessibleDescription(problem);
        expect(await sentDates(page, name)).toEqual([text]);
      });
    }
  }

  test('a form with a date typed wrongly is saved once it is corrected', async ({ page }) => {
    const [founded, inspected, period] = ['Founded', 'Inspected', 'Period'].map(name => boxOf(page, name));
    await founded.fill('next week');
    await inspected.fill('31/02/2026');
    await period.fill('15/06/2026 to soon');
    const save = async () => {
      const [response] = await Promise.all([
        page.waitForResponse(response => response.url().includes('/form/action')),
        page.locator('form button[type="submit"]').click(),
      ]);
      await waitForIdle(page, 'form', 0);
      return response.status();
    };
    expect(await save()).toBe(422);
    for (const [name, box, text, problem] of [
      ['Founded', founded, 'next week', `Type a date like 15/12/${YEAR}`],
      ['Inspected', inspected, '31/02/2026', `Type a date like 15/12/${YEAR}`],
      ['Period', period, '15/06/2026 to soon', `Type dates like 15/12/${YEAR} to 18/12/${YEAR}`],
    ] as const) {
      await expect(box).toHaveValue(text);
      await expect(problemOf(page, name)).toHaveText([problem]);
      expect(await sentDates(page, name)).toEqual([text]);
    }

    // By typing, by emptying and by picking.
    await inspected.fill('28/02/2026');
    await inspected.press('Tab');
    await expect(problemOf(page, 'Inspected')).toHaveCount(0);
    await expect(inspected).not.toHaveAttribute('aria-invalid', 'true');
    expect(await sentDates(page, 'Inspected')).toEqual(['2026-02-28T00:00:00.000']);

    await period.fill('');
    await period.press('Tab');
    await expect(problemOf(page, 'Period')).toHaveCount(0);
    expect(await sentDates(page, 'Period')).toEqual(['']);

    await founded.click();
    await liveUpdate(page, () => openCalendar(page).locator('.flatpickr-day[aria-label="June 12, 2026"]').click());
    await expect(founded).toHaveValue('12/06/2026');
    await expect(problemOf(page, 'Founded')).toHaveCount(0);
    expect(await save()).toBe(200);
  });

  // The message took a line of its own as the press began, and the button was
  // no longer under the pointer when it ended.
  test('a press on a button below reaches it', async ({ page }) => {
    const save = page.locator('form button[type="submit"]');
    const period = boxOf(page, 'Period');
    for (const [text, status] of [['soon', 422], ['15/06/2026 to 18/06/2026', 200]] as const) {
      await period.fill(text);
      const answered = page.waitForResponse(response => response.url().includes('/form/action'));
      await save.click();
      expect((await answered).status()).toBe(status);
      await waitForIdle(page, 'form', 0);
    }
  });

  // An answer is shown over what the box held, and gives its text back.
  test('a date typed wrongly stays through a live update, and so does the text typed over it', async ({ page }) => {
    const box = boxOf(page, 'Inspected');
    await box.fill('31/02/2026');
    await box.press('Tab');
    const message = problemOf(page, 'Inspected');
    await expect(message).toHaveText([`Type a date like 15/12/${YEAR}`]);
    await delayFormRoutes(page, 600, '**/form/live**');
    const live = page.waitForResponse(response => response.url().includes('/form/live'));
    await boxOf(page, 'Founded').fill('16/06/2026');
    await box.focus();
    await box.selectText();
    await page.keyboard.type('28/0');
    await live;
    await waitForIdle(page, 'form', 0);
    await expect(page.locator('input[name="Description"]')).toHaveValue('2026-06-16');
    await expect(box).toBeFocused();
    await expect(box).toHaveValue('28/0');
    await page.keyboard.type('2/2026');
    await box.press('Tab');
    await expect(message).toHaveCount(0);
    expect(await sentDates(page, 'Inspected')).toEqual(['2026-02-28T00:00:00.000']);
  });

  // "Reopened" can't be before "Founded".
  test('a date refused by a limit is taken once the limit allows it', async ({ page }) => {
    const box = boxOf(page, 'Reopened');
    await box.fill('12/06/2026');
    await box.press('Tab');
    await expect(problemOf(page, 'Reopened')).toHaveText(['Must be after or equal to 15/06/2026']);

    // The server refuses the text until it is sent as a date.
    const founded = boxOf(page, 'Founded');
    await founded.fill('11/06/2026');
    const live = page.waitForResponse(response => response.url().includes('/form/live'));
    await founded.press('Tab');
    expect((await live).status()).toBe(422);
    await waitForIdle(page, 'form', 0);
    await expect(problemOf(page, 'Reopened')).toHaveCount(0);
    await expect(box).toHaveValue('12/06/2026');
    await expect(box).not.toHaveAttribute('aria-invalid', 'true');
    expect(await sentDates(page, 'Reopened')).toEqual(['2026-06-12T00:00:00.000']);
    const saved = page.waitForResponse(response => response.url().includes('/form/action'));
    await page.locator('form button[type="submit"]').click();
    expect((await saved).status()).toBe(200);
  });

  test('a time typed on a 24-hour clock is taken by a box that shows a 12-hour one', async ({ page }) => {
    const box = boxOf(page, 'Closing');
    await box.click();
    await box.fill('16/06/2026 14:30');
    await page.keyboard.press('Tab');
    await expect(box).toHaveValue('16/06/2026 2:30 PM');
    expect(await sentDates(page, 'Closing')).toEqual(['2026-06-16T14:30:00.000']);
  });

  test('an emptied box still clears the date', async ({ page }) => {
    const box = boxOf(page, 'Founded');
    await box.click();
    await box.fill('');
    await liveUpdate(page, () => page.keyboard.press('Tab'));
    await expect(page.locator('input[name="Description"]')).toHaveValue('nothing');
    await expect(box).toHaveValue('');
  });
});

test('a filter keeps a date typed wrongly in its box, and the table as it is', async ({ page }) => {
  await page.goto('/test/city/date-filter');
  const rows = page.locator('table tbody tr:has(td)');
  await expect(rows.filter({ hasText: 'Auckland' })).toHaveCount(1);
  const box = boxOf(page, 'Founded');
  await box.fill('31/02/2026');
  await box.press('Tab');
  await expect(box).toHaveValue('31/02/2026');
  await expect(problemOf(page, 'Founded')).toHaveText([`Type a date like 15/12/${YEAR}`]);
  await expect(rows.filter({ hasText: 'Auckland' })).toHaveCount(1);

  await box.fill('28/02/2026');
  await box.press('Tab');
  await expect(problemOf(page, 'Founded')).toHaveCount(0);
  await expect(rows.filter({ hasText: 'Auckland' })).toHaveCount(0);
  await expect(box).toHaveValue('28/02/2026');
});

// The table was filtered by the day it kept, and the box was empty.
test('a kept filter shows its date when its user comes back', async ({ page }) => {
  const rows = page.locator('table tbody tr:has(td)');
  const box = boxOf(page, 'Founded');
  await page.goto('/test/city/date-filter');
  await expect(rows.filter({ hasText: 'Auckland' })).toHaveCount(1);
  await box.fill('28/02/2026');
  await box.press('Tab');
  await expect(rows.filter({ hasText: 'Auckland' })).toHaveCount(0);

  // By a plain link, without the address that carries the filter.
  await page.goto('/test/city/date-filter');
  await expect(box).toHaveValue('28/02/2026');
  await expect(rows.filter({ hasText: 'Auckland' })).toHaveCount(0);
});

// flatpickr kept its clock within the limits whatever was entered: 14:30 on the
// last day became 09:14 without a word, and a stored time outside them changed
// when its clock was opened and closed.
test('a time entered past a limit stays, for the save to refuse', async ({ page }) => {
  await gotoForm(page, '/test/city/clock-limits');
  const calendar = openCalendar(page);
  const elsewhere = page.locator('input[name="Name"]');

  const opening = boxOf(page, 'Opening');
  await opening.click();
  await expect(calendar).toBeVisible();
  await elsewhere.click();
  await expect(calendar).toHaveCount(0);
  await expect(opening).toHaveValue('08:05');

  const closing = boxOf(page, 'Closing');
  await closing.click();
  await calendar.locator('.flatpickr-day[aria-label="June 15, 2026"]').click();
  // A clock nobody has set starts within the limit.
  await expect(closing).toHaveValue('2026-06-15 09:00');
  await closing.click();
  await calendar.locator('.flatpickr-hour').fill('14');
  await calendar.locator('.flatpickr-minute').fill('30');
  await elsewhere.click();
  await expect(closing).toHaveValue('2026-06-15 14:30');
  expect(await sentDates(page, 'Closing')).toEqual(['2026-06-15T14:30:00.000']);

  await page.locator('form button[type="submit"]').click();
  await expect(problemOf(page, 'Closing')).toContainText(['Must be before or equal to']);
  await expect(closing).toHaveValue('2026-06-15 14:30');
});

// The calendar closes as the pointer leaves it. Its clock was read after that,
// and the form had the time a third of a second after the box did.
test('a time typed just before Save is saved', async ({ page }) => {
  const reset = await page.request.post('/e2e/reset?inspected=2026-09-22T13:05:00Z');
  expect(reset.status()).toBe(204);
  await gotoForm(page, '/test/city/1/dates');
  await boxOf(page, 'Inspected').click();
  await openCalendar(page).locator('.flatpickr-minute').click();
  await page.keyboard.type('47');
  await page.mouse.move(0, 0);
  await expect(openCalendar(page)).toHaveCount(0);

  const save = page.waitForResponse(response => response.url().includes('/form/action'));
  await page.locator('form button[type="submit"]').click();
  expect((await save).status()).toBe(200);
  const { inspected } = await (await page.request.get('/e2e/city?id=1')).json();
  expect(new Date(inspected).getUTCMinutes()).toBe(47);
});

// Picking a day selects the hour. The press on it then put the cursor between
// its digits: 14 typed there made 0149, which was read as 01.
test('a number typed in the clock replaces the one that is pressed', async ({ page }) => {
  await gotoForm(page, '/test/city/clock-limits');
  await boxOf(page, 'Closing').click();
  await openCalendar(page).locator('.flatpickr-day[aria-label="June 14, 2026"]').click();
  const hour = openCalendar(page).locator('.flatpickr-hour');
  await expect(hour).toBeFocused();
  await hour.click();
  await page.keyboard.type('14');
  await expect(hour).toHaveValue('14');
});

// On a page left open overnight the calendar called yesterday today, and its
// limits were those of the day before.
test('a calendar opened the next day shows it as today, and its form is asked for again', async ({ page }) => {
  await page.clock.install({ time: new Date('2026-06-15T23:50:00') });
  await gotoForm(page, '/test/city/live-dates');
  const today = openCalendar(page).locator('.flatpickr-day.today');
  await boxOf(page, 'Founded').click();
  await expect(today).toHaveAttribute('aria-label', 'June 15, 2026');
  await page.keyboard.press('Escape');

  await page.clock.setSystemTime(new Date('2026-06-16T00:10:00'));
  const asked = page.waitForResponse(response => response.url().includes('/form?feid='));
  await boxOf(page, 'Founded').click();
  await expect(today).toHaveAttribute('aria-label', 'June 16, 2026');
  expect((await asked).status()).toBe(200);
});

// The box was emptied, and nothing was sent.
test('a range that is cleared is sent', async ({ page }) => {
  await gotoForm(page, '/test/city/live-range');
  const box = boxOf(page, 'Period');
  const heard = page.locator('input[name="Description"]');
  await box.click();
  const days = openCalendar(page).locator('.flatpickr-day:not(.prevMonthDay):not(.nextMonthDay)');
  await days.nth(9).click();
  await days.nth(12).click();
  await liveUpdate(page, () => page.keyboard.press('Escape'));
  await expect(heard).toHaveValue(/^\d{4}-\d\d-10,\d{4}-\d\d-13$/);

  await box.click();
  await expect(openCalendar(page)).toBeVisible();
  await page.keyboard.press('Backspace');
  await liveUpdate(page, () => page.keyboard.press('Escape'));
  await expect(heard).toHaveValue('');
  await expect(box).toHaveValue('');
});

// flatpickr clears on Backspace only while its calendar is open, and nothing
// on the box said that a chosen date could be taken away.
test.describe('Clearing a date', () => {
  const clearOf = (page: Page, name: string) => pickerOf(page, name).getByRole('button', { name: 'Clear' });
  const heard = (page: Page) => page.locator('input[name="Description"]');

  test('its button or a key empties the field, and the save stores no date', async ({ page }) => {
    const stored = '2026-09-22T13:05:00Z';
    const reset = await page.request.post(`/e2e/reset?founded=${stored}&inspected=${stored}`);
    expect(reset.status()).toBe(204);
    await gotoForm(page, '/test/city/1/dates');

    await clearOf(page, 'Founded').click();
    await expect(boxOf(page, 'Founded')).toHaveValue('');
    await expect(boxOf(page, 'Founded')).toBeFocused();
    await expect(clearOf(page, 'Founded')).toBeHidden();
    await expect(openCalendar(page)).toBeHidden();

    await expect(clearOf(page, 'Inspected')).toBeVisible();
    await boxOf(page, 'Inspected').focus();
    await page.keyboard.press('Backspace');
    await expect(boxOf(page, 'Inspected')).toHaveValue('');

    const save = page.waitForResponse(response => response.url().includes('/form/action'));
    await page.locator('form button[type="submit"]').click();
    expect((await save).status()).toBe(200);
    const city = await (await page.request.get('/e2e/city?id=1')).json();
    expect(city).toMatchObject({ founded: '0001-01-01T00:00:00Z', inspected: '0001-01-01T00:00:00Z' });
  });

  test('a range is cleared, and can be picked again', async ({ page }) => {
    await gotoForm(page, '/test/city/live-range');
    const box = boxOf(page, 'Period');
    const days = openCalendar(page).locator('.flatpickr-day:not(.prevMonthDay):not(.nextMonthDay)');
    const pick = async (first: number, last: number) => {
      await box.click();
      await days.nth(first).click();
      await days.nth(last).click();
      await liveUpdate(page, () => page.keyboard.press('Escape'));
    };
    await expect(clearOf(page, 'Period')).toBeHidden();
    await pick(9, 12);
    await expect(heard(page)).toHaveValue(/^\d{4}-\d\d-10,\d{4}-\d\d-13$/);
    await liveUpdate(page, () => clearOf(page, 'Period').click());
    await expect(heard(page)).toHaveValue('');
    await expect(box).toHaveValue('');

    await pick(4, 5);
    await expect(heard(page)).toHaveValue(/^\d{4}-\d\d-05,\d{4}-\d\d-06$/);
    await liveUpdate(page, () => page.keyboard.press('Delete'));
    await expect(heard(page)).toHaveValue('');
  });

  test('Backspace edits the text of a box that takes typing', async ({ page }) => {
    await gotoForm(page, '/test/city/typed-dates');
    const box = boxOf(page, 'Closing');
    await expect(box).toHaveValue('2:15 PM');
    await box.focus();
    await page.keyboard.press('End');
    await page.keyboard.press('Backspace');
    await expect(box).toHaveValue('2:15 P');
    await liveUpdate(page, () => clearOf(page, 'Closing').click());
    await expect(box).toHaveValue('');
    await expect(heard(page)).toHaveValue('nothing');
  });

  // flatpickr puts an inline calendar in the box's row, after the box.
  test('its button is in the box of an inline calendar', async ({ page }) => {
    for (const width of [1280, 390]) {
      await page.setViewportSize({ width, height: 1200 });
      await gotoForm(page, '/test/city/live-dates');
      const field = pickerOf(page, 'Festival');
      const box = (await boxOf(page, 'Festival').boundingBox())!;
      const button = (await clearOf(page, 'Festival').boundingBox())!;
      const calendar = (await field.locator('.flatpickr-calendar').boundingBox())!;
      expect(button.y).toBeCloseTo(box.y, 0);
      expect(button.x + button.width).toBeCloseTo(box.x + box.width, 0);
      expect(box.width).toBeGreaterThan(150);
      expect(calendar.x + calendar.width).toBeLessThanOrEqual(width);
    }
    await clearOf(page, 'Festival').click();
    await expect(boxOf(page, 'Festival')).toHaveValue('');
  });

  // The room kept for the button cut the day off the date.
  test('a narrow box shows its whole date beside the button', async ({ page }) => {
    await page.setViewportSize({ width: 200, height: 900 });
    await gotoForm(page, '/test/city/live-dates');
    const box = boxOf(page, 'Founded');
    await expect(box).toHaveValue('2026-06-15');
    await expect(clearOf(page, 'Founded')).toBeInViewport({ ratio: 1 });
    expect(await box.evaluate(input => input.scrollWidth - input.clientWidth)).toBe(0);

    await clearOf(page, 'Founded').click();
    await expect(box).toHaveValue('');
    await expect(pickerOf(page, 'Founded').locator('.ir-input-icon')).toBeInViewport({ ratio: 1 });
  });

  // At just 14rem, a third of this row, the icon stayed without its room, over
  // the date. In a box a little narrower it was left on the page beside it. A
  // little wider, a date and its time lost its AM or PM.
  const narrowBoxes = [
    { what: 'a date', url: '/test/city/live-dates', name: 'Founded', date: '2026-12-28', icon: { '13.9rem': false, '14rem': false, '14.1rem': true } },
    {
      what: 'a date and its time', url: '/test/album/1/tracks', name: 'Recorded', date: '2026-12-28 12:58 PM',
      icon: { '13.9rem': false, '14rem': false, '14.1rem': false, '16rem': false, '16.1rem': true },
    },
  ];
  for (const { what, url, name, date, icon } of narrowBoxes) {
    test(`a narrow box shows ${what} whole, without its icon`, async ({ page }) => {
      await page.setViewportSize({ width: 1100, height: 760 });
      await gotoForm(page, url);
      const box = page.locator(`input[data-name$="${name}"]:visible`).first();
      await expect(box).not.toHaveValue('');
      for (const [width, withIcon] of Object.entries(icon)) {
        const shown = await box.evaluate((input: HTMLInputElement, { width, date }) => {
          const wrapper = input.closest<HTMLElement>('.ir-input-wrapper')!;
          wrapper.style.width = width;
          input.value = date;
          const icon = wrapper.querySelector('.ir-input-icon')!.getBoundingClientRect();
          const textStart = input.getBoundingClientRect().left + parseFloat(getComputedStyle(input).paddingLeft);
          return { icon: icon.right > 0, iconClear: icon.right < textStart, cut: input.scrollWidth - input.clientWidth };
        }, { width, date });
        expect(shown, `in a box of ${width}`).toEqual({ icon: withIcon, iconClear: true, cut: 0 });
      }
    });
  }

  test('a field that must have a date, or is locked, has no button', async ({ page }) => {
    await gotoForm(page, '/test/city/phone-dates');
    const required = boxOf(page, 'Founded');
    await required.click();
    await openCalendar(page).locator('.flatpickr-day.today').click();
    await expect(required).not.toHaveValue('');
    await expect(clearOf(page, 'Founded')).toHaveCount(0);

    await gotoForm(page, '/test/city/live-dates');
    await expect(clearOf(page, 'Founded')).toBeVisible();
    await chooseSeason(page, 'closed');
    await expect(clearOf(page, 'Founded')).toHaveCount(0);
    await chooseSeason(page, 'any');
    await clearOf(page, 'Founded').click();
    await expect(boxOf(page, 'Founded')).toHaveValue('');
    expect(await sentDates(page, 'Founded')).toEqual(['']);
  });
});

test.describe("A phone's own date picker", () => {
  test.use({
    userAgent: 'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1',
    hasTouch: true,
    viewport: { width: 393, height: 727 },
  });

  // The morph took the phone's input away and showed the one it replaces.
  test('stays through a live update', async ({ page }) => {
    await gotoForm(page, '/test/city/live-dates');
    const picker = pickerOf(page, 'Opening');
    const phone = picker.locator('input[type="datetime-local"]');
    await expect(phone).not.toHaveValue('');
    const shown = await phone.inputValue();
    const element = await phone.elementHandle();

    await liveUpdate(page, () => page.locator('input[name="Name"]').fill('Harbour'));
    await expect(picker.locator('input:not([type="hidden"])')).toHaveCount(1);
    await expect(phone).toHaveValue(shown);
    expect(await element?.evaluate(input => input.isConnected)).toBe(true);

    await phone.fill('2026-06-18T09:45');
    expect(await sentDates(page, 'Opening')).toEqual(['2026-06-18T09:45:00.000']);
    await chooseSeason(page, 'closed');
    await expect(phone).toBeDisabled();
  });

  // The time was replaced by noon, the one in a clock the phone never shows.
  test('a time chosen in it is sent', async ({ page }) => {
    await gotoForm(page, '/test/city/phone-dates');
    const phone = pickerOf(page, 'Closing').locator('input[type="time"]');
    await expect(phone).toHaveValue(/^14:15/);
    await liveUpdate(page, () => phone.fill('07:30'));
    await expect(page.locator('input[name="Description"]')).toHaveValue('07:30');
    await expect(phone).toHaveValue(/^07:30/);
  });

  test('a time chosen in it is cleared by its button', async ({ page }) => {
    await gotoForm(page, '/test/city/phone-dates');
    const picker = pickerOf(page, 'Closing');
    await expect(picker.locator('input[type="time"]')).toHaveValue(/^14:15/);
    await liveUpdate(page, () => picker.getByRole('button', { name: 'Clear' }).click());
    await expect(picker.locator('input[type="time"]')).toHaveValue('');
    await expect(page.locator('input[name="Description"]')).toHaveValue('nothing');
  });

  test("has the field's label and shows its error", async ({ page }) => {
    await gotoForm(page, '/test/city/phone-dates');
    const phone = page.getByLabel('Founded');
    await expect(phone).toHaveAttribute('type', 'date');
    // Its tabindex="1" put it before everything else on the page.
    await expect(phone).not.toHaveAttribute('tabindex');
    await page.locator('form button[type="submit"]').click();
    await expect(phone).toHaveAttribute('aria-invalid', 'true');
    await expect(phone).toHaveAccessibleDescription(/required/i);
  });
});
