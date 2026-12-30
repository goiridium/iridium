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

  // On a phone, one line has less than a circle's width for each of twelve
  // steps, so their markers take two.
  test('the markers of many steps never cover one another', async ({ page }) => {
    await page.setViewportSize({ width: 375, height: 700 });
    await page.goto('/test/city');
    const circles = async (steps: number) => {
      const markers = Array.from({ length: steps }, (_, i) => `<li class="ir-wizard-step-marker">
        <span class="ir-wizard-step-circle">${i + 1}</span>
        <span class="ir-wizard-step-text"><span class="ir-wizard-step-label">Shipping address ${i + 1}</span></span></li>`);
      await page.setContent(`<!doctype html><html><head>
        <link rel="stylesheet" href="/static/assets/css/ir-theme.css">
        <link rel="stylesheet" href="/static/assets/css/iridium.css">
        </head><body><div class="ir-wizard"><nav class="ir-wizard-nav"><ol class="ir-wizard-steps">${markers.join('')}</ol></nav></div></body></html>`);
      return page.locator('.ir-wizard-step-circle').evaluateAll(all => all.map(circle => {
        const { left, right, top, bottom } = circle.getBoundingClientRect();
        return { left, right, top, bottom };
      }));
    };

    const many = await circles(12);
    many.forEach((a, i) => many.slice(i + 1).forEach((b, j) => {
      const apart = a.right <= b.left || b.right <= a.left || a.bottom <= b.top || b.bottom <= a.top;
      expect(apart, `circles ${i + 1} and ${i + j + 2}`).toBe(true);
    }));
    expect(await page.evaluate(() => document.documentElement.scrollWidth), 'the page stays as wide as the phone').toBe(375);

    const few = await circles(5);
    expect(new Set(few.map(circle => circle.top)).size, 'five fit on one line').toBe(1);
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
