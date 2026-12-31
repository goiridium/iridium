import { test, expect, cutOffByLoad, Page, Request } from '../fixtures';

/**
 * Form E2E tests - validates form rendering, server-side validation errors,
 * live callback / reactivity, successful submission, and edit-page behaviour.
 *
 * Key design decisions:
 *  - `page.evaluate(() => form.noValidate = true)` disables browser-native
 *    constraint checking so we can exercise the *server-side* validation path.
 *  - All network waits use `waitForResponse` keyed on the form route rather
 *    than `waitForLoadState('networkidle')`, which never fires because
 *    Iridium keeps a persistent SSE connection open.
 *  - The City form has:
 *      Name       - required, minLength 2, maxLength 100
 *      Population - numeric, live (debounce 300 ms, hx-post → /form/live)
 */

const CREATE_URL = '/test/city/create';
const EDIT_URL   = '/test/city/1/edit';

// The action / live routes used by the city create form.
const ACTION_ROUTE_SUFFIX = '/form/action';
const LIVE_ROUTE_SUFFIX   = '/form/live';

// ── helpers ──────────────────────────────────────────────────────────────────

/** Navigate to the create form and wait until the <form> is visible. */
async function gotoCreate(page: Page) {
  await page.goto(CREATE_URL);
  await page.waitForSelector('form', { state: 'visible' });
}

/**
 * Navigate to the edit form for record 1 and wait until the form is visible
 * with the Name input pre-filled.  The server renders the full page including
 * the form in a single response, so waiting for the input to be non-empty is
 * sufficient.
 */
async function gotoEdit(page: Page) {
  await page.goto(EDIT_URL);
  await page.waitForSelector('input[name="Name"]', { state: 'visible', timeout: 10_000 });
  // Give Alpine a moment to hydrate field values
  await page.waitForFunction(
    () => {
      const el = document.querySelector('input[name="Name"]') as HTMLInputElement | null;
      return el !== null && el.value !== '';
    },
    { timeout: 5_000 },
  ).catch(() => {});
}

/**
 * Disable the browser's built-in constraint validation on the page's <form>
 * so that server-side validation is exercised instead of native HTML5.
 */
async function disableBrowserValidation(page: Page) {
  await page.evaluate(() => {
    const form = document.querySelector('form') as HTMLFormElement | null;
    if (form) form.noValidate = true;
  });
}

/** Read ordinary form fields from either urlencoded or multipart requests. */
function requestFormBody(request: Request) {
  const raw = request.postData() || '';
  const contentType = request.headers()['content-type'] || '';
  if (!contentType.toLowerCase().startsWith('multipart/form-data')) {
    return new URLSearchParams(raw);
  }

  const boundaryMatch = contentType.match(/boundary=(?:"([^"]+)"|([^;]+))/i);
  const boundary = boundaryMatch?.[1] || boundaryMatch?.[2];
  if (!boundary) throw new Error(`multipart request has no boundary: ${contentType}`);

  const values = new Map<string, string[]>();
  for (const part of raw.split(`--${boundary}`)) {
    const separator = part.indexOf('\r\n\r\n');
    if (separator < 0) continue;
    const header = part.slice(0, separator);
    const name = header.match(/(?:^|\r\n)Content-Disposition:[^\r\n]*\bname="([^"]+)"/i)?.[1];
    if (!name) continue;
    let value = part.slice(separator + 4);
    if (value.endsWith('\r\n')) value = value.slice(0, -2);
    values.set(name, [...(values.get(name) || []), value]);
  }

  return {
    get(name: string) { return values.get(name)?.[0] ?? null; },
    has(name: string) { return values.has(name); },
  };
}

/**
 * Click the submit button and wait for the form's action-route POST to
 * complete, then give Alpine / HTMX a short moment to morph the DOM.
 */
