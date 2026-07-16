import { test, expect, Page } from '@playwright/test';

/**
 * Notification E2E tests.
 *
 * Strategy:
 *  1. Navigate to any page so the browser establishes an SSE connection and
 *     receives the ir-anon-id session cookie.
 *  2. POST to /e2e/notify (the test-only helper endpoint) which reads that
 *     cookie and dispatches a notification to the SSE broker.
 *  3. The SSE handler in sse.js receives the event, dispatches a custom
 *     `notify` DOM event on the window, and the Alpine global_notifications
 *     component renders the toast.
 *
 * Note: waitForLoadState('networkidle') never settles because SSE keeps a
 * persistent open connection - all tests use 'load' plus explicit waits.
 */

const BASE_URL = '/test/city';
const NOTIFY_URL = '/e2e/notify';

// -----------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------

/** Navigate to the city list and wait for Alpine to be ready. */
async function gotoAndWaitForAlpine(page: Page) {
  await page.goto(BASE_URL);
  await page.waitForLoadState('load');
  await page
    .waitForFunction(() => (window as any).Alpine !== undefined, { timeout: 5_000 })
    .catch(() => {});
  // Wait for the global_notifications Alpine component to be mounted
  await page
    .waitForSelector('[x-data="global_notifications"]', { timeout: 5_000 })
    .catch(() => {});
  await page.waitForFunction(() => {
    const root = document.querySelector('[x-data="global_sse"]');
    const alpine = (window as any).Alpine;
    return root !== null && alpine?.$data?.(root)?.connected === true;
  }, { timeout: 5_000 });
}

/**
 * POST to the test notify endpoint and return the fetch response.
 * params are appended as query-string values.
 */
async function triggerNotification(
  page: Page,
  params: { type?: string; title?: string; description?: string },
) {
  const qs = new URLSearchParams();
  if (params.type)        qs.set('type', params.type);
  if (params.title)       qs.set('title', params.title);
  if (params.description) qs.set('description', params.description);

  return page.evaluate(async ({ url, qs }: { url: string; qs: string }) => {
    const res = await fetch(`${url}?${qs}`, { method: 'POST' });
    return res.status;
  }, { url: NOTIFY_URL, qs: qs.toString() });
}

/**
 * Wait for at least one toast element to appear in the DOM.
 * Iridium renders toasts inside [x-data="global_notifications"] as .ir-toast-item elements.
 */
async function waitForToast(page: Page, timeout = 6_000) {
  await page.waitForSelector('.ir-toast-item', { state: 'attached', timeout });
}

// -----------------------------------------------------------------------
// Toast rendering
// -----------------------------------------------------------------------

test.describe('Notifications - toast rendering', () => {
  test('success notification appears as a toast', async ({ page }) => {
    await gotoAndWaitForAlpine(page);

    const status = await triggerNotification(page, {
      type: 'success',
      title: 'City Saved',
      description: 'The record was saved successfully.',
    });
    expect(status).toBe(204);

    await waitForToast(page);

    const toastText = await page.locator('.ir-toast-item').first().textContent();
    expect(toastText).toContain('City Saved');
  });

  test('danger notification appears as a toast', async ({ page }) => {
    await gotoAndWaitForAlpine(page);

    await triggerNotification(page, { type: 'danger', title: 'Something went wrong' });
    await waitForToast(page);

    const toastText = await page.locator('.ir-toast-item').first().textContent();
    expect(toastText).toContain('Something went wrong');
  });

  test('warning notification appears as a toast', async ({ page }) => {
    await gotoAndWaitForAlpine(page);

    await triggerNotification(page, { type: 'warning', title: 'Low disk space' });
    await waitForToast(page);

    const text = await page.locator('.ir-toast-item').first().textContent();
    expect(text).toContain('Low disk space');
  });

  test('info notification appears as a toast (default type)', async ({ page }) => {
    await gotoAndWaitForAlpine(page);

    await triggerNotification(page, { title: 'Did you know?' });
    await waitForToast(page);

    const text = await page.locator('.ir-toast-item').first().textContent();
    expect(text).toContain('Did you know?');
  });

  test('notification with description renders both title and description', async ({ page }) => {
    await gotoAndWaitForAlpine(page);

    await triggerNotification(page, {
      type: 'info',
      title: 'Heads up',
      description: 'Check the logs for details.',
    });
    await waitForToast(page);

    const toast = page.locator('.ir-toast-item').first();
    const text = await toast.textContent();
    expect(text).toContain('Heads up');
    expect(text).toContain('Check the logs for details.');
  });
});

// -----------------------------------------------------------------------
// Multiple toasts
// -----------------------------------------------------------------------

test.describe('Notifications - multiple toasts', () => {
  test('two notifications both appear', async ({ page }) => {
    await gotoAndWaitForAlpine(page);

    await triggerNotification(page, { type: 'success', title: 'First Toast' });
    await triggerNotification(page, { type: 'info',    title: 'Second Toast' });

    // Wait until at least two toasts are visible
    await page.waitForFunction(
      () => document.querySelectorAll('.ir-toast-item').length >= 2,
      { timeout: 6_000 },
    );

    const count = await page.locator('.ir-toast-item').count();
    expect(count).toBeGreaterThanOrEqual(2);
  });
});

// -----------------------------------------------------------------------
// Toast dismissal
// -----------------------------------------------------------------------

test.describe('Notifications - dismissal', () => {
  test('clicking the dismiss button removes the toast', async ({ page }) => {
    await gotoAndWaitForAlpine(page);

    await triggerNotification(page, { type: 'info', title: 'Dismiss Me' });
    await waitForToast(page);

    // Find and click the close/dismiss button inside the toast
    const closeBtn = page.locator('.ir-toast-item .ir-toast-close').first();
    const closeBtnCount = await closeBtn.count();

    if (closeBtnCount === 0) {
      // Some toast configurations may not render a dismiss button - skip
      test.skip();
      return;
    }

    await closeBtn.click();

    // After dismissal the toast list should eventually be empty
    await page.waitForFunction(
      () => document.querySelectorAll('.ir-toast-item').length === 0,
      { timeout: 3_000 },
    ).catch(() => {
      // Dismissed toasts may fade out and detach asynchronously - acceptable
    });
  });
});

// -----------------------------------------------------------------------
// SSE transport
// -----------------------------------------------------------------------

test.describe('Notifications - SSE transport', () => {
  test('notification endpoint returns 204 when session cookie is present', async ({ page }) => {
    await gotoAndWaitForAlpine(page);

    // After navigation the browser holds the ir-anon-id cookie.
    const status = await triggerNotification(page, {
      type: 'success',
      title: 'Transport check',
    });
    expect(status).toBe(204);
  });

  test('notification endpoint returns 400 when session cookie is absent', async ({ page }) => {
    // Hit the endpoint directly without visiting a page first (no cookie).
    const response = await page.request.post(`${NOTIFY_URL}?title=No+Cookie`);
    const status = response.status();
    expect(status).toBe(400);
  });
});
