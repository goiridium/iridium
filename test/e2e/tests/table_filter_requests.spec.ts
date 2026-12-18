import { test, expect, Page } from '../fixtures';

/**
 * A table with a select filter above it (test/e2e/server/resources/city_select_filters.go):
 * fifteen cities, five in each of Edmonton, Kamloops and Red Deer.
 */

// Records the query of every request for the table's rows, and how many are
// in flight.
function watchRowRequests(page: Page) {
  const requests: URLSearchParams[] = [];
  let inFlight = 0;
  const isRows = (url: string) => url.includes('/table/data');
  page.on('request', request => {
    if (!isRows(request.url())) return;
    requests.push(new URL(request.url()).searchParams);
    inFlight++;
  });
  const done = (request: { url(): string }) => { if (isRows(request.url())) inFlight--; };
  page.on('requestfinished', done);
  page.on('requestfailed', done);
  return { requests, inFlight: () => inFlight };
}

test.describe('Table filter requests', () => {
  // A select dispatches its change from a nextTick callback, so setFilter's
  // refresh ran before Alpine's watchers, and the filters watcher then asked
  // for the same rows again once the first answer came back.
  test('choosing a select filter option asks for the rows once', async ({ page }) => {
    await page.goto('/test/city/select-filters');
    await expect(page.locator('tbody tr')).toHaveCount(5);
    const rows = watchRowRequests(page);

    await page.locator('.ir-select-trigger').first().click();
    await page.getByRole('option', { name: 'Red Deer' }).click();

    await expect(page.locator('tbody tr').filter({ hasNotText: 'Red Deer' })).toHaveCount(0);
    await expect.poll(() => rows.inFlight()).toBe(0);
    // A second request starts as soon as the first is answered.
    await page.waitForTimeout(500);
    expect(rows.inFlight()).toBe(0);
    expect(rows.requests).toHaveLength(1);
    expect(rows.requests[0].get('filter[Region]')).toBe('Red Deer');
  });
});
