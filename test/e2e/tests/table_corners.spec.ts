import { inflateSync } from 'zlib';
import { test, expect, Page } from '../fixtures';

/**
 * A table's container has rounded corners, but they don't clip what is
 * inside it, so that popovers can leave it. A table without a title or top
 * bar starts with its column header, whose square corners covered the
 * container's rounded top corners. The first row with a background now
 * rounds its own: the column header, or the active filters or the selection
 * bar when they show above it.
 *
 * The checks read what is painted, from screenshots. Hit testing can't tell:
 * Chromium 147 (Playwright 1.59's) hit-tests the sticky header cells as if
 * their scroll wrapper's corners were square, though it paints them clipped.
 */

type Paint = 'column header' | 'active filters' | 'selection bar' | 'outside the table';

// The colour painted at a point, from a one-pixel screenshot. Such an image
// needs no unfiltering: every PNG filter adds zero to the first row's first
// pixel.
async function colourAt(page: Page, x: number, y: number): Promise<number[]> {
  const png = await page.screenshot({ clip: { x: Math.floor(x), y: Math.floor(y), width: 1, height: 1 }, scale: 'css' });
  const data: Buffer[] = [];
  for (let offset = 8; offset < png.length; offset += png.readUInt32BE(offset) + 12) {
    if (png.toString('latin1', offset + 4, offset + 8) === 'IDAT') {
      data.push(png.subarray(offset + 8, offset + 8 + png.readUInt32BE(offset)));
    }
  }
  return [...inflateSync(Buffer.concat(data)).subarray(1, 4)];
}

// What is painted at each point, with the column header painted red, the
// active filters blue and the selection bar green, colours nothing else on the
// page uses.
async function paintAt(page: Page, points: [number, number][]): Promise<Paint[]> {
  await page.evaluate(() => {
    const paint = (selector: string, colour: string) => document.querySelectorAll<HTMLElement>(selector)
      .forEach(element => element.style.setProperty('background-color', colour, 'important'));
    paint('.ir-table thead, .ir-table th', 'rgb(255, 0, 0)');
    paint('.ir-active-filters-container', 'rgb(0, 0, 255)');
    paint('[data-table-selection-bar]', 'rgb(0, 255, 0)');
  });
  const paints: Paint[] = [];
  for (const [x, y] of points) {
    const [red, green, blue] = await colourAt(page, x, y);
    if (red > 200 && green < 80 && blue < 80) paints.push('column header');
    else if (blue > 200 && red < 80 && green < 80) paints.push('active filters');
    else if (green > 200 && red < 80 && blue < 80) paints.push('selection bar');
    else paints.push('outside the table');
  }
  return paints;
}

// What is painted just inside the container's top corners, where its rounding
// should leave only the page behind it.
async function topCorners(page: Page): Promise<Paint[]> {
  const box = await page.locator('.ir-table-container').first().evaluate(container => container.getBoundingClientRect().toJSON());
  return paintAt(page, [[box.left + 2, box.top + 2], [box.right - 3, box.top + 2]]);
}

// Whether the column header fills the top corners of its own box: below a
// bar, rounding them would cut notches into it.
async function headerCornersSquare(page: Page): Promise<boolean> {
  const box = await page.locator('.ir-table-scroll-wrapper').first().evaluate(wrapper => wrapper.getBoundingClientRect().toJSON());
  const paints = await paintAt(page, [[box.left + 1, box.top + 1], [box.right - 2, box.top + 1]]);
  return paints.every(paint => paint === 'column header');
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

test('the selection bar above the column header takes over the rounded corners', async ({ page }) => {
  await page.goto('/test/city/click-to-select');
  const box = page.locator('[data-table-select-row]').first();
  await expect(box).toBeVisible();
  expect(await topCorners(page)).toEqual(['outside the table', 'outside the table']);
  expect(await headerCornersSquare(page), 'the closed bar leaves the corners to the column header').toBe(false);

  await box.check();
  const bar = page.locator('[data-table-selection-bar]');
  await expect(bar.getByText('1 selected', { exact: true })).toBeVisible();
  const { left, bottom } = await bar.evaluate(element => element.getBoundingClientRect().toJSON());
  expect(await paintAt(page, [[left + 40, bottom - 3]])).toEqual(['selection bar']);
  expect(await topCorners(page)).toEqual(['outside the table', 'outside the table']);
  expect(await headerCornersSquare(page), 'the column header below the bar stays square').toBe(true);
});

test('a column header below the top bar keeps square corners', async ({ page }) => {
  await page.goto('/test/city');
  await expect(page.locator('.ir-table-topbar').first()).toBeVisible();

  expect(await headerCornersSquare(page)).toBe(true);
});
