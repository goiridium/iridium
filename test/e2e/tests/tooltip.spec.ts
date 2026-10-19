import { test, expect, Page } from '../fixtures';

/**
 * Tooltip E2E tests: a field's help tooltip inside a modal.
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
