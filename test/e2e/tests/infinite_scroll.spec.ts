import { test, expect, Page } from '../fixtures';

/**
 * Infinite scroll E2E tests - verifies that sorting and scrolling on an
 * infinite-scroll table produces the correct, non-duplicated rows.
 *
 * The seeded dataset has 15 cities (10 on page 1, 5 on page 2 at per-page=10):
 *   Page 1 ASC:  Auckland, Berlin, Calgary, Dallas, Edinburgh, Frankfurt,
 *                Glasgow, Helsinki, Istanbul, Jakarta
 *   Page 2 ASC:  Montreal, Ottawa, Toronto, Vancouver, Zurich
 *
 *   Page 1 DESC: Zurich, Vancouver, Toronto, Ottawa, Montreal,
 *                Jakarta, Istanbul, Helsinki, Glasgow, Frankfurt
 *   Page 2 DESC: Edinburgh, Dallas, Calgary, Berlin, Auckland
 */

const INFINITE_URL = '/test/city/infinite';

async function gotoInfiniteTable(page: Page) {
  await page.goto(INFINITE_URL);
  await page.waitForLoadState('load');
  await page.waitForSelector('table', { state: 'visible' });
  // Wait for Alpine to initialise the infinite scroll component
  await page.waitForFunction(() => (window as any).Alpine !== undefined, undefined, { timeout: 5_000 }).catch(() => {});
}

/** Returns the text content of each visible data cell in the Name column (index 0). */
async function getNameColumnValues(page: Page): Promise<string[]> {
  const cells = page.locator('table tbody tr[data-row-id] td:first-child');
  const count = await cells.count();
  const values: string[] = [];
  for (let i = 0; i < count; i++) {
    const text = (await cells.nth(i).textContent())?.trim() ?? '';
    if (text) values.push(text);
  }
  return values;
}

/** Waits for a table/data response and returns. */
async function waitForTableData(page: Page) {
  return page.waitForResponse(
    resp => resp.url().includes('table/data') && resp.status() === 200,
    { timeout: 5_000 },
  );
}

async function waitForAllSeededRows(page: Page) {
  await page.evaluate(() => window.scrollTo(0, document.body.scrollHeight));
  await expect(page.locator('table tbody tr[data-row-id] td:first-child')).toHaveCount(15);
}

// -----------------------------------------------------------------------
// Rendering
// -----------------------------------------------------------------------

test.describe('Infinite scroll - rendering', () => {
  test('renders the infinite table with rows', async ({ page }) => {
    await gotoInfiniteTable(page);
    const rows = page.locator('table tbody tr');
    await expect(rows.first()).toBeVisible();
    const count = await rows.count();
    expect(count).toBeGreaterThan(0);
  });

  test('renders the Name column header', async ({ page }) => {
    await gotoInfiniteTable(page);
    await expect(page.locator('table thead')).toContainText('Name');
  });

  test('shows first page of cities (ascending by default)', async ({ page }) => {
    await gotoInfiniteTable(page);
    const names = await getNameColumnValues(page);
    // The first row should be Auckland (first alphabetically)
    expect(names[0]).toBe('Auckland');
    // Berlin should appear before Jakarta on page 1
    const berlinIdx = names.indexOf('Berlin');
    const jakartaIdx = names.indexOf('Jakarta');
    expect(berlinIdx).toBeGreaterThanOrEqual(0);
    expect(jakartaIdx).toBeGreaterThan(berlinIdx);
  });

  test('does not show a traditional pagination footer', async ({ page }) => {
    await gotoInfiniteTable(page);
    // Infinite scroll tables have no "Next page" button
    await expect(page.locator('[aria-label="Next page"], .pagination-next')).toHaveCount(0);
  });

  test('never paints taller than its capped height while the page loads', async ({ page }) => {
    // Record the scroll wrapper's height on every frame the shell is shown.
    await page.addInitScript(() => {
      const frames: number[] = [];
      (window as any).__infiniteHeights = frames;
      const tick = () => {
        const wrapper = document.querySelector('.ir-table-scroll-wrapper');
        const shown = (document.querySelector('[data-main]')?.getBoundingClientRect().height ?? 0) > 0;
        if (shown && wrapper && location.pathname === '/test/city/infinite') {
          frames.push(Math.round(wrapper.getBoundingClientRect().height));
        }
        requestAnimationFrame(tick);
      };
      requestAnimationFrame(tick);
    });
    const tallestFrameAboveFinal = async () => {
      const wrapper = page.locator('.ir-table-scroll-wrapper');
      await expect(wrapper).toHaveAttribute('style', /height:/);
      await page.waitForTimeout(200);
      return page.evaluate(() => {
        const frames: number[] = (window as any).__infiniteHeights;
        const final = frames[frames.length - 1];
        return Math.max(...frames) - final;
      });
    };

    for (let i = 0; i < 3; i++) {
      await page.goto(INFINITE_URL);
      expect(await tallestFrameAboveFinal()).toBeLessThanOrEqual(1);
    }

    for (let i = 0; i < 3; i++) {
      await page.locator('[data-sidebar] a[href="/test/city"]').click();
      await expect(page).toHaveURL(/\/test\/city$/);
      await page.evaluate(() => { (window as any).__infiniteHeights.length = 0; });
      await page.locator(`[data-sidebar] a[href="${INFINITE_URL}"]`).click();
      await expect(page).toHaveURL(new RegExp(`${INFINITE_URL}$`));
      expect(await tallestFrameAboveFinal()).toBeLessThanOrEqual(1);
    }
  });
});

