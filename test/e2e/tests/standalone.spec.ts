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

    await expect(page.locator('.ir-toast-item', { hasText: 'Message received' })).toBeVisible();
    await expect(page.locator('#content input[name="Name"]')).toBeVisible();
    await expect(page.locator('#content #content')).toHaveCount(0);
  });
});
