import { test, expect, type Page } from '../fixtures';

// Follows a link the way a boosted sidebar one works: an innerHTML swap of
// #content. The E2E server runs in CSP mode, so the link borrows the page's
// hx-nonce; without it htmx ignores the link and the browser does a full page
// load.
async function followPanelLink(page: Page, url: string) {
  await page.evaluate((href) => {
    (window as any).__e2eSameDocument = true;
    document.getElementById('e2e-nav')?.remove();
    const link = document.createElement('a');
    link.id = 'e2e-nav';
    link.href = href;
    link.textContent = 'Navigate';
    link.setAttribute('hx-get', href);
    link.setAttribute('hx-target', '#content');
    link.setAttribute('hx-swap', 'innerHTML');
    link.setAttribute('hx-push-url', 'true');
    link.setAttribute('hx-nonce', document.querySelector('[data-sidebar] [hx-nonce]')!.getAttribute('hx-nonce')!);
    link.style.cssText = 'position:fixed;right:8px;bottom:8px;z-index:2147483647;';
    document.body.append(link);
    (window as any).htmx.process(link);
  }, url);
  await page.locator('#e2e-nav').click();
}

async function navigateInPanel(page: Page, url: string) {
  await followPanelLink(page, url);
  await expect(page).toHaveURL(new RegExp(`${url}$`));
  // A full page load would reset window state and skip the swap under test.
  expect(await page.evaluate(() => (window as any).__e2eSameDocument === true)).toBe(true);
}

async function beforeUnloadPrompted(page: Page) {
  let prompted = false;
  page.on('dialog', (dialog) => {
    if (dialog.type() === 'beforeunload') prompted = true;
    void dialog.dismiss();
  });
  await page.close({ runBeforeUnload: true });
  // The beforeunload dialog is raised asynchronously after close is requested.
  await new Promise((resolve) => setTimeout(resolve, 500));
  return prompted;
}

const unsavedDialog = (page: Page) => page.locator('dialog[open]').filter({ hasText: 'unsaved changes' });

// Back from an edited record, then Cancel: the record and its edit stay on
// screen, so the address must stay on it too. Back still asks after that.
async function cancelledBackKeepsTheAddress(page: Page) {
  await page.goto('/test/city/1/edit');
  await navigateInPanel(page, '/test/city/2/edit');
  const form = page.locator('#content form');
  const name = form.locator('input[name="Name"]');
  await expect(name).toHaveValue('Berlin');
  await name.fill('Berlin edited');
  await expect(form).toHaveAttribute('data-iridium-form-dirty', 'true');

  await page.evaluate(() => history.back());
  await unsavedDialog(page).getByRole('button', { name: 'Cancel', exact: true }).click();
  await expect(page).toHaveURL(/\/test\/city\/2\/edit$/);
  await expect(name).toHaveValue('Berlin edited');
  // Returning to the record's entry neither loads it again nor asks again.
  await page.waitForTimeout(500);
  await expect(unsavedDialog(page)).toHaveCount(0);
  await expect(name).toHaveValue('Berlin edited');

  await page.evaluate(() => history.back());
  await unsavedDialog(page).getByRole('button', { name: 'Continue', exact: true }).click();
  await expect(page).toHaveURL(/\/test\/city\/1\/edit$/);
  await expect(name).toHaveValue('Auckland');
}