// -----------------------------------------------------------------------
// Sort - descending order reflects in page 1 results
// -----------------------------------------------------------------------

test.describe('Infinite scroll - sorting', () => {
  test('the table can still be resized after a sort swaps its content', async ({ page }) => {
    await gotoInfiniteTable(page);

    await Promise.all([
      waitForTableData(page),
      page.locator('[data-sort-col="Name"]').first().click(),
    ]);
    await page.waitForTimeout(300);

    const wrapper = page.locator('.ir-table-scroll-wrapper').first();
    const handle = page.locator('.ir-table-infinite-resize-handle, .ir-table-infinite-footer-resize-handle').first();
    await handle.scrollIntoViewIfNeeded();
    const before = (await wrapper.boundingBox())!.height;
    const box = (await handle.boundingBox())!;
    const x = box.x + box.width / 2;
    const y = box.y + box.height / 2;

    await page.mouse.move(x, y);
    await page.mouse.down();
    await page.mouse.move(x, y - 60, { steps: 5 });
    await page.mouse.up();

    await expect.poll(async () => (await wrapper.boundingBox())!.height).toBeLessThan(before - 30);
  });

  test('clicking Name header sorts page 1 descending', async ({ page }) => {
    await gotoInfiniteTable(page);
    await waitForAllSeededRows(page);

    // Click once for ASC (already ASC by default on first click in some implementations),
    // then again for DESC. We want DESC so click twice.
    const nameHeader = page.locator('[data-sort-col="Name"]').first();

    // First click → ASC (or first sort direction)
    await Promise.all([
      waitForTableData(page),
      nameHeader.click(),
    ]);
    await page.waitForTimeout(300);

    // Second click → DESC
    await Promise.all([
      waitForTableData(page),
      nameHeader.click(),
    ]);
    await page.waitForTimeout(300);

    const names = await getNameColumnValues(page);
    // In DESC order page 1 should start with Zurich
    expect(names[0]).toBe('Zurich');
    // Vancouver comes after Zurich
    const zurichIdx = names.indexOf('Zurich');
    const vancouverIdx = names.indexOf('Vancouver');
    expect(zurichIdx).toBeGreaterThanOrEqual(0);
    expect(vancouverIdx).toBeGreaterThan(zurichIdx);
  });

  test('rows are in descending order after sorting', async ({ page }) => {
    await gotoInfiniteTable(page);
    await waitForAllSeededRows(page);

    const nameHeader = page.locator('[data-sort-col="Name"]').first();

    // Two clicks → DESC
    await Promise.all([waitForTableData(page), nameHeader.click()]);
    await page.waitForTimeout(200);
    await Promise.all([waitForTableData(page), nameHeader.click()]);
    await page.waitForTimeout(300);

    const names = await getNameColumnValues(page);
    // Verify the visible names are in non-ascending order
    for (let i = 0; i < names.length - 1; i++) {
      expect(names[i].localeCompare(names[i + 1])).toBeGreaterThanOrEqual(0);
    }
  });
});

