import { test, expect, e2eTempPath, type Locator, type Page } from '../fixtures';
import * as fs from 'fs';
import { recordErrorNotifications, waitForCoordinator } from '../support/live_form';

/**
 * A create form that stays on its page after saving shows a fresh create
 * form: the values the server rendered, not the ones the user typed. The
 * server sends that form back either way: the page reloads into #content
 * (the default), or the submit's own response carries it
 * (RerenderAfterSubmit). Both morph the form in place, and a morph changes a
 * control's attributes, not what the user typed in it.
 */

const CREATE_URL = '/test/city/create';

// The seed has 15 cities, so the first one a test creates is the 16th.
const FIRST_CREATED = 16;

async function createdName(page: Page, id = FIRST_CREATED): Promise<string | null> {
  const response = await page.request.get(`/e2e/city?id=${id}`);
  return response.ok() ? (await response.json()).name : null;
}

const contentForm = (page: Page) => page.locator('#content form');

async function open(page: Page, url: string, selector = '#content form') {
  await page.goto(url);
  await waitForCoordinator(page, selector);
  await recordErrorNotifications(page);
}

/** Waits until the form shows another draft than `previous`: the fresh one. */
async function waitForNewDraft(form: Locator, previous: string | null) {
  await expect(form).not.toHaveAttribute('data-iridium-state-draft', previous!);
}

/** Submits the form and waits for the save and for the fresh form. */
async function save(page: Page, form: Locator, submit = form.locator('button[type="submit"]')) {
  const draft = await form.getAttribute('data-iridium-state-draft');
  const saved = page.waitForResponse(r => r.url().includes('/form/action') && r.request().method() === 'POST');
  await submit.click();
  expect((await saved).status()).toBe(200);
  await waitForNewDraft(form, draft);
}

/** What each field of the form shows, in order, with what it would send. */
function shown(form: Locator): Promise<Record<string, unknown>> {
  return form.evaluate(element => {
    const fields: Record<string, unknown[]> = {};
    for (const control of Array.from((element as HTMLFormElement).elements) as HTMLInputElement[]) {
      const name = control.name || control.dataset.name || '';
      if (!name || name.startsWith('_iridium') || ['button', 'submit', 'file'].includes(control.type)) continue;
      const choice = control.type === 'checkbox' || control.type === 'radio';
      (fields[name] ||= []).push(choice ? `${control.value}: ${control.checked}` : control.value);
    }
    const text = (selector: string) => Array.from(element.querySelectorAll<HTMLElement>(selector)).map(node => node.innerText.trim());
    return {
      ...fields,
      'range label': text('.ir-range span'),
      'colour label': text('.ir-color-value'),
      'chosen tags': text('[x-data="global_select"] [x-ref="trigger"]'),
      'clear buttons shown': Array.from(element.querySelectorAll<HTMLElement>('[data-input-clear]')).filter(node => node.offsetParent !== null).length,
      'key-value rows': element.querySelectorAll('[data-repeater-card]').length,
    };
  });
}

async function fillEveryField(page: Page, form: Locator, name: string) {
  await form.locator('input[name="Name"]').fill(name);
  await form.locator('input[name="Population"]').fill('1234');
  await form.locator('textarea[name="Description"]').fill('First line\nSecond line');
  await form.locator('input[name="Notes"]').fill('a secret');
  await form.locator('select[name="Region"]').selectOption('kamloops');
  await form.locator('input[name="Logo"][value="square"]').check();
  await form.locator('input[name="Featured"][type="checkbox"]').check();
  await form.locator('input[name="ArchivedPopulation"]').fill('75');
  await form.locator('input[name="DataFile"]').fill('#0077be');

  await form.locator('input[data-name="Founded"]').click();
  await page.locator('.flatpickr-calendar.open .flatpickr-day:not(.prevMonthDay):not(.nextMonthDay)').nth(14).click();
  await expect(form.locator('input[type="hidden"][name="Founded"]')).not.toHaveValue('');
  // A click elsewhere closes the calendar: Escape would close a modal too.
  await form.locator('input[name="Name"]').click();

  await form.locator('[x-data="global_select"] [x-ref="trigger"]').click();
  await page.getByRole('option', { name: 'Coastal' }).click();
  await page.getByRole('option', { name: 'Historic' }).click();
  await form.locator('input[name="Name"]').click();
}