async function submitAndWait(page: Page, urlMatch: string | RegExp) {
  const [response] = await Promise.all([
    page.waitForResponse(
      r => (typeof urlMatch === 'string'
              ? r.url().includes(urlMatch)
              : urlMatch.test(r.url())),
    ),
    page.locator('button[type="submit"]').first().click(),
  ]);
  // Let Alpine morph settle
  await page.waitForTimeout(150);
  return response;
}

// Has the page reload itself. Playwright's reload() presses the Reload button of
// Firefox instead, and in its Firefox 148 Back then loads the same page again.
async function reloadItself(page: Page) {
  const reloaded = page.waitForEvent('framenavigated', frame => frame === page.mainFrame());
  await page.evaluate(() => { setTimeout(() => location.reload()); });
  await reloaded;
}

test.describe('Back after a reload', () => {
  test.use({ allowedPageProblems: [cutOffByLoad] });

  // Back changed the address, and left the reloaded page on screen under it.
  test('before the page has its scripts, shows the page gone back to', async ({ page }) => {
    await page.goto('/test/city');
    await page.locator('[data-sidebar] a[href="/test/city/create"]').first().click();
    await expect(page.getByRole('heading', { name: 'Create City', exact: true })).toBeVisible();

    let send = () => {};
    const held = new Promise<void>(resolve => { send = resolve; });
    await page.route(/\.js(\?|$)/, async route => {
      await held;
      await route.continue();
    });
    await reloadItself(page);
    await page.locator('#content h1', { hasText: 'Create City' }).waitFor({ state: 'attached' });
    await page.evaluate(() => history.back());
    await expect(page).toHaveURL(/\/test\/city$/);
    send();
    await expect(page.getByRole('heading', { name: 'Cities', exact: true })).toBeVisible();
    await expect(page).toHaveURL(/\/test\/city$/);
  });

  test('CSP form remains interactive after reload and back navigation', async ({ page }) => {
    const errors: string[] = [];
    const note = (error: string) => { if (!cutOffByLoad.test(error)) errors.push(error); };
    page.on('pageerror', error => note(error.message));
    page.on('console', message => { if (message.type() === 'error') note(message.text()); });
    await page.goto('/test/city');
    await page.locator('[data-sidebar] a[href="/test/city/create"]').first().click();
    await expect(page).toHaveURL(/\/test\/city\/create$/);
    await reloadItself(page);
    await page.waitForLoadState();
    await page.goBack();
    await expect(page.getByRole('heading', { name: 'Cities', exact: true })).toBeVisible();
    await page.locator('[data-sidebar] a[href="/test/city/create"]').first().click();
    await expect(page.locator('#content form')).toBeVisible();
    const liveResponse = page.waitForResponse(response => response.url().includes(LIVE_ROUTE_SUFFIX));
    await page.locator('input[name="Population"]').fill('12000');
    expect((await liveResponse).ok()).toBe(true);
    await expect(page.locator('#content form')).toHaveAttribute('data-iridium-form-dirty', 'true');
    expect(errors).toEqual([]);
  });
});

// ── Form rendering ────────────────────────────────────────────────────────────

test.describe('Form - rendering', () => {
  test('create form renders a <form> element', async ({ page }) => {
    await gotoCreate(page);
    await expect(page.locator('form')).toBeVisible();
  });

  test('form hx-post targets the action route', async ({ page }) => {
    await gotoCreate(page);
    const hxPost = await page.locator('form').getAttribute('hx-post');
    expect(hxPost).toMatch(ACTION_ROUTE_SUFFIX);
  });

  test('form uses htmx outerMorph swap strategy', async ({ page }) => {
    await gotoCreate(page);
    const form = page.locator('form');
    await expect(form).toHaveAttribute('hx-swap:inherited', 'outerMorph');
    await expect(form).toHaveAttribute('hx-target:inherited', 'this');
    await expect(form).not.toHaveAttribute('hx-ext');
  });

  test('Name input is visible', async ({ page }) => {
    await gotoCreate(page);
    await expect(page.locator('input[name="Name"]')).toBeVisible();
  });

  test('Name input carries the required attribute', async ({ page }) => {
    await gotoCreate(page);
    const req = await page.locator('input[name="Name"]').getAttribute('required');
    expect(req).not.toBeNull();
  });

  test('Name label is rendered', async ({ page }) => {
    await gotoCreate(page);
    await expect(page.locator('body')).toContainText('Name');
  });

  test('Population input is visible', async ({ page }) => {
    await gotoCreate(page);
    await expect(page.locator('input[name="Population"]')).toBeVisible();
  });

  test('page title contains "Create City"', async ({ page }) => {
    await gotoCreate(page);
    await expect(page.locator('body')).toContainText('Create City');
  });

  test('submit button is present', async ({ page }) => {
    await gotoCreate(page);
    await expect(page.locator('button[type="submit"]').first()).toBeVisible();
  });
});