// -----------------------------------------------------------------------
// Scroll - loading page 2 while sorted
// -----------------------------------------------------------------------

test.describe('Infinite scroll - sort + scroll', () => {
  test('rapid broadcasts replace page one with the latest hidden filter', async ({ page }) => {
    let releaseEdmonton!: () => void;
    const edmontonGate = new Promise<void>(resolve => { releaseEdmonton = resolve; });
    const requestedRegions: string[] = [];

    await page.route('**/table/data**', async route => {
      const region = new URL(route.request().url()).searchParams.get('filter[Region]') ?? '';
      if (region) requestedRegions.push(region);
      if (region === 'Edmonton') await edmontonGate;
      await route.continue();
    });

    await page.goto(`${INFINITE_URL}?per_page=2`);
    await page.waitForSelector('table', { state: 'visible' });

    const broadcastRegion = async (region: string) => {
      await page.evaluate(value => {
        window.dispatchEvent(new CustomEvent('iridium:field-broadcast', {
          detail: {
            name: 'Region',
            values: [value],
            multiple: false,
            global: true,
          },
        }));
      }, region);
    };

    const edmontonRequest = page.waitForRequest(request => {
      const url = new URL(request.url());
      return url.pathname.endsWith('/table/data') && url.searchParams.get('filter[Region]') === 'Edmonton';
    });
    await broadcastRegion('Edmonton');
    await edmontonRequest;

    await broadcastRegion('Red Deer');
    await page.waitForTimeout(50);
    await broadcastRegion('Kamloops');
    await page.waitForTimeout(50);

    const kamloopsResponse = page.waitForResponse(response => {
      const url = new URL(response.url());
      return response.status() === 200
        && url.pathname.endsWith('/table/data')
        && url.searchParams.get('filter[Region]') === 'Kamloops';
    });
    releaseEdmonton();
    await kamloopsResponse;

    // Reloads from the top render the initial infinite window, so every
    // Kamloops row arrives with the filtered response.
    await expect(page.locator('table tbody tr[data-row-id]')).toHaveCount(5);
    expect(requestedRegions).toEqual(['Edmonton', 'Kamloops']);
    expect(await getNameColumnValues(page)).toEqual([
      'Montreal',
      'Ottawa',
      'Toronto',
      'Vancouver',
      'Zurich',
    ]);
  });

  test('an aggressive upward flick reloads pages trimmed from the top', async ({ page }) => {
    await page.goto(`${INFINITE_URL}?per_page=1`);
    await page.waitForLoadState('load');
    const content = page.locator('[id^="table-content-"]');
    const wrapper = page.locator('.ir-table-scroll-wrapper');
    const rows = page.locator('tbody tr[data-row-id]');

    const initialThroughPage = Number(await content.getAttribute('data-loaded-through-page'));
    let loadedThroughPage = initialThroughPage;
    while (loadedThroughPage < 15) {
      const previousThroughPage = loadedThroughPage;
      await wrapper.evaluate(element => { element.scrollTop = element.scrollHeight; });
      await expect.poll(async () =>
        Number(await content.getAttribute('data-loaded-through-page')),
      ).toBeGreaterThan(previousThroughPage);
      loadedThroughPage = Number(await content.getAttribute('data-loaded-through-page'));
    }
    await expect(content).toHaveAttribute('data-loaded-from-page', '6');
    const pageRequests: string[] = [];
    page.on('request', request => {
      if (!request.url().includes('/table/row')) return;
      const params = new URL(request.url()).searchParams;
      pageRequests.push(`${params.get('page')} ${params.get('infinite_direction') || 'next'}`);
    });
    await wrapper.evaluate(element => { element.scrollTop = 0; });

    await expect(content).toHaveAttribute('data-loaded-from-page', '1');
    await expect(rows.first()).toHaveAttribute('data-row-id', '1');
    // Back at the top with a full window, the table must not start loading
    // forward again (that trimmed page 1 and reloaded it, endlessly).
    await page.waitForTimeout(500);
    expect(pageRequests).toEqual(['5 previous', '4 previous', '3 previous', '2 previous', '1 previous']);
    await expect(content).toHaveAttribute('data-loaded-from-page', '1');
    await expect(content).toHaveAttribute('data-loaded-through-page', '10');
  });

  test('page down and page up scroll the table by its visible rows', async ({ page }) => {
    await gotoInfiniteTable(page);
    const wrapper = page.locator('.ir-table-scroll-wrapper');
    await expect(page.locator('tbody tr[data-row-id]').first()).toBeVisible();

    await page.keyboard.press('PageDown');
    await expect.poll(() => wrapper.evaluate(element => element.scrollTop)).toBeGreaterThan(0);
    const scrolled = await wrapper.evaluate(element => element.scrollTop);
    const visible = await wrapper.evaluate(element => element.clientHeight);
    expect(scrolled).toBeLessThan(visible);

    await page.keyboard.press('PageUp');
    await expect.poll(() => wrapper.evaluate(element => element.scrollTop)).toBe(0);
  });

  test('end scrolls to the last row and home returns to the first', async ({ page }) => {
    await gotoInfiniteTable(page);
    const rows = page.locator('tbody tr[data-row-id]');
    await expect(rows).toHaveCount(15);

    await page.keyboard.press('End');
    await expect(rows.last()).toContainText('Zurich');
    await expect(rows.last()).toBeInViewport();

    await page.keyboard.press('Home');
    await expect(rows.first()).toContainText('Auckland');
    await expect(rows.first()).toBeInViewport();
    await expect.poll(() => page.locator('.ir-table-scroll-wrapper').evaluate(element => element.scrollTop)).toBe(0);
  });

  test('end loads the last page when the window has not reached it', async ({ page }) => {
    // Forward loads are refused, so only End can bring in the last page.
    await page.route('**/table/row?**', route => {
      const url = new URL(route.request().url());
      if (url.searchParams.get('infinite_direction') === 'previous') return route.continue();
      return route.abort();
    });
    await page.goto(`${INFINITE_URL}?per_page=1`);
    await page.waitForLoadState('load');
    const content = page.locator('[id^="table-content-"]');
    const rows = page.locator('tbody tr[data-row-id]');
    await expect(rows.first()).toContainText('Auckland');
    await expect(content).not.toHaveAttribute('data-loaded-through-page', '15');

    const lastPage = page.waitForResponse(response =>
      response.url().includes('table/data') && new URL(response.url()).searchParams.get('page') === '15',
    );
    await page.keyboard.press('End');
    await lastPage;
    await expect(content).toHaveAttribute('data-loaded-through-page', '15');
    await expect(rows.last()).toContainText('Zurich');
    await expect(rows.last()).toBeInViewport();
  });

  test('page 2 loads after scrolling to the bottom', async ({ page }) => {
    await gotoInfiniteTable(page);

    // Scroll to the bottom of the table to trigger the IntersectionObserver
    await page.evaluate(() => window.scrollTo(0, document.body.scrollHeight));
    await page.waitForTimeout(800);

    const names = await getNameColumnValues(page);
    // With 15 cities and default per-page=10, after one scroll we should see > 10 rows
    expect(names.length).toBeGreaterThan(10);
  });

  test('loading another page does not replace the browser URL', async ({ page }) => {
    await gotoInfiniteTable(page);
    const pageUrl = page.url();

    await waitForAllSeededRows(page);

    expect(page.url()).toBe(pageUrl);
  });

  test('loaded rows remain in correct DESC order after sorting', async ({ page }) => {
    await gotoInfiniteTable(page);
    await waitForAllSeededRows(page);

    const nameHeader = page.locator('[data-sort-col="Name"]').first();

    // Sort descending (two clicks)
    await Promise.all([waitForTableData(page), nameHeader.click()]);
    await page.waitForTimeout(200);
    await Promise.all([waitForTableData(page), nameHeader.click()]);
    await page.waitForTimeout(400);

    const names = await getNameColumnValues(page);

    // All 15 cities should be present
    expect(names.length).toBe(15);

    // The full list in DESC order should include page-2 cities after page-1 cities
    // DESC: Zurich, Vancouver, Toronto, Ottawa, Montreal (page 1),
    //       Jakarta, Istanbul, Helsinki, Glasgow, Frankfurt (page 1 cont.),
    //       Edinburgh, Dallas, Calgary, Berlin, Auckland   (page 2)
    expect(names[0]).toBe('Zurich');
    expect(names[14]).toBe('Auckland');

    // Verify the entire combined list is sorted descending
    for (let i = 0; i < names.length - 1; i++) {
      expect(names[i].localeCompare(names[i + 1])).toBeGreaterThanOrEqual(0);
    }
  });

  test('no duplicate rows after changing sort with page 2 loaded', async ({ page }) => {
    await gotoInfiniteTable(page);
    await waitForAllSeededRows(page);

    const nameHeader = page.locator('[data-sort-col="Name"]').first();

    // Sort ASC (one click)
    await Promise.all([waitForTableData(page), nameHeader.click()]);
    await page.waitForTimeout(200);

    // Change to DESC. The refresh should preserve the loaded depth and replace all rows.
    await Promise.all([waitForTableData(page), nameHeader.click()]);
    await page.waitForTimeout(400);

    const names = await getNameColumnValues(page);

    expect(names.length).toBe(15);

    // No duplicates: every city name should appear at most once
    const unique = new Set(names);
    expect(unique.size).toBe(names.length);

    // Page 1 DESC should start with Zurich
    expect(names[0]).toBe('Zurich');
  });

  test('loaded page 2 rows are not from stale unsorted state', async ({ page }) => {
    await gotoInfiniteTable(page);
    await waitForAllSeededRows(page);

    const nameHeader = page.locator('[data-sort-col="Name"]').first();

    // Sort DESC (two clicks)
    await Promise.all([waitForTableData(page), nameHeader.click()]);
    await page.waitForTimeout(200);
    await Promise.all([waitForTableData(page), nameHeader.click()]);
    await page.waitForTimeout(400);

    const names = await getNameColumnValues(page);

    // In DESC order, the page-2 cities should NOT include any page-1 DESC cities
    // Page 1 DESC: Zurich, Vancouver, Toronto, Ottawa, Montreal, Jakarta, Istanbul, Helsinki, Glasgow, Frankfurt
    // Page 2 DESC: Edinburgh, Dallas, Calgary, Berlin, Auckland
    const page2Expected = ['Edinburgh', 'Dallas', 'Calgary', 'Berlin', 'Auckland'];
    const page1Cities = ['Zurich', 'Vancouver', 'Toronto', 'Ottawa', 'Montreal', 'Jakarta', 'Istanbul', 'Helsinki', 'Glasgow', 'Frankfurt'];

    // All page 2 cities should be present
    for (const city of page2Expected) {
      expect(names).toContain(city);
    }

    // The last 5 entries should be the page-2 DESC cities in order
    const lastFive = names.slice(-5);
    expect(lastFive).toEqual(page2Expected);

    // No page-1 city should appear in the last 5
    for (const city of page1Cities) {
      expect(lastFive).not.toContain(city);
    }
  });
});

