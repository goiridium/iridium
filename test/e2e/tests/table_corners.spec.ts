import { test, expect, Page } from '../fixtures';

/**
 * A table's container has rounded corners, but they don't clip what is
 * inside it, so that popovers can leave it. A table without a title or top
 * bar starts with its column header, whose square corners covered the
 * container's rounded top corners. The first row with a background now
 * rounds its own: the column header, or the active filters when they show
 * above it.
 */

type Hit = 'column header' | 'active filters' | 'outside the table';

// What sits just inside the container's top corners, where its rounding
// should leave only the page behind it.
async function topCorners(page: Page): Promise<Hit[]> {
  return page.locator('.ir-table-container').first().evaluate(container => {
    const box = container.getBoundingClientRect();
    return [
      document.elementFromPoint(box.left + 2, box.top + 2),
      document.elementFromPoint(box.right - 3, box.top + 2),
    ].map(element => {
      if (element?.closest('th')) return 'column header';
      if (element?.closest('.ir-active-filters-container')) return 'active filters';
      return 'outside the table';
    }) as Hit[];
  });
}

// Whether the column header fills the top corners of its own box: below a
// bar, rounding them would cut notches into it.
async function headerCornersSquare(page: Page): Promise<boolean> {
  return page.locator('.ir-table-scroll-wrapper').first().evaluate(wrapper => {
    const box = wrapper.getBoundingClientRect();
    return [
      document.elementFromPoint(box.left + 1, box.top + 1),
      document.elementFromPoint(box.right - 2, box.top + 1),
    ].every(element => element?.closest('th') != null);
  });
}

test.beforeEach(async ({ page }) => {
  await page.setViewportSize({ width: 1200, height: 900 });
});

test('a table without header bars keeps its column header inside its rounded corners', async ({ page }) => {
  await page.goto('/test/city/modal');
  await expect(page.locator('.ir-table th').first()).toBeVisible();
  await expect(page.locator('.ir-table-topbar, .ir-table-title-header')).toHaveCount(0);

  expect(await topCorners(page)).toEqual(['outside the table', 'outside the table']);
});

test('active filters above the column header take over the rounded corners', async ({ page }) => {
  await page.goto('/test/city/modal');
  // A sort shows its label in the active filters, above the column header.
  await page.locator('.ir-table th', { hasText: 'Name' }).first().click();
  const bar = page.locator('.ir-active-filters-container').first();
  await expect(bar.locator('.ir-active-filter-badge')).toBeVisible();
  // Let the bar finish opening: its collapse wrapper is as tall as the bar.
  await expect.poll(() => bar.evaluate(element => {
    const wrapper = element.parentElement!;
    const open = Math.abs(wrapper.getBoundingClientRect().height - element.getBoundingClientRect().height) < 1;
    return open && wrapper.getAnimations().length === 0;
  })).toBe(true);

  expect(await topCorners(page)).toEqual(['outside the table', 'outside the table']);
  expect(await headerCornersSquare(page), 'the column header below the active filters stays square').toBe(true);
});

test('a column header below the top bar keeps square corners', async ({ page }) => {
  await page.goto('/test/city');
  await expect(page.locator('.ir-table-topbar').first()).toBeVisible();

  expect(await headerCornersSquare(page)).toBe(true);
});
