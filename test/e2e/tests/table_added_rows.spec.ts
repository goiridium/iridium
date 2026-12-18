import type { Locator } from '@playwright/test';
import { test, expect, Page } from '../fixtures';

/**
 * A live update highlights the rows it adds for a moment, so the reader sees
 * why the rows below them moved: a row starts tinted and fades to its own
 * background in a second and a half. Only its colour changes, and rows the
 * reader brings by paging or scrolling are not highlighted.
 *
 * Before, rows moved under the reader with nothing to show why.
 */

// Live tables of the same 3,000 entries, in rank order.
const PAGED = '/test/entry/paged';
const MIXED = '/test/entry/long-mixed';

const rows = (page: Page) => page.locator('tbody.ir-table-body > tr[data-row-id]');
const highlighted = (page: Page) => page.locator('tbody.ir-table-body > tr.ir-table-row-added');
const scrollArea = (page: Page) => page.locator('.ir-table-scroll-wrapper');

// Opens a live table once its updates can reach it, and returns its id.
async function openLiveTable(page: Page, url: string) {
  await page.goto(url);
  await expect(rows(page).first()).toBeVisible();
  await page.waitForFunction(() => {
    const root = document.querySelector('[x-data="global_sse"]');
    return root !== null && (window as any).Alpine?.$data?.(root)?.connected === true;
  });
  return page.locator('[data-table-config]').first()
    .evaluate(el => JSON.parse(el.getAttribute('data-table-config') || '{}').feid as string);
}

// Notes every row that is ever highlighted, by id.
async function recordHighlights(page: Page) {
  await page.evaluate(() => {
    const ids: string[] = (window as any).highlightedRows = [];
    new MutationObserver(records => {
      for (const record of records) {
        const row = record.target as HTMLElement;
        if (row.classList.contains('ir-table-row-added') && !ids.includes(row.dataset.rowId!)) ids.push(row.dataset.rowId!);
      }
    }).observe(document.body, { subtree: true, attributes: true, attributeFilter: ['class'] });
  });
  return async () => page.evaluate(() => [...(window as any).highlightedRows as string[]].sort());
}

// Adds entries right after the one ranked after, as another user would, and
// waits for the table's live refresh.
async function addEntries(page: Page, feid: string, after: number, count = 1) {
  const refreshed = page.waitForResponse(response => {
    const url = new URL(response.url());
    return url.pathname.endsWith('/table/row') && url.searchParams.get('live_refresh') === 'true';
  });
  const added = await page.request.post(`/e2e/entries?insert-after=${after}&count=${count}&feid=${encodeURIComponent(feid)}`);
  expect(added.status()).toBe(204);
  await refreshed;
}

// The fade a row shows: the animations it runs (a hover's transition aside),
// where the highlight's is, and the row's colour.
const fadeOf = (row: Locator) => row.evaluate((element: HTMLElement) => {
  const animations = element.getAnimations().filter(animation => animation instanceof CSSAnimation) as CSSAnimation[];
  const fade = animations.find(animation => animation.animationName === 'ir-table-row-added');
  return {
    animations: animations.map(animation => animation.animationName),
    at: Number(fade?.currentTime ?? -1),
    background: getComputedStyle(element).backgroundColor,
  };
});

// Waits until the table has stopped moving and loading rows.
async function settled(page: Page) {
  let last = '';
  await expect.poll(async () => {
    const now = await scrollArea(page).evaluate(area =>
      [area.scrollTop, area.scrollHeight, area.querySelectorAll('tbody tr[data-row-id]').length].join(' '));
    const still = now === last;
    last = now;
    return still;
  }, { intervals: [300] }).toBe(true);
}

const TRANSPARENT = 'rgba(0, 0, 0, 0)';

