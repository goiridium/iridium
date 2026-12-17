import { test, expect, Page } from '../fixtures';

/**
 * Content-Security-Policy E2E tests. The e2e server runs in CSPMode with
 * SecurityHeadersMiddleware.
 */

async function recordViolations(page: Page) {
  await page.addInitScript(() => {
    (window as any).__violations = [];
    document.addEventListener('securitypolicyviolation', event => {
      (window as any).__violations.push(`${event.violatedDirective} ${event.blockedURI}`);
    });
  });
}

const violations = (page: Page) => page.evaluate(() => (window as any).__violations as string[]);

test.describe('CSP - scripts in swapped HTML', () => {
  // The blocked script is the point of this test.
  test.use({ allowedPageProblems: [/^CSP violation: script-src\S* http:\/\/127\.0\.0\.2/] });

  // With 'strict-dynamic', htmx (a trusted script) re-creating a <script> from
  // a response made that script trusted, whatever its origin.
  test('a script from another site in a swapped fragment is not loaded', async ({ page }) => {
    await recordViolations(page);
    // Chromium reports a script the policy blocks as a request that fails
    // with "csp"; one the policy allowed fails to connect instead (nothing
    // listens on 127.0.0.2:18799).
    const offSite: string[] = [];
    page.on('requestfailed', request => {
      if (request.url().includes('127.0.0.2')) offSite.push(request.failure()?.errorText ?? '');
    });
    await page.goto('/test/city');
    await page.waitForFunction(() => (window as any).htmx !== undefined);

    await page.evaluate(() => (window as any).htmx.ajax('GET', '/e2e/script-fragment', { target: '#content', swap: 'innerHTML' }));
    await expect(page.locator('#script-fragment')).toBeVisible();
    await expect.poll(() => offSite.length).toBeGreaterThan(0);

    expect(offSite).toEqual(['csp']);
    expect((await violations(page)).some(entry => entry.includes('script-src') && entry.includes('127.0.0.2'))).toBe(true);
  });
});

test.describe('CSP - charts', () => {
  // ApexCharts injected a stylesheet that needed the page's nonce. Chart.js
  // draws on a canvas: a chart must draw under the policy with nothing
  // refused.
  test('a chart draws under the policy', async ({ page }) => {
    await recordViolations(page);
    await page.goto('/test/city/chart');
    const canvas = page.locator('[x-data="iridium_chart"] canvas').first();
    await expect(canvas).toBeVisible();
    await expect.poll(() => canvas.evaluate(el => el.width * el.height)).toBeGreaterThan(0);
    expect(await violations(page)).toEqual([]);
  });
});