// ── Live callback / reactivity ────────────────────────────────────────────────

// Each browser drops what a number box can't hold from pasted text: "(5)" and
// a dash before the 5 both left 5, and Chromium dropped the minus sign too.
test('a number pasted with a minus that is no hyphen stays negative', async ({ page }) => {
  await page.goto('/test/city/values');
  await page.waitForFunction(() => (window as any).Alpine !== undefined);
  const text = page.locator('input[name="Name"]');
  const balance = page.locator('input[name="Balance"]');
  const paste = async (copied: string) => {
    await text.fill(copied);
    await text.selectText();
    await page.keyboard.press('ControlOrMeta+C');
    await balance.selectText();
    await page.keyboard.press('ControlOrMeta+V');
  };
  for (const [copied, pasted] of [
    ['\u22125', '-5'],
    ['\u20132.5', '-2.5'],
    ['(12)', '-12'],
    ['-7', '-7'],
    ['8', '8'],
  ]) {
    await paste(copied);
    await expect(balance, copied).toHaveValue(pasted);
  }

  // One undo takes the pasted number back, as it does any other.
  await paste('(5)');
  await expect(balance).toHaveValue('-5');
  await page.keyboard.press('ControlOrMeta+Z');
  await expect(balance).not.toHaveValue('-5');
});

test.describe('Form - live callback / reactivity', () => {
  test('Population input has hx-post pointing to the live route', async ({ page }) => {
    await gotoCreate(page);
    const hxPost = await page.locator('input[name="Population"]').getAttribute('hx-post');
    expect(hxPost).not.toBeNull();
    expect(hxPost).toMatch(LIVE_ROUTE_SUFFIX);
  });

  test('Population live trigger contains debounce delay', async ({ page }) => {
    await gotoCreate(page);
    const trigger = await page.locator('input[name="Population"]').getAttribute('hx-trigger');
    expect(trigger).not.toBeNull();
    // e.g. "input changed delay:300ms"
    expect(trigger).toMatch(/delay:\d+ms/);
  });

  test('Population live field targets the form for outerMorph', async ({ page }) => {
    await gotoCreate(page);
    const field = page.locator('input[name="Population"]');
    await expect(field).toHaveAttribute('hx-target', 'closest form');
    await expect(field).toHaveAttribute('hx-swap', 'outerMorph');
  });

  test('typing in Population fires a POST to the live route', async ({ page }) => {
    await gotoCreate(page);

    const [liveResponse] = await Promise.all([
      page.waitForResponse(r => r.url().includes(LIVE_ROUTE_SUFFIX) && r.request().method() === 'POST'),
      // Type a value; HTMX debounce fires after the "changed" event
      page.locator('input[name="Population"]').fill('500000'),
    ]);

    expect(liveResponse.status()).toBe(200);
  });

  test('live request carries complete controls and the new state metadata envelope', async ({ page }) => {
    await gotoCreate(page);

    const [liveRequest] = await Promise.all([
      page.waitForRequest(r => r.url().includes(LIVE_ROUTE_SUFFIX) && r.method() === 'POST'),
      page.waitForResponse(r => r.url().includes(LIVE_ROUTE_SUFFIX) && r.request().method() === 'POST'),
      page.locator('input[name="Population"]').fill('500001'),
    ]);

    const body = requestFormBody(liveRequest);
    expect(body.get('Name')).toBe('');
    expect(body.get('Population')).toBe('500001');
    expect(body.get('_iridium_state')).toBeTruthy();
    expect(body.has('_iridium_delta')).toBe(false);
    const meta = JSON.parse(body.get('_iridium_meta') || '');
    expect(meta.version).toBe(1);
    expect(meta.touched).toContain('Population');
    expect(meta.commands).toEqual([]);
  });

  test('live response returns form HTML (morph target)', async ({ page }) => {
    await gotoCreate(page);

    const [liveResponse] = await Promise.all([
      page.waitForResponse(r => r.url().includes(LIVE_ROUTE_SUFFIX)),
      page.locator('input[name="Population"]').fill('99999'),
    ]);

    const body = await liveResponse.text();
    // The response should be the re-rendered form element
    expect(body).toContain('<form');
  });

  test('form is still present after live request (no full navigation)', async ({ page }) => {
    await gotoCreate(page);

    await Promise.all([
      page.waitForResponse(r => r.url().includes(LIVE_ROUTE_SUFFIX)),
      page.locator('input[name="Population"]').fill('42'),
    ]);

    // Page must not have navigated - create form should still be visible
    await expect(page.locator('form')).toBeVisible();
    expect(page.url()).toContain('/create');
  });

  test('typing non-numeric value triggers live validation error', async ({ page }) => {
    await gotoCreate(page);

    await Promise.all([
      page.waitForResponse(r => r.url().includes(LIVE_ROUTE_SUFFIX)),
      page.locator('input[name="Population"]').fill('not-a-number'),
    ]);

    // After morph the Population field's wrapper should show a validation message
    await page.waitForSelector('.ir-validation-message-primary', { state: 'visible', timeout: 3_000 });
    const errText = await page.locator('.ir-validation-message-primary').first().textContent();
    expect(errText?.length).toBeGreaterThan(0);
  });
});

