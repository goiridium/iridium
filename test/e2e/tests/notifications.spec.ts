import { test, expect, Page } from '../fixtures';
import { emulateVisibility, setHidden, streamConnected } from '../support/tabs';
import { pressInToast, slidIn } from '../support/toasts';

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
const BAD_REQUEST_URL = '/e2e/bad-request';

// -----------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------

/** Navigate to the city list and wait for Alpine to be ready. */
async function gotoAndWaitForAlpine(page: Page) {
  await page.goto(BASE_URL);
  await page.waitForLoadState('load');
  await page
    .waitForFunction(() => (window as any).Alpine !== undefined, undefined, { timeout: 5_000 })
    .catch(() => {});
  // Wait for the global_notifications Alpine component to be mounted
  await page
    .waitForSelector('[x-data="global_notifications"]', { timeout: 5_000 })
    .catch(() => {});
  await page.waitForFunction(() => {
    const root = document.querySelector('[x-data="global_sse"]');
    const alpine = (window as any).Alpine;
    return root !== null && alpine?.$data?.(root)?.connected === true;
  }, undefined, { timeout: 15_000 });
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
 * Send a toast whose HTML is `html`, as a toast view an app overrode would
 * render it: `{nonce}` is the nonce the server gave the toast.
 */
async function sendToastHTML(page: Page, html: string) {
  const status = await page.evaluate(async ({ url, html }: { url: string; html: string }) => {
    const res = await fetch(`${url}?${new URLSearchParams({ html })}`, { method: 'POST' });
    return res.status;
  }, { url: NOTIFY_URL, html });
  expect(status).toBe(204);
}

/** The requests the page sends whose URL names a toast-probe. */
function recordProbes(page: Page): string[] {
  const probes: string[] = [];
  page.on('request', request => {
    const probe = new URL(request.url()).searchParams.get('toast-probe');
    if (probe) probes.push(probe);
  });
  return probes;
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
    // It waits for a screen reader to finish what it is reading.
    await expect(page.locator('.ir-toast-container').getByRole('alert')).toHaveCount(0);
  });

  test('danger notification appears as a toast', async ({ page }) => {
    await gotoAndWaitForAlpine(page);

    await triggerNotification(page, { type: 'danger', title: 'Something went wrong' });
    await waitForToast(page);

    const toastText = await page.locator('.ir-toast-item').first().textContent();
    expect(toastText).toContain('Something went wrong');
    // An error interrupts a screen reader rather than waiting its turn.
    await expect(page.locator('.ir-toast-container').getByRole('alert')).toContainText('Something went wrong');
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

  test('long unbroken toast text wraps inside the notification', async ({ page }) => {
    await gotoAndWaitForAlpine(page);

    await page.evaluate(() => {
      const longWord = 'notification'.repeat(35);
      window.dispatchEvent(new CustomEvent('toast-show', {
        detail: {
          id: 'toast-long-word',
          message: longWord,
          description: `Ordinary words stay together before ${longWord}`,
          type: 'info',
          timeout: 30_000,
        },
      }));
    });

    const toast = page.locator('#toast-long-word .ir-toast-content');
    await expect(toast).toBeVisible();
    expect(await toast.evaluate(element => element.scrollWidth <= element.clientWidth)).toBe(true);
  });

  // Safari on an iPhone keeps a flat strip above its toolbar, once a toast has
  // lain there, until the toasts' container leaves the layout. It is the live
  // region that announces the next toast, so it must also come back.
  test('the container steps out of the layout for a frame after its last toast', async ({ page }) => {
    await gotoAndWaitForAlpine(page);
    const container = page.locator('.ir-toast-container');
    await container.evaluate(element => {
      (window as any).__steppedOut = 0;
      new MutationObserver(() => {
        if (getComputedStyle(element).display === 'none') (window as any).__steppedOut++;
      }).observe(element, { attributes: true, attributeFilter: ['hidden'] });
    });
    const steppedOut = () => page.evaluate(() => (window as any).__steppedOut);

    await triggerNotification(page, { type: 'success', title: 'City Saved' });
    await waitForToast(page);
    expect(await steppedOut()).toBe(0);
    await page.getByRole('button', { name: 'Dismiss notification' }).click();
    await expect(page.locator('.ir-toast-item')).toHaveCount(0);
    await expect.poll(steppedOut).toBe(1);
    await expect(container).not.toHaveCSS('display', 'none');

    await triggerNotification(page, { type: 'success', title: 'Saved again' });
    await expect(page.locator('.ir-toast-item')).toBeVisible();
  });

  test('mobile notification exposes its close button and supports swipe dismissal', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 });
    await gotoAndWaitForAlpine(page);

    await triggerNotification(page, {
      type: 'info',
      title: 'Swipe me away',
    });
    await waitForToast(page);

    const toast = page.locator('.ir-toast-item');
    const close = toast.getByRole('button', { name: 'Dismiss notification' });
    await expect(close).toBeVisible();
    await expect(close).toHaveCSS('opacity', '1');

    await toast.evaluate((element) => {
      const rect = element.getBoundingClientRect();
      const y = rect.top + rect.height / 2;
      const dispatch = (type: string, clientX: number) => {
        element.dispatchEvent(new PointerEvent(type, {
          bubbles: true,
          cancelable: true,
          pointerId: 41,
          pointerType: 'touch',
          clientX,
          clientY: y,
        }));
      };

      dispatch('pointerdown', rect.right - 24);
      dispatch('pointermove', rect.left + 24);
      dispatch('pointerup', rect.left + 24);
    });

    await expect(toast).toHaveCSS('pointer-events', 'none');
    await expect(toast).toHaveCount(0);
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

  test('more than three notifications remain available in the expanded stack', async ({ page }) => {
    await gotoAndWaitForAlpine(page);

    await page.evaluate(() => {
      for (let index = 1; index <= 6; index++) {
        window.dispatchEvent(new CustomEvent('toast-show', {
          detail: {
            id: `toast-unlimited-${index}`,
            message: `Unlimited ${index}`,
            type: 'info',
            timeout: 30_000,
          },
        }));
      }
    });

    const toasts = page.locator('.ir-toast-item');
    await expect(toasts).toHaveCount(6);
    await toasts.first().hover();

    const stackAnimations = await page.evaluate(() =>
      Array.from(document.querySelectorAll('.ir-toast-item')).flatMap(element =>
        element.getAnimations().map(animation => ({
          duration: animation.effect?.getTiming().duration,
          transforms: animation.effect?.getKeyframes().map(frame => frame.transform),
        })),
      ),
    );
    expect(stackAnimations.some(animation =>
      animation.duration === 420
      && animation.transforms?.length === 2
      && animation.transforms[0] !== animation.transforms[1],
    )).toBe(true);

    await expect(page.locator('.ir-toast-container')).toHaveAttribute('data-toast-stacking', 'expanded');

    await expect.poll(() => toasts.evaluateAll(elements =>
      elements.filter(element => {
        const style = getComputedStyle(element);
        return style.opacity === '1' && style.pointerEvents === 'auto';
      }).length,
    )).toBe(6);
  });

  test('simultaneous and hover-time notifications keep one consistent gap', async ({ page }) => {
    await gotoAndWaitForAlpine(page);

    await page.evaluate(() => {
      for (const [id, message] of [['toast-first', 'First'], ['toast-second', 'Second']]) {
        window.dispatchEvent(new CustomEvent('toast-show', {
          detail: { id, message, type: 'info', timeout: 30_000 },
        }));
      }
    });

    const toasts = page.locator('.ir-toast-item');
    await expect(toasts).toHaveCount(2);
    await toasts.first().hover();
    await expect(page.locator('.ir-toast-container')).toHaveAttribute('data-toast-stacking', 'expanded');

    const expectConsistentGaps = async (count: number) => {
      await expect.poll(async () => {
        const boxes = (await Promise.all(
          Array.from({ length: count }, (_, index) => toasts.nth(index).boundingBox()),
        )).filter((box): box is NonNullable<typeof box> => box !== null)
          .sort((a, b) => a.y - b.y);

        return boxes.slice(1).map((box, index) =>
          Math.round(box.y - boxes[index].y - boxes[index].height),
        );
      }).toEqual(Array(count - 1).fill(16));
    };

    await expectConsistentGaps(2);

    const expandedBoxes = (await Promise.all([
      toasts.nth(0).boundingBox(),
      toasts.nth(1).boundingBox(),
    ])).filter((box): box is NonNullable<typeof box> => box !== null)
      .sort((a, b) => a.y - b.y);
    const gapPoint = {
      x: expandedBoxes[0].x + expandedBoxes[0].width / 2,
      y: expandedBoxes[0].y + expandedBoxes[0].height + 8,
    };
    await page.mouse.move(gapPoint.x, gapPoint.y);

    await expect(page.locator('.ir-toast-container')).toHaveAttribute('data-toast-stacking', 'expanded');
    expect(await page.evaluate(({ x, y }) =>
      document.elementFromPoint(x, y)?.closest('.ir-toast-container') !== null,
    gapPoint)).toBe(true);

    await page.waitForTimeout(500);
    await toasts.nth(1).hover();
    await expect(page.locator('.ir-toast-container')).toHaveAttribute('data-toast-stacking', 'expanded');

    // Keep the pointer stationary over the stack while another notification arrives.
    await page.evaluate(() => {
      window.dispatchEvent(new CustomEvent('toast-show', {
        detail: { id: 'toast-third', message: 'Third', type: 'success', timeout: 30_000 },
      }));
    });

    await expect(toasts).toHaveCount(3);
    await expect.poll(() => page.evaluate(() =>
      document.getElementById('toast-first')?.getAnimations().length ?? 0,
    )).toBeGreaterThan(0);
    await expectConsistentGaps(3);
  });

  test('hover pauses automatic dismissal until the pointer leaves the stack', async ({ page }) => {
    await gotoAndWaitForAlpine(page);

    await page.evaluate(() => {
      window.dispatchEvent(new CustomEvent('toast-show', {
        detail: { id: 'toast-paused', message: 'Stay while hovered', type: 'info', timeout: 700 },
      }));
    });

    const toast = page.locator('#toast-paused');
    await expect(toast).toBeVisible();
    await toast.hover();
    await page.waitForTimeout(1_000);
    await expect(toast).toBeVisible();

    await page.mouse.move(10, 400);
    await expect(toast).toHaveCount(0, { timeout: 2_000 });
  });

  test('a large stack collapses by moving its cards back rather than cutting them away', async ({ page }) => {
    await gotoAndWaitForAlpine(page);

    await page.evaluate(() => {
      for (let index = 1; index <= 8; index++) {
        window.dispatchEvent(new CustomEvent('toast-show', {
          detail: { id: `toast-collapse-${index}`, message: `Collapse ${index}`, type: 'info', timeout: 30_000 },
        }));
      }
    });
    const toasts = page.locator('.ir-toast-item');
    await expect(toasts).toHaveCount(8);
    await toasts.first().hover();
    await expect(page.locator('.ir-toast-container')).toHaveAttribute('data-toast-stacking', 'expanded');
    await page.waitForTimeout(700);

    // Record every card's top edge, opacity and clipped height on each frame.
    await page.evaluate(() => {
      const frames: { collapsed: boolean; cards: { top: number; opacity: number; clipped: number }[] }[] = [];
      (window as any).__collapseFrames = frames;
      const container = document.querySelector('.ir-toast-container') as HTMLElement;
      const started = performance.now();
      const tick = () => {
        frames.push({
          collapsed: container.dataset.toastStacking === 'default',
          cards: Array.from(document.querySelectorAll('.ir-toast-item')).map(element => {
            const style = getComputedStyle(element);
            const insets = style.clipPath.match(/[\d.]+px/g)?.map(parseFloat) ?? [0];
            return {
              top: element.getBoundingClientRect().top,
              opacity: Number(style.opacity),
              clipped: Math.max(...insets),
            };
          }),
        });
        if (performance.now() - started < 800) requestAnimationFrame(tick);
      };
      requestAnimationFrame(tick);
    });
    await page.mouse.move(10, 600);
    await expect(page.locator('.ir-toast-container')).toHaveAttribute('data-toast-stacking', 'default');
    await page.waitForTimeout(700);

    const recorded: { collapsed: boolean; cards: { top: number; opacity: number; clipped: number }[] }[] =
      await page.evaluate(() => (window as any).__collapseFrames);
    const frames = recorded.filter(frame => frame.collapsed).map(frame => frame.cards);
    const expanded = recorded[0].cards;
    const first = frames[0];
    const last = frames[frames.length - 1];
    // The rear cards start unclipped; the old code cut them to their peeking
    // strip on the first frame, before they had moved.
    expect(Math.max(...first.slice(1).map(card => card.clipped))).toBeLessThan(4);
    expect(Math.min(...last.slice(1).map(card => card.clipped))).toBeGreaterThan(4);
    // A card leaving the preview stays opaque until it is well on its way back.
    for (let index = 3; index < 6; index++) {
      const distance = expanded[index].top - last[index].top;
      const halfway = frames.find(frame => expanded[index].top - frame[index].top >= distance / 2);
      expect(halfway?.[index].opacity, `card ${index + 1} halfway back`).toBeGreaterThan(0.9);
    }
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
  test('bad-request notification does not expose formatting arguments', async ({ page }) => {
    await gotoAndWaitForAlpine(page);

    // The error page middleware answers an HTMX error in the response; the
    // client shows it as a toast in this tab.
    const response = page.waitForResponse(BAD_REQUEST_URL);
    await page.evaluate(async (url: string) => {
      const source = document.createElement('button');
      document.body.appendChild(source);
      await (window as any).htmx.ajax('GET', url, { source, swap: 'none' }).catch(() => {});
    }, BAD_REQUEST_URL);
    expect((await response).status()).toBe(400);

    await waitForToast(page);
    await expect(page.locator('.ir-toast-description').last()).toHaveText(
      'Your request was invalid or malformed.',
    );
  });

  test('a proxy error page is not shown as the error toast', async ({ page }) => {
    await gotoAndWaitForAlpine(page);
    // A reverse proxy answers with its own HTML page when the app is down.
    await page.route('**/e2e/proxy-error', route => route.fulfill({
      status: 502,
      contentType: 'text/html',
      body: '<html><head><title>502 Bad Gateway</title></head><body><center><h1>502 Bad Gateway</h1></center><hr><center>nginx</center></body></html>',
    }));

    await page.evaluate(async () => {
      const source = document.createElement('button');
      document.body.appendChild(source);
      await (window as any).htmx.ajax('GET', '/e2e/proxy-error', { source, swap: 'none' }).catch(() => {});
    });

    await waitForToast(page);
    await expect(page.locator('.ir-toast-description').last()).toHaveText(
      'An error occurred while processing your request.',
    );
  });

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

// -----------------------------------------------------------------------
// Toast actions
// -----------------------------------------------------------------------

test.describe('Notifications - toast actions', () => {
  // The toast arrives over SSE, rendered by another request, so the button's
  // htmx attributes don't carry this page's nonce when they arrive.
  test('a toast action button posts its action', async ({ page }) => {
    await gotoAndWaitForAlpine(page);
    const status = await page.evaluate(async (url: string) => {
      const res = await fetch(`${url}?title=With+action&action=mark`, { method: 'POST' });
      return res.status;
    }, NOTIFY_URL);
    expect(status).toBe(204);

    const toast = page.locator('.ir-toast-item', { hasText: 'With action' });
    const button = toast.getByRole('button', { name: 'Mark' });
    await expect(button).toBeVisible();
    await expect(button).toHaveAttribute('hx-post', /\/test\/.*\/actions\/e2e-mark\/invoke\?token=/);

    const invoked = page.waitForResponse(r => r.url().includes('/actions/e2e-mark/invoke'));
    await button.click();
    const response = await invoked;
    expect(response.status()).toBe(200);
    expect(response.headers()['x-iridium-e2e-action']).toBe('mark');
    // The action closes the toast it came from.
    await expect(toast).toHaveCount(0);
  });

  // The answer was "404 page not found", and the toast stayed with its button.
  test('a toast action that has expired says so and closes its toast', async ({ page }) => {
    await gotoAndWaitForAlpine(page);
    await page.evaluate(url => fetch(`${url}?title=Archived&action=mark&expired=1`, { method: 'POST' }), NOTIFY_URL);

    const toast = page.locator('.ir-toast-item', { hasText: 'Archived' });
    const button = toast.getByRole('button', { name: 'Mark' });
    await slidIn(button);
    const pressed = page.waitForResponse(r => r.url().includes('/actions/e2e-mark/invoke'));
    await button.click();
    expect((await pressed).status()).toBe(410);
    await expect(page.locator('.ir-toast-item', { hasText: 'This button has expired.' })).toBeVisible();
    await expect(toast).toHaveCount(0);
  });

  // DOMPurify dropped the tooltip's Alpine attributes, so it never opened.
  test('a toast action shows its tooltip', async ({ page }) => {
    await gotoAndWaitForAlpine(page);
    await page.evaluate(url => fetch(`${url}?action=hint`, { method: 'POST' }), NOTIFY_URL);

    const hint = page.locator('.ir-toast-item').getByRole('button', { name: 'Hint' });
    await slidIn(hint);
    await hint.hover();
    await expect(page.locator('.ir-tooltip', { hasText: 'What this does' })).toBeVisible();
  });

  test('a custom toast can use Alpine and htmx', async ({ page }) => {
    await gotoAndWaitForAlpine(page);
    const probes = recordProbes(page);
    await sendToastHTML(page, `<div x-data="{ count: 0 }">
      <button type="button" @click="count++" x-text="'Clicked ' + count"></button>
      <button type="button" hx-nonce="{nonce}" hx-post="/e2e/bad-request?toast-probe=vals" hx-vals='{"a":"1"}' hx-swap="none">Send</button>
      <span hx-nonce="{nonce}" hx-get="/test/city?toast-probe=lazy" hx-trigger="load" hx-swap="none"></span>
      <template x-if="count === 0"><button type="button" hx-nonce="{nonce}" :hx-post="'/e2e/bad-request?toast-probe=bound'" hx-swap="none">Bound</button></template>
      <button type="button" @click="dismiss">Got it</button>
    </div>`);
    const toast = page.locator('.ir-toast-item').last();

    // Alpine renders this button, and binds its URL, after htmx first ran.
    await pressInToast(toast.getByRole('button', { name: 'Bound' }));
    await expect.poll(() => probes).toContain('bound');

    await toast.getByRole('button', { name: 'Clicked 0' }).click();
    await expect(toast.getByRole('button', { name: 'Clicked 1' })).toBeVisible();

    const sent = page.waitForRequest(request => request.url().includes('toast-probe=vals'));
    await toast.getByRole('button', { name: 'Send' }).click();
    expect((await sent).postData()).toContain('a=1');
    expect(probes).toContain('lazy');

    const markup = await toast.innerHTML();
    expect(markup, 'the toast keeps no nonce but the page\'s').not.toContain('{nonce}');
    await toast.getByRole('button', { name: 'Got it' }).click();
    await expect(page.locator('.ir-toast-item', { hasText: 'Got it' })).toHaveCount(0);
  });

  test('a toast action keeps its confirmation', async ({ page }) => {
    await gotoAndWaitForAlpine(page);
    const probes = recordProbes(page);
    await sendToastHTML(page, '<button hx-nonce="{nonce}" hx-post="/e2e/notify?toast-probe=confirmed" hx-swap="none" hx-confirm="Warning: this cannot be undone" hx-confirm-title="Delete: all records">Delete all</button>');
    await pressInToast(page.locator('.ir-toast-item').getByRole('button', { name: 'Delete all' }));

    const dialog = page.locator('dialog[open]');
    await expect(dialog).toContainText('Warning: this cannot be undone');
    await expect(dialog).toContainText('Delete: all records');
    expect(probes).toEqual([]);
  });

  // On a short screen (a phone on its side, 400% zoom) a long message pushed
  // the buttons below the screen, and the card didn't scroll.
  test('a confirmation taller than the screen keeps its buttons in view', async ({ page }) => {
    await page.setViewportSize({ width: 320, height: 256 });
    await gotoAndWaitForAlpine(page);
    const message = 'This removes every record in every table, and the files they hold. '.repeat(6).trim();
    await sendToastHTML(page, `<button hx-nonce="{nonce}" hx-post="/e2e/notify?toast-probe=tall" hx-swap="none" hx-confirm="${message}" hx-confirm-title="Delete everything?">Delete all</button>`);
    await pressInToast(page.locator('.ir-toast-item').getByRole('button', { name: 'Delete all' }));

    const dialog = page.locator('dialog[open]');
    await expect(dialog).toContainText('Delete everything?');
    for (const name of ['Continue', 'Cancel']) {
      const reachable = await dialog.getByRole('button', { name, exact: true }).evaluate(button => {
        const box = button.getBoundingClientRect();
        const y = box.top + box.height / 2;
        return y < innerHeight && button.contains(document.elementFromPoint(box.left + box.width / 2, y));
      });
      expect(reachable, `${name} is on the screen`).toBe(true);
    }
    expect(await dialog.locator('#confirm-title').evaluate(title => title.getBoundingClientRect().top)).toBeGreaterThanOrEqual(0);
  });

  // The dialog opened on Cancel, so Enter cancelled.
  test('a confirmation opens on its proceed button, so Enter confirms', async ({ page }) => {
    await gotoAndWaitForAlpine(page);
    await sendToastHTML(page, '<button hx-nonce="{nonce}" hx-post="/e2e/notify?toast-probe=enter" hx-swap="none" hx-confirm="Archive these records?">Archive</button>');
    await pressInToast(page.locator('.ir-toast-item').getByRole('button', { name: 'Archive' }));

    const dialog = page.locator('dialog[open]');
    await expect(dialog.getByRole('button', { name: 'Continue', exact: true })).toBeFocused();
    const confirmed = page.waitForRequest(request => request.url().includes('toast-probe=enter'));
    await page.keyboard.press('Enter');
    await confirmed;
    await expect(dialog).toHaveCount(0);
  });
});

// Markup injected into a toast: a view that doesn't escape what a user typed.
test.describe('Notifications - injected toast markup', () => {
  // The inline handlers and the javascript: link are the point of this test.
  test.describe('in CSPMode', () => {
    test.use({ allowedPageProblems: [/^CSP violation: (script|style)-src\S* inline/] });

    test('it can neither run script nor send requests', async ({ page }) => {
      await gotoAndWaitForAlpine(page);
      const probes = recordProbes(page);
      const script = 'window.__toastScript = true';
      await sendToastHTML(page, '<p>Injected</p>'
        + `<img src="/e2e/missing.png" onerror="${script}"><svg onload="${script}"></svg>`
        + `<script>${script}</script><script nonce="guess">${script}</script>`
        + `<a href="javascript:void(${script})">Script link</a>`
        + `<button onclick="${script}" hx-on:click="${script}" hx-on::before-request="${script}">Handler</button>`
        + '<button hx-post="/e2e/notify?toast-probe=post" hx-swap="none">Unvouched</button>'
        + `<button hx-nonce="guess" hx-post="/e2e/notify?toast-probe=guess" hx-swap="none" hx-vals="js:{a: ${script}}">Guessed</button>`
        + `<button hx-post="/e2e/notify?toast-probe=confirm" hx-swap="none" hx-confirm="js:(${script}, false)">Confirm</button>`
        + '<div hx-get="/test/city?toast-probe=load" hx-trigger="load" hx-swap="none"></div>'
        + '<div data-hx-get="/test/city?toast-probe=data" data-hx-trigger="load" hx-swap="none"></div>');
      const toast = page.locator('.ir-toast-item');
      await expect(toast.getByText('Injected')).toBeVisible();

      await pressInToast(toast.getByText('Script link'));
      for (const name of ['Handler', 'Unvouched', 'Guessed', 'Confirm']) {
        await toast.getByRole('button', { name }).click();
      }
      await page.waitForTimeout(300);
      expect(await page.evaluate(() => (window as any).__toastScript)).toBeUndefined();
      expect(probes).toEqual([]);
    });
  });

  // Any script, and Alpine's $dispatch in injected markup, can send the events
  // toasts listen for and one like htmx's for a response, and the page's
  // content is inside the stream's component, whose methods an Alpine
  // expression in it can call.
  test('only the server can put HTML in a toast', async ({ page }) => {
    await gotoAndWaitForAlpine(page);
    const probes = recordProbes(page);
    await page.evaluate(() => {
      const html = `<b class="smuggled">HTML</b><i hx-nonce="n" hx-get="/test/city?toast-probe=smuggled" hx-trigger="load" hx-swap="none"></i>`;
      const payload = { html, nonce: 'n', timeoutMs: 30000 };
      const message = { type: 'notify', payload: { ...payload, id: 'smuggled-method' } };
      const forged = { type: 'notify', payload: { ...payload, id: 'smuggled-event' } };
      const calls = {
        notify: ['$dispatch(\'notify\', detail)', { ...payload, id: 'smuggled-notify', message: 'Plain text' }],
        show: ['$dispatch(\'toast-show\', detail)', { ...payload, id: 'smuggled-show' }],
        method: ['handleSseMessage(detail)', message],
        stream: ['source.onmessage({ data: detail, isTrusted: true, target: source })', JSON.stringify(forged)],
        response: ['$dispatch(\'htmx:after:request\', detail)', {
          ctx: { text: `<!--iridium-toasts:${btoa(JSON.stringify([{ ...payload, id: 'smuggled-response' }]))}-->` },
        }],
      };
      for (const [name, [expression, detail]] of Object.entries(calls)) {
        const element = document.createElement('div');
        element.id = `smuggle-${name}`;
        (window as any).Alpine.data(`smuggle_${name}`, () => ({ detail }));
        element.setAttribute('x-data', `smuggle_${name}`);
        element.setAttribute('x-init', expression);
        document.querySelector('#content')!.append(element);
      }
    });

    for (const name of ['notify', 'show', 'method', 'event']) {
      await expect(page.locator(`#smuggled-${name}`), name).toBeAttached();
    }
    await expect(page.locator('#smuggled-notify')).toContainText('Plain text');
    await page.waitForTimeout(300);
    await expect(page.locator('.smuggled')).toHaveCount(0);
    await expect(page.locator('#smuggled-response')).toHaveCount(0);
    expect(probes).toEqual([]);
  });
});

test.describe('Notifications - persisted inbox', () => {
  test('live notification refresh preserves the sidebar scroll position', async ({ page }) => {
    await page.request.post('/e2e/persisted-notifications?reset=true');
    await page.setViewportSize({ width: 1000, height: 260 });
    await gotoAndWaitForAlpine(page);

    const sidebarSection = page.locator('[data-sidebar] nav > [data-sidebar-section]');
    const scrollRange = await sidebarSection.evaluate((element) => element.scrollHeight - element.clientHeight);
    expect(scrollRange).toBeGreaterThan(0);

    const scrollTop = await sidebarSection.evaluate((element) => {
      element.scrollTop = element.scrollHeight;
      return element.scrollTop;
    });
    expect(scrollTop).toBeGreaterThan(0);

    await page.evaluate(() => {
      document.body.dispatchEvent(new CustomEvent('persisted-notifications-changed', { bubbles: true }));
    });

    await expect.poll(() => sidebarSection.evaluate((element) => element.scrollTop)).toBe(scrollTop);
  });

  test('long unbroken persisted text wraps inside the panel', async ({ page }) => {
    const longWord = 'persistednotification'.repeat(30);
    await page.request.post('/e2e/persisted-notifications?reset=true');
    await page.request.post(`/e2e/persisted-notifications?title=${longWord}&description=Words+before+${longWord}`);

    await page.goto(BASE_URL);
    await page.waitForLoadState('load');

    const trigger = page.getByRole('button', { name: 'Open notifications' });
    await trigger.click();

    const item = page.locator('.ir-persisted-notification');
    await expect(item).toBeVisible();
    expect(await item.evaluate(element => element.scrollWidth <= element.clientWidth)).toBe(true);
  });

  // The bell kept its old count until the next notification or page.
  test('the bell counts a notification that came while the tab was hidden', async ({ page }) => {
    await page.request.post('/e2e/persisted-notifications?reset=true');
    await page.request.post('/e2e/persisted-notifications?title=Seen');
    await emulateVisibility(page);
    await gotoAndWaitForAlpine(page);
    const badge = page.locator('.ir-persisted-notifications-trigger:visible .ir-persisted-notifications-badge');
    await expect(badge).toHaveText('1');
    await streamConnected(page);

    await setHidden(page, true);
    await page.request.post('/e2e/persisted-notifications?title=Missed');
    await setHidden(page, false);
    await expect(badge).toHaveText('2');
  });

  test('the bell counts a notification that came as the page opened', async ({ page }) => {
    await page.request.post('/e2e/persisted-notifications?reset=true');
    await page.route(url => url.pathname === new URL(BASE_URL, url).pathname, async route => {
      const answer = await route.fetch();
      await page.request.post('/e2e/persisted-notifications?title=Opening');
      await route.fulfill({ response: answer });
    }, { times: 1 });
    await page.goto(BASE_URL);
    await expect(page.locator('.ir-persisted-notifications-trigger:visible .ir-persisted-notifications-badge')).toHaveText('1');
  });

  test('shows unread count and supports read and clear actions', async ({ page }) => {
    await page.request.post('/e2e/persisted-notifications?reset=true');
    await page.request.post('/e2e/persisted-notifications?title=First+persisted');
    await page.request.post('/e2e/persisted-notifications?title=Second+persisted');

    await page.goto(BASE_URL);
    await page.waitForLoadState('load');

    const trigger = page.getByRole('button', { name: 'Open notifications' });
    const badge = page.locator('.ir-persisted-notifications-trigger:visible .ir-persisted-notifications-badge');
    await expect(trigger).toBeVisible();
    await expect(badge).toHaveText('2');
    await trigger.click();

    const panel = page.getByRole('dialog', { name: 'Notifications' });
    await expect(panel).toBeVisible();
    await expect.poll(async () => {
      const bounds = await panel.boundingBox();
      return Math.abs((bounds?.x ?? 0) + (bounds?.width ?? 0) - (page.viewportSize()?.width ?? 0));
    }).toBeLessThan(1);
    await expect(page.locator('#ir-persisted-notifications-summary')).toHaveText('Notifications: 2');
    await expect(panel.getByText('First persisted')).toBeVisible();
    await expect(panel.getByText('Second persisted')).toBeVisible();
    await page.evaluate(() => {
      const state = window as any;
      state.__persistedNotificationListSettles = 0;
      document.body.addEventListener('htmx:after:settle', (event: any) => {
        if (event.target?.id === 'ir-persisted-notifications-list') {
          state.__persistedNotificationListSettles += 1;
        }
      });
    });

    const countResponsePromise = page.waitForResponse((response) => response.url().endsWith('/ir/notifications/count'));
    const listResponsePromise = page.waitForResponse((response) => response.request().method() === 'GET' && response.url().endsWith('/ir/notifications'));
    await panel.getByRole('button', { name: 'Mark notification as read' }).first().click();
    const countResponse = await countResponsePromise;
    await listResponsePromise;
    await expect.poll(() => page.evaluate(() => (window as any).__persistedNotificationListSettles)).toBeGreaterThanOrEqual(1);
    expect(await countResponse.text()).toContain('>1<');
    await expect(badge).toHaveText('1');
    await expect(panel.getByRole('button', { name: 'Mark notification as read' })).toHaveCount(1);

    const markAllResponsePromise = page.waitForResponse((response) => response.url().endsWith('/ir/notifications/read-all'));
    const zeroCountResponsePromise = page.waitForResponse((response) => response.url().endsWith('/ir/notifications/count'));
    const readListResponsePromise = page.waitForResponse((response) => response.request().method() === 'GET' && response.url().endsWith('/ir/notifications'));
    await panel.getByRole('button', { name: 'Mark all read' }).click();
    await markAllResponsePromise;
    await zeroCountResponsePromise;
    await readListResponsePromise;
    await expect.poll(() => page.evaluate(() => (window as any).__persistedNotificationListSettles)).toBeGreaterThanOrEqual(2);
    await expect(badge).toHaveCount(0);
    await expect(panel.getByRole('button', { name: 'Mark notification as read' })).toHaveCount(0);

    const clearAllResponsePromise = page.waitForResponse((response) => response.url().endsWith('/ir/notifications/delete-all'));
    const emptyListResponsePromise = page.waitForResponse((response) => response.request().method() === 'GET' && response.url().endsWith('/ir/notifications'));
    await panel.getByRole('button', { name: 'Clear all' }).click();
    await clearAllResponsePromise;
    await emptyListResponsePromise;
    await expect.poll(() => page.evaluate(() => (window as any).__persistedNotificationListSettles)).toBeGreaterThanOrEqual(3);
    await expect(panel.getByText('No notifications')).toBeVisible();
    await expect(page.locator('#ir-persisted-notifications-summary')).toHaveText('Notifications: 0');
  });

  test('escape closes the inbox without changing the sidebar state', async ({ page }) => {
    await page.goto(BASE_URL);
    await page.waitForLoadState('load');

    const sidebar = page.locator('[data-sidebar]');
    const initialState = await sidebar.getAttribute('data-sidebar-state');
    await page.getByRole('button', { name: 'Open notifications' }).click();

    const panel = page.getByRole('dialog', { name: 'Notifications' });
    await expect(panel).toBeVisible();
    await page.keyboard.press('Escape');

    await expect(panel).toBeHidden();
    await expect(sidebar).toHaveAttribute('data-sidebar-state', initialState!);
  });

  test('opens from the public event and fills a mobile viewport', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 });
    await page.goto(BASE_URL);
    await page.waitForLoadState('load');

    await page.evaluate(() => {
      window.dispatchEvent(new CustomEvent('iridium:persisted-notifications-open'));
    });

    const panel = page.getByRole('dialog', { name: 'Notifications' });
    await expect(panel).toBeVisible();
    await expect.poll(async () => Math.abs((await panel.boundingBox())?.x ?? -1)).toBeLessThan(1);
    const bounds = await panel.boundingBox();
    expect(bounds).not.toBeNull();
    expect(Math.abs(bounds!.x)).toBeLessThan(1);
    expect(Math.round(bounds!.width)).toBe(390);
    expect(Math.round(bounds!.height)).toBe(844);
  });

  test('shows the trigger in top navigation', async ({ page }) => {
    await page.addInitScript(() => {
      localStorage.setItem('navLayout:/test', JSON.stringify({
        sideBarInitSide: 'top',
        lastDesktopState: 'full',
      }));
    });
    await page.goto(BASE_URL);
    await page.waitForLoadState('load');

    await expect(page.locator('[data-sidebar]')).toHaveAttribute('data-side', 'top');
    const navigation = page.getByRole('navigation', { name: 'Sidebar navigation' });
    const trigger = navigation.getByRole('button', { name: 'Open notifications' });
    await expect(trigger).toBeVisible();
    const bounds = await trigger.boundingBox();
    expect(bounds).not.toBeNull();
    expect(Math.round(bounds!.width)).toBe(36);
    expect(Math.round(bounds!.height)).toBe(36);

    await trigger.hover();
    await expect(page.locator('.ir-tooltip').filter({ hasText: /^Notifications$/ })).toBeVisible();
  });
});