test.describe('A create form after a save', () => {
  // The text fields kept what the user typed, so nothing showed that the save
  // had worked and a second Submit created the same city again.
  test('is empty, and a second submit creates nothing', async ({ page }) => {
    await open(page, CREATE_URL);
    const form = contentForm(page);
    const name = form.locator('input[name="Name"]');
    const population = form.locator('input[name="Population"]');
    await name.fill('Moncton');
    await population.fill('79000');

    await save(page, form);
    await expect(name).toHaveValue('');
    await expect(population).toHaveValue('');
    expect(await createdName(page)).toBe('Moncton');

    await form.locator('button[type="submit"]').click();
    await page.waitForTimeout(500);
    expect(await createdName(page, FIRST_CREATED + 1)).toBeNull();

    // The fresh form creates the next city.
    await name.fill('Gander');
    await save(page, form);
    await expect(name).toHaveValue('');
    expect(await createdName(page, FIRST_CREATED + 1)).toBe('Gander');
  });

  for (const { title, url, openForm } of [
    { title: 'that reloads its page', url: '/test/city/create-another', openForm: undefined },
    { title: 'that stays in place', url: '/test/city/create-in-place', openForm: undefined },
    { title: 'in a modal that stays open', url: '/test/city/create-in-modal', openForm: 'Add cities' },
  ]) {
    test(`shows every field as first loaded: ${title}`, async ({ page }) => {
      let form = contentForm(page);
      if (openForm) {
        await page.goto(url);
        await page.getByRole('button', { name: openForm }).click();
        form = page.locator('#global-modal form');
        await expect(form).toBeVisible();
        await waitForCoordinator(page, '#global-modal form');
        await recordErrorNotifications(page);
      } else {
        await open(page, url);
      }
      // Flatpickr and Alpine write their own controls after the first paint.
      await page.waitForTimeout(300);
      const fresh = await shown(form);

      await fillEveryField(page, form, 'Moncton');
      const filled = await shown(form);
      const untouched = Object.keys(fresh).filter(field => JSON.stringify(fresh[field]) === JSON.stringify(filled[field]));
      expect(untouched).toEqual(['key-value rows']);

      await save(page, form);
      await expect.poll(() => shown(form)).toEqual(fresh);
      expect(await createdName(page)).toBe('Moncton');
      expect(await page.evaluate(() => (window as any).__iridiumErrors)).toEqual([]);

      // Nothing is unsaved on a fresh form.
      await page.waitForTimeout(300);
      await expect(form).toHaveAttribute('data-iridium-form-dirty', 'false');

      // It is a working form: the next save stores the next city.
      await form.locator('input[name="Name"]').fill('Gander');
      await save(page, form);
      await expect.poll(() => shown(form)).toEqual(fresh);
      expect(await createdName(page, FIRST_CREATED + 1)).toBe('Gander');
    });
  }

  test('drops the rows added to a key-value field', async ({ page }) => {
    await open(page, '/test/city/create-another');
    const form = contentForm(page);
    const rows = form.locator('[data-repeater-card]');
    const before = await rows.count();
    await form.locator('[data-key-value-add]').click();
    await expect(rows).toHaveCount(before + 1);
    await rows.last().locator('input[name$=".Key"]').fill('twinned with');
    await rows.last().locator('input[name$=".Value"]').fill('Lafayette');
    await form.locator('input[name="Name"]').fill('Moncton');

    await save(page, form);
    await expect(rows).toHaveCount(before);
    await expect(form.locator('input[name="Name"]')).toHaveValue('');
  });

  // The uploader kept listing the saved file. Sent again by the next city, it
  // was refused: it belongs to the first one.
  test('drops the uploaded file, and the next city saves without it', async ({ page }) => {
    await open(page, CREATE_URL);
    const form = contentForm(page);
    const uploader = form.locator('[x-data="global_file_upload"][data-name="DataFile"]');
    const csv = e2eTempPath('fresh-form.csv');
    fs.writeFileSync(csv, 'a,b\n1,2\n');
    await uploader.locator('.filepond--browser').setInputFiles(csv);
    await expect(uploader.locator('.filepond--item')).toHaveAttribute('data-filepond-item-state', 'processing-complete');
    await form.locator('input[name="Name"]').fill('Moncton');

    await save(page, form);
    await expect(uploader.locator('.filepond--item')).toHaveCount(0);
    expect(await createdName(page)).toBe('Moncton');

    await form.locator('input[name="Name"]').fill('Gander');
    await save(page, form);
    expect(await createdName(page, FIRST_CREATED + 1)).toBe('Gander');
    expect(await page.evaluate(() => (window as any).__iridiumErrors)).toEqual([]);
  });

  // The fields touched before the save are blank in the fresh form. A request
  // that still named them would have the server check them, and report the
  // required one.
  test('reports no errors when the next request edits no field', async ({ page }) => {
    await open(page, '/test/city/create-another');
    const form = contentForm(page);
    await form.locator('input[name="Name"]').fill('Moncton');
    await save(page, form);
    await page.waitForTimeout(300);

    const rows = form.locator('[data-repeater-card]');
    const before = await rows.count();
    const live = page.waitForResponse(r => r.url().includes('/form/live') && r.request().method() === 'POST');
    await form.locator('[data-key-value-add]').click();
    expect((await live).status()).toBe(200);
    await expect(rows).toHaveCount(before + 1);
    await expect(form.locator('input[name="Name"]')).toHaveValue('');
    await expect(form.locator('.ir-validation-message, [aria-invalid="true"]')).toHaveCount(0);
  });

  test('is left without an unsaved changes warning', async ({ page }) => {
    await open(page, CREATE_URL);
    const form = contentForm(page);
    await form.locator('input[name="Name"]').fill('Moncton');
    await expect(form).toHaveAttribute('data-iridium-form-dirty', 'true');
    await save(page, form);
    await page.waitForTimeout(300);

    await page.locator('[data-sidebar] a[href="/test/city"]').first().click();
    await expect(page).toHaveURL(/\/test\/city$/);
    await expect(page.locator('dialog[open]').filter({ hasText: 'unsaved changes' })).toHaveCount(0);
  });
});

