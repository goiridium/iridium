import { test, expect, Page } from '../fixtures';
import {
  DELAY_MS,
  delayFormRoutes,
  failOnErrorNotifications,
  formRequests,
  gotoForm,
  holdFormRoutes,
  multipartValue,
  waitForIdle,
} from '../support/live_form';

/**
 * Live form requests under latency on text, switch, and select fields, plus
 * submit, validation, failure, repeater, and CSRF interactions.
 */

const LIVE_URL = '/test/city/live';

async function gotoLive(page: Page, delay = DELAY_MS) {
  await delayFormRoutes(page, delay);
  await gotoForm(page, LIVE_URL);
}

failOnErrorNotifications();

test('edit made during a locked live switch request survives and the form stays usable', async ({ page }) => {
  await gotoLive(page);
  const requests = formRequests(page);

  await page.locator('input[name="Featured"][role="switch"]').click();
  await page.waitForTimeout(100);
  await page.locator('input[name="Name"]').fill('Typed during flight');
  await waitForIdle(page);

  // A plain field needs no live request of its own. The edit must survive the
  // morph.
  expect(requests.filter(request => request.url.includes('/form/live'))).toHaveLength(1);
  await expect(page.locator('input[name="Name"]')).toHaveValue('Typed during flight');

  // The form is still usable, and the submit carries the edit.
  await page.locator('button[type="submit"]').click();
  await waitForIdle(page);
  const action = requests.find(request => request.url.includes('/form/action'));
  expect(action).toBeTruthy();
  expect(multipartValue(action!.body, 'Name')).toEqual(['Typed during flight']);
});

test('typing into another field while a live text request is in flight keeps the typed value', async ({ page }) => {
  await gotoLive(page);
  const requests = formRequests(page);

  await page.locator('input[name="Population"]').fill('42');
  await page.waitForRequest(request => request.url().includes('/form/live'));
  await page.locator('input[name="Name"]').fill('Kept');
  await page.locator('input[name="Population"]').focus();
  await waitForIdle(page);

  await expect(page.locator('input[name="Name"]')).toHaveValue('Kept');
  await expect(page.locator('input[name="Description"]')).toHaveValue('population set');
  expect(requests.filter(request => request.url.includes('/form/live'))).toHaveLength(1);
});

test('changing a server-updated field during flight keeps the user edit', async ({ page }) => {
  await gotoLive(page);

  await page.locator('input[name="Population"]').fill('7');
  await page.waitForRequest(request => request.url().includes('/form/live'));
  await page.locator('input[name="Description"]').fill('mine');
  await waitForIdle(page);

  await expect(page.locator('input[name="Description"]')).toHaveValue('mine');
});

test('select changed during another live request keeps its selection', async ({ page }) => {
  await gotoLive(page);
  const requests = formRequests(page);

  await page.locator('input[name="Population"]').fill('9');
  await page.waitForRequest(request => request.url().includes('/form/live'));

  const select = page.locator('[x-data="global_select"]').filter({ has: page.locator('input[name="Region"]') });
  await select.locator('[x-ref="trigger"]').click();
  await page.getByRole('option', { name: 'Kamloops' }).click();
  await waitForIdle(page);

  await expect(page.locator('input[name="Region"]')).toHaveValue('Kamloops');
  await expect(select.locator('[x-ref="trigger"]')).toContainText('Kamloops');
  const last = requests.filter(request => request.url.includes('/form/live')).at(-1)!;
  expect(multipartValue(last.body, 'Region')).toEqual(['Kamloops']);
});

test('a plain select changed during a live request keeps its selection', async ({ page }) => {
  await gotoLive(page);
  const requests = formRequests(page);

  await page.locator('input[name="Population"]').fill('9');
  await page.waitForRequest(request => request.url().includes('/form/live'));

  // Morph reconciliation must not reset a component the user changed while
  // the request was in flight; its Alpine state is the only copy of the edit.
  const select = page.locator('[x-data="global_select"]').filter({ has: page.locator('input[name="Logo"]') });
  await select.locator('[x-ref="trigger"]').click();
  await page.getByRole('option', { name: 'Square' }).click();
  await waitForIdle(page);

  await expect(page.locator('input[name="Logo"]')).toHaveValue('square');
  await expect(select.locator('[x-ref="trigger"]')).toContainText('Square');
  expect(requests.filter(request => request.url.includes('/form/live'))).toHaveLength(1);

  await page.locator('button[type="submit"]').click();
  await waitForIdle(page);
  const action = requests.find(request => request.url.includes('/form/action'));
  expect(multipartValue(action!.body, 'Logo')).toEqual(['square']);
});

