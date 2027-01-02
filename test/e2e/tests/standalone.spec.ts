import { test, expect } from '../fixtures';

/**
 * Standalone pages render without the panel's chrome, with the default view.
 */
test.describe('Standalone pages', () => {
  // A standalone page had no notification stream and no #content: a toast
  // sent from its form never showed, and the form's reload after a save
  // failed with "htmx Target not found".
  test('a standalone form shows its toast and reloads after a save', async ({ page }) => {
    await page.goto('/test/contact');
    await page.waitForFunction(() => {
      const root = document.querySelector('[x-data="global_sse"]');
      const alpine = (window as any).Alpine;
      return root !== null && alpine?.$data?.(root)?.connected === true;
    }, undefined, { timeout: 15_000 });
    await expect(page.locator('[data-sidebar]')).toHaveCount(0);

    await page.locator('input[name="Name"]').fill('Ada');
    const reload = page.waitForResponse(response =>
      new URL(response.url()).pathname === '/test/contact' && response.request().method() === 'GET',
    );
    await page.locator('#content button[type="submit"]').click();
    const reloaded = await reload;
    expect(await reloaded.text()).not.toContain('<html');

    // It comes in the response and over the stream, and shows once.
    await expect(page.locator('.ir-toast-item', { hasText: 'Message received' })).toBeVisible();
    await page.waitForTimeout(300);
    await expect(page.locator('.ir-toast-item', { hasText: 'Message received' })).toHaveCount(1);
    await expect(page.locator('#content input[name="Name"]')).toBeVisible();
    await expect(page.locator('#content #content')).toHaveCount(0);
  });

  // The toast travelled over the notification stream alone: sent while the
  // page's stream was still opening, or down, it was lost, and a refused
  // sign-in looked as if nothing had happened.
  test('a form shows its toast while the notification stream is down', async ({ page }) => {
    await page.route('**/ir/sse', () => { /* never answered */ });
    await page.goto('/test/contact');
    await page.locator('input[name="Name"]').fill('Ada');
    await page.locator('#content button[type="submit"]').click();
    await expect(page.locator('.ir-toast-item', { hasText: 'Message received' })).toBeVisible();
  });

  // The actions of a standalone table answered 404, and the page had neither
  // dialog of a panel: the one a form opens in, and the one that asks first.
  test('a standalone table runs its actions, in their dialogs', async ({ page }) => {
    await page.goto('/test/notes');
    const row = (title: string) => page.locator('#content tbody tr', { hasText: title });
    await row('Welcome').getByRole('button', { name: 'Rename' }).click();
    const title = page.locator('#modal-content input[name="Title"]');
    await expect(title).toHaveValue('Welcome');
    await title.fill('House rules');
    await page.locator('#modal-content button[type="submit"]').click();
    await expect(title).toHaveCount(0);
    await expect(row('House rules')).toBeVisible();

    await row('House rules').getByRole('button', { name: 'Pin' }).click();
    const asked = page.locator('dialog[open]');
    await expect(asked).toContainText('Pin?');
    await asked.getByRole('button', { name: 'Pin' }).click();
    await expect(page.locator('.ir-toast-item', { hasText: 'House rules is pinned' })).toBeVisible();
  });

  // The body is held to the window's height for the panel, which scrolls
  // inside itself. A standalone page has nothing that does, so whatever didn't
  // fit (the end of a long form, a sign-in button on a phone held sideways)
  // was cut off and couldn't be scrolled to.
  test('a standalone page taller than the window scrolls to its end', async ({ page }) => {
    await page.setViewportSize({ width: 640, height: 110 });
    await page.goto('/test/contact');
    const submit = page.locator('#content button[type="submit"]');
    await expect(submit).not.toBeInViewport();

    await page.mouse.move(320, 50);
    await page.mouse.wheel(0, 2000);
    await expect(submit).toBeInViewport({ ratio: 1 });
  });
});