/** The steps of a form's wizard, and its buttons. */
function wizardOf(form: Locator) {
  return {
    step: (index: number) => form.locator(`.ir-wizard-step-content[data-step-index="${index}"]`),
    marker: (index: number) => form.locator(`.ir-wizard-step-marker[data-step-index="${index}"]`),
    next: form.locator('.ir-wizard-btn-next'),
    submit: form.locator('.ir-wizard-btn-submit'),
  };
}

/** Walks the city's wizard to its last step, filling a field on each. */
async function fillEveryStep(form: Locator, name: string) {
  const wizard = wizardOf(form);
  await form.locator('input[name="Name"]').fill(name);
  await wizard.next.click();
  await form.locator('select[name="Region"]').selectOption('kamloops');
  await wizard.next.click();
  await form.locator('textarea[name="Description"]').fill('On the bend');
  await expect(wizard.step(2)).toBeVisible();
}

test.describe('A create form in a wizard, after a save', () => {
  // The wizard kept its step through the morph into the fresh form, so the
  // next city started on the last step, with its first steps behind it.
  for (const { title, url, openForm } of [
    { title: 'that reloads its page', url: '/test/city/create-steps', openForm: undefined },
    { title: 'that stays in place', url: '/test/city/create-steps-in-place', openForm: undefined },
    { title: 'in a modal that stays open', url: '/test/city/create-steps-in-modal', openForm: 'Add cities' },
  ]) {
    test(`starts on its first step: ${title}`, async ({ page }) => {
      let form = contentForm(page);
      if (openForm) {
        await page.goto(url);
        await page.getByRole('button', { name: openForm }).click();
        form = page.locator('#global-modal form');
        await expect(form).toBeVisible();
        await waitForCoordinator(page, '#global-modal form');
        await recordErrorNotifications(page);
      } else {
        await open(page, url);
      }
      const wizard = wizardOf(form);
      await expect(wizard.step(0)).toBeVisible();

      await fillEveryStep(form, 'Moncton');
      await save(page, form, wizard.submit);
      await expect(wizard.step(0)).toBeVisible();
      await expect(wizard.step(2)).toBeHidden();
      await expect(wizard.marker(0)).toHaveAttribute('data-state', 'current');
      // A guided wizard: the steps ahead are locked again until Next opens them.
      await expect(wizard.marker(2)).toHaveAttribute('aria-disabled', 'true');
      await expect(wizard.submit).toBeHidden();
      await expect(form.locator('input[name="Name"]')).toHaveValue('');
      await expect(form.locator('select[name="Region"]')).toHaveValue('calgary');
      expect(await createdName(page)).toBe('Moncton');
      expect(await page.evaluate(() => (window as any).__iridiumErrors)).toEqual([]);

      // The next city walks the wizard from its start.
      await fillEveryStep(form, 'Gander');
      await save(page, form, wizard.submit);
      await expect(wizard.step(0)).toBeVisible();
      expect(await createdName(page, FIRST_CREATED + 1)).toBe('Gander');
    });
  }

  // Someone typing as the fresh form arrives (here, while the page reloads)
  // isn't moved off the step they are typing on.
  test('stays on the step the user typed in while it was loading', async ({ page }) => {
    const url = '/test/city/create-steps';
    await open(page, url);
    const form = contentForm(page);
    const wizard = wizardOf(form);
    await fillEveryStep(form, 'Moncton');

    let release = () => {};
    const released = new Promise<void>(resolve => { release = resolve; });
    await page.route(`**${url}`, async route => {
      await released;
      await route.continue();
    });
    const draft = await form.getAttribute('data-iridium-state-draft');
    const reload = page.waitForRequest(r => new URL(r.url()).pathname === url);
    await wizard.submit.click();
    await reload;
    await form.locator('textarea[name="Description"]').fill('Next to the river');
    release();

    await waitForNewDraft(form, draft);
    await page.waitForTimeout(300);
    await expect(wizard.step(2)).toBeVisible();
    await expect(form.locator('textarea[name="Description"]')).toHaveValue('Next to the river');
    await expect(form.locator('input[name="Name"]')).toHaveValue('');
  });

  // An edit form shows the record it saved: the user stays where they were.
  test('of an edit form keeps its step', async ({ page }) => {
    await open(page, '/test/city/1/edit-steps');
    const form = contentForm(page);
    const wizard = wizardOf(form);
    await fillEveryStep(form, 'Moncton');

    await save(page, form, wizard.submit);
    await page.waitForTimeout(300);
    await expect(wizard.step(2)).toBeVisible();
    await expect(form.locator('textarea[name="Description"]')).toHaveValue('On the bend');
    expect(await createdName(page, 1)).toBe('Moncton');
  });
});