// ── Server-side validation errors ─────────────────────────────────────────────

test.describe('Form - server-side validation', () => {
  test('submitting empty form returns validation error for Name', async ({ page }) => {
    await gotoCreate(page);
    await disableBrowserValidation(page);

    const response = await submitAndWait(page, ACTION_ROUTE_SUFFIX);
    expect(response.status()).toBe(422);

    // Server morphs the form back with error messages
    await page.waitForSelector('.ir-validation-message-primary', { state: 'visible', timeout: 3_000 });
    const errText = await page.locator('.ir-validation-message-primary').first().textContent();
    expect(errText).toContain('required');
  });

  test('validation error keeps the form visible (no redirect)', async ({ page }) => {
    await gotoCreate(page);
    await disableBrowserValidation(page);

    await submitAndWait(page, ACTION_ROUTE_SUFFIX);

    await expect(page.locator('form')).toBeVisible();
    expect(page.url()).toContain('/create');
  });

  test('submitting Name shorter than min-length shows validation message', async ({ page }) => {
    await gotoCreate(page);
    // Disable all browser-side length constraints as well
    await page.evaluate(() => {
      const input = document.querySelector('input[name="Name"]') as HTMLInputElement | null;
      if (input) { input.removeAttribute('minlength'); input.removeAttribute('required'); }
      const form = document.querySelector('form') as HTMLFormElement | null;
      if (form) form.noValidate = true;
    });

    await page.locator('input[name="Name"]').fill('A'); // 1 char < minLength(2)

    const response = await submitAndWait(page, ACTION_ROUTE_SUFFIX);
    expect(response.status()).toBe(422);

    await page.waitForSelector('.ir-validation-message-primary', { state: 'visible', timeout: 3_000 });
    const errText = await page.locator('.ir-validation-message-primary').first().textContent() ?? '';
    // The field has a maximum too, and one message for both.
    expect(errText).toContain('Length must be between 2 and 100 characters');
  });

  test('a refused save moves focus to the first invalid field', async ({ page }) => {
    await gotoCreate(page);
    await page.evaluate(() => {
      const input = document.querySelector('input[name="Name"]') as HTMLInputElement | null;
      if (input) { input.removeAttribute('minlength'); input.removeAttribute('required'); }
      const form = document.querySelector('form') as HTMLFormElement | null;
      if (form) form.noValidate = true;
    });
    await page.locator('input[name="Name"]').fill('A');

    const response = await submitAndWait(page, ACTION_ROUTE_SUFFIX);
    expect(response.status()).toBe(422);

    const name = page.locator('input[name="Name"]');
    await expect(name).toBeFocused();
    await expect(name).toHaveAttribute('aria-invalid', 'true');
    const describedBy = await name.getAttribute('aria-describedby');
    await expect(page.locator(`[id="${describedBy}"]`)).toContainText(/length/i);
  });

  // Live responses report errors with the same 422 while the user types in
  // another field; they must not pull focus back to the invalid one.
  test('a live response leaves focus where the user is typing', async ({ page }) => {
    await gotoCreate(page);
    await page.evaluate(() => {
      const input = document.querySelector('input[name="Name"]') as HTMLInputElement | null;
      if (input) { input.removeAttribute('minlength'); input.removeAttribute('required'); }
    });
    await page.locator('input[name="Name"]').fill('A');
    const population = page.locator('input[name="Population"]');
    await population.click();
    const live = page.waitForResponse(r => r.url().includes(LIVE_ROUTE_SUFFIX));
    await population.pressSequentially('12');
    expect((await live).status()).toBe(422);
    await page.waitForTimeout(200);
    await page.keyboard.type('34');

    await expect(population).toBeFocused();
    await expect(population).toHaveValue('1234');
    await expect(page.locator('input[name="Name"]')).toHaveValue('A');
  });

  test('only a refused save shakes the submit button', async ({ page }) => {
    await gotoCreate(page);
    await page.evaluate(() => {
      const input = document.querySelector('input[name="Name"]') as HTMLInputElement | null;
      if (input) { input.removeAttribute('minlength'); input.removeAttribute('required'); }
      const form = document.querySelector('form') as HTMLFormElement | null;
      if (form) form.noValidate = true;
      (window as any).__shakes = 0;
      new MutationObserver(records => {
        for (const record of records) {
          if ((record.target as HTMLElement).classList.contains('ir-shake')) (window as any).__shakes++;
        }
      }).observe(document.body, { subtree: true, attributes: true, attributeFilter: ['class'] });
    });
    await page.locator('input[name="Name"]').fill('A');
    const live = page.waitForResponse(r => r.url().includes(LIVE_ROUTE_SUFFIX));
    await page.locator('input[name="Population"]').fill('12');
    expect((await live).status()).toBe(422);
    await page.waitForTimeout(300);
    expect(await page.evaluate(() => (window as any).__shakes)).toBe(0);

    const response = await submitAndWait(page, ACTION_ROUTE_SUFFIX);
    expect(response.status()).toBe(422);
    await expect.poll(() => page.evaluate(() => (window as any).__shakes)).toBeGreaterThan(0);
  });

  test('validation error message is non-empty', async ({ page }) => {
    await gotoCreate(page);
    await disableBrowserValidation(page);

    await submitAndWait(page, ACTION_ROUTE_SUFFIX);

    const msg = await page.locator('.ir-validation-message-primary').first().textContent();
    expect((msg ?? '').trim().length).toBeGreaterThan(0);
  });

  test('submitting non-numeric Population shows numeric validation error', async ({ page }) => {
    await gotoCreate(page);
    await disableBrowserValidation(page);

    await page.locator('input[name="Name"]').fill('ValidCity');
    await page.locator('input[name="Population"]').fill('not-a-number');
    // Suppress the live response to ensure we hit the action path instead
    const response = await submitAndWait(page, ACTION_ROUTE_SUFFIX);
    expect(response.status()).toBe(422);

    await page.waitForSelector('.ir-validation-message-primary', { state: 'visible', timeout: 3_000 });
    const errText = await page.locator('.ir-validation-message-primary').first().textContent() ?? '';
    expect(errText.length).toBeGreaterThan(0);
  });
});