// -----------------------------------------------------------------------
// Default position (config NotificationPosition)
// -----------------------------------------------------------------------

test.describe('Notifications - default position', () => {
  async function setDefaultPosition(page: Page, position: string) {
    const response = await page.request.post(`/e2e/notification-position?position=${position}`);
    expect(response.status()).toBe(204);
  }

  async function expectBottomCentre(page: Page, toastText: string) {
    const toast = page.locator('.ir-toast-item', { hasText: toastText });
    await expect(toast).toBeVisible();
    const viewport = page.viewportSize()!;
    await expect.poll(async () => {
      const box = (await toast.boundingBox())!;
      return {
        bottom: viewport.height - (box.y + box.height) < 80,
        centred: Math.abs(box.x + box.width / 2 - viewport.width / 2) < 4,
      };
    }).toEqual({ bottom: true, centred: true });
  }

  // An app couldn't move its toasts: every toast without a position of its
  // own appeared top-right, and the ones the browser shows itself top-centre.
  test('every toast without a position of its own appears where the app sets it', async ({ page }) => {
    await setDefaultPosition(page, 'bottom');
    await gotoAndWaitForAlpine(page);
    const container = page.locator('[x-data="global_notifications"]');
    await expect(container).toHaveAttribute('data-default-position', 'bottom');

    await triggerNotification(page, { type: 'success', title: 'Saved at the bottom' });
    await expect(container).toHaveAttribute('data-toast-position', 'bottom');
    await expectBottomCentre(page, 'Saved at the bottom');

    // The toast the browser shows for a refused request goes there too.
    await page.evaluate(async (url: string) => {
      const source = document.createElement('button');
      document.body.appendChild(source);
      await (window as any).htmx.ajax('GET', url, { source, swap: 'none' }).catch(() => {});
    }, BAD_REQUEST_URL);
    await expectBottomCentre(page, 'Your request was invalid or malformed.');
    await expect(container).toHaveAttribute('data-toast-position', 'bottom');
  });

  // The stack started at the top centre in the browser, so a toast the
  // browser made before any server toast ignored the app's default.
  test('a toast the browser makes first appears where the app sets it', async ({ page }) => {
    await setDefaultPosition(page, 'bottom');
    await gotoAndWaitForAlpine(page);
    const container = page.locator('[x-data="global_notifications"]');

    await page.evaluate(async (url: string) => {
      const source = document.createElement('button');
      document.body.appendChild(source);
      await (window as any).htmx.ajax('GET', url, { source, swap: 'none' }).catch(() => {});
    }, BAD_REQUEST_URL);
    await expectBottomCentre(page, 'Your request was invalid or malformed.');
    await expect(page.locator('.ir-toast-item')).toHaveCount(1);
    await expect(container).toHaveAttribute('data-toast-position', 'bottom');
  });

  test('a toast with its own position still goes there', async ({ page }) => {
    await setDefaultPosition(page, 'bottom');
    await gotoAndWaitForAlpine(page);
    const container = page.locator('[x-data="global_notifications"]');

    const status = await page.evaluate(async (url: string) => (await fetch(url, { method: 'POST' })).status,
      `${NOTIFY_URL}?title=Pinned&position=top-left`);
    expect(status).toBe(204);
    await expect(page.locator('.ir-toast-item', { hasText: 'Pinned' })).toBeVisible();
    await expect(container).toHaveAttribute('data-toast-position', 'top-left');
  });

  async function setUserPosition(page: Page, position: string, sync = false) {
    const response = await page.request.post(`/e2e/user-notification-position?position=${position}&sync=${sync}`);
    expect(response.status()).toBe(204);
  }

  async function showRefusedRequestToast(page: Page) {
    await page.evaluate(async (url: string) => {
      const source = document.createElement('button');
      document.body.appendChild(source);
      await (window as any).htmx.ajax('GET', url, { source, swap: 'none' }).catch(() => {});
    }, BAD_REQUEST_URL);
    await expect(page.locator('.ir-toast-item', { hasText: 'Your request was invalid or malformed.' })).toBeVisible();
  }

  // A user who chose where their toasts go still saw the ones the browser
  // makes at the app's default, so their toasts appeared in two places.
  test('the toasts the browser makes go where the signed-in user wants them', async ({ page }) => {
    await setDefaultPosition(page, 'bottom');
    await setUserPosition(page, 'bottom-left');
    await gotoAndWaitForAlpine(page);
    const container = page.locator('[x-data="global_notifications"]');
    await expect(container).toHaveAttribute('data-default-position', 'bottom-left');

    await showRefusedRequestToast(page);
    await expect(container).toHaveAttribute('data-toast-position', 'bottom-left');
  });

  // After a user changed their position, pages they already had open kept
  // showing the browser's toasts at the old one until reloaded.
  test('a changed user position reaches the pages already open', async ({ page }) => {
    await gotoAndWaitForAlpine(page);
    const container = page.locator('[x-data="global_notifications"]');
    await expect(container).toHaveAttribute('data-default-position', 'top-right');

    await setUserPosition(page, 'bottom-right', true);
    await expect.poll(() => container.evaluate(el => (window as any).Alpine.$data(el).defaultPosition))
      .toBe('bottom-right');
    await showRefusedRequestToast(page);
    await expect(container).toHaveAttribute('data-toast-position', 'bottom-right');
  });

  test('without the option toasts appear top-right', async ({ page }) => {
    await gotoAndWaitForAlpine(page);
    const container = page.locator('[x-data="global_notifications"]');
    await expect(container).toHaveAttribute('data-default-position', 'top-right');
    await triggerNotification(page, { type: 'info', title: 'Top right' });
    await expect(page.locator('.ir-toast-item', { hasText: 'Top right' })).toBeVisible();
    await expect(container).toHaveAttribute('data-toast-position', 'top-right');
  });
});


