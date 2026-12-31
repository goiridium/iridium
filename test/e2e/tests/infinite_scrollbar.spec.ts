import type { Request } from '@playwright/test';
import { test, expect, Page } from '../fixtures';

/**
 * An infinite table's scrollbar covers every row of its result: a space
 * above the loaded rows and one below stand in for the rest, and the rows
 * wherever the reader stops load in one request. These tables have 3,000
 * entries, ten to a page, and keep at most ten pages loaded.
 *
 * The scrollbar used to measure only the loaded rows. Its thumb shrank as rows
 * loaded and moved back up while the reader scrolled down, and a drag to the
 * bottom landed on row 30.
 */

const LONG = '/test/entry/long';
const MIXED = '/test/entry/long-mixed';
const HUGE = '/test/entry/huge';
// The long table with a sortable, resizable Name column and selectable rows.
const LONG_SELECT = '/test/entry/long-select';
const ENTRIES = 3000;
// Ten pages of ten rows, and the pages the reader needs beyond those.
const MOST_ROWS = 120;

// Chromium draws its scrollbars, so a spec can drag the thumb with the mouse.
test.use({ launchOptions: { ignoreDefaultArgs: ['--hide-scrollbars'] } });

const scrollArea = (page: Page) => page.locator('.ir-table-scroll-wrapper');
const rows = (page: Page) => page.locator('tbody.ir-table-body > tr[data-row-id]');

type RowRequest = { from: number; through: number; done: boolean; failed: boolean };

// Records the requests for rows (live refreshes aside): the pages each asked
// for, and whether it is done.
function watchRowRequests(page: Page) {
  const requests: RowRequest[] = [];
  const byRequest = new Map<Request, RowRequest>();
  page.on('request', request => {
    const url = new URL(request.url());
    if (!url.pathname.endsWith('/table/row') || url.searchParams.get('live_refresh') === 'true') return;
    const entry = {
      from: Number(url.searchParams.get('loaded_from_page')),
      through: Number(url.searchParams.get('loaded_through_page')),
      done: false,
      failed: false,
    };
    requests.push(entry);
    byRequest.set(request, entry);
  });
  page.on('requestfinished', request => {
    const entry = byRequest.get(request);
    if (entry) entry.done = true;
  });
  page.on('requestfailed', request => {
    const entry = byRequest.get(request);
    if (entry) Object.assign(entry, { done: true, failed: true });
  });
  return requests;
}

// Waits until no rows are on their way and the table has stopped moving:
// once the scrolling stops, it sizes its spaces exactly, which can move the
// scroll position.
async function settled(page: Page, requests: RowRequest[]) {
  let last = '';
  await expect.poll(async () => {
    const now = await scrollArea(page).evaluate(area =>
      [area.scrollTop, area.scrollHeight, area.querySelectorAll('tbody tr[data-row-id]').length].join(' '));
    const still = now === last && requests.every(request => request.done);
    last = now;
    return still;
  }, { intervals: [300] }).toBe(true);
}

async function openTable(page: Page, url: string) {
  const requests = watchRowRequests(page);
  await page.goto(url);
  await expect(rows(page).first()).toBeVisible();
  await expect(scrollArea(page)).toHaveAttribute('style', /height:/);
  await settled(page, requests);
  return requests;
}

const scrollMetrics = (page: Page) => scrollArea(page).evaluate(area => ({
  top: area.scrollTop,
  height: area.scrollHeight,
  max: area.scrollHeight - area.clientHeight,
}));

// The first row in view below the header, and the last: the entry each
// shows, and for the first how far its top is below the header, for the last
// how far its bottom is above the bottom of the view.
const rowsInView = (page: Page) => scrollArea(page).evaluate(area => {
  const header = area.querySelector('thead')?.getBoundingClientRect().height ?? 0;
  const top = area.getBoundingClientRect().top + area.clientTop + header;
  const bottom = area.getBoundingClientRect().top + area.clientTop + area.clientHeight;
  const loaded = Array.from(area.querySelectorAll<HTMLElement>('tbody tr[data-row-id]'));
  const entry = (row: HTMLElement) => {
    const name = row.querySelector('td[data-col-key="Name"]')?.textContent?.trim() ?? '';
    const match = /^Entry (\d+)$/.exec(name);
    return match ? Number(match[1]) : null;
  };
  const first = loaded.find(row => row.getBoundingClientRect().bottom > top + 0.5);
  const last = [...loaded].reverse().find(row => row.getBoundingClientRect().top < bottom - 0.5);
  return {
    first: first ? { entry: entry(first), id: first.dataset.rowId!, offset: first.getBoundingClientRect().top - top, rowIndex: first.getAttribute('aria-rowindex') } : null,
    last: last ? { entry: entry(last), gap: bottom - last.getBoundingClientRect().bottom } : null,
    loaded: loaded.length,
  };
});

// The number of the entry a name stands for, or null for an added one.
const entryNumber = (name: string) => {
  const match = /^Entry (\d+)$/.exec(name);
  return match ? Number(match[1]) : null;
};

// The entries loaded, in order.
const loadedEntries = async (page: Page) =>
  (await rows(page).locator('td[data-col-key="Name"]').allTextContents()).map(name => entryNumber(name.trim()));

// What is wrong with the entries loaded, when `gone` were removed: rows left
// out, shown twice, out of order, or shown after they were removed. Added
// rows have other names, and don't count.
function wrongRows(entries: (number | null)[], gone: number[] = []) {
  const numbers = entries.filter(entry => entry !== null);
  const wrong: string[] = [];
  for (let i = 1; i < numbers.length; i++) {
    let next = numbers[i - 1] + 1;
    while (gone.includes(next)) next++;
    if (numbers[i] !== next) wrong.push(`${numbers[i]} after ${numbers[i - 1]}`);
  }
  return [...wrong, ...gone.filter(entry => numbers.includes(entry)).map(entry => `${entry} was removed`)];
}

