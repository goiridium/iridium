import { test, expect, Locator, Page } from '../fixtures';

/**
 * One form four times on a page: the page's own, two widgets under it, and the
 * modal of the action "2nd city" (test/e2e/server/resources/city_two_forms.go).
 * An id comes from a field's name, so a form that shares its page puts its slug
 * before them.
 */
const onPage = (page: Page) => page.locator('[data-content] form.ir-form');

async function gotoForms(page: Page) {
  await page.goto('/test/city/two-forms');
  await expect(onPage(page)).toHaveCount(3);
  await expect(onPage(page).locator('.filepond--browser')).toHaveCount(3, { timeout: 10_000 });
}

async function openModal(page: Page) {
  await page.getByRole('button', { name: '2nd city' }).click();
  const modal = page.locator('#modal-content form');
  await expect(modal.locator('input[name="Name"]')).toBeFocused();
  await expect(modal.locator('.filepond--browser')).toHaveCount(1);
  return modal;
}

/** Each control of a form is found by its label, once, inside the form. */
async function expectNamedControls(form: Locator) {
  for (const [role, name] of [
    ['textbox', 'Name'], ['combobox', 'Region'], ['radio', 'Round'], ['textbox', 'Founded'],
    ['tab', 'About'], ['textbox', 'Description'], ['group', 'Attributes'],
  ] as const) {
    await expect(form.getByRole(role, { name })).toHaveCount(1);
  }
}

test('no two elements share an id, and every label names a control of its own form', async ({ page }) => {
  await gotoForms(page);
  for (const form of await onPage(page).all()) await expectNamedControls(form);
  const modal = await openModal(page);
  await expectNamedControls(modal);

  const { repeated, astray } = await page.evaluate(() => {
    const seen = new Map<string, number>();
    for (const el of document.querySelectorAll('[id]')) seen.set(el.id, (seen.get(el.id) ?? 0) + 1);
    const form = (el: Element | null) => el?.closest('form');
    return {
      repeated: [...seen].filter(([, n]) => n > 1).map(([id]) => id),
      astray: ['for', 'aria-labelledby', 'aria-describedby'].flatMap(attribute =>
        [...document.querySelectorAll(`form.ir-form [${attribute}]`)]
          .filter(el => el.getAttribute(attribute)!.split(' ').some(id => form(document.getElementById(id)) !== form(el)))
          .map(el => `${attribute}=${el.getAttribute(attribute)}`)),
    };
  });
  expect(repeated).toEqual([]);
  expect(astray).toEqual([]);
});

test('a label focuses the control of its own form', async ({ page }) => {
  await gotoForms(page);
  const check = async (form: Locator) => {
    await form.locator('label', { hasText: /^Name/ }).click();
    await expect(form.locator('input[name="Name"]')).toBeFocused();
    await form.locator('label', { hasText: /^Region/ }).click();
    await expect(form.getByRole('combobox', { name: 'Region' })).toBeFocused();
  };
  for (const form of await onPage(page).all()) await check(form);
  await check(await openModal(page));
});

test('a refused save describes the field of its own form, through a live update too', async ({ page }) => {
  await gotoForms(page);
  const [own, first] = await onPage(page).all();
  const name = first.getByRole('textbox', { name: 'Name' });
  await first.evaluate((form: HTMLFormElement) => { form.noValidate = true; });
  await first.locator('button[type="submit"]').click();
  await expect(name).toHaveAccessibleDescription(/required/);
  await expect(name).toBeFocused();
  await expect(own.locator('.ir-validation-message')).toHaveCount(0);

  await name.fill('Kamloops');
  await expect(first.locator('.ir-validation-message')).toHaveCount(0);
  await expect(name).toHaveAccessibleDescription('');
  await expect(name).toBeFocused();
  await expect(own.locator('input[name="Name"]')).toHaveValue('');
});

test('a select searches in its own list', async ({ page }) => {
  await gotoForms(page);
  const modal = await openModal(page);
  await modal.getByRole('combobox', { name: 'Region' }).click();
  await page.locator('.ir-select-popover input').fill('kam');
  const options = page.locator('.ir-select-popover').getByRole('option');
  await expect(options).toHaveText(['Kamloops']);
  await options.click();
  await expect(modal.locator('input[name="Region"]')).toHaveValue('kamloops');
});

// A row's ids hold its position, and the browser renumbers them before the
// answer is morphed in.
test('typing in a row goes on while one above it is removed', async ({ page }) => {
  await gotoForms(page);
  const modal = await openModal(page);
  const rows = modal.locator('[data-repeater-card]');
  await expect(rows).toHaveCount(3);
  let answer = () => {};
  const released = new Promise<void>(resolve => { answer = resolve; });
  await page.route('**/form/live**', async route => {
    await released;
    await route.continue();
  });

  const last = modal.locator('[data-repeater-item-id="attr-c"] input[name$=".Value"]');
  await rows.first().locator('[data-repeater-remove]').click();
  await last.fill('sl');
  answer();
  await expect(rows).toHaveCount(2);
  await page.keyboard.type('im');
  await expect(last).toBeFocused();
  await expect(last).toHaveValue('slim');
  await expect(last).toHaveAttribute('name', 'Attributes[1].Value');
});
