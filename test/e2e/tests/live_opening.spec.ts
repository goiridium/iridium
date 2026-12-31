import { test, expect, Page } from '../fixtures';
import { streamConnected } from '../support/tabs';

/**
 * A live table's rows are read when the server answers, and the table can hear
 * of a change only once it is in the page and the page has its event stream.
 * What another user changed in between used to stay as it was until the next
 * change: a deleted row, still there.
 */

const TABLE = '/test/entry/paged';
const entry = (page: Page, number: number) =>
  page.locator('tbody.ir-table-body > tr[data-row-id]', { hasText: `Entry ${String(number).padStart(4, '0')}` });

// The next time the browser asks for the table, another user deletes its
// fifth entry once the server has read the rows, and before they arrive.
async function deleteOnTheWay(page: Page, told: () => Promise<unknown> = async () => {}) {
  await page.route(url => url.pathname === TABLE, async route => {
    const answer = await route.fetch();
    expect(await answer.text()).toContain('Entry 0005');
    const deleted = await page.request.post('/e2e/entries?remove=5&feid=paged-entries');
    expect(deleted.status()).toBe(204);
    await told();
    await route.fulfill({ response: answer });
  }, { times: 1 });
}

test('a row deleted as the page opens leaves the table', async ({ page }) => {
  await deleteOnTheWay(page);
  await page.goto(TABLE);
  await expect(entry(page, 4)).toBeVisible();
  await expect(entry(page, 5)).toHaveCount(0);
  await expect(entry(page, 6)).toBeVisible();
});

// The page's stream tells it of the change before the table is there to hear.
test('a row deleted as the reader goes back to the table leaves it', async ({ page }) => {
  await page.goto(TABLE);
  await expect(entry(page, 5)).toBeVisible();
  await streamConnected(page);
  await page.evaluate(() => {
    window.addEventListener('sync-paged-entries', () => { (window as any).__told = true; }, { once: true });
  });
  await page.locator('[data-sidebar] a[href="/test/city"]').first().click();
  await expect(page.getByRole('heading', { name: 'Cities', exact: true })).toBeVisible();

  await deleteOnTheWay(page, () => page.waitForFunction(() => (window as any).__told));
  await page.evaluate(() => history.back());
  await expect(entry(page, 4)).toBeVisible();
  await expect(entry(page, 5)).toHaveCount(0);
  expect(await page.evaluate(() => (window as any).__told), 'the page is the one that heard').toBe(true);
});
