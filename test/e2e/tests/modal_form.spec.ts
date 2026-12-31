import { test, expect, Locator, Page } from '../fixtures';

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

  // Safari on an iPhone fills the space behind its toolbar with a flat strip
  // while something fixed covers the bottom of the screen, and keeps the strip
  // until that has left the layout. The modal's overlay stayed in it, empty.
  test('a closed modal leaves nothing over the page', async ({ page }) => {
    await gotoModalTable(page);
    const overlay = page.locator('#global-modal');
    await expect(overlay).toBeHidden();

    await page.locator('table tbody tr').first().click();
    await expect(overlay).toBeVisible();
    await overlay.locator('.ir-modal-close-btn').click();
    await expect(overlay).toBeHidden();
  });

  // The overlay goes once its parts have faded out, which a modal opened in
  // the meantime calls off.
  test('a modal opened while the last one fades out stays open', async ({ page }) => {
    await gotoModalTable(page);
    const overlay = page.locator('#global-modal');
    const name = overlay.locator('input[name="Name"]');
    await page.locator('table tbody tr').first().click();
    await expect(name).toBeFocused();

    for (const wait of [0, 40, 120, 160]) {
      await page.evaluate(async delay => {
        document.querySelector<HTMLElement>('#global-modal .ir-modal-close-btn')!.click();
        await new Promise(resolve => setTimeout(resolve, delay));
        document.querySelector<HTMLElement>('table tbody tr')!.click();
      }, wait);
      await expect(name, `opened again after ${wait} ms`).toBeFocused();
      await page.waitForTimeout(400);
      await expect(name, `still open, ${wait} ms`).toBeVisible();
      await expect(overlay.locator('.ir-modal-backdrop'), `backdrop, ${wait} ms`).toHaveCSS('opacity', '1');
    }
  });

  // htmx sends the events that come with an answer from the form that asked,
  // or from the document once that form has gone. The sidebar and the bell
  // listened on the body, so they missed those of a save answered after its
  // modal was closed.
  test('a save answered after its modal closed still refreshes the sidebar and the bell', async ({ page }) => {
    await gotoModalTable(page);
    await page.locator('table tbody tr').first().click();
    const modal = page.locator('#global-modal');
    await expect(modal.locator('input[name="Name"]')).toBeFocused();

    let answer = () => {};
    const modalClosed = new Promise<void>(resolve => { answer = resolve; });
    await page.route('**/form/action**', async route => {
      const response = await route.fetch();
      await modalClosed;
      await route.fulfill({
        response,
        headers: { ...response.headers(), 'hx-trigger': 'iridium-nav-refresh, persisted-notifications-changed' },
      });
    });
    const asks = (path: string) => page.waitForRequest(request => new URL(request.url()).pathname.endsWith(path));
    await Promise.all([asks('/form/action'), modal.locator('button[type="submit"]').click()]);
    await modal.locator('.ir-modal-close-btn').click();
    await expect(modal.locator('form')).toHaveCount(0);

    const refreshes = Promise.all([asks('/ir/nav'), asks('/ir/notifications/count')]);
    answer();
    await refreshes;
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

  // Back closes the modal and shows the previous page; Escape closes only the
  // modal. A confirmation used to stay open over the page Back reached.
  test.describe('leaving a page with a modal open', () => {
    const previous = '/test/city';
    const shortcuts = '/test/city/shortcuts';
    const note = (page: Page) => page.locator('#global-modal input[name="Notes"]');
    const modals = [
      { kind: "a header action's modal", button: (page: Page) => page.getByRole('button', { name: 'Add note' }), dialog: note },
      { kind: "a row action's modal", button: (page: Page) => page.locator('tbody tr').first().getByRole('button', { name: 'Note', exact: true }), dialog: note },
      { kind: 'a confirmation', button: (page: Page) => page.getByRole('button', { name: 'Clear notes' }), dialog: (page: Page) => page.getByRole('dialog').getByText('Clear every note?') },
    ];
    // Back fetches a page a link was followed from, and loads one a page load
    // left.
    const arrivals = [
      { by: 'a link', go: (page: Page) => page.locator(`[data-sidebar] a[href="${shortcuts}"]`).first().click() },
      { by: 'a page load', go: (page: Page) => page.goto(shortcuts) },
    ];

    async function expectPageAlone(page: Page, path: string, heading: string) {
      await expect(page).toHaveURL(new RegExp(`${path}$`));
      await expect(page.getByRole('heading', { name: heading, exact: true })).toBeVisible();
      await expect(page.locator('tbody tr').first()).toBeVisible();
      await expect(page.locator('dialog[open]')).toHaveCount(0);
      await expect(page.locator('#global-modal')).not.toHaveClass(/pointer-events-auto/);
      await expect(page.locator('.ir-modal-backdrop')).toBeHidden();
      // It scrolls, and takes a click and the focus.
      const scrolled = () => page.evaluate(() => document.scrollingElement!.scrollTop + document.querySelector('main')!.scrollTop);
      const before = await scrolled();
      await page.getByRole('heading', { name: heading, exact: true }).hover();
      await page.mouse.wheel(0, 100);
      await expect.poll(scrolled).toBeGreaterThan(before);
      const search = page.getByRole('textbox', { name: 'Search' });
      await search.click();
      await expect(search).toBeFocused();
    }

    test.use({
      viewport: { width: 1280, height: 420 },
      // WebKit reports the live stream that a page load cuts off.
      allowedPageProblems: [/\/ir\/sse due to access control checks/],
    });

    for (const { kind, button, dialog } of modals) {
      for (const { by, go } of arrivals) {
        test(`Back over ${kind}, on a page reached by ${by}`, async ({ page }) => {
          await page.goto(previous);
          await go(page);
          await expect(page).toHaveURL(new RegExp(`${shortcuts}$`));
          await button(page).click();
          await expect(dialog(page)).toBeVisible();

          await page.goBack({ waitUntil: 'commit' });
          await expectPageAlone(page, previous, 'Cities');
          await page.goForward({ waitUntil: 'commit' });
          await expectPageAlone(page, shortcuts, 'Keyboard shortcuts');
          await expect(note(page)).toHaveCount(0);
          await button(page).click();
          await expect(dialog(page)).toBeVisible();
        });
      }

      test(`Escape over ${kind} stays on the page`, async ({ page }) => {
        await page.goto(shortcuts);
        await button(page).click();
        await expect(dialog(page)).toBeVisible();
        await page.keyboard.press('Escape');
        await expectPageAlone(page, shortcuts, 'Keyboard shortcuts');
      });
    }
  });

  // The modal closed with what was open in it, or asked whether to discard
  // what was typed.
  test.describe('Escape with something open in a modal', () => {
    const cities = async (page: Page) => {
      await page.goto('/test/city/create-in-modal');
      await page.getByRole('button', { name: 'Add cities' }).click();
    };
    const describeCity = async (page: Page) => {
      await page.goto('/test/city/modal-tooltip');
      await page.locator('table tbody tr').first().click();
    };
    const kinds = [
      {
        name: 'a select',
        form: cities,
        open: (dialog: Locator) => dialog.getByRole('combobox', { name: 'Tags' }).press('Enter'),
        popup: (page: Page) => page.getByRole('option', { name: 'Coastal' }),
        control: (dialog: Locator) => dialog.getByRole('combobox', { name: 'Tags' }),
      },
      {
        name: 'a date picker',
        form: cities,
        open: (dialog: Locator) => dialog.locator('input[data-name="Founded"]').click(),
        popup: (page: Page) => page.locator('.flatpickr-calendar.open'),
        control: (dialog: Locator) => dialog.locator('input[data-name="Founded"]'),
      },
      {
        name: 'a tooltip',
        form: describeCity,
        open: (dialog: Locator) => dialog.locator('[data-tooltip-info]').hover(),
        popup: (page: Page) => page.locator('.ir-tooltip:visible'),
        control: (dialog: Locator) => dialog.locator('input[name="Name"]'),
      },
      {
        name: "a field's errors",
        form: describeCity,
        open: async (dialog: Locator) => {
          await dialog.locator('input[name="Notes"]').fill('ab1');
          await dialog.locator('button[type="submit"]').click();
          await expect(dialog.locator('input[name="Notes"]')).toBeFocused();
          await dialog.locator('.ir-validation-badge').focus();
        },
        popup: (page: Page) => page.locator('.ir-validation-popover'),
        control: (dialog: Locator) => dialog.locator('.ir-validation-badge'),
      },
    ];
    for (const { name, form, open, popup, control } of kinds) {
      test(`closes ${name} first, then the modal`, async ({ page }) => {
        await form(page);
        const dialog = page.locator('.ir-modal-dialog');
        await expect(dialog.locator('input[name="Name"]')).toBeFocused();
        await open(dialog);
        await expect(popup(page)).toBeVisible();

        await page.keyboard.press('Escape');
        await expect(popup(page)).toBeHidden();
        await expect(page.locator('#global-modal')).toHaveClass(/pointer-events-auto/);
        await expect(control(dialog)).toBeFocused();

        await page.keyboard.press('Escape');
        await expect(dialog).toBeHidden();
      });
    }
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