// ── Successful form submission ────────────────────────────────────────────────

test.describe('Form - successful submission', () => {
  test('submitting a valid create form returns HTTP 200', async ({ page }) => {
    await gotoCreate(page);

    await page.locator('input[name="Name"]').fill('TestCity_' + Date.now());
    await page.locator('input[name="Population"]').fill('100000');

    const response = await submitAndWait(page, ACTION_ROUTE_SUFFIX);
    expect(response.status()).toBe(200);
  });

  test('submit carries edited complete controls and the encrypted checkpoint', async ({ page }) => {
    await gotoCreate(page);

    const name = 'PayloadCity_' + Date.now();
    await page.locator('input[name="Name"]').fill(name);
    const [request] = await Promise.all([
      page.waitForRequest(r => r.url().includes(ACTION_ROUTE_SUFFIX) && r.method() === 'POST'),
      page.waitForResponse(r => r.url().includes(ACTION_ROUTE_SUFFIX) && r.request().method() === 'POST'),
      page.locator('button[type="submit"]').first().click(),
    ]);

    const body = requestFormBody(request);
    expect(body.get('Name')).toBe(name);
    expect(body.get('Population')).toBe('');
    expect(body.get('_iridium_state')).toBeTruthy();
    expect(body.has('_iridium_delta')).toBe(false);
    const meta = JSON.parse(body.get('_iridium_meta') || '');
    expect(meta.version).toBe(1);
    expect(meta.touched).toContain('Name');
    expect(meta.commands).toEqual([]);
  });

  test('successful submission produces no validation errors in the response', async ({ page }) => {
    await gotoCreate(page);

    await page.locator('input[name="Name"]').fill('GoodCity_' + Date.now());
    await page.locator('input[name="Population"]').fill('250000');

    const response = await submitAndWait(page, ACTION_ROUTE_SUFFIX);
    const body = await response.text();
    expect(body).not.toContain('ir-validation-message-primary');
  });

  test('successful submission triggers htmx reload (HX-Location header set)', async ({ page }) => {
    await gotoCreate(page);

    await page.locator('input[name="Name"]').fill('HXCity_' + Date.now());
    await page.locator('input[name="Population"]').fill('300000');

    const response = await submitAndWait(page, ACTION_ROUTE_SUFFIX);
    // Iridium sets HX-Location on success to reload the page
    const hxLocation = response.headers()['hx-location'];
    expect(hxLocation).toBeTruthy();
  });

  test('no uncaught JS errors after successful submission', async ({ page }) => {
    const errors: string[] = [];
    page.on('console', msg => {
      if (msg.type() === 'error') errors.push(msg.text());
    });

    await gotoCreate(page);
    await page.locator('input[name="Name"]').fill('JSCity_' + Date.now());
    await page.locator('input[name="Population"]').fill('400000');
    await submitAndWait(page, ACTION_ROUTE_SUFFIX);
    await page.waitForTimeout(300);

    const uncaught = errors.filter(e => e.toLowerCase().includes('uncaught'));
    expect(uncaught).toHaveLength(0);
  });
});