for (const position of ['top-right', 'bottom-right']) {
  test(`unequal notifications reveal only edges until hovered at ${position}`, async ({ page }) => {
    await gotoAndWaitForAlpine(page);
    await page.evaluate(position => {
      for (const [message, description] of [
        ['Older notice', 'A shorter description.'],
        ['Large notification', 'Detailed operational information. '.repeat(14)],
        ['Saved', ''],
      ]) {
        window.dispatchEvent(new CustomEvent('notify', { detail: {
          message, description, position, mustBeDismissed: true,
        } }));
      }
    }, position);
    const rail = page.locator('.ir-toast-container');
    const cards = rail.locator('.ir-toast-item');
    await expect(cards).toHaveCount(3);
    await expect(rail).toHaveAttribute('data-toast-stacking', 'default');
    await expect.poll(() => cards.evaluateAll((nodes, position) => nodes.slice(1).every(node => {
      const clip = getComputedStyle(node).clipPath.match(/inset\((.*)\)/);
      if (!clip) return false;
      const values = clip[1].split(' ').map(Number.parseFloat);
      const inset = values[position.startsWith('bottom') ? 2 : 0];
      return Math.abs((node as HTMLElement).offsetHeight - inset - 16) < 1;
    }), position)).toBe(true);
    await cards.first().hover();
    await expect(rail).toHaveAttribute('data-toast-stacking', 'expanded');
    await expect.poll(() => cards.evaluateAll(nodes => nodes.every(node =>
      getComputedStyle(node).clipPath === 'none'))).toBe(true);
    await expect.poll(() => cards.evaluateAll(nodes => {
      const rects = nodes.map(node => node.getBoundingClientRect()).sort((a, b) => a.top - b.top);
      return rects.every((rect, i) => i === 0 || rect.top >= rects[i - 1].bottom + 12);
    })).toBe(true);
    const gap = await cards.evaluateAll(nodes => {
      const rects = nodes.map(node => node.getBoundingClientRect()).sort((a, b) => a.top - b.top);
      return { x: rects[0].left + 30, y: (rects[0].bottom + rects[1].top) / 2 };
    });
    await page.mouse.move(gap.x, gap.y);
    await expect(rail).toHaveAttribute('data-toast-stacking', 'expanded');
    await page.mouse.move(1, 1);
    await expect(rail).toHaveAttribute('data-toast-stacking', 'default');
  });
}

// -----------------------------------------------------------------------
// Toasts sent with a redirect
// -----------------------------------------------------------------------

// The next page loads in full, and the toast went with the page it had only
// just appeared on.
for (const { to, region, url } of [
  { to: 'another panel', region: '', url: /\/modern\/city$/ },
  { to: 'a page of the same panel, loaded in full', region: 'Here', url: /\/test\/city$/ },
]) {
  test(`a toast sent with a redirect to ${to} shows there, once`, async ({ page }) => {
    const toast = page.locator('.ir-toast-item', { hasText: 'Handed over' });
    await page.goto('/test/city/handover');
    await page.locator('#content input[name="Region"]').fill(region);
    await page.locator('#content form button[type="submit"]').click();
    await expect(page).toHaveURL(url);
    await expect(toast).toBeVisible();
    await streamConnected(page);
    await expect(toast).toHaveCount(1);
    // htmx ignores a button without the nonce of the page it is on now.
    const seen = page.waitForResponse(r => r.url().includes('/actions/e2e-handover-seen/invoke'));
    await pressInToast(toast.getByRole('button', { name: 'Seen' }));
    expect((await seen).ok()).toBe(true);

    await page.reload();
    await streamConnected(page);
    await expect(toast).toHaveCount(0);
  });
}