test.describe('unsaved changes', () => {
  test('navigating between records of the same form does not report unsaved changes', async ({ page }) => {
    await page.goto('/test/city/1/edit');
    const form = page.locator('#content form');
    await expect(form.locator('input[name="Name"]')).toHaveValue('Auckland');
    await expect(form).toHaveAttribute('data-iridium-unsaved-changes', 'true');
    const formId = await form.getAttribute('id');

    // Alpine initialises swapped content at htmx:before:settle and the form
    // takes its clean baseline from what it sees then. Record that state so the
    // check does not depend on how quickly htmx settles on this page.
    await page.evaluate(() => {
      (window as any).__atSettle = [];
      document.body.addEventListener('htmx:before:settle', () => {
        const settling = document.querySelector('#content form');
        if (!settling) return;
        (window as any).__atSettle.push({
          name: (settling.querySelector('input[name="Name"]') as HTMLInputElement | null)?.value,
          xData: settling.getAttribute('x-data'),
        });
      }, true);
    });

    for (const [id, name] of [['2', 'Berlin'], ['3', 'Calgary'], ['1', 'Auckland']]) {
      await page.evaluate(() => { (window as any).__atSettle.length = 0; });
      await navigateInPanel(page, `/test/city/${id}/edit`);
      await expect(page).toHaveURL(new RegExp(`/test/city/${id}/edit$`));
      await expect(form.locator('input[name="Name"]')).toHaveValue(name);
      const atSettle = await page.evaluate(() => (window as any).__atSettle[0]);
      expect(atSettle?.name).toBe(name);
      expect(atSettle?.xData).toBe(await form.getAttribute('x-data'));
      // Every record renders the same form id, which is what let the previous
      // record's attributes carry over during the swap.
      await expect(form).toHaveAttribute('id', formId!);
      await expect(unsavedDialog(page)).toHaveCount(0);
      await expect(form).toHaveAttribute('data-iridium-form-dirty', 'false');
    }

    await page.locator('[data-sidebar] a[href="/test/city"]').first().click();
    await expect(page).toHaveURL(/\/test\/city$/);
    await expect(unsavedDialog(page)).toHaveCount(0);
  });

  test('an unedited record still warns once it is edited', async ({ page }) => {
    await page.goto('/test/city/1/edit');
    await navigateInPanel(page, '/test/city/2/edit');
    const form = page.locator('#content form');
    await expect(form.locator('input[name="Name"]')).toHaveValue('Berlin');

    await form.locator('input[name="Name"]').fill('Berlin edited');
    await expect(form).toHaveAttribute('data-iridium-form-dirty', 'true');
    await page.locator('[data-sidebar] a[href="/test/city"]').first().click();
    const dialog = page.locator('dialog[open]');
    await expect(dialog).toContainText('unsaved changes');
    await dialog.getByRole('button', { name: 'Cancel', exact: true }).click();
    await expect(page).toHaveURL(/\/test\/city\/2\/edit$/);
    await expect(form.locator('input[name="Name"]')).toHaveValue('Berlin edited');
  });

  // Another panel's page loads in full, and the browser asks about that too.
  test('leaving for another panel asks about unsaved changes once', async ({ page }) => {
    await page.goto('/test/city/1/edit');
    const form = page.locator('#content form');
    await form.locator('input[name="Name"]').click();
    await page.keyboard.type(' edited');
    await expect(form).toHaveAttribute('data-iridium-form-dirty', 'true');

    const askedByTheBrowser: string[] = [];
    page.on('dialog', (dialog) => {
      askedByTheBrowser.push(dialog.type());
      void dialog.accept();
    });
    await followPanelLink(page, '/modern/city');
    await unsavedDialog(page).getByRole('button', { name: 'Continue', exact: true }).click();
    await expect(page).toHaveURL(/\/modern\/city$/);
    expect(askedByTheBrowser).toEqual([]);
  });

  test('a saved record can be left without an unsaved changes warning', async ({ page }) => {
    await page.goto('/test/city/1/edit');
    const form = page.locator('#content form');
    await form.locator('input[name="Name"]').fill('Auckland saved');
    await expect(form).toHaveAttribute('data-iridium-form-dirty', 'true');

    await form.evaluate((element: HTMLFormElement) => element.requestSubmit());
    await expect(form).not.toHaveAttribute('data-iridium-state-submitting', 'true');
    await page.waitForTimeout(800);
    await expect(form).toHaveAttribute('data-iridium-form-dirty', 'false');
    await expect(unsavedDialog(page)).toHaveCount(0);
    await page.locator('[data-sidebar] a[href="/test/city"]').first().click();
    await expect(page).toHaveURL(/\/test\/city$/);
    await expect(unsavedDialog(page)).toHaveCount(0);
  });

  test('a dirty opted-in form prompts before unload', async ({ page }) => {
    await page.goto('/test/city/create');
    await page.locator('#content form input[name="Name"]').fill('Unsaved city');
    expect(await beforeUnloadPrompted(page)).toBe(true);
  });

  // Leave, then Stay at "Leave site?": the page carries on as it was. Its live
  // stream had been closed as the browser asked, and nothing opened it again,
  // so the page heard of no more changes.
  test('staying at "Leave site?" keeps the live stream open', async ({ page }) => {
    await page.goto('/test/city/1/edit');
    const streamOpen = () => page.evaluate(() => {
      const root = document.querySelector('[x-data="global_sse"]');
      return (window as any).Alpine?.$data?.(root)?.source?.readyState === 1;
    });
    await expect.poll(streamOpen).toBe(true);
    const name = page.locator('#content form input[name="Name"]');
    await name.click();
    await page.keyboard.type(' edited');
    await expect(page.locator('#content form')).toHaveAttribute('data-iridium-form-dirty', 'true');

    let asked = false;
    page.once('dialog', (dialog) => {
      asked = dialog.type() === 'beforeunload';
      void dialog.dismiss();
    });
    await page.evaluate(() => {
      const link = Object.assign(document.createElement('a'), { id: 'e2e-away', href: 'https://example.invalid/', textContent: 'Away' });
      link.style.cssText = 'position:fixed;right:8px;bottom:8px;z-index:2147483647;';
      document.body.append(link);
    });
    await page.locator('#e2e-away').click();
    await expect.poll(() => asked).toBe(true);
    await expect(page).toHaveURL(/\/test\/city\/1\/edit$/);
    expect(await streamOpen()).toBe(true);
  });

  test('an opted-out form never warns on navigation', async ({ page }) => {
    await page.goto('/test/city/quiet');
    const form = page.locator('#content form');
    await expect(form).toBeVisible();
    await expect(form).not.toHaveAttribute('data-iridium-unsaved-changes', /.*/);

    await form.locator('input[name="Name"]').fill('Edited but opted out');
    await expect(form).not.toHaveAttribute('data-iridium-form-dirty', /.*/);
    await page.locator('[data-sidebar] a[href="/test/city"]').first().click();
    await expect(page).toHaveURL(/\/test\/city$/);
    await expect(unsavedDialog(page)).toHaveCount(0);
  });

  test('an opted-out form reached from an opted-in form does not inherit its protection', async ({ page }) => {
    await page.goto('/test/city/create');
    await navigateInPanel(page, '/test/city/quiet');
    await expect(page).toHaveURL(/\/test\/city\/quiet$/);
    const form = page.locator('#content form');
    await expect(form).not.toHaveAttribute('data-iridium-unsaved-changes', /.*/);

    await form.locator('input[name="Name"]').fill('Edited but opted out');
    await page.locator('[data-sidebar] a[href="/test/city"]').first().click();
    await expect(page).toHaveURL(/\/test\/city$/);
    await expect(unsavedDialog(page)).toHaveCount(0);
  });

  test('an edited opted-out form does not prompt before unload', async ({ page }) => {
    await page.goto('/test/city/quiet');
    await page.locator('#content form input[name="Name"]').fill('Edited but opted out');
    expect(await beforeUnloadPrompted(page)).toBe(false);
  });

  test('cancelling Back keeps the address of the record left on screen', async ({ page }) => {
    await cancelledBackKeepsTheAddress(page);
  });

  test('cancelling Forward keeps the address of the record left on screen', async ({ page }) => {
    await page.goto('/test/city/1/edit');
    await navigateInPanel(page, '/test/city/2/edit');
    await page.evaluate(() => history.back());
    await expect(page).toHaveURL(/\/test\/city\/1\/edit$/);
    const name = page.locator('#content form input[name="Name"]');
    await expect(name).toHaveValue('Auckland');
    await name.fill('Auckland edited');

    await page.evaluate(() => history.forward());
    await unsavedDialog(page).getByRole('button', { name: 'Cancel', exact: true }).click();
    await expect(page).toHaveURL(/\/test\/city\/1\/edit$/);
    await page.waitForTimeout(500);
    await expect(unsavedDialog(page)).toHaveCount(0);
    await expect(name).toHaveValue('Auckland edited');
  });
});

// htmx restores pages on popstate instead of through the Navigation API when
// the browser says it is Firefox.
test.describe('unsaved changes, with pages restored on popstate', () => {
  test.use({ userAgent: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:147.0) Gecko/20100101 Firefox/147.0' });

  test('cancelling Back keeps the address of the record left on screen', async ({ page }) => {
    await cancelledBackKeepsTheAddress(page);
  });
});
