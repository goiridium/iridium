import { test, expect, Page } from '../fixtures';

/**
 * Tooltip E2E tests: a field's help tooltip inside a modal, a row menu's items'
 * tooltips, and tooltips on a touch screen.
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
  // The dialog slides up as it opens. A tooltip shown before it is in place
  // may open above its icon and then have room only below it.
  await expect(modal.locator('.ir-modal-dialog')).toHaveCSS('scale', 'none');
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

const MENU_TOOLTIP_URL = '/test/city/menu-tooltip';

// Opens the first row's menu, at the right edge of the window, and rests the
// pointer on one of its items.
async function hoverMenuItem(page: Page, name: string) {
  await page.goto(MENU_TOOLTIP_URL);
  await page.waitForSelector('table tbody tr', { state: 'visible' });
  await page.locator('table tbody tr').first().getByRole('button', { name: 'Row actions' }).click();
  const item = page.locator('.ir-table-context-menu').getByRole('menuitem', { name, exact: true });
  await expect(item).toBeVisible();
  await item.hover();
  const wrapper = page.locator('.ir-menu-action-tooltip-wrapper', { has: page.getByRole('menuitem', { name, exact: true }) });
  const tooltip = wrapper.locator('.ir-tooltip');
  await expect(tooltip).toBeVisible();
  return tooltip;
}

// Whether the whole tooltip is inside the window, once it has settled, and
// nothing cuts off its far corner.
async function expectInsideWindow(page: Page, tooltip: ReturnType<Page['locator']>) {
  const { width, height } = page.viewportSize()!;
  await expect.poll(async () => {
    const box = await tooltip.boundingBox();
    if (!box || box.x < 0 || box.y < 0 || box.x + box.width > width || box.y + box.height > height) return false;
    return tooltip.evaluate((el: HTMLElement) => {
      // The pointer passes through a tooltip, so hit testing finds it only
      // while it is made to take the pointer.
      el.style.pointerEvents = 'auto';
      const rect = el.getBoundingClientRect();
      const onTop = el.contains(document.elementFromPoint(rect.right - 4, rect.bottom - 4));
      el.style.pointerEvents = '';
      return onTop;
    });
  }).toBe(true);
}

test.describe('Tooltips in a menu', () => {
  // A menu item's tooltip was placed inside the menu, which scrolls, so it
  // lined up with the narrow menu and ran off the right edge of the window.
  test("a menu item's tooltip opens whole inside the window", async ({ page }) => {
    const tooltip = await hoverMenuItem(page, 'Pin');
    await expectInsideWindow(page, tooltip);
  });

  // In a short window, as at 400% zoom, it ran off the top or the bottom.
  test("a menu item's tooltip fits a short window", async ({ page }) => {
    await page.setViewportSize({ width: 320, height: 256 });
    const tooltip = await hoverMenuItem(page, 'Share');
    await expectInsideWindow(page, tooltip);
  });

  // A menu item's tooltip covers the items beside it. A quick move onto one
  // landed on the tooltip, which kept its own item hovered and itself open,
  // so the item beneath couldn't be reached.
  test("a quick move reaches the item a menu item's tooltip covers", async ({ page }) => {
    const tooltip = await hoverMenuItem(page, 'Share');
    const tip = (await tooltip.boundingBox())!;
    let covered: { name: string; x: number; y: number } | null = null;
    for (const name of ['Pin', 'Archive']) {
      const box = (await page.locator('.ir-table-context-menu').getByRole('menuitem', { name, exact: true }).boundingBox())!;
      const [x, y] = [box.x + box.width / 2, box.y + box.height / 2];
      if (x > tip.x && x < tip.x + tip.width && y > tip.y && y < tip.y + tip.height) covered = { name, x, y };
    }
    expect(covered, "Share's tooltip covers Pin or Archive").not.toBeNull();
    // One move, as a quick one is.
    await page.mouse.move(covered!.x, covered!.y);
    await expect(tooltip).toBeHidden();
    const reached = page.locator('.ir-menu-action-tooltip-wrapper', { has: page.getByRole('menuitem', { name: covered!.name, exact: true }) });
    await expect(reached.locator('.ir-tooltip')).toBeVisible();
  });

  test("a menu item's tooltip closes with its menu", async ({ page }) => {
    const tooltip = await hoverMenuItem(page, 'Pin');
    await page.keyboard.press('Escape');
    await expect(page.locator('.ir-table-context-menu').getByRole('menuitem', { name: 'Pin', exact: true })).toBeHidden();
    await expect(tooltip).toBeHidden();
    await expect(page.locator('.ir-tooltip:visible', { hasText: 'Describe the city' })).toHaveCount(0);
  });
});

test.describe("A table's active filters", () => {
  // Their tooltips open beside them, in the page. One fixed to the window, as
  // a menu item's is, landed up and to the left of its label, by as far as the
  // table is from the window's corner.
  test("the label's tooltip opens just above it", async ({ page }) => {
    await page.goto('/test/city/modal');
    // A sort shows the active filters, with their label.
    await page.locator('.ir-table th', { hasText: 'Name' }).first().click();
    const label = page.locator('.ir-active-filters-label');
    await expect(label).toBeVisible();
    // The bar slides open; the pointer goes to the label once it's in place.
    const bar = page.locator('.ir-active-filters-container').first();
    await expect.poll(() => bar.evaluate(element => {
      const wrapper = element.parentElement!;
      const open = Math.abs(wrapper.getBoundingClientRect().height - element.getBoundingClientRect().height) < 1;
      return open && wrapper.getAnimations().length === 0;
    })).toBe(true);
    await label.hover();
    const tooltip = page.locator('.ir-active-filters-label-tooltip', { has: label }).locator('.ir-tooltip');
    await expect(tooltip).toBeVisible();
    await expect.poll(async () => {
      const [tip, under] = [await tooltip.boundingBox(), await label.boundingBox()];
      if (!tip || !under) return 'not laid out';
      const gap = under.y - (tip.y + tip.height);
      const overlaps = tip.x < under.x + under.width && under.x < tip.x + tip.width;
      return gap >= 0 && gap <= 16 && overlaps ? 'above the label' : `${gap} px above, ${overlaps ? '' : 'not '}over it`;
    }).toBe('above the label');
  });
});
