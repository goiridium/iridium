import { test, expect, Page } from '@playwright/test';

/**
 * Helpers for exercising stateful forms under latency. Delaying the form
 * routes lets a test keep editing while a request is in flight, which is where
 * the form-state coordinator, HTMX request handling, and morph settling meet.
 */

export const DELAY_MS = 600;

export async function delayFormRoutes(page: Page, delay = DELAY_MS, pattern = '**/form/**') {
  await page.route(pattern, async route => {
    await new Promise(resolve => setTimeout(resolve, delay));
    await route.continue();
  });
}

// Holds the form requests until the returned function is called, for a test
// whose edits must all land while a request is in flight: on a busy machine
// they can take longer than any fixed delay.
export async function holdFormRoutes(page: Page, pattern = '**/form/**') {
  let release!: () => void;
  const released = new Promise<void>(resolve => { release = resolve; });
  await page.route(pattern, async route => {
    await released;
    await route.continue();
  });
  return release;
}

// Records every error notification so a test can assert that none appeared.
export async function recordErrorNotifications(page: Page) {
  await page.evaluate(() => {
    (window as any).__iridiumErrors = [];
    window.addEventListener('notify', (event: any) => {
      if (event.detail?.type === 'error') (window as any).__iridiumErrors.push(event.detail);
    });
  });
}

export async function waitForCoordinator(page: Page, formSelector = 'form') {
  await page.waitForFunction(selector => {
    const form = document.querySelector(selector) as any;
    return Boolean(form?.__iridiumFormStateCoordinator);
  }, formSelector);
}

export async function gotoForm(page: Page, url: string) {
  await page.goto(url);
  await page.waitForSelector('form button[type="submit"]', { state: 'visible' });
  await waitForCoordinator(page);
  await recordErrorNotifications(page);
}

export async function errorNotifications(page: Page) {
  return page.evaluate(() => (window as any).__iridiumErrors || []);
}

// Fails each test in the file that raised an error notification, unless the
// test annotates itself with `expects-error`.
export function failOnErrorNotifications() {
  test.afterEach(async ({ page }, testInfo) => {
    if (testInfo.annotations.some(annotation => annotation.type === 'expects-error')) return;
    expect(await errorNotifications(page)).toEqual([]);
  });
}

export function formRequests(page: Page) {
  const seen: { url: string; body: string }[] = [];
  page.on('request', request => {
    if (request.method() !== 'POST' || !request.url().includes('/form/')) return;
    seen.push({ url: request.url(), body: request.postData() || '' });
  });
  return seen;
}

export async function waitForIdle(page: Page, formSelector = 'form', delay = DELAY_MS) {
  await page.waitForFunction(selector => {
    const form = document.querySelector(selector) as any;
    const coordinator = form?.__iridiumFormStateCoordinator;
    return coordinator && !coordinator.active && !coordinator.pendingIntent &&
      !coordinator.pendingDispatch && coordinator.requests.size === 0;
  }, formSelector, { timeout: 10_000 });
  // A request can still be waiting in the route delay before it registers.
  await page.waitForTimeout(delay + 200);
  await page.waitForFunction(selector => {
    const coordinator = (document.querySelector(selector) as any)?.__iridiumFormStateCoordinator;
    return !coordinator || (!coordinator.active && coordinator.requests.size === 0);
  }, formSelector, { timeout: 10_000 });
}

export function multipartValue(body: string, name: string): string[] {
  const values: string[] = [];
  const pattern = new RegExp(`name="${name.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}"\\r\\n\\r\\n([^\\r]*)`, 'g');
  for (const match of body.matchAll(pattern)) values.push(match[1]);
  return values;
}