test('submit clicked during a live request is queued and sends the latest values', async ({ page }) => {
  await gotoLive(page);
  const requests = formRequests(page);

  await page.locator('input[name="Population"]').fill('11');
  await page.waitForRequest(request => request.url().includes('/form/live'));
  await page.locator('input[name="Name"]').fill('Submitted');
  await page.locator('button[type="submit"]').click();
  await waitForIdle(page);

  const action = requests.find(request => request.url.includes('/form/action'));
  expect(action).toBeTruthy();
  expect(multipartValue(action!.body, 'Name')).toEqual(['Submitted']);
  expect(multipartValue(action!.body, 'Population')).toEqual(['11']);
});

test('hidden field value is kept by the server and restored when shown again', async ({ page }) => {
  await gotoLive(page);

  const toggle = page.locator('input[name="Featured"][role="switch"]');
  await toggle.click();
  await waitForIdle(page);
  await expect(page.locator('input[name="Notes"]')).toBeVisible();
  await page.locator('input[name="Notes"]').fill('secret note');

  await toggle.click();
  await waitForIdle(page);
  await expect(page.locator('input[name="Notes"]')).toHaveCount(0);
  expect(await page.content()).not.toContain('secret note');

  await toggle.click();
  await waitForIdle(page);
  await expect(page.locator('input[name="Notes"]')).toHaveValue('secret note');
});

test('rapid typing in a live input converges on the final value', async ({ page }) => {
  await gotoLive(page, 300);
  const requests = formRequests(page);

  const population = page.locator('input[name="Population"]');
  await population.click();
  for (const key of '12345') {
    await population.press(key);
    await page.waitForTimeout(200);
  }
  await waitForIdle(page);

  await expect(population).toHaveValue('12345');
  const last = requests.filter(request => request.url.includes('/form/live')).at(-1)!;
  expect(multipartValue(last.body, 'Population')).toEqual(['12345']);
});

// The server keeps a text input's value without the spaces around it, and its
// answer to "Ada " took the space from the box.
test('a space typed after a word is still there for the next word', async ({ page }) => {
  await delayFormRoutes(page);
  await gotoForm(page, '/test/city/colour');
  const requests = formRequests(page);
  const name = page.locator('input[name="Name"]');

  await name.pressSequentially('Ada ');
  await waitForIdle(page);
  expect(requests.length).toBeGreaterThan(0);
  await name.pressSequentially('Lovelace');
  await waitForIdle(page);

  await expect(name).toHaveValue('Ada Lovelace');
});

test('a live field changed and changed back does not disturb the form', async ({ page }) => {
  await gotoLive(page, 0);
  const requests = formRequests(page);

  await page.locator('input[name="Name"]').fill('Typed before');
  const population = page.locator('input[name="Population"]');
  await population.press('End');
  await population.press('4');
  await population.press('Backspace');
  await waitForIdle(page);

  // The request brings the name and a population that holds its old value.
  const live = requests.filter(request => request.url.includes('/form/live'));
  expect(live).toHaveLength(1);
  expect(multipartValue(live[0].body, 'Name')).toEqual(['Typed before']);
  await expect(page.locator('.ir-toast-message')).toHaveCount(0);
  await expect(page.locator('input[name="Name"]')).toHaveValue('Typed before');
});

