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

  // The form's spinner sits in its own footer, which a wizard hides, so a
  // wizard's save showed no spinner at all.
  test('the wizard\'s Submit shows a spinner while it saves', async ({ page }) => {
    await page.route('**/form/action**', async route => {
      await new Promise(resolve => setTimeout(resolve, 1500));
      await route.continue();
    });
    await gotoWizard(page);
    const next = page.locator('.ir-wizard-btn-next');
    await next.click();
    await next.click();
    const submit = page.locator('.ir-wizard-btn-submit');
    await submit.click();
    await expect(submit.locator('.ir-form-submit-indicator')).toBeVisible();
    await expect(submit.locator('.ir-form-submit-indicator')).toHaveCSS('opacity', '1');
  });

  // The wizard's Submit said "Submit" whatever the form's SubmitLabel.
  test('the wizard\'s Submit carries the form\'s label', async ({ page }) => {
    await gotoWizard(page);
    const next = page.locator('.ir-wizard-btn-next');
    await next.click();
    await next.click();
    await expect(page.locator('.ir-wizard-btn-submit')).toHaveText('Create city');
  });

  // With Back hidden on the first step, Next was the footer's only item, and
  // the footer's justify-between put it on the left.
  test('Next sits on the right on the first step, and Back on the left after it', async ({ page }) => {
    await gotoWizard(page);
    const footer = (await page.locator('.ir-wizard-footer').boundingBox())!;
    const next = page.locator('.ir-wizard-btn-next');
    const first = (await next.boundingBox())!;
    expect(Math.abs((footer.x + footer.width) - (first.x + first.width))).toBeLessThan(2);

    await next.click();
    const back = page.locator('.ir-wizard-btn-back');
    await expect(back).toBeVisible();
    const backBox = (await back.boundingBox())!;
    expect(Math.abs(backBox.x - footer.x)).toBeLessThan(2);
    const second = (await next.boundingBox())!;
    expect(Math.abs((footer.x + footer.width) - (second.x + second.width))).toBeLessThan(2);
  });

  // Enter in a field of an early step posted the whole form through the
  // wizard's Submit, the form's default button even while hidden.
  test('Enter in an early step moves on instead of submitting', async ({ page }) => {
    await gotoWizard(page);
    const posts: string[] = [];
    page.on('request', request => {
      if (request.method() === 'POST' && request.url().includes('/form/action')) posts.push(request.url());
    });
    const name = page.locator('input[name="Name"]');
    await name.fill('Calgary');
    await name.press('Enter');
    await expect(page.locator('.ir-wizard-step-content[data-step-index="1"]')).toBeVisible();
    await page.waitForTimeout(300);
    expect(posts).toEqual([]);
  });

  // A guided wizard's markers had no click handler, so a step already
  // visited couldn't be reopened from its marker, and no marker answered
  // the keyboard.
  test('a visited step\'s marker reopens it, by mouse and keyboard; one ahead stays locked', async ({ page }) => {
    await gotoWizard(page);
    const step = (i: number) => page.locator(`.ir-wizard-step-content[data-step-index="${i}"]`);
    const marker = (i: number) => page.locator(`.ir-wizard-step-marker[data-step-index="${i}"]`);
    await page.locator('.ir-wizard-btn-next').click();
    await expect(step(1)).toBeVisible();

    await marker(0).click();
    await expect(step(0)).toBeVisible();

    await expect(marker(2)).toHaveAttribute('aria-disabled', 'true');
    await marker(2).focus();
    await page.keyboard.press('Enter');
    await expect(step(0)).toBeVisible();

    await marker(1).focus();
    await page.keyboard.press(' ');
    await expect(step(1)).toBeVisible();
  });
});