// ── Edit form ─────────────────────────────────────────────────────────────────

test.describe('Form - edit page', () => {
  test('edit form renders a <form> element', async ({ page }) => {
    await gotoEdit(page);
    await expect(page.locator('form')).toBeVisible();
  });

  test('edit form pre-fills Name for city 1', async ({ page }) => {
    await gotoEdit(page);
    const value = await page.locator('input[name="Name"]').inputValue();
    expect(value.length).toBeGreaterThan(0);
  });

  test('edit form pre-fills Population for city 1', async ({ page }) => {
    await gotoEdit(page);
    // Population may be bound via Alpine :value; wait briefly for hydration
    await page.waitForFunction(() => {
      const el = document.querySelector('input[name="Population"]') as HTMLInputElement | null;
      return el !== null && el.value !== '';
    }, undefined, { timeout: 3_000 }).catch(() => {});
    const value = await page.locator('input[name="Population"]').inputValue();
    expect(value.length).toBeGreaterThan(0);
  });

  test('edit page title contains "Editing"', async ({ page }) => {
    await gotoEdit(page);
    await expect(page.locator('body')).toContainText('Editing');
  });

  test('edit form hx-post targets the edit action route', async ({ page }) => {
    await gotoEdit(page);
    const hxPost = await page.locator('form').getAttribute('hx-post');
    expect(hxPost).toMatch(ACTION_ROUTE_SUFFIX);
    // Should include the record ID in the path
    expect(hxPost).toMatch(/\/1\//);
  });

  test('submitting valid edit form returns HTTP 200', async ({ page }) => {
    await gotoEdit(page);

    // Change the name to something unique
    await page.locator('input[name="Name"]').fill('Toronto_Updated_' + Date.now());

    const response = await submitAndWait(page, ACTION_ROUTE_SUFFIX);
    expect(response.status()).toBe(200);
  });

  test('successful edit triggers htmx reload', async ({ page }) => {
    await gotoEdit(page);

    await page.locator('input[name="Name"]').fill('EditedCity_' + Date.now());
    const response = await submitAndWait(page, ACTION_ROUTE_SUFFIX);

    const hxLocation = response.headers()['hx-location'];
    expect(hxLocation).toBeTruthy();
  });

  test('submitting empty Name on edit shows validation error', async ({ page }) => {
    await gotoEdit(page);
    await disableBrowserValidation(page);

    await page.locator('input[name="Name"]').fill('');

    const response = await submitAndWait(page, ACTION_ROUTE_SUFFIX);
    expect(response.status()).toBe(422);

    await page.waitForSelector('.ir-validation-message-primary', { state: 'visible', timeout: 3_000 });
    const msg = await page.locator('.ir-validation-message-primary').first().textContent() ?? '';
    expect(msg.trim().length).toBeGreaterThan(0);
  });

  test('edit form Population live field has hx-post', async ({ page }) => {
    await gotoEdit(page);
    const hxPost = await page.locator('input[name="Population"]').getAttribute('hx-post');
    expect(hxPost).not.toBeNull();
    expect(hxPost).toMatch(LIVE_ROUTE_SUFFIX);
  });
});

// ── A page that is out of date ────────────────────────────────────────────────

// A page that outlived a sign-in, a sign-out or its session holds a token the
// server no longer takes. Its save was refused with "Invalid CSRF token",
// which tells the user nothing they can act on.
test.describe('Form - a page that is out of date', () => {
  test('a save the token check refuses says to reload the page', async ({ page }) => {
    await gotoEdit(page);
    await page.evaluate(() => { (window as any).Alpine.store('security').csrf = 'out-of-date'; });

    const refused = page.waitForResponse(r => r.url().includes(ACTION_ROUTE_SUFFIX) && r.request().method() === 'POST');
    await page.locator('button[type="submit"]').first().click();
    expect((await refused).status()).toBe(403);

    await expect(page.locator('.ir-toast-item').filter({ hasText: /reload/i })).toHaveCount(1);
    await expect(page.locator('.ir-toast-item')).not.toContainText('CSRF');
  });

  // A form's controls are disabled while it saves, and a disabled control
  // loses focus: after a save the server refused, focus was left on the page's
  // body, and a keyboard user started again from the top of the page.
  test('a refused save leaves focus in the field the user saved from', async ({ page }) => {
    await gotoEdit(page);
    await page.evaluate(() => { (window as any).Alpine.store('security').csrf = 'out-of-date'; });

    const name = page.locator('input[name="Name"]');
    const refused = page.waitForResponse(r => r.url().includes(ACTION_ROUTE_SUFFIX) && r.request().method() === 'POST');
    await name.press('Enter');
    expect((await refused).status()).toBe(403);

    await expect(name).toBeEnabled();
    await expect(name).toBeFocused();
  });
});