// The answer makes the fields read-only or disabled while they hold an edit it
// doesn't know. The edit was put back and sent, and the server refused it as a
// change to a locked field, with every request after that.
for (const state of ['readonly', 'disabled']) {
  test(`an edit made while a request makes its field ${state} is dropped`, async ({ page }) => {
    await gotoForm(page, '/test/city/locking');
    // The answer waits for the edits. Behind a fixed delay it could come
    // first on a busy machine, and the locked select closed its list before
    // the test could pick from it.
    const release = await holdFormRoutes(page);
    const choose = (name: string, value: string) => page.locator(`label:has(input[name="${name}"][value="${value}"])`).click();
    const name = page.locator('input[name="Name"]');
    const featured = page.locator('input[name="Featured"][role="switch"]');
    const round = page.locator('input[name="Description"][value="round"]');
    const size = page.locator('.ir-field-wrapper:has([name="Notes"]) .ir-select-trigger');

    const locking = page.waitForRequest(request => request.url().includes('/form/live'));
    await choose('Region', state);
    await locking;
    await name.fill('Typed meanwhile');
    await featured.click();
    await choose('Description', 'square');
    await size.click();
    await page.getByRole('option', { name: 'Large' }).click();
    // Every edit shows before the answer goes through.
    await expect(name).toHaveValue('Typed meanwhile');
    await expect(featured).not.toBeChecked();
    await expect(round).not.toBeChecked();
    await expect(size).toHaveText('Large');
    release();
    await waitForIdle(page);

    const expectRendered = async () => {
      await expect(name).toHaveValue('Harbour');
      await expect(featured).toBeChecked();
      await expect(round).toBeChecked();
      await expect(size).toHaveText('Small');
    };
    await expectRendered();

    await choose('Region', 'open');
    await waitForIdle(page);
    await expectRendered();
    await expect(name).toBeEditable();
  });
}

// The answer locks the select while its list is open. The list closes, but
// stays on screen while it fades out, and a click on an option in that time
// must not choose it.
for (const [state, configKey] of [['readonly', 'readOnly'], ['disabled', 'disabled']]) {
  test(`an option clicked as a request makes its select ${state} is not chosen`, async ({ page }) => {
    await gotoForm(page, '/test/city/locking');
    let release!: () => void;
    const held = new Promise<void>(resolve => { release = resolve; });
    await page.route('**/form/live**', async route => {
      await held;
      await route.continue();
    });
    const size = page.locator('.ir-field-wrapper:has([name="Notes"]) .ir-select-trigger');

    await page.locator(`label:has(input[name="Region"][value="${state}"])`).click();
    await size.click();
    await expect(page.getByRole('option', { name: 'Large' })).toBeVisible();

    // Once the answer that locks the select has settled, click Large while
    // the list is still on screen.
    await page.evaluate(configKey => {
      const onSettle = () => {
        const select = document.querySelector('[x-data="global_select"]:has(input[name="Notes"])');
        if (!JSON.parse(select?.getAttribute('data-select-config') || '{}')[configKey]) return;
        document.removeEventListener('htmx:after:settle', onSettle, true);
        setTimeout(() => {
          const large = Array.from(document.querySelectorAll<HTMLElement>('[role="option"]'))
            .find(option => option.textContent?.trim() === 'Large' && option.getClientRects().length > 0);
          large?.click();
          (window as any).__clickedLarge = Boolean(large);
        }, 0);
      };
      document.addEventListener('htmx:after:settle', onSettle, true);
    }, configKey);
    release();
    await page.waitForFunction(() => (window as any).__clickedLarge !== undefined);
    expect(await page.evaluate(() => (window as any).__clickedLarge)).toBe(true);
    await waitForIdle(page);

    await expect(size).toHaveText('Small');
    await expect(page.locator('input[name="Notes"]')).toHaveValue('small');
  });
}

test('two live fields changed back to back both reach the server', async ({ page }) => {
  await gotoLive(page);
  const requests = formRequests(page);

  const toggled = page.waitForRequest(request => request.url().includes('/form/live'));
  await page.locator('input[name="Featured"][role="switch"]').click();
  await toggled;
  const select = page.locator('[x-data="global_select"]').filter({ has: page.locator('input[name="Region"]') });
  await select.locator('[x-ref="trigger"]').click();
  await page.getByRole('option', { name: 'Red Deer' }).click();
  await waitForIdle(page);

  const live = requests.filter(request => request.url.includes('/form/live'));
  expect(live).toHaveLength(2);
  expect(multipartValue(live[1].body, 'Region')).toEqual(['Red Deer']);
  await expect(page.locator('input[name="Featured"][role="switch"]')).toBeChecked();
  await expect(page.locator('input[name="Notes"]')).toBeVisible();
  await expect(select.locator('[x-ref="trigger"]')).toContainText('Red Deer');
});