test.describe('Rows a live update adds', () => {
  test('a row added to a page is highlighted until its fade ends, without changing size, and the next page is not', async ({ page }) => {
    const feid = await openLiveTable(page, PAGED);
    await expect(rows(page)).toHaveCount(10);
    const seen = await recordHighlights(page);
    const height = (await rows(page).nth(3).boundingBox())!.height;

    // A row is added after the third: the rows below it move down, and it
    // shows why.
    await addEntries(page, feid, 3);
    const added = rows(page).nth(3);
    await expect(added).toContainText('New entry 1 after 3');
    await expect(highlighted(page)).toHaveCount(1);
    await expect(added).toHaveClass(/\bir-table-row-added\b/);
    const addedId = await added.getAttribute('data-row-id');
    const fade = await fadeOf(added);
    expect(fade.animations).toEqual(['ir-table-row-added']);
    expect(fade.background).not.toBe(TRANSPARENT);
    expect((await fadeOf(rows(page).nth(4))).background).toBe(TRANSPARENT);
    const below = (await rows(page).nth(4).boundingBox())!;
    expect((await added.boundingBox())!.height).toBe(height);

    // The fade ends with the row's own background, and nothing moves.
    await expect(highlighted(page)).toHaveCount(0, { timeout: 3_000 });
    expect(await fadeOf(added)).toEqual({ animations: [], at: -1, background: TRANSPARENT });
    expect((await added.boundingBox())!.height).toBe(height);
    expect(await rows(page).nth(4).boundingBox()).toEqual(below);

    // The rows of the next page are new to the reader, who asked for them.
    await page.locator('nav[aria-label="Pagination"]').getByRole('button', { name: 'Next' }).click();
    await expect(rows(page).first()).toContainText('Entry 0010');
    expect(await seen()).toEqual([addedId]);
  });

  test('a row keeps its fade when the next update adds a row above it', async ({ page }) => {
    const feid = await openLiveTable(page, PAGED);
    await addEntries(page, feid, 3);
    const first = page.locator('tbody.ir-table-body > tr', { hasText: 'New entry 1 after 3' });
    await expect(first).toHaveClass(/\bir-table-row-added\b/);
    await page.waitForTimeout(600);

    // The next row goes above it, so every row below moves into the element
    // below, as htmx's morph reuses them.
    await addEntries(page, feid, 2);
    const second = page.locator('tbody.ir-table-body > tr', { hasText: 'New entry 1 after 2' });
    await expect(second).toHaveClass(/\bir-table-row-added\b/);
    await expect(first).toHaveClass(/\bir-table-row-added\b/);
    const [older, newer] = await Promise.all([fadeOf(first), fadeOf(second)]);
    expect(older.animations).toEqual(['ir-table-row-added']);
    expect(newer.animations).toEqual(['ir-table-row-added']);
    // The first row's fade went on from where it was; the second's started.
    expect(older.at - newer.at).toBeGreaterThan(400);
    expect(newer.at).toBeLessThan(400);

    // Each ends in turn.
    await expect(first).not.toHaveClass(/\bir-table-row-added\b/, { timeout: 3_000 });
    await expect(highlighted(page)).toHaveCount(0, { timeout: 3_000 });
  });

  test('rows added above the reader of an infinite table are highlighted, the reader stays put, and the rows they scroll into are not', async ({ page }) => {
    const feid = await openLiveTable(page, MIXED);
    const seen = await recordHighlights(page);
    await scrollArea(page).evaluate(area => { area.scrollTop = 600; });
    await settled(page);
    const firstInView = () => scrollArea(page).evaluate(area => {
      const top = area.getBoundingClientRect().top + area.clientTop + (area.querySelector('thead')?.getBoundingClientRect().height ?? 0);
      const row = Array.from(area.querySelectorAll<HTMLElement>('tbody tr[data-row-id]'))
        .find(element => element.getBoundingClientRect().bottom > top + 0.5)!;
      return { id: row.dataset.rowId!, offset: row.getBoundingClientRect().top - top };
    });
    const before = await firstInView();
    expect(Number(before.id)).toBeGreaterThan(8);

    // Two rows are added above the row the reader looks at.
    await addEntries(page, feid, 4, 2);
    await expect(highlighted(page)).toHaveCount(2);
    await expect(highlighted(page).first()).toContainText('New entry 1 after 4');
    await expect(highlighted(page).last()).toContainText('New entry 2 after 4');
    const added = await highlighted(page).evaluateAll(elements => elements.map(element => (element as HTMLElement).dataset.rowId!).sort());
    const after = await firstInView();
    expect(after.id).toBe(before.id);
    expect(after.offset).toBeCloseTo(before.offset, 0);

    // The reader scrolls on, into rows that load, while those rows fade.
    const loaded = page.waitForResponse(response => {
      const url = new URL(response.url());
      return url.pathname.endsWith('/table/row') && url.searchParams.get('live_refresh') !== 'true';
    });
    await scrollArea(page).hover();
    for (let step = 0; step < 8; step++) await page.mouse.wheel(0, 300);
    await loaded;
    await expect(highlighted(page)).toHaveCount(0, { timeout: 3_000 });
    expect(await seen()).toEqual(added);
  });

  test('a reader who asks for less motion sees no fade', async ({ page }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' });
    const feid = await openLiveTable(page, PAGED);
    const seen = await recordHighlights(page);
    await addEntries(page, feid, 3);
    const calm = page.locator('tbody.ir-table-body > tr', { hasText: 'New entry 1 after 3' });
    await expect(calm).toBeVisible();
    expect(await fadeOf(calm)).toMatchObject({ animations: [], background: TRANSPARENT });
    expect(await seen()).toEqual([]);

    // Without the setting, the next row fades.
    await page.emulateMedia({ reducedMotion: 'no-preference' });
    await addEntries(page, feid, 5);
    const faded = page.locator('tbody.ir-table-body > tr', { hasText: 'New entry 1 after 5' });
    await expect(faded).toHaveClass(/\bir-table-row-added\b/);
    expect((await fadeOf(faded)).animations).toEqual(['ir-table-row-added']);
    await expect(calm).not.toHaveClass(/\bir-table-row-added\b/);
  });
});
