import { test, expect } from '../fixtures';

/**
 * A live update that turns on a field's controls morphs the field in place.
 * The shared fixture fails a test on an uncaught error.
 */
test.describe('Live controls', () => {
  // A disabled clearable input's wrapper was x-data="{ show: false }"; the
  // live update that enabled it gave the kept wrapper x-data="global_input",
  // which Alpine never set up, so the clear control threw "hasValue" errors.
  test('a clearable input enabled by a live update clears', async ({ page }) => {
    await page.goto('/test/city/clearable');
    await page.waitForFunction(() => (window as any).Alpine !== undefined && (window as any).htmx !== undefined);
    const notes = page.locator('input[name="Notes"]');
    await expect(notes).toBeDisabled();

    const live = page.waitForResponse(response => response.url().includes('/form/live'));
    await page.locator('input[name="Featured"][role="switch"]').click();
    await live;
    await expect(notes).toBeEnabled();

    await notes.fill('Harbour view');
    const clear = notes.locator('xpath=ancestor::div[contains(@class, "ir-input-wrapper")]').locator('.ir-input-clear');
    await expect(clear).toBeVisible();
    await clear.click();
    await expect(notes).toHaveValue('');
    await expect(clear).toBeHidden();
  });
});
