import type { Page } from '@playwright/test';
import { test, expect } from '../fixtures';
import { gotoForm, waitForIdle } from '../support/live_form';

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

  // A disabled select is rendered without the placeholder's x-if template.
  // The morph then matched the label's template with the placeholder's, so
  // the box went blank and stayed blank once the select was enabled again.
  test('selects keep their labels when a live update disables and enables them', async ({ page }) => {
    await gotoForm(page, '/test/city/locking');
    const size = page.locator('.ir-field-wrapper:has([name="Notes"]) .ir-select-trigger');
    const sizes = page.locator('.ir-field-wrapper:has([name="Tags"]) .ir-select-trigger');
    await expect(size).toHaveText('Small');

    for (const state of ['disabled', 'open', 'readonly', 'disabled', 'open']) {
      await chooseState(page, state);
      await expect(size).toHaveText('Small');
      await expect(sizes.locator('[data-select-badge]')).toHaveText(['Small', 'Large']);
      // Only an open select offers to remove a choice.
      await expect(sizes.locator('[data-select-clear-item]')).toHaveCount(state === 'open' ? 2 : 0);
    }

    await size.click();
    await page.getByRole('option', { name: 'Large' }).click();
    await expect(size).toHaveText('Large');
  });

  // The form still sent the password, and the server refused it as a change
  // to a read-only field, with every request after that.
  test('a password typed before its field became read-only does not stop the form', async ({ page }) => {
    await gotoForm(page, '/test/city/locking');
    const password = page.locator('input[name="DataFile"]');
    await password.fill('s3cret');
    await chooseState(page, 'readonly');
    await expect(password).toHaveAttribute('readonly');
    await chooseState(page, 'open');
    await expect(password).not.toHaveAttribute('readonly');
    await expect(password).toHaveValue('s3cret');
  });

  // Browsers ignore readonly on a slider. It moved with the mouse and the arrow
  // keys, and the save was refused: "This form can no longer be continued".
  test('a read-only slider stays where it is, and the form can be saved', async ({ page }) => {
    await gotoForm(page, '/test/city/locking');
    const slider = page.getByRole('slider', { name: 'Loudness' });
    const shown = page.locator('.ir-range:has([name="ArchivedPopulation"]) [x-text="val"]');
    const clickAt = async (share: number) => {
      await slider.scrollIntoViewIfNeeded();
      const box = (await slider.boundingBox())!;
      await page.mouse.click(box.x + box.width * share, box.y + box.height / 2);
    };
    await slider.press('ArrowRight');
    await expect(slider).toHaveValue('41');

    await chooseState(page, 'readonly');
    for (const key of ['ArrowRight', 'End', 'Home']) await slider.press(key);
    await expect(slider).toHaveValue('41');
    await clickAt(0.9);
    await expect(slider).toHaveValue('41');
    await expect(shown).toHaveText('41');
    await expect(slider).toHaveAttribute('aria-readonly', 'true');

    await chooseState(page, 'open');
    await expect(slider).not.toHaveAttribute('aria-readonly');
    await clickAt(0.5);
    await expect(slider).toHaveValue('50');
    await expect(shown).toHaveText('50');

    await chooseState(page, 'readonly');
    await slider.press('ArrowRight');
    const saved = page.waitForResponse(response => response.request().method() === 'POST' && !response.url().includes('/form/live'));
    await page.locator('main form button[type="submit"]').click();
    expect((await saved).status()).toBe(200);
    await expect(page.getByText('can no longer be continued')).toHaveCount(0);
  });

  // A read-only box is filled, or it looks like one to type in. Its text isn't
  // faded as a disabled one's is, and its badges don't vanish into the fill.
  for (const scheme of ['light', 'dark'] as const) {
    test(`a read-only field doesn't look like one to edit, in ${scheme}`, async ({ page }) => {
      await page.emulateMedia({ colorScheme: scheme });
      await gotoForm(page, '/test/city/locking');
      const boxes = page.locator('.ir-field-wrapper').locator('.ir-input:not([type="checkbox"]):visible, .ir-select-trigger:visible');
      const looks = () => boxes.evaluateAll(elements => elements.map(element => {
        const { backgroundColor, color, opacity } = getComputedStyle(element);
        return { backgroundColor, color, opacity };
      }));
      const open = await looks();
      expect(open.length).toBe(5);

      await chooseState(page, 'readonly');
      const readOnly = await looks();
      expect(readOnly.length).toBe(open.length);
      for (const [index, look] of readOnly.entries()) {
        expect(look.backgroundColor).not.toBe(open[index].backgroundColor);
        expect({ color: look.color, opacity: look.opacity }).toEqual({ color: open[index].color, opacity: '1' });
      }
      const pageColour = await page.locator('body').evaluate(body => getComputedStyle(body).backgroundColor);
      await expect(page.locator('.ir-select-trigger [data-select-badge]:visible').first()).toHaveCSS('background-color', pageColour);

      await chooseState(page, 'open');
      expect(await looks()).toEqual(open);
    });
  }
});

// Chooses what the other fields are, and waits for the answer.
async function chooseState(page: Page, state: string) {
  const live = page.waitForResponse(response => response.url().includes('/form/live'));
  await page.locator(`label:has(input[name="Region"][value="${state}"])`).click();
  expect((await live).status()).toBe(200);
  await waitForIdle(page, 'form', 0);
}
