import { test, expect, Page } from '../fixtures';

/**
 * The wizard layout: a guided three-step wizard on a create form
 * (test/e2e/server/resources/city_wizard.go).
 */
async function gotoWizard(page: Page) {
  await page.goto('/test/city/wizard');
  await page.waitForFunction(() => (window as any).Alpine !== undefined && (window as any).htmx !== undefined);
  await expect(page.locator('.ir-wizard-step-content[data-step-index="0"]')).toBeVisible();
}

test.describe('Wizard', () => {
  // The stylesheet's rule for hiding the form's own footer under a wizard
  // matched no element, so the last step showed two Submit buttons.
  test('the last step shows one Submit, the wizard\'s', async ({ page }) => {
    await gotoWizard(page);
    const next = page.locator('.ir-wizard-btn-next');
    await next.click();
    await next.click();
    await expect(page.locator('.ir-wizard-step-content[data-step-index="2"]')).toBeVisible();
    const submits = page.locator('form button[type="submit"]:visible');
    await expect(submits).toHaveCount(1);
    await expect(submits.first()).toHaveClass(/ir-wizard-btn-submit/);
  });
});
