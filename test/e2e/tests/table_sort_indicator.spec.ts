import { test, expect, Page } from '../fixtures';

/**
 * A sortable column showed one of three icons, each faded in and out with
 * x-show. While the sort changed, the icon leaving and the icon arriving were
 * both displayed, one above the other, so the icons jumped up and down by a
 * whole icon. They now share one grid cell and cross-fade in place; one
 * chevron turns to show the direction.
 */

type Frame = { height: number; tops: number[] };

// Records the indicator's layout every frame while a click changes the sort.
// offsetTop and offsetHeight ignore the icons' scale and rotation.
async function clickAndRecord(page: Page, column: string): Promise<Frame[]> {
  await page.evaluate(label => {
    const frames: Frame[] = [];
    (window as unknown as { sortFrames: Frame[] }).sortFrames = frames;
    const started = performance.now();
    const tick = () => {
      const header = [...document.querySelectorAll('th')].find(th => th.textContent?.includes(label));
      const indicator = header?.querySelector('.ir-table-header-sort-icon')?.lastElementChild as HTMLElement | null;
      if (indicator) {
        const shown = [...indicator.children].filter(icon => getComputedStyle(icon).display !== 'none') as HTMLElement[];
        frames.push({ height: indicator.offsetHeight, tops: shown.map(icon => icon.offsetTop) });
      }
      if (performance.now() - started < 600) requestAnimationFrame(tick);
    };
    requestAnimationFrame(tick);
  }, column);
  await page.locator('th', { hasText: column }).locator('.ir-table-header-sort-icon').click();
  await page.waitForTimeout(700);
  return page.evaluate(() => (window as unknown as { sortFrames: Frame[] }).sortFrames);
}

// The indicator's state and what it shows, once its transitions have ended.
function indicatorState(page: Page, column: string) {
  const indicator = page.locator('th', { hasText: column }).locator('.ir-table-sort-indicator');
  return () => indicator.evaluate(element => {
    const style = (selector: string) => getComputedStyle(element.querySelector(selector)!);
    return {
      sort: element.getAttribute('data-sort'),
      both: Number(style('.ir-table-sort-indicator-both').opacity),
      arrow: Number(style('.ir-table-sort-indicator-arrow').opacity),
      rotate: style('.ir-table-sort-indicator-arrow').rotate,
    };
  });
}

test('the sort icons change in place, without jumping', async ({ page }) => {
  await page.setViewportSize({ width: 1200, height: 900 });
  await page.goto('/test/city/modal');
  const first = (await page.locator('th', { hasText: 'Name' }).locator('.ir-table-header-sort-icon').evaluate(sort =>
    (sort.lastElementChild as HTMLElement).offsetHeight));

  for (let click = 1; click <= 3; click++) {
    const frames = await clickAndRecord(page, 'Name');
    expect(frames.length, 'frames recorded').toBeGreaterThan(10);
    for (const frame of frames) {
      expect(frame.height, `click ${click}: the indicator grew while the icons changed`).toBe(first);
      expect(new Set(frame.tops).size, `click ${click}: the icons stacked while they changed`).toBe(1);
    }
  }
});

test('one chevron turns to show the sort direction', async ({ page }) => {
  await page.setViewportSize({ width: 1200, height: 900 });
  await page.goto('/test/city/modal');
  const sort = page.locator('th', { hasText: 'Name' }).locator('.ir-table-header-sort-icon');
  const state = indicatorState(page, 'Name');

  await expect.poll(state).toEqual({ sort: 'none', both: 1, arrow: 0, rotate: 'none' });
  await sort.click();
  await expect.poll(state).toEqual({ sort: 'asc', both: 0, arrow: 1, rotate: 'none' });
  await sort.click();
  await expect.poll(state).toEqual({ sort: 'desc', both: 0, arrow: 1, rotate: '180deg' });
  await sort.click();
  await expect.poll(state).toEqual({ sort: 'none', both: 1, arrow: 0, rotate: 'none' });
});

// The header of a sortable column is a button, which browsers draw without the
// capitals around it, so a theme's reached the other columns only.
test("a theme's capitals reach the sortable headers", async ({ page }) => {
  await page.goto('/test/city');
  await page.evaluate(() => {
    const theme = new CSSStyleSheet();
    theme.replaceSync('.ir-table thead th { text-transform: uppercase; letter-spacing: 0.04em; }');
    document.adoptedStyleSheets = [...document.adoptedStyleSheets, theme];
  });
  const headers = await page.locator('.ir-table thead th[data-col-key]').evaluateAll(cells => cells.map(cell => {
    const label = getComputedStyle(cell.querySelector('.ir-table-header-sort-icon') ?? cell);
    return { sortable: cell.hasAttribute('data-sort-col') || !!cell.querySelector('.ir-table-header-sort-icon'), capitals: label.textTransform, spaced: label.letterSpacing !== 'normal' };
  }));
  expect(headers.map(header => header.sortable), 'both kinds of column').toContain(true);
  for (const header of headers) expect(header).toMatchObject({ capitals: 'uppercase', spaced: true });
});

// A sortable header was a div with a click handler, so the keyboard couldn't
// reach it, and nothing told a screen reader how the rows were sorted.
test('a column sorts from the keyboard and says how the rows are sorted', async ({ page }) => {
  await page.setViewportSize({ width: 1200, height: 900 });
  await page.goto('/test/city');
  const header = page.locator('th', { hasText: 'Name' });
  const focused = () => page.evaluate(() => {
    const active = document.activeElement as HTMLElement | null;
    return active?.closest('th') ? active.getAttribute('data-focus-key') ?? active.tagName : active?.tagName;
  });

  await expect(header).not.toHaveAttribute('aria-sort');
  // Tab from the search box reaches the header before the rows.
  await page.locator('input[data-table-search]').focus();
  for (let tab = 0; tab < 20 && await focused() !== 'sort-Name'; tab++) await page.keyboard.press('Tab');
  expect(await focused()).toBe('sort-Name');
  await expect(header.getByRole('button', { name: 'Name' })).toBeFocused();

  await page.keyboard.press('Enter');
  await expect(header).toHaveAttribute('aria-sort', 'ascending');
  await expect.poll(focused).toBe('sort-Name');
  await page.keyboard.press('Space');
  await expect(header).toHaveAttribute('aria-sort', 'descending');
  await expect.poll(focused).toBe('sort-Name');
  await page.keyboard.press('Enter');
  await expect(header).not.toHaveAttribute('aria-sort');
  await expect.poll(focused).toBe('sort-Name');
});