test.describe('What the user types is kept', () => {
  test('while the fresh form is still loading after a save', async ({ page }) => {
    await open(page, CREATE_URL);
    const form = contentForm(page);
    const name = form.locator('input[name="Name"]');
    const population = form.locator('input[name="Population"]');
    await name.fill('Moncton');
    await population.fill('79000');

    let release = () => {};
    const released = new Promise<void>(resolve => { release = resolve; });
    await page.route(`**${CREATE_URL}`, async route => {
      await released;
      await route.continue();
    });
    const draft = await form.getAttribute('data-iridium-state-draft');
    const reload = page.waitForRequest(r => new URL(r.url()).pathname === CREATE_URL);
    await form.locator('button[type="submit"]').click();
    await reload;
    // The next city, typed over the saved one before the page came back.
    await name.fill('Gander');
    release();

    await waitForNewDraft(form, draft);
    await expect(name).toHaveValue('Gander');
    await expect(population).toHaveValue('');
    await page.waitForTimeout(300);
    await expect(form).toHaveAttribute('data-iridium-form-dirty', 'true');
    await save(page, form);
    expect(await createdName(page, FIRST_CREATED + 1)).toBe('Gander');
    expect(await page.evaluate(() => (window as any).__iridiumErrors)).toEqual([]);
  });

  test('by a live refresh of the fresh form', async ({ page }) => {
    await open(page, CREATE_URL);
    const form = contentForm(page);
    const name = form.locator('input[name="Name"]');
    await name.fill('Moncton');
    await save(page, form);

    const live = page.waitForResponse(r => r.url().includes('/form/live') && r.request().method() === 'POST');
    await form.locator('input[name="Population"]').fill('9000');
    // Still typing when the live request is sent, and again when it ends.
    await name.fill('Gan');
    await live;
    await name.fill('Gander');
    await page.waitForTimeout(500);
    await expect(name).toHaveValue('Gander');
    await expect(form.locator('input[name="Population"]')).toHaveValue('9000');
  });

  test('by a page reload that no save of the form asked for', async ({ page }) => {
    // This form does not warn of unsaved changes: one that does asks first.
    const url = '/test/city/quiet';
    await open(page, url);
    const form = contentForm(page);
    const name = form.locator('input[name="Name"]');
    await name.fill('Moncton');
    const draft = await form.getAttribute('data-iridium-state-draft');

    // What ctx.Reload() in an action on the page has the browser do.
    await page.evaluate(path => (window as any).htmx.ajax('GET', path, {
      source: document.querySelector('#content h1'), target: '#content', swap: 'innerMorph',
    }), url);
    await waitForNewDraft(form, draft);
    await page.waitForTimeout(300);
    await expect(name).toHaveValue('Moncton');
  });
});

