import type { Locator } from '@playwright/test';

/**
 * Waits until the toast that holds an element has slid in.
 *
 * A toast comes in from past the edge of the window, and on a busy machine it
 * starts late. Until then only the edge of its last button is on the screen.
 * Playwright takes that for a button at rest and presses the edge, the page
 * behind it gets the press, and the test goes on as if the button had it.
 */
export async function slidIn(target: Locator) {
  await target.evaluate(element => Promise.allSettled(
    element.closest('.ir-toast-item')!.getAnimations({ subtree: true }).map(slide => slide.finished)));
}

/** Presses something in a toast that may have only just appeared. */
export async function pressInToast(target: Locator) {
  await slidIn(target);
  await target.click();
}
