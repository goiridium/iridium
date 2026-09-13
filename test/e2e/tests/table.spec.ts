import { test, expect, Page } from '@playwright/test';

/**
 * Table E2E tests - verifies rendering, sorting, searching, and navigation
 * on the Cities table page within the test panel.
 */

const TABLE_URL = '/test/city';

// Helper: navigate and wait for the table to be visible
async function gotoTable(page: Page) {
  await page.goto(TABLE_URL);
  // Use 'load' rather than 'networkidle': Iridium's HTMX keeps a persistent
  // connection, so networkidle never fires.
  await page.waitForLoadState('load');
  await page.waitForSelector('table', { state: 'visible' });
}

// -----------------------------------------------------------------------
// Basic rendering
// -----------------------------------------------------------------------

test.describe('Table - rendering', () => {
  test('renders the table with data rows', async ({ page }) => {
    await gotoTable(page);
    const rows = page.locator('table tbody tr');
    const count = await rows.count();
    expect(count).toBeGreaterThan(0);
  });

  test('renders the Name column header', async ({ page }) => {
    await gotoTable(page);
    await expect(page.locator('table thead')).toContainText('Name');
  });

  test('renders seeded city data', async ({ page }) => {
    await gotoTable(page);
    await expect(page.locator('table')).toContainText('Auckland');
  });

  test('page title shows "Cities"', async ({ page }) => {
    await gotoTable(page);
    await expect(page.locator('h1, [data-page-title]').first()).toContainText('Cities');
  });

  test('clearable text inputs show and use the clear control', async ({ page }) => {
    await gotoTable(page);

    const filter = page.locator('input[name="Region"]');
    const clear = filter.locator('xpath=ancestor::div[contains(@class, "ir-input-wrapper")]').locator('.ir-input-clear');

    await filter.fill('Edmonton');
    await expect(clear).toBeVisible();

    await clear.click();
    await expect(filter).toHaveValue('');
    await expect(clear).toBeHidden();
  });
});

// -----------------------------------------------------------------------
// Column sorting
// -----------------------------------------------------------------------

test.describe('Table - sorting', () => {
  test('repeated clicks cycle through ascending, descending, and unsorted', async ({ page }) => {
    await gotoTable(page);

    const sortControl = page.locator('[data-sort-col="Name"]');
    const readSorts = () => page.locator('[data-table-root]').evaluate((root) => {
      const table = (root as any)._x_dataStack?.find((scope: any) => scope && typeof scope.toggleSort === 'function');
      return table ? JSON.parse(JSON.stringify(table.sorts)) : null;
    });
    const clickAndWaitForTableData = async () => {
      await Promise.all([
        page.waitForResponse(resp => resp.url().includes('table/data') && resp.status() === 200),
        sortControl.click(),
      ]);
      await page.waitForTimeout(100);
    };

    expect(await readSorts()).toEqual({});

    await clickAndWaitForTableData();
    expect(await readSorts()).toEqual({ Name: 'asc' });

    await clickAndWaitForTableData();
    expect(await readSorts()).toEqual({ Name: 'desc' });

    await clickAndWaitForTableData();
    expect(await readSorts()).toEqual({});
  });

  test('clicking Name column header triggers sort request', async ({ page }) => {
    await gotoTable(page);

    // Capture the HTMX sort request
    const [request] = await Promise.all([
      page.waitForRequest(req =>
        req.url().includes('sort[') || req.url().includes('sort%5B')
      ),
      page.locator('table th').filter({ hasText: 'Name' }).first().click(),
    ]);

    expect(request.url()).toMatch(/sort/i);
  });

  test('sort request includes column name', async ({ page }) => {
    await gotoTable(page);

    const [request] = await Promise.all([
      page.waitForRequest(req =>
        req.url().includes('sort[') || req.url().includes('sort%5B')
      ),
      page.locator('table th').filter({ hasText: 'Name' }).first().click(),
    ]);

    expect(request.url()).toMatch(/Name/i);
  });

  test('sorting does not duplicate rows', async ({ page }) => {
    await gotoTable(page);

    const rowCountBefore = await page.locator('table tbody tr').count();

    // Sort the table and wait for the response to come back
    await Promise.all([
      page.waitForResponse(resp =>
        resp.url().includes('table/data') && resp.status() === 200
      ).catch(() => null),
      page.locator('table th').filter({ hasText: 'Name' }).first().click(),
    ]);
    // Allow HTMX to swap the new rows in
    await page.waitForTimeout(500);

    const rowCountAfter = await page.locator('table tbody tr').count();

    // Row count should be equal or less (never higher from duplication)
    expect(rowCountAfter).toBeLessThanOrEqual(rowCountBefore);
  });
});

// -----------------------------------------------------------------------
// Row navigation
// -----------------------------------------------------------------------

test.describe('Table - row navigation', () => {
  test('direct URL navigation to a record view page works', async ({ page }) => {
    // Navigate directly to the view page for city #1 (seeded data)
    await page.goto('/test/city/1/view');
    await page.waitForLoadState('load');

    // The page should render without error (URL should match the pattern)
    expect(page.url()).toMatch(/\/test\/city\/1\/view/);
    await expect(page.locator('body')).not.toContainText('404');
  });

  test('table row has a data-row-id attribute', async ({ page }) => {
    await gotoTable(page);

    // Each row should have a data-row-id (used by Alpine table component)
    const firstRow = page.locator('table tbody tr').first();
    const rowId = await firstRow.getAttribute('data-row-id');
    expect(rowId).not.toBeNull();
  });
});
