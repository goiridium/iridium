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

  // The wrapper's component was set up without a clear control, so it never
  // read the value: the control stayed hidden until the user typed.
  test('a clearable input that already holds a value shows its clear control once enabled', async ({ page }) => {
    await page.goto('/test/city/clearable');
    await page.waitForFunction(() => (window as any).Alpine !== undefined && (window as any).htmx !== undefined);
    const description = page.locator('input[name="Description"]');
    await expect(description).toBeDisabled();
    await expect(description).toHaveValue('Harbour view');

    const live = page.waitForResponse(response => response.url().includes('/form/live'));
    await page.locator('input[name="Featured"][role="switch"]').click();
    await live;
    await expect(description).toBeEnabled();

    const clear = description.locator('xpath=ancestor::div[contains(@class, "ir-input-wrapper")]').locator('.ir-input-clear');
    await expect(clear).toBeVisible();
    await clear.click();
    await expect(description).toHaveValue('');
  });

  // The server never renders a password back, and form state restored the
  // live response's empty value after the morph, wiping what the user typed.
  test('a password the user typed survives a live update', async ({ page }) => {
    await page.goto('/test/city/live-password');
    await page.waitForFunction(() => (window as any).Alpine !== undefined && (window as any).htmx !== undefined);
    const form = page.locator('form[data-iridium-state-revision]');
    const password = page.locator('input[name="Notes"]');
    await password.fill('s3cret');
    const revision = await form.getAttribute('data-iridium-state-revision');

    const live = page.waitForResponse(response => response.url().includes('/form/live'));
    await page.locator('input[name="Name"]').fill('Edmonton');
    await live;
    await expect(form).not.toHaveAttribute('data-iridium-state-revision', revision!);
    // Form state restores accepted values again after Alpine's settle pass.
    await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));

    await expect(password).toHaveValue('s3cret');
    expect(await password.getAttribute('value')).toBeNull();
  });
});
