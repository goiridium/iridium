import { test, expect, Page } from '../fixtures';

/**
 * Tooltip E2E tests: a field's help tooltip inside a modal, and tooltips on a
 * touch screen.
 */

const MODAL_TOOLTIP_URL = '/test/city/modal-tooltip';

async function openTooltipModal(page: Page, { tap = false } = {}) {
  await page.goto(MODAL_TOOLTIP_URL);
  await page.waitForLoadState('load');
  const row = page.locator('table tbody tr').first();
  await expect(row).toBeVisible();
  if (tap) await row.tap();
  else await row.click();

  const modal = page.locator('#global-modal');
  await expect(modal).toHaveClass(/pointer-events-auto/);
  const icon = modal.locator('.ir-tooltip-icon');
  await expect(icon).toBeVisible();
  return { modal, icon };
}

function fieldTooltip(page: Page) {
  return page.locator('.ir-tooltip', { hasText: 'Describe the city' });
}

// How far the dialog's content reaches past its edges, which shows as scrollbars.
function dialogOverflow(page: Page) {
  return page.locator('.ir-modal-dialog').evaluate(dialog => ({
    x: dialog.scrollWidth - dialog.clientWidth,
    y: dialog.scrollHeight - dialog.clientHeight,
  }));
}

test.describe('Tooltips in a modal', () => {
  // A field's tooltip rendered inside its label. In a modal, which scrolls,
  // long help text was cut off at the dialog's edge and gave it scrollbars.
  test('a long field tooltip opens outside the dialog, whole and without scrollbars', async ({ page }) => {
    const { icon } = await openTooltipModal(page);
    await icon.hover();
    const tooltip = fieldTooltip(page);
    await expect(tooltip).toBeVisible();

    await expect.poll(() => dialogOverflow(page)).toEqual({ x: 0, y: 0 });
    await expect.poll(async () => {
      const box = (await tooltip.boundingBox())!;
      const viewport = page.viewportSize()!;
      return box.x >= 0 && box.y >= 0
        && box.x + box.width <= viewport.width && box.y + box.height <= viewport.height;
    }).toBe(true);
  });

  test('the pointer can rest on a field tooltip, and a click on it keeps the modal open', async ({ page }) => {
    const { modal, icon } = await openTooltipModal(page);
    await icon.hover();
    const tooltip = fieldTooltip(page);
    await expect(tooltip).toBeVisible();

    const box = (await tooltip.boundingBox())!;
    await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2, { steps: 4 });
    await page.waitForTimeout(400);
    await expect(tooltip).toBeVisible();

    await page.mouse.click(box.x + box.width / 2, box.y + box.height / 2);
    await expect(modal).toHaveClass(/pointer-events-auto/);
  });
});

test.describe('Tooltips on a touch screen', () => {
  test.use({ hasTouch: true, isMobile: true, viewport: { width: 393, height: 727 } });

  // A tap on a field's info icon went through to the label, which focused the
  // field (on a phone, opening the keyboard) and closed the tooltip at once.
  test('a tap opens and closes a field tooltip without focusing the field', async ({ page }) => {
    const { modal, icon } = await openTooltipModal(page, { tap: true });
    const tooltip = fieldTooltip(page);

    await icon.tap();
    await expect(tooltip).toHaveAttribute('data-state', 'open');
    await expect(modal.locator('input[name="Description"]')).not.toBeFocused();

    // Placed beside its icon, not over it.
    await expect.poll(async () => {
      const iconBox = (await icon.boundingBox())!;
      const tipBox = (await tooltip.boundingBox())!;
      return tipBox.y + tipBox.height <= iconBox.y || tipBox.y >= iconBox.y + iconBox.height;
    }).toBe(true);

    await icon.tap();
    await expect(tooltip).toHaveCount(0);

    // A tap elsewhere in the dialog, in its padding below the form.
    await icon.tap();
    await expect(tooltip).toHaveAttribute('data-state', 'open');
    const dialog = (await modal.locator('.ir-modal-dialog').boundingBox())!;
    await page.touchscreen.tap(dialog.x + dialog.width / 2, dialog.y + dialog.height - 8);
    await expect(tooltip).toHaveCount(0);
    await expect(modal).toHaveClass(/pointer-events-auto/);
  });

  test('a field tooltip fits a narrow phone screen', async ({ page }) => {
    await page.setViewportSize({ width: 320, height: 568 });
    const { icon } = await openTooltipModal(page, { tap: true });
    await icon.tap();
    const tooltip = fieldTooltip(page);
    await expect(tooltip).toHaveAttribute('data-state', 'open');

    await expect.poll(async () => {
      const box = (await tooltip.boundingBox())!;
      return box.x >= 0 && box.y >= 0 && box.x + box.width <= 320 && box.y + box.height <= 568;
    }).toBe(true);
  });

  // A tap on a button with a tooltip showed the tooltip after its delay and
  // left it up until the next tap somewhere else.
  test('a tap on a button leaves its tooltip closed', async ({ page }) => {
    await page.goto('/test/city/paged-actions');
    await page.waitForLoadState('load');
    const button = page.getByRole('button', { name: 'Inspect' }).first();
    await expect(button).toBeVisible();

    await button.tap();
    await page.waitForTimeout(900);
    await expect(page.locator('.ir-tooltip', { hasText: 'Inspect this city' })).toHaveCount(0);
  });
});