test('a failed live request leaves the form usable', async ({ page }) => {
  test.info().annotations.push({ type: 'expects-error' });
  let failNext = true;
  await page.route('**/form/live**', async route => {
    await new Promise(resolve => setTimeout(resolve, DELAY_MS));
    if (failNext) {
      failNext = false;
      await route.fulfill({ status: 500, body: 'boom' });
      return;
    }
    await route.continue();
  });
  await gotoForm(page, LIVE_URL);
  const requests = formRequests(page);

  await page.locator('input[name="Population"]').fill('5');
  await page.waitForRequest(request => request.url().includes('/form/live'));
  await page.locator('input[name="Name"]').fill('After failure');
  await waitForIdle(page);
  await expect(page.locator('input[name="Name"]')).toHaveValue('After failure');
  await expect(page.locator('input[name="Population"]')).toHaveValue('5');

  // The failed request did not advance the checkpoint, so the next live
  // request continues from the previous token and succeeds.
  await page.locator('input[name="Population"]').fill('6');
  await waitForIdle(page);
  await expect(page.locator('input[name="Description"]')).toHaveValue('population set');

  await page.locator('button[type="submit"]').click();
  await waitForIdle(page);
  const action = requests.find(request => request.url.includes('/form/action'));
  expect(multipartValue(action!.body, 'Name')).toEqual(['After failure']);
  expect(multipartValue(action!.body, 'Population')).toEqual(['6']);
});

test('a validation failure queued behind a live request keeps later edits', async ({ page }) => {
  await delayFormRoutes(page);
  await gotoForm(page, '/test/city/create');
  const requests = formRequests(page);
  // Exercise the server's 422 path. The morph drops a novalidate set by
  // script, so re-apply it (in capture, before the coordinator dispatches).
  await page.evaluate(() => {
    const disable = () => { (document.querySelector('form') as HTMLFormElement).noValidate = true; };
    disable();
    document.addEventListener('htmx:after:swap', disable, true);
  });

  const live = page.waitForRequest(request => request.url().includes('/form/live'));
  await page.locator('input[name="Population"]').fill('12');
  await live;
  const submitted = page.waitForRequest(request => request.url().includes('/form/action'));
  await page.locator('button[type="submit"]').click();
  await submitted;
  await waitForIdle(page);

  // Name is required, so the server answers 422 and renders the error.
  await expect(page.locator('form')).toContainText(/required/i);
  await expect(page.locator('input[name="Population"]')).toHaveValue('12');

  await page.locator('input[name="Name"]').fill('Valid name');
  await page.locator('button[type="submit"]').click();
  await waitForIdle(page);
  const actions = requests.filter(request => request.url.includes('/form/action'));
  expect(actions).toHaveLength(2);
  expect(multipartValue(actions[1].body, 'Name')).toEqual(['Valid name']);
});

test('repeater commands issued during a request are all applied', async ({ page }) => {
  await delayFormRoutes(page);
  await gotoForm(page, '/test/city/repeater');
  const items = page.locator('[data-field-repeater][data-repeater-name="Items"]');
  await expect(items.locator('[data-repeater-card]')).toHaveCount(3);
  await waitForIdle(page);

  const add = items.getByRole('button', { name: 'Add item', exact: true });
  const added = page.waitForRequest(request => request.url().includes('/form/live'));
  await add.click();
  await added;
  await items.locator('[data-repeater-card]').first().locator('[data-repeater-remove]').click();
  await waitForIdle(page);

  await expect(items.locator('[data-repeater-card]')).toHaveCount(3);
  const ids = await items.locator('[data-repeater-card]').evaluateAll(cards =>
    cards.map(card => card.getAttribute('data-repeater-item-id')));
  expect(ids).not.toContain('item-a');
  expect(ids.slice(0, 2)).toEqual(['item-b', 'item-c']);
  await expect(page.getByText(/can no longer be continued/i)).toHaveCount(0);
});

// Concurrent requests finish out of order, and a request can be aborted after
// its headers arrived. Either way the cookie can move on while the page still
// holds the token from another response. The token must survive that.
test('a POST whose response the page never reads does not break the form', async ({ page }) => {
  await gotoLive(page);
  const responses: number[] = [];
  page.on('response', response => {
    if (response.url().includes('/form/live')) responses.push(response.status());
  });

  const other = await page.evaluate(async () => {
    const response = await fetch('/test/city/table/bulk-actions/verify-selected', {
      method: 'POST',
      headers: { 'HX-Request': 'true', 'X-CSRF-Token': (window as any).Alpine.store('security').csrf },
    });
    return response.status;
  });
  expect(other).not.toBe(403);

  await page.locator('input[name="Population"]').fill('3');
  await waitForIdle(page);
  expect(responses).toEqual([200]);
  await expect(page.locator('input[name="Description"]')).toHaveValue('population set');
});
