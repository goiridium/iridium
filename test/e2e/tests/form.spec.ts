import { test, expect, Page } from '@playwright/test';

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

// ── Form rendering ────────────────────────────────────────────────────────────

test.describe('Form - rendering', () => {
  test('CSP history cache restores Alpine state with the current nonce', async ({ page }) => {
    await gotoCreate(page);

    await page.evaluate(async () => {
      const probe = document.createElement('div');
      probe.id = 'history-alpine-probe';
      probe.setAttribute('x-data', 'global_tab_container');
      probe.dataset.defaultTab = JSON.stringify('initial');
      document.querySelector('#content')?.appendChild(probe);
      (window as any).Alpine.initTree(probe);
      (probe as any)._x_dataStack[0].currentTab = 'preserved';

      const source = document.createElement('button');
      source.id = 'history-navigation-source';
      document.body.appendChild(source);
      await (window as any).htmx.ajax('GET', '/test/city', {
        source,
        target: '#content',
        swap: 'innerHTML',
        push: 'true',
      });
    });
    await expect(page).toHaveURL(/\/test\/city$/);

    await page.reload();
    await page.evaluate(() => {
      (window as any).__historyCacheHit = false;
      document.addEventListener('htmx:history:cache:hit', () => {
        (window as any).__historyCacheHit = true;
      }, { once: true });
    });

    await page.goBack();
    await expect(page).toHaveURL(new RegExp(`${CREATE_URL}$`));
    await page.waitForFunction(() => (window as any).__historyCacheHit === true);
    await page.waitForSelector('#history-alpine-probe');

    const restored = await page.evaluate(() => {
      const probe = document.querySelector('#history-alpine-probe') as any;
      const currentNonce = (document.querySelector('script[nonce]') as HTMLScriptElement | null)?.nonce ?? '';
      const htmxElements = Array.from(document.querySelectorAll(
        '[hx-action],[hx-get],[hx-post],[hx-put],[hx-patch],[hx-delete],[hx-query],[hx-swap-oob]',
      ));
      return {
        alpineState: probe?._x_dataStack?.[0]?.currentTab,
        currentNonce,
        allHTMXNoncesCurrent: htmxElements.length > 0
          && htmxElements.every(element => element.getAttribute('hx-nonce') === currentNonce),
      };
    });
    expect(restored.alpineState).toBe('preserved');
    expect(restored.currentNonce).not.toBe('');
    expect(restored.allHTMXNoncesCurrent).toBe(true);

    const liveResponse = page.waitForResponse(response => response.url().includes(LIVE_ROUTE_SUFFIX));
    await page.locator('input[name="Population"]').fill('12000');
    expect((await liveResponse).ok()).toBe(true);
  });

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
    // Iridium i18n: "Minimum length is %d characters" or "Too short"
    expect(errText.toLowerCase()).toMatch(/minimum|length|short/);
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
    }, { timeout: 3_000 }).catch(() => {});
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