// -----------------------------------------------------------------------
// Live refresh - scrolling while its rows are on their way
// -----------------------------------------------------------------------

/**
 * The table noted the reader's place when it asked for a live refresh and went
 * back to it once the rows had arrived, which undid whatever they had scrolled
 * in between, and stopped a smooth scroll such as the one back to the top.
 */
test.describe('Infinite scroll - live refresh', () => {
  const rows = (page: Page) => page.locator('tbody tr[data-row-id]');
  const scrollArea = (page: Page) => page.locator('.ir-table-scroll-wrapper');
  const isLiveRefresh = (url: string) => new URL(url).searchParams.get('live_refresh') === 'true';

  // How far the rows can still be scrolled, up and down.
  const roomLeft = (page: Page) => scrollArea(page).evaluate(area => ({
    above: Math.round(area.scrollTop),
    below: Math.round(area.scrollHeight - area.clientHeight - area.scrollTop),
  }));

  // Opens the table, listening for live updates, once it shows `count` rows.
  async function openLiveTable(page: Page, query: string, count: number) {
    await page.goto(`${INFINITE_URL}?${query}`);
    await expect(rows(page)).toHaveCount(count);
    await expect(scrollArea(page)).toHaveAttribute('style', /height:/);
    await page.waitForFunction(() => {
      const root = document.querySelector('[x-data="global_sse"]');
      return root !== null && (window as any).Alpine?.$data?.(root)?.connected === true;
    });
  }

  // Moves Auckland to a region, as another user's edit would. The table hears
  // of it and asks for its rows, which reach it when the returned function is
  // called.
  async function holdLiveUpdate(page: Page, region: string) {
    let release!: () => void;
    const held = new Promise<void>(resolve => { release = resolve; });
    await page.route(url => isLiveRefresh(url.href), async route => {
      const response = await route.fetch();
      await held;
      await route.fulfill({ response });
    });
    const feid = await page.locator('[data-table-config]').first()
      .evaluate(el => JSON.parse(el.getAttribute('data-table-config') || '{}').feid as string);
    const asked = page.waitForRequest(request => isLiveRefresh(request.url()));
    const moved = await page.request.post(`/e2e/city-region?id=1&region=${region}&feid=${encodeURIComponent(feid)}`);
    expect(moved.status()).toBe(204);
    await asked;
    return release;
  }

  // Opens Kamloops' five cities in a table that shows two of them.
  const openKamloops = (page: Page) => openLiveTable(page, 'per_page=2&filter[Region]=Kamloops', 5);

  // Moves Auckland to Kamloops, and the reader scrolls before the rows arrive,
  // with Auckland first.
  async function scrollDuringLiveUpdate(page: Page, distance: number) {
    const release = await holdLiveUpdate(page, 'Kamloops');

    await scrollArea(page).hover();
    await page.mouse.wheel(0, distance);
    await expect.poll(async () => (await roomLeft(page))[distance > 0 ? 'below' : 'above']).toBeLessThanOrEqual(1);
    const last = await rows(page).last().boundingBox();

    release();
    await expect(rows(page)).toHaveCount(6);
    await expect(rows(page).first()).toContainText('Auckland');
    // Waits a tick, so a restore that comes after the swap is seen too.
    await page.evaluate(() => new Promise<void>(resolve => (window as any).Alpine.nextTick(resolve)));
    return { last: last! };
  }

  test('a reader who scrolls down while a live update is on its way keeps their place', async ({ page }) => {
    await openKamloops(page);

    const { last } = await scrollDuringLiveUpdate(page, 1000);

    await expect(rows(page).last()).toContainText('Zurich');
    expect(Math.abs((await rows(page).last().boundingBox())!.y - last.y), 'the last row moved').toBeLessThan(2);
  });

  test('a reader who scrolls to the top while a live update is on its way stays there', async ({ page }) => {
    await openKamloops(page);
    await scrollArea(page).evaluate(area => { area.scrollTop = area.scrollHeight; });
    await expect(rows(page).last()).toBeInViewport({ ratio: 1 });

    await scrollDuringLiveUpdate(page, -1000);

    expect((await roomLeft(page)).above, 'the table moved away from the top').toBe(0);
    await expect(rows(page).first()).toBeInViewport({ ratio: 1 });
  });

  test('back to top reaches the top when a live update lands on the way up', async ({ page }) => {
    await openLiveTable(page, 'per_page=2', 15);
    await scrollArea(page).evaluate(area => { area.scrollTop = area.scrollHeight; });
    const backToTop = page.getByRole('button', { name: 'Back to top of table' });
    await expect(backToTop).toBeVisible();
    // Auckland stays in Edmonton, so the same rows come back.
    const release = await holdLiveUpdate(page, 'Edmonton');

    // The rows arrive once the table has set off for the top.
    await page.exposeFunction('releaseLiveUpdate', release);
    await scrollArea(page).evaluate(area => {
      const from = area.scrollTop;
      area.addEventListener('scroll', function setOff() {
        if (area.scrollTop >= from) return;
        area.removeEventListener('scroll', setOff);
        (window as any).releaseLiveUpdate();
      });
      document.addEventListener('htmx:after:settle', () => {
        (window as any).swappedAt ??= area.scrollTop;
      });
    });
    await backToTop.click();

    await page.waitForFunction(() => (window as any).swappedAt !== undefined);
    const swappedAt = await page.evaluate(() => (window as any).swappedAt as number);
    expect(swappedAt, 'the rows arrived after the table had reached the top').toBeGreaterThan(0);
    await expect.poll(async () => (await roomLeft(page)).above, { message: 'the table stopped short of the top' }).toBe(0);
    await expect(rows(page)).toHaveCount(15);
  });
});