// The entry a scroll position shows at the top of the view, in a table whose
// rows are all as tall as its first.
async function entryAt(page: Page, scrollTop: number) {
  const height = await rows(page).first().evaluate(row => row.getBoundingClientRect().height);
  return Math.floor(scrollTop / height) + 1;
}

// Drags the scrollbar's thumb to a share of its track, 0 the top and 1 the
// bottom; a share past either end holds it at that end. It holds the thumb
// there until the rows have loaded, and lets go. The mouse does it in Chromium
// on a Mac. WebKit's overlay scrollbar can't be held with it, and how long the
// arrows and the thumb of another system's scrollbar are isn't known, so there
// the drag moves the scroll position over a few frames between a press and a
// release, as a drag of the thumb does.
async function dragThumb(page: Page, share: number, requests: RowRequest[]) {
  const bar = await scrollArea(page).evaluate(area => {
    const rect = area.getBoundingClientRect();
    return {
      width: area.offsetWidth - area.clientWidth - area.clientLeft * 2,
      x: rect.right - area.clientLeft,
      top: rect.top + area.clientTop,
      track: area.clientHeight,
      at: area.scrollTop / Math.max(1, area.scrollHeight - area.clientHeight),
    };
  });
  if (bar.width > 0 && process.platform === 'darwin') {
    // How far the middle of the thumb is from an end of the bar it is at. The
    // thumb of so long a result is as short as a thumb gets: about 16px.
    const middle = 8;
    const x = bar.x - bar.width / 2;
    const y = (at: number) => bar.top + middle + (bar.track - middle * 2) * at;
    await page.mouse.move(x, y(bar.at));
    await page.mouse.down();
    await page.mouse.move(x, y(share), { steps: 8 });
    await settled(page, requests);
    await page.mouse.up();
  } else {
    await scrollArea(page).evaluate(async (area, share) => {
      const frame = () => new Promise(resolve => requestAnimationFrame(resolve));
      area.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true, pointerType: 'mouse', buttons: 1 }));
      // The thumb keeps its share of the track when rows load and the result
      // turns out longer.
      const range = () => Math.max(1, area.scrollHeight - area.clientHeight);
      const from = area.scrollTop / range();
      const to = Math.min(1, Math.max(0, share));
      for (let step = 1; step <= 8; step++) {
        area.scrollTop = (from + (to - from) * step / 8) * range();
        await frame();
      }
    }, share);
    await settled(page, requests);
    await page.evaluate(() => window.dispatchEvent(new PointerEvent('pointerup', { bubbles: true, pointerType: 'mouse' })));
  }
  await settled(page, requests);
}

type Frame = {
  scrollTop: number;
  byTable: number;
  height: number;
  tracked: string | null;
  trackedTop: number | null;
  next: string | null;
  nextTop: number | null;
  loaded: number;
};

// Records, on every frame, where the rows are below the header, so a spec can
// tell whether they moved by more than the reader scrolled. A row that moved
// and was put back a frame later still counts. The table moves the view
// itself to keep a row in place, with scrollBy; those moves are counted
// apart from the reader's.
async function startRecordingFrames(page: Page) {
  await scrollArea(page).evaluate(area => {
    const frames: Frame[] = [];
    const recorder = { frames, running: true };
    (window as any).__frames = recorder;
    let byTable = 0;
    for (const name of ['scrollBy', 'scrollTo'] as const) {
      const move = area[name].bind(area) as (...args: unknown[]) => void;
      area[name] = ((...args: unknown[]) => {
        const before = area.scrollTop;
        move(...args);
        byTable += area.scrollTop - before;
      }) as typeof area.scrollBy;
    }
    let next: string | null = null;
    const tick = () => {
      if (!recorder.running) return;
      const header = area.querySelector('thead')?.getBoundingClientRect().height ?? 0;
      const top = area.getBoundingClientRect().top + area.clientTop + header;
      const loaded = Array.from(area.querySelectorAll<HTMLElement>('tbody.ir-table-body > tr[data-row-id]'));
      const tracked = next === null ? undefined : loaded.find(row => row.dataset.rowId === next);
      const first = loaded.find(row => row.getBoundingClientRect().bottom > top + 0.5);
      frames.push({
        scrollTop: area.scrollTop,
        byTable,
        height: area.scrollHeight,
        tracked: tracked ? next : null,
        trackedTop: tracked ? tracked.getBoundingClientRect().top - top : null,
        next: first?.dataset.rowId ?? null,
        nextTop: first ? first.getBoundingClientRect().top - top : null,
        loaded: loaded.length,
      });
      byTable = 0;
      next = first?.dataset.rowId ?? null;
      requestAnimationFrame(tick);
    };
    requestAnimationFrame(tick);
  });
}

// Stops recording, and returns the frames in which the rows moved by more
// than the reader scrolled, and how far the scroll position moved in each.
async function stopRecordingFrames(page: Page) {
  const frames: Frame[] = await page.evaluate(() => {
    const recorder = (window as any).__frames;
    recorder.running = false;
    return recorder.frames;
  });
  const jumps: { frame: number; by: number }[] = [];
  const scrolled: number[] = [];
  for (let i = 1; i < frames.length; i++) {
    const before = frames[i - 1];
    const after = frames[i];
    scrolled.push(after.scrollTop - before.scrollTop);
    if (after.tracked === null || after.tracked !== before.next || before.nextTop === null || after.trackedTop === null) continue;
    // Scrolling down by d moves a row up by d: the two add up to nothing.
    const byReader = after.scrollTop - before.scrollTop - after.byTable;
    const by = (after.trackedTop - before.nextTop) + byReader;
    if (Math.abs(by) > 1) jumps.push({ frame: i, by: Math.round(by * 10) / 10 });
  }
  return { frames, jumps, scrolled, tracked: frames.filter(frame => frame.tracked !== null).length };
}