// The page reload that follows a save brings the fresh draft. A request made
// before it was in went out for the draft the save used up, and the server
// refused it: "This form can no longer be continued".
test.describe('A request made while the fresh form loads', () => {
  test('waits for it, and the next city saves', async ({ page }) => {
    const url = '/test/city/create-another';
    await open(page, url);
    const form = contentForm(page);
    const name = form.locator('input[name="Name"]');
    const population = form.locator('input[name="Population"]');
    await name.fill('Moncton');

    const live: number[] = [];
    page.on('response', response => {
      if (response.url().includes('/form/live')) live.push(response.status());
    });
    let release = () => {};
    const released = new Promise<void>(resolve => { release = resolve; });
    await page.route(`**${url}`, async route => {
      await released;
      await route.continue();
    });
    const draft = await form.getAttribute('data-iridium-state-draft');
    const reload = page.waitForRequest(request => new URL(request.url()).pathname === url);
    await form.locator('button[type="submit"]').click();
    await reload;
    // A live field, typed in before the fresh form is in. Its request is
    // made once the field's delay has passed.
    await page.evaluate(() => {
      document.body.addEventListener('htmx:config:request', (event: any) => {
        if (event.detail?.ctx?.sourceElement?.name === 'Population') (window as any).__populationRequested = true;
      });
    });
    await population.fill('9000');
    await page.waitForFunction(() => (window as any).__populationRequested);
    release();

    await waitForNewDraft(form, draft);
    // Sent once the fresh form is in, for its draft.
    await expect.poll(() => live).toEqual([200]);
    await expect(population).toHaveValue('9000');
    await expect(name).toHaveValue('');
    expect(await createdName(page)).toBe('Moncton');

    await name.fill('Gander');
    await save(page, form);
    expect(await createdName(page, FIRST_CREATED + 1)).toBe('Gander');
    expect(await page.evaluate(() => (window as any).__iridiumErrors)).toEqual([]);
  });
});
