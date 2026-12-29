import type { Page } from '@playwright/test';

/**
 * Helpers for a browser with several tabs open. Headless Chromium reports
 * every page as visible, so a test switches its pages to hidden and back the
 * way the browser does for background tabs.
 */

/** Lets setHidden hide the page; call it before the page loads. */
export async function emulateVisibility(page: Page) {
  await page.addInitScript(() => {
    Object.defineProperty(Document.prototype, 'visibilityState', {
      configurable: true,
      get() { return (window as any).__iridiumHidden ? 'hidden' : 'visible'; },
    });
  });
}

export async function setHidden(page: Page, hidden: boolean) {
  await page.evaluate(value => {
    (window as any).__iridiumHidden = value;
    document.dispatchEvent(new Event('visibilitychange'));
  }, hidden);
}

/** Waits for the page's event stream to be open. */
export async function streamConnected(page: Page, timeout = 5_000) {
  await page.waitForFunction(() => {
    const root = document.querySelector('[x-data="global_sse"]');
    return (window as any).Alpine?.$data?.(root)?.connected === true;
  }, undefined, { timeout });
}