// Turns the mouse wheel over the rows in steps.
async function wheel(page: Page, delta: number, steps: number) {
  await scrollArea(page).hover();
  for (let step = 0; step < steps; step++) {
    await page.mouse.wheel(0, delta);
    await page.waitForTimeout(30);
  }
}

test.describe('An infinite table whose scrollbar covers every row', () => {
  test('the scrollbar is as long as every row, and keeps its length while rows load and are dropped', async ({ page }) => {
    const requests = await openTable(page, LONG);
    const rowHeight = await rows(page).first().evaluate(row => row.getBoundingClientRect().height);
    const start = await scrollMetrics(page);
    expect(start.height, 'the scroll height of every row').toBeGreaterThan(ENTRIES * rowHeight * 0.99);
    expect(start.height).toBeLessThan(ENTRIES * rowHeight * 1.01 + 100);

    // Five hundred rows down, past pages loaded and pages dropped.
    await startRecordingFrames(page);
    await wheel(page, 600, 32);
    await settled(page, requests);
    const { frames, jumps } = await stopRecordingFrames(page);

    const heights = frames.map(frame => frame.height);
    expect(Math.max(...heights) - Math.min(...heights), 'the scroll height changed').toBeLessThanOrEqual(2);
    expect(jumps, 'rows moved by more than the reader scrolled').toEqual([]);
    const view = await rowsInView(page);
    expect(view.first!.entry).toBeGreaterThan(400);
    expect(view.first!.entry).toBe(await entryAt(page, (await scrollMetrics(page)).top));
    expect(Math.max(...frames.map(frame => frame.loaded)), 'rows kept').toBeLessThanOrEqual(MOST_ROWS);
  });

  test('a drag of the thumb goes straight to the rows it points at, and to either end', async ({ page }) => {
    const requests = await openTable(page, LONG);

    await dragThumb(page, 0.5, requests);
    let metrics = await scrollMetrics(page);
    let view = await rowsInView(page);
    expect(metrics.top / metrics.max).toBeGreaterThan(0.4);
    expect(metrics.top / metrics.max).toBeLessThan(0.6);
    expect(view.first!.entry, 'the row the thumb points at').toBe(await entryAt(page, metrics.top));
    // The rows there came in one request, not one for every page on the way.
    expect(requests.filter(request => !request.failed)).toHaveLength(1);
    expect(requests[0].from).toBeLessThanOrEqual(Math.ceil(view.first!.entry! / 10));
    expect(requests[0].through).toBeGreaterThanOrEqual(Math.ceil(view.last!.entry! / 10));

    await dragThumb(page, 1.2, requests);
    metrics = await scrollMetrics(page);
    view = await rowsInView(page);
    expect(metrics.top).toBeGreaterThanOrEqual(metrics.max - 1);
    expect(view.last!.entry).toBe(ENTRIES);
    expect(Math.abs(view.last!.gap), 'the last row ends at the bottom of the view').toBeLessThanOrEqual(1);

    await dragThumb(page, -0.2, requests);
    metrics = await scrollMetrics(page);
    view = await rowsInView(page);
    expect(metrics.top).toBe(0);
    expect(view.first!.entry).toBe(1);
    expect(Math.abs(view.first!.offset)).toBeLessThanOrEqual(1);

    // Back at the top, the table stops asking for rows.
    const asked = requests.length;
    await page.waitForTimeout(500);
    expect(requests).toHaveLength(asked);
    expect(view.loaded).toBeLessThanOrEqual(MOST_ROWS);
  });

  test('end, home and the page keys go straight there', async ({ page }) => {
    const requests = await openTable(page, LONG);
    const full = (await scrollMetrics(page)).height;

    await page.keyboard.press('End');
    await settled(page, requests);
    let view = await rowsInView(page);
    expect(view.last!.entry).toBe(ENTRIES);
    expect(Math.abs(view.last!.gap)).toBeLessThanOrEqual(1);
    expect((await scrollMetrics(page)).height, 'the scroll height of every row').toBeGreaterThan(full - 2);
    expect(requests.filter(request => !request.failed)).toHaveLength(1);
    expect(requests[0].through).toBe(ENTRIES / 10);

    await page.keyboard.press('PageUp');
    await settled(page, requests);
    view = await rowsInView(page);
    expect(view.last!.entry).toBeLessThan(ENTRIES - 5);
    expect(view.last!.entry).toBeGreaterThan(ENTRIES - 15);

    await page.keyboard.press('Home');
    await settled(page, requests);
    view = await rowsInView(page);
    expect(view.first!.entry).toBe(1);
    expect((await scrollMetrics(page)).top).toBe(0);

    await page.keyboard.press('PageDown');
    await settled(page, requests);
    view = await rowsInView(page);
    expect(view.first!.entry).toBeGreaterThan(5);
    expect(view.first!.entry).toBeLessThan(15);
  });

  test('a click in the track goes to where it points', async ({ page }) => {
    const requests = await openTable(page, LONG);
    const bar = await scrollArea(page).evaluate(area => {
      const rect = area.getBoundingClientRect();
      return { width: area.offsetWidth - area.clientWidth - area.clientLeft * 2, x: rect.right - area.clientLeft, bottom: rect.top + area.clientTop + area.clientHeight };
    });
    test.skip(bar.width === 0, 'the scrollbar is an overlay a mouse cannot click');

    // The track stands for every row, so a click in it leads anywhere in
    // the result: on macOS straight to where it points, elsewhere a page on.
    const rowHeight = await rows(page).first().evaluate(row => row.getBoundingClientRect().height);
    expect((await scrollMetrics(page)).height).toBeGreaterThan(ENTRIES * rowHeight * 0.99);
    await page.mouse.click(bar.x - bar.width / 2, bar.bottom - 40);
    await settled(page, requests);
    const metrics = await scrollMetrics(page);
    const view = await rowsInView(page);
    expect(metrics.top).toBeGreaterThan(0);
    expect(view.first!.entry).toBe(await entryAt(page, metrics.top));
  });

  for (const [name, url] of [['all as tall as each other', LONG], ['of different heights', MIXED]]) {
    test(`rows ${name} stay put while the reader scrolls up through rows loading above`, async ({ page }) => {
      const requests = await openTable(page, url);
      await dragThumb(page, 0.6, requests);
      const start = await rowsInView(page);
      const heights = await rows(page).evaluateAll(loaded => loaded.map(row => row.getBoundingClientRect().height));
      const where = `rows of ${[...new Set(heights)].join(', ')}px at ${JSON.stringify(await scrollMetrics(page))}`;
      expect(start.first!.entry, where).toBeGreaterThan(ENTRIES * 0.55);
      expect(start.first!.entry, where).toBeLessThan(ENTRIES * 0.65);

      await startRecordingFrames(page);
      await wheel(page, -120, 40);
      await settled(page, requests);
      const { jumps, scrolled, tracked } = await stopRecordingFrames(page);

      expect(tracked, 'frames with a row to follow').toBeGreaterThan(20);
      expect(jumps, 'rows moved by more than the reader scrolled').toEqual([]);
      const end = await rowsInView(page);
      // Six pages of ten rows, so rows loaded above many times.
      const px = Math.round(scrolled.reduce((sum, by) => sum + by, 0));
      expect(start.first!.entry! - end.first!.entry!, `rows passed in ${px}px`).toBeGreaterThan(60);
      if (url === LONG) {
        // The thumb only moves up while the reader scrolls up.
        expect(scrolled.filter(by => by > 0.5), 'the thumb moved down').toEqual([]);
      }
    });
  }

  test('rows of different heights reach the last row exactly', async ({ page }) => {
    const requests = await openTable(page, MIXED);
    await dragThumb(page, 1.2, requests);
    const view = await rowsInView(page);
    expect(view.last!.entry).toBe(ENTRIES);
    expect(Math.abs(view.last!.gap), 'the last row ends at the bottom of the view').toBeLessThanOrEqual(1);
    const metrics = await scrollMetrics(page);
    expect(metrics.top).toBeGreaterThanOrEqual(metrics.max - 1);
  });

  test('placeholder lines show until the rows arrive, and a request the reader left behind is dropped', async ({ page }) => {
    const requests = await openTable(page, LONG);
    // The first jump's rows are held until the reader has moved on.
    let releaseFirst!: () => void;
    const firstHeld = new Promise<void>(resolve => { releaseFirst = resolve; });
    let held = 0;
    await page.route('**/table/row?**', async route => {
      if (held++ === 0) {
        await firstHeld;
        // The reader moved on, so the table has dropped the request.
        await route.continue().catch(() => {});
        return;
      }
      await route.continue();
    });

    await scrollArea(page).evaluate(area => { area.scrollTop = (area.scrollHeight - area.clientHeight) * 0.3; });
    await expect.poll(() => requests.length).toBe(1);
    // The space stands in for the rows there, with lines where they will be.
    const bar = page.locator('.ir-table-row-space:not([hidden]) .ir-table-row-space-bar').first();
    await expect(bar).toBeInViewport();
    expect((await rowsInView(page)).first, 'no row is in view').toBeNull();

    await scrollArea(page).evaluate(area => { area.scrollTop = (area.scrollHeight - area.clientHeight) * 0.7; });
    await expect.poll(() => requests.length).toBe(2);
    await expect.poll(() => requests[0].failed, { message: 'the first request was dropped' }).toBe(true);
    releaseFirst();
    await settled(page, requests);

    const metrics = await scrollMetrics(page);
    const view = await rowsInView(page);
    expect(view.first!.entry).toBe(await entryAt(page, metrics.top));
    expect(view.first!.entry).toBeGreaterThan(ENTRIES * 0.65);
    await expect(page.locator('.ir-toast, [role="alert"]').filter({ hasText: /error/i })).toHaveCount(0);
  });

  test('a screen reader hears where each row is in the whole result', async ({ page }) => {
    const requests = await openTable(page, LONG);
    await expect(page.locator('table.ir-table')).toHaveAttribute('aria-rowcount', String(ENTRIES + 1));
    await expect(page.locator('thead tr').first()).toHaveAttribute('aria-rowindex', '1');
    await dragThumb(page, 0.5, requests);
    const view = await rowsInView(page);
    // The header is the first row.
    expect(view.first!.rowIndex).toBe(String(view.first!.entry! + 1));
  });

  test('a live update while the reader scrolls keeps the row they look at', async ({ page }) => {
    const requests = await openTable(page, LONG);
    await page.waitForFunction(() => {
      const root = document.querySelector('[x-data="global_sse"]');
      return root !== null && (window as any).Alpine?.$data?.(root)?.connected === true;
    });
    await dragThumb(page, 0.5, requests);
    const start = await rowsInView(page);
    const firstLoaded = Number(await rows(page).first().getAttribute('data-row-id'));
    expect(firstLoaded).toBeLessThan(start.first!.entry! - 4);

    // Three loaded rows above the reader go, as another user's edit would
    // remove them. The rows reach the table once the reader has scrolled on.
    let release!: () => void;
    const held = new Promise<void>(resolve => { release = resolve; });
    const isLiveRefresh = (url: URL) => url.searchParams.get('live_refresh') === 'true';
    await page.route(isLiveRefresh, async route => {
      const response = await route.fetch();
      await held;
      await route.fulfill({ response });
    });
    const feid = await page.locator('[data-table-config]').first()
      .evaluate(el => JSON.parse(el.getAttribute('data-table-config') || '{}').feid as string);
    const asked = page.waitForRequest(request => isLiveRefresh(new URL(request.url())));
    const removed = await page.request.post(`/e2e/entries?remove=${firstLoaded + 1}-${firstLoaded + 3}&feid=${encodeURIComponent(feid)}`);
    expect(removed.status()).toBe(204);
    await asked;

    await startRecordingFrames(page);
    await wheel(page, 120, 3);
    release();
    await expect(page.locator(`tbody tr[data-row-id="${firstLoaded + 1}"]`)).toHaveCount(0);
    await settled(page, requests);
    const { jumps } = await stopRecordingFrames(page);

    expect(jumps, 'rows moved by more than the reader scrolled').toEqual([]);
    await expect(page.locator('table.ir-table')).toHaveAttribute('aria-rowcount', String(ENTRIES - 3 + 1));
    const metrics = await scrollMetrics(page);
    const view = await rowsInView(page);
    // The scrollbar covers the rows that are left.
    expect(view.first!.entry! - 3).toBe(await entryAt(page, metrics.top));
  });

  // Rows load by their place in the result, so a row removed above moved the
  // rest up by one: the next rows left one out. One added there showed a row
  // twice. It stayed so until a live refresh, which waits for a reader who
  // scrolls.
  for (const [name, edit, direction] of [
    ['removed above', 'remove=5', 'down'],
    ['added above', 'insert-after=5&count=3', 'down'],
    ['removed above', 'remove=5', 'up'],
  ] as const) {
    test(`rows ${name} leave none out and show none twice as the reader scrolls ${direction}`, async ({ page }) => {
      const requests = await openTable(page, LONG);
      if (direction === 'up') await dragThumb(page, 0.4, requests);
      const before = await loadedEntries(page);

      // The table hears of it only from the rows it loads.
      const edited = await page.request.post(`/e2e/entries?${edit}`);
      expect(edited.status()).toBe(204);
      await wheel(page, direction === 'down' ? 200 : -200, 12);
      await settled(page, requests);

      const entries = await loadedEntries(page);
      expect(entries, 'no rows loaded').not.toEqual(before);
      expect(wrongRows(entries, edit === 'remove=5' ? [5] : [])).toEqual([]);
      // The scrollbar covers the rows there are now.
      const left = ENTRIES + (edit === 'remove=5' ? -1 : 3);
      await expect(page.locator('table.ir-table')).toHaveAttribute('aria-rowcount', String(left + 1));
    });
  }

  test('a live update while the reader scrolls on leaves no row out and shows none twice, in any frame', async ({ page }) => {
    await openTable(page, LONG);
    await page.waitForFunction(() => {
      const root = document.querySelector('[x-data="global_sse"]');
      return root !== null && (window as any).Alpine?.$data?.(root)?.connected === true;
    });
    await scrollArea(page).evaluate(area => {
      const seen: string[][] = (window as any).seen = [];
      let last = '';
      const look = () => {
        const names = Array.from(area.querySelectorAll('tbody.ir-table-body > tr[data-row-id] td[data-col-key="Name"]'), cell => cell.textContent!.trim());
        if (names.join() !== last) seen.push(names);
        last = names.join();
        requestAnimationFrame(look);
      };
      look();
    });
    await scrollArea(page).hover();
    for (let step = 0; step < 24; step++) {
      if (step === 5) {
        const removed = await page.request.post('/e2e/entries?remove=5&feid=long-entries');
        expect(removed.status()).toBe(204);
      }
      await page.mouse.wheel(0, 100);
      await page.waitForTimeout(60);
    }
    await expect.poll(async () => (await loadedEntries(page)).includes(5)).toBe(false);

    // Entry 5 is in the rows until the table loads them again, with the rest
    // as they were; from then on it is gone, and nothing else.
    const seen = await page.evaluate(() => (window as any).seen as string[][]);
    expect(seen.length).toBeGreaterThan(3);
    for (const names of seen) {
      const entries = names.map(entryNumber);
      expect(wrongRows(entries, entries.includes(5) ? [] : [5])).toEqual([]);
    }
  });

  // Off screen, the rows and spaces have no size: each page that loaded left
  // the reader short of the next one, so the table asked for rows without end.
  test('a table that is not on screen asks for its rows once after a live update, and keeps the reader\'s place', async ({ page }) => {
    const requests = await openTable(page, LONG);
    await page.waitForFunction(() => {
      const root = document.querySelector('[x-data="global_sse"]');
      return root !== null && (window as any).Alpine?.$data?.(root)?.connected === true;
    });
    await wheel(page, 300, 10);
    await settled(page, requests);
    const before = await rowsInView(page);
    expect(before.first!.entry!).toBeGreaterThan(40);

    // A tab that isn't open hides what it holds.
    const show = (display: string) => page.locator('[data-table-root]').evaluate((root, value) => {
      root.parentElement!.style.display = value;
    }, display);
    let asked = 0;
    page.on('request', request => { if (new URL(request.url()).pathname.endsWith('/table/row')) asked++; });
    await show('none');
    const refreshed = page.waitForResponse(response => new URL(response.url()).searchParams.get('live_refresh') === 'true');
    const removed = await page.request.post(`/e2e/entries?remove=${ENTRIES - 5}&feid=long-entries`);
    expect(removed.status()).toBe(204);
    await refreshed;
    await page.waitForTimeout(600);
    expect(asked).toBe(1);

    await show('');
    await settled(page, requests);
    const after = await rowsInView(page);
    expect(after.first).toEqual(before.first);
  });

  // The table asks for one thing at a time, and a live refresh asks for every
  // loaded page again. Sent while the reader scrolled, it held back the rows
  // they scrolled into for as long as it took to answer.
  test('rows the reader scrolls into load before a live update, which waits until they stop', async ({ page }) => {
    await openTable(page, LONG);
    await page.waitForFunction(() => {
      const root = document.querySelector('[x-data="global_sse"]');
      return root !== null && (window as any).Alpine?.$data?.(root)?.connected === true;
    });
    const feid = await page.locator('[data-table-config]').first()
      .evaluate(el => JSON.parse(el.getAttribute('data-table-config') || '{}').feid as string);

    // Rows take a while to arrive, as across a network.
    await page.route(url => url.pathname.endsWith('/table/row'), async route => {
      await new Promise(resolve => setTimeout(resolve, 250));
      await route.continue();
    });
    // Every scroll and every request for rows is noted in the page's own
    // time: a scroll before the table hears of it, a request as the page
    // sends it.
    await scrollArea(page).evaluate(area => {
      const scrolls: number[] = (window as any).scrolls = [];
      document.addEventListener('scroll', event => {
        if (event.target === area) scrolls.push(performance.now());
      }, { capture: true, passive: true });
      const sent: { live: boolean; at: number }[] = (window as any).sent = [];
      const send = window.fetch.bind(window);
      window.fetch = (input, init) => {
        const url = new URL(typeof input === 'string' ? input : input instanceof URL ? input.href : input.url, location.href);
        if (url.pathname.endsWith('/table/row')) {
          sent.push({ live: url.searchParams.get('live_refresh') === 'true', at: performance.now() });
        }
        return send(input, init);
      };
    });

    // The reader scrolls down steadily, and a row far below is removed
    // meanwhile, as another user's edit would. It moves none of theirs.
    await scrollArea(page).hover();
    let editedAt = 0;
    for (let step = 0; step < 40; step++) {
      await page.mouse.wheel(0, 100);
      await page.waitForTimeout(50);
      if (step === 4) {
        const removed = await page.request.post(`/e2e/entries?remove=${ENTRIES - 5}&feid=${encodeURIComponent(feid)}`);
        expect(removed.status()).toBe(204);
        editedAt = await page.evaluate(() => performance.now());
      }
    }

    // The table asked for its rows again once, only after the reader had
    // stopped for as long as it waits after a scroll (150 ms, less a little
    // for a coarse clock). Rows went on loading after the edit. A scroll just
    // before the request came once the table had decided to send it: it doesn't
    // count, and there is at most one, as the wheel turns every 50 ms.
    const rowRequests = () => page.evaluate(() => (window as any).sent as { live: boolean; at: number }[]);
    await expect.poll(async () => (await rowRequests()).filter(request => request.live).length).toBe(1);
    const requests = await rowRequests();
    const live = requests.find(request => request.live)!;
    const lastScroll = await page.evaluate(at => Math.max(...((window as any).scrolls as number[]).filter(scroll => scroll < at - 40)), live.at);
    expect(Number.isFinite(lastScroll), 'the reader scrolled before the live refresh').toBe(true);
    expect(live.at - lastScroll, 'the live refresh went while the reader scrolled').toBeGreaterThanOrEqual(145);
    expect(requests.filter(request => !request.live && request.at > editedAt).length).toBeGreaterThan(2);
    await expect(page.locator('table.ir-table')).toHaveAttribute('aria-rowcount', String(ENTRIES));
  });

  test('a reader who goes everywhere keeps no more rows than the window', async ({ page }) => {
    const requests = await openTable(page, LONG);
    const elements = await page.evaluate(() => document.getElementsByTagName('*').length);
    for (const share of [0.9, 0.1, 0.7, 0.3, 1.2, 0.5, -0.2]) {
      await dragThumb(page, share, requests);
      const metrics = await scrollMetrics(page);
      const view = await rowsInView(page);
      expect(view.first!.entry, `the rows at ${share}`).toBe(await entryAt(page, metrics.top));
      // A drag goes about as far into the result as along the track.
      const along = Math.min(1, Math.max(0, share));
      expect(Math.abs(view.first!.entry! - along * ENTRIES), `the rows at ${share}`).toBeLessThan(ENTRIES * 0.05);
      expect(view.loaded).toBeLessThanOrEqual(MOST_ROWS);
    }
    await wheel(page, 600, 30);
    await settled(page, requests);
    expect((await rowsInView(page)).loaded).toBeLessThanOrEqual(MOST_ROWS);
    // As many elements as when the table opened, give or take the rows.
    const now = await page.evaluate(() => document.getElementsByTagName('*').length);
    expect(now - elements).toBeLessThan(MOST_ROWS * 8);
  });

  test('a result taller than a browser can draw still reaches its last row', async ({ page }) => {
    const requests = await openTable(page, HUGE);
    // Chromium and WebKit draw no more than about 33.5 million device pixels,
    // and Firefox about 17.9 million CSS pixels, so the table keeps its
    // spaces and rows under 16 million CSS pixels, fewer at a higher pixel
    // ratio.
    const { height, ratio } = await scrollArea(page).evaluate(area => ({ height: area.scrollHeight, ratio: window.devicePixelRatio }));
    const tallest = 16_000_000 / Math.max(1, ratio);
    expect(height).toBeLessThanOrEqual(tallest + 1_000);
    expect(height).toBeGreaterThan(tallest * 0.95);

    await dragThumb(page, 0.5, requests);
    let view = await rowsInView(page);
    expect(view.first!.entry).toBeGreaterThan(480_000);
    expect(view.first!.entry).toBeLessThan(520_000);

    await dragThumb(page, 1.2, requests);
    view = await rowsInView(page);
    expect(view.last!.entry).toBe(1_000_000);
    expect(Math.abs(view.last!.gap)).toBeLessThanOrEqual(1);

    // Scrolling up from the end loads rows above without moving the view.
    await startRecordingFrames(page);
    await wheel(page, -120, 20);
    await settled(page, requests);
    const { jumps } = await stopRecordingFrames(page);
    expect(jumps).toEqual([]);

    await page.keyboard.press('Home');
    await settled(page, requests);
    view = await rowsInView(page);
    expect(view.first!.entry).toBe(1);
  });
});