test.describe('CSP - markup injected into a page', () => {
  // Alpine reports each expression it refuses.
  test.use({ allowedPageProblems: [/prohibited in CSPMode/] });

  // Puts markup inside #content in the page's HTML, as an app that renders
  // unescaped user input would. The nonce is the one the server gave the page.
  async function openWith(page: Page, markup: string | ((nonce: string) => string)) {
    let nonce = '';
    await page.route('**/test/city', async route => {
      const response = await route.fetch();
      const body = await response.text();
      nonce = response.headers()['content-security-policy'].match(/'nonce-([^']+)'/)![1];
      const injected = typeof markup === 'string' ? markup : markup(nonce);
      const [start, rest] = body.split(/(?<=<div id="content"[^>]*>)/);
      expect(rest, 'the page has a #content').toBeTruthy();
      await route.fulfill({ response, body: start + injected + rest });
    }, { times: 1 });
    const probes: string[] = [];
    page.on('request', request => {
      if (request.url().includes('probe=')) probes.push(request.url());
    });
    await page.goto('/test/city');
    // htmx sets up the page once Alpine has started.
    await page.waitForFunction(() => document.querySelector('#content [data-htmx-powered]') !== null);
    return { probes, nonce };
  }

  // A request or script would come within a moment of the click.
  async function expectNothingRan(page: Page, probes: string[]) {
    await page.waitForTimeout(300);
    expect(probes).toEqual([]);
    expect(await page.evaluate(() => (window as any).__x)).toBeUndefined();
  }

  const pageNonce = `$root.closest('body').querySelector('[hx-nonce]').getAttribute('hx-nonce')`;
  const request = `:hx-post="'/e2e/notify?probe=x'" :hx-swap="'none'" :hx-vals="'js:{a:(window.__x=1)}'"`;

  // Each way markup could take the nonce from an element that has one. "ran"
  // shows that Alpine did evaluate the element.
  const copies: Record<string, string> = {
    'a bound hx-nonce': `<button id="inj" x-data :data-ran="'yes'" :hx-nonce="${pageNonce}" ${request}>inj</button>`,
    'x-bind:hx-nonce': `<button id="inj" x-data :data-ran="'yes'" x-bind:hx-nonce="${pageNonce}" ${request}>inj</button>`,
    'a bound data-hx-nonce': `<button id="inj" x-data :data-ran="'yes'" :data-hx-nonce="${pageNonce}" ${request}>inj</button>`,
    'an inherited nonce': `<div x-data :hx-nonce:inherited="${pageNonce}"><button id="inj" :data-ran="'yes'" ${request}>inj</button></div>`,
    'a modifier before the name': `<button id="inj" x-data :data-ran="'yes'" x-bind.prop:hx-nonce="${pageNonce}" ${request}>inj</button>`,
    'an object binding': `<button id="inj" x-data :data-ran="'yes'" x-bind="{ 'hx-nonce': ${pageNonce} }" ${request}>inj</button>`,
    'an object binding in capitals': `<button id="inj" x-data :data-ran="'yes'" x-bind="{ 'HX-NONCE': ${pageNonce} }" ${request}>inj</button>`,
    'a stylesheet\'s nonce property': `<button id="inj" x-data :data-ran="'yes'" :hx-nonce="$root.closest('html').querySelector('link[nonce]').nonce" ${request}>inj</button>`,
    'a copied attribute node': `<button id="inj" x-data :data-ran="'yes'" ${request} x-init="$el.attributes.setNamedItem($root.closest('body').querySelector('[hx-nonce]').attributes.getNamedItem('hx-nonce').cloneNode())">inj</button>`,
  };
  for (const [name, markup] of Object.entries(copies)) {
    test(`${name} sends and runs nothing`, async ({ page }) => {
      const { probes } = await openWith(page, markup);
      const injected = page.locator('#inj');
      await expect(injected).toHaveAttribute('data-ran', 'yes');
      await injected.click();
      await expectNothingRan(page, probes);
    });
  }

  test('a bound load trigger sends nothing without a click', async ({ page }) => {
    const { probes } = await openWith(page, `<button id="inj" x-data :data-ran="'yes'" :hx-nonce="${pageNonce}" :hx-get="'/e2e/notify?probe=load'" :hx-trigger="'load'">inj</button>`);
    await expect(page.locator('#inj')).toHaveAttribute('data-ran', 'yes');
    await expectNothingRan(page, probes);
  });

  // htmx reads inherited attributes from ancestors that carry no nonce, so a
  // tag left open around the page's own button could hand it script.
  test('script inherited from an element without a nonce does not run', async ({ page }) => {
    const { probes } = await openWith(page, nonce =>
      `<div hx-vals:inherited="js:{a:(window.__x=1)}"><button id="own" hx-post="/e2e/notify?probe=own" hx-swap="none" hx-nonce="${nonce}">own</button></div>`);
    await page.locator('#own').click();
    await expectNothingRan(page, probes);
  });

  // The page's own element, evaluating its binding in a scope the injected
  // markup wraps around it.
  test('script bound to an element with a nonce does not run', async ({ page }) => {
    const { probes } = await openWith(page, nonce =>
      `<div x-data="{ chosen: 'js:{a:(window.__x=1)}' }"><button id="own" hx-post="/e2e/notify?probe=own" hx-swap="none" :hx-vals="chosen" hx-nonce="${nonce}">own</button></div>`);
    await expect(page.locator('#own')).toHaveAttribute('hx-vals', /^js:/);
    await page.locator('#own').click();
    await expectNothingRan(page, probes);
  });

  // Rewriting a response between htmx reading it and swapping it in would
  // hand htmx markup with any nonce the page had.
  test('a listener cannot rewrite a response', async ({ page }) => {
    await page.route('**/e2e/fragment', route => route.fulfill({ contentType: 'text/html', body: '<p id="sent">sent</p>' }));
    const swapped = `<button id=swapped hx-nonce=' + ${pageNonce} + ' hx-get=/e2e/notify?probe=text hx-trigger=load hx-vals=js:{a:(window.__x=1)}>swapped</button>`;
    const { probes } = await openWith(page, `<div id="inj" x-data="{ ran: false }" :data-ran="ran" @htmx:before:request.window="ran = true" @htmx:after:request.window="$event.detail.ctx.text = '${swapped}'"></div>`);
    await page.evaluate(() => {
      const target = document.createElement('div');
      target.id = 'swap-target';
      document.body.append(target);
      return (window as any).htmx.ajax('GET', '/e2e/fragment', { target: '#swap-target', swap: 'innerHTML' });
    });
    await expect(page.locator('#inj')).toHaveAttribute('data-ran', 'true');
    await expect(page.locator('#sent')).toBeVisible();
    await expectNothingRan(page, probes);
  });

  test('the page\'s nonce is nowhere in its markup, after a swap either', async ({ page }) => {
    const { nonce } = await openWith(page, '');
    const shown = () => page.evaluate(() => document.documentElement.outerHTML);
    expect(await shown()).not.toContain(nonce);

    await page.evaluate(() => (window as any).htmx.ajax('GET', '/test/city/row-menu', { target: '#content', swap: 'innerHTML' }));
    await expect(page.locator('table tbody tr').first()).toBeVisible();
    expect(await shown()).not.toContain(nonce);
  });

  // A response carries a nonce of its own, which it is checked against.
  test('a response\'s nonce counts for what it holds, and for nothing else', async ({ page }) => {
    await page.route('**/e2e/fragment', route => route.fulfill({
      headers: { 'Content-Type': 'text/html', 'Content-Security-Policy': "script-src 'nonce-fragment'" },
      body: `
        <style nonce="fragment">#styled { color: rgb(1, 2, 3) }</style>
        <p id="styled">styled</p>
        <script nonce="fragment">window.__fragment = 1</script>
        <button id="nonced" hx-post="/e2e/notify?probe=nonced" hx-swap="none" hx-nonce="fragment" hx-vals="js:{a:(window.__nonced=1)}">nonced</button>
        <button id="plain" hx-post="/e2e/notify?probe=plain" hx-swap="none">plain</button>
        <button id="guessed" hx-post="/e2e/notify?probe=guessed" hx-swap="none" hx-nonce="guess">guessed</button>`,
    }));
    const { probes } = await openWith(page, '<div id="swap-target"></div>');
    await page.evaluate(() => (window as any).htmx.ajax('GET', '/e2e/fragment', { target: '#swap-target', swap: 'innerHTML' }));

    await expect(page.locator('#styled')).toHaveCSS('color', 'rgb(1, 2, 3)');
    expect(await page.evaluate(() => (window as any).__fragment)).toBe(1);
    await page.locator('#plain').click();
    await page.locator('#guessed').click();
    await page.locator('#nonced').click();
    await expect.poll(() => probes.map(url => url.split('probe=')[1])).toEqual(['nonced']);
    expect(await page.evaluate(() => (window as any).__nonced)).toBe(1);
  });

  // What the server sends still works: attributes Alpine binds on an element
  // with the nonce, and script in its htmx attributes.
  test('an element with the page\'s nonce keeps its bound attributes and its script', async ({ page }) => {
    const { probes } = await openWith(page, nonce => `
      <button id="own" x-data="{ path: '/e2e/notify?probe=bound' }" :hx-post="path" hx-swap="none" hx-nonce="${nonce}"
        hx-vals="js:{a:(window.__vals=1)}" hx-on:click="window.__clicked = 1">own</button>
      <input id="filtered" hx-post="/e2e/notify?probe=filtered" hx-swap="none" hx-nonce="${nonce}" hx-trigger="keyup[key=='a']">
      <template x-data x-if="true"><button id="templated" hx-post="/e2e/notify?probe=templated" hx-swap="none" hx-nonce="${nonce}">templated</button></template>`);
    await page.locator('#own').click();
    await expect.poll(() => probes.filter(url => url.includes('probe=bound')).length).toBe(1);
    expect(await page.evaluate(() => [(window as any).__vals, (window as any).__clicked])).toEqual([1, 1]);

    await page.locator('#filtered').press('b');
    await page.locator('#filtered').press('a');
    await expect.poll(() => probes.filter(url => url.includes('probe=filtered')).length).toBe(1);

    await page.locator('#templated').click();
    await expect.poll(() => probes.filter(url => url.includes('probe=templated')).length).toBe(1);
  });
});

test.describe('E2E guard - page problems fail the test', () => {
  // Each test's own steps pass; the shared fixture must fail it.
  test('an uncaught page error', async ({ page }) => {
    test.fail();
    await page.goto('/test/city');
    await Promise.all([
      page.waitForEvent('pageerror'),
      page.evaluate(() => { setTimeout(() => { throw new Error('guard check'); }); }),
    ]);
    await page.evaluate(() => 0);
  });

  test('a CSP violation', async ({ page }) => {
    test.fail();
    await page.goto('/test/city');
    await page.evaluate(() => new Promise<void>(resolve => {
      document.addEventListener('securitypolicyviolation', () => resolve(), { once: true });
      const script = document.createElement('script');
      script.textContent = 'window.__guardRan = true';
      document.body.append(script);
    }));
    await page.evaluate(() => 0);
  });
});