test.describe('An infinite table whose scrollbar covers every row, with the rest of the table', () => {
  // The first row wholly in view below the header.
  const firstWhollyInView = (page: Page) => scrollArea(page).evaluate(area => {
    const header = area.querySelector('thead')?.getBoundingClientRect().height ?? 0;
    const top = area.getBoundingClientRect().top + area.clientTop + header;
    return Array.from(area.querySelectorAll<HTMLElement>('tbody.ir-table-body > tr[data-row-id]'))
      .find(row => row.getBoundingClientRect().top >= top - 0.5)!.dataset.rowId!;
  });

  test('selected rows stay selected when their rows are dropped and load again', async ({ page }) => {
    const requests = await openTable(page, LONG_SELECT);
    const table = page.locator('[data-table-root]');
    const selection = (id: string) => page.locator(`tbody.ir-table-body > tr[data-row-id="${id}"] [data-table-select-row]`);
    const firstIds = await rows(page).evaluateAll(list => list.slice(0, 3).map(row => (row as HTMLElement).dataset.rowId!));
    for (const id of firstIds) await selection(id).check();

    await dragThumb(page, 0.5, requests);
    expect((await rowsInView(page)).first!.entry).toBeGreaterThan(1000);
    await selection(await firstWhollyInView(page)).check();
    await expect(table.getByText('4 selected', { exact: true })).toBeVisible();

    // The first rows were dropped for the ones in the middle, and come back.
    await dragThumb(page, -0.2, requests);
    expect((await rowsInView(page)).first!.entry).toBe(1);
    for (const id of firstIds) await expect(selection(id)).toBeChecked();

    const counted = page.waitForResponse(response =>
      response.url().includes('/bulk-actions/count-selected') && response.ok());
    await table.getByRole('button', { name: 'Count selected', exact: true }).click();
    expect((await counted).headers()['x-iridium-e2e-selected-count']).toBe('4');
  });

  test('a sort after a jump starts the sorted rows at the top, and the scrollbar still covers every row', async ({ page }) => {
    const requests = await openTable(page, LONG_SELECT);
    await dragThumb(page, 0.5, requests);
    const header = page.locator('th[data-col-key="Name"]');

    for (const [direction, first] of [['asc', 1], ['desc', ENTRIES]] as const) {
      const reloaded = page.waitForResponse(response => response.url().includes('/table/data') && response.ok());
      await header.click();
      await reloaded;
      await settled(page, requests);
      await expect(page).toHaveURL(new RegExp(`sort%5BName%5D=${direction}`));

      const metrics = await scrollMetrics(page);
      const view = await rowsInView(page);
      expect(metrics.top).toBe(0);
      expect(view.first!.entry, `sorted ${direction}`).toBe(first);
      expect(view.first!.rowIndex).toBe('2');
      const rowHeight = await rows(page).first().evaluate(row => row.getBoundingClientRect().height);
      expect(metrics.height).toBeGreaterThan(ENTRIES * rowHeight * 0.99);
    }
  });

  // A reload brings the first rows. A table that shows more of them had an empty
  // place at its bottom, until the reader scrolled.
  test('a tall table is full of rows again after a sort', async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 2000 });
    const requests = await openTable(page, LONG_SELECT);
    const handle = page.locator('.ir-table-infinite-resize-handle, .ir-table-infinite-footer-resize-handle');
    const box = (await handle.boundingBox())!;
    const [x, y] = [box.x + box.width / 2, box.y + box.height / 2];
    await page.mouse.move(x, y);
    await page.mouse.down();
    await page.mouse.move(x, y + 1200, { steps: 5 });
    await page.mouse.up();
    await settled(page, requests);
    expect((await rowsInView(page)).last!.gap, 'full before the sort').toBeLessThanOrEqual(0.5);

    for (const direction of ['asc', 'desc']) {
      const reloaded = page.waitForResponse(response => response.url().includes('/table/data') && response.ok());
      await page.locator('th[data-col-key="Name"]').click();
      await reloaded;
      await settled(page, requests);
      await expect(page).toHaveURL(new RegExp(`sort%5BName%5D=${direction}`));
      const view = await rowsInView(page);
      expect(view.first!.rowIndex).toBe('2');
      expect(view.last!.gap, `the empty place below the rows, sorted ${direction}`).toBeLessThanOrEqual(0.5);
    }
  });

  test('a column resized by hand keeps its width while rows load', async ({ page }) => {
    const requests = await openTable(page, LONG_SELECT);
    const name = page.locator('th[data-col-key="Name"]');
    const before = (await name.boundingBox())!.width;
    const divider = (await name.locator('.ir-table-col-resize-handle').boundingBox())!;
    const y = divider.y + divider.height / 2;
    const x = divider.x + divider.width / 2;
    await page.mouse.move(x, y);
    await page.mouse.down();
    await page.mouse.move(x + 120, y, { steps: 6 });
    await page.mouse.up();
    const resized = (await name.boundingBox())!.width;
    expect(resized).toBeGreaterThan(before + 60);

    for (const share of [0.5, 1.2, 0.3]) {
      await dragThumb(page, share, requests);
      expect((await name.boundingBox())!.width, `after a drag to ${share}`).toBeCloseTo(resized, 0);
    }
  });

  test('keyboard navigation walks on into rows that load as it goes', async ({ page }) => {
    await openTable(page, LONG);
    const active = () => page.evaluate(() => {
      const name = document.activeElement?.querySelector?.('td[data-col-key="Name"]')?.textContent?.trim() ?? '';
      return Number(/^Entry (\d+)$/.exec(name)?.[1] ?? 0);
    });

    // Three pages are loaded; the walk goes on into the fifth.
    for (let entry = 1; entry <= 45; entry++) {
      await page.keyboard.press('ArrowDown');
      await expect.poll(active).toBe(entry);
    }
    await expect(page.locator('tbody.ir-table-body > tr[data-row-id]:focus')).toBeInViewport();
    for (let entry = 44; entry >= 40; entry--) {
      await page.keyboard.press('ArrowUp');
      await expect.poll(active).toBe(entry);
    }
  });

  // The column header covers the top of the rows. Going up, the active row and
  // a focused control stopped behind it, where the reader can't see them.
  for (const [state, selecting] of [['', false], [', with rows selected', true]] as const) {
    test(`going up by the keyboard stops below the column header${state}`, async ({ page }) => {
      const requests = await openTable(page, LONG_SELECT);
      const boxes = scrollArea(page).locator('[data-table-select-row]');
      if (selecting) {
        await boxes.nth(1).check();
        await expect(page.locator('[data-table-root]').getByText('1 selected', { exact: true })).toBeVisible();
        await boxes.nth(1).blur();
      }
      const goTo = async (top: number) => {
        await scrollArea(page).evaluate((area, top) => area.scrollTo({ top, behavior: 'instant' }), top);
        await settled(page, requests);
      };
      const roomAboveFocus = () => scrollArea(page).evaluate(area =>
        document.activeElement!.getBoundingClientRect().top - area.querySelector('thead th')!.getBoundingClientRect().bottom);

      await goTo(600);
      await page.keyboard.press('ArrowDown');
      for (let step = 1; step <= 5; step++) {
        await page.keyboard.press('ArrowUp');
        expect(await roomAboveFocus(), `the active row, ${step} up`).toBeGreaterThanOrEqual(0);
      }
      await page.keyboard.press('Escape');

      await goTo(620);
      const covered = await boxes.evaluateAll(inputs => {
        const line = document.querySelector('.ir-table-scroll-wrapper thead th')!.getBoundingClientRect().bottom;
        return inputs.filter(input => input.getBoundingClientRect().bottom <= line).length - 1;
      });
      await boxes.nth(covered).focus();
      expect(await roomAboveFocus(), 'a focused control, with room for its ring').toBeGreaterThanOrEqual(3);

      // A control in the header is in view already.
      if (selecting) return;
      const before = (await scrollMetrics(page)).top;
      await page.locator('th[data-col-key="Name"] button').focus();
      expect((await scrollMetrics(page)).top).toBe(before);
    });
  }

  test('right to left, the placeholder lines start at the right, and the rows load where the reader stops', async ({ page }) => {
    const requests = await openTable(page, LONG);
    await page.evaluate(() => { document.documentElement.dir = 'rtl'; });
    let release!: () => void;
    const held = new Promise<void>(resolve => { release = resolve; });
    await page.route(url => url.pathname.endsWith('/table/row') && url.searchParams.get('live_refresh') !== 'true', async route => {
      await held;
      await route.continue();
    });

    await scrollArea(page).evaluate(area => { area.scrollTop = (area.scrollHeight - area.clientHeight) / 2; });
    await expect.poll(() => requests.length).toBe(1);
    // The Name column comes first, at the right; its line starts there.
    const line = await scrollArea(page).evaluate(area => {
      const view = area.getBoundingClientRect();
      const cell = Array.from(area.querySelectorAll<HTMLElement>('.ir-table-row-space:not([hidden]) td'))
        .find(td => td.querySelector('.ir-table-row-space-bar') !== null
          && td.getBoundingClientRect().bottom > view.top && td.getBoundingClientRect().top < view.bottom)!;
      const bar = cell.querySelector('.ir-table-row-space-bar')!.getBoundingClientRect();
      const box = cell.getBoundingClientRect();
      return { start: box.right - bar.right, end: bar.left - box.left, width: box.width, column: cell.cellIndex };
    });
    expect(line.column).toBe(0);
    expect(line.start).toBeCloseTo(8, 0);
    expect(line.end).toBeGreaterThan(line.width * 0.3);

    release();
    await settled(page, requests);
    const metrics = await scrollMetrics(page);
    expect((await rowsInView(page)).first!.entry).toBe(await entryAt(page, metrics.top));
  });
});
