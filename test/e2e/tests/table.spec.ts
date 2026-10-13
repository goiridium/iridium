import { test, expect, Locator, Page } from '../fixtures';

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

test.describe('Table - accessible names', () => {
  // Every row's box was id="switch" and the select-all box id="id", none
  // with a name, and the search box had only a placeholder.
  test('selection boxes and search have their own ids and names', async ({ page }) => {
    await gotoTable(page);
    const rowBoxes = page.locator('[data-table-select-row]');
    const ids = await rowBoxes.evaluateAll(boxes => boxes.map(box => box.id));
    expect(ids.length).toBeGreaterThan(1);
    expect(new Set(ids).size).toBe(ids.length);
    await expect(page.getByRole('checkbox', { name: 'Select row' })).toHaveCount(ids.length);
    await expect(page.getByRole('checkbox', { name: 'Select visible rows' })).toHaveCount(1);
    await expect(page.getByRole('textbox', { name: 'Search' })).toHaveCount(1);
  });
});

test.describe('Table - selection header', () => {
  test('the header checkbox explains that it selects the visible rows', async ({ page }) => {
    await gotoTable(page);
    await page.locator('[data-table-select-all]').hover();
    await expect(page.locator('[role="tooltip"]', { hasText: 'Select visible rows' })).toBeVisible();
  });
});

test.describe('Table - selection bar', () => {
  test('select all takes every filtered record and keeps them after the filter is cleared', async ({ page }) => {
    await page.goto('/test/city?per_page=2');
    await page.waitForLoadState('load');
    const table = page.locator('[data-table-root]');
    const bar = table.locator('[data-table-selection-bar]');
    const selectAllMatching = bar.locator('[data-table-select-all-matching]');
    const rowBox = (name: string) => table.locator('tr', { hasText: name }).locator('[data-table-select-row]');

    await expect(bar).toBeHidden();
    await rowBox('Auckland').check();
    await expect(bar).toContainText('1 selected');
    await expect(selectAllMatching).toHaveText('Select all 15');

    const filter = page.locator('input[name="Region"]');
    await filter.fill('Kamloops');
    await expect(table.locator('tbody')).not.toContainText('Auckland');
    await expect(selectAllMatching).toHaveText('Select all 5');
    await Promise.all([
      page.waitForResponse(r => r.url().includes('table/selection') && r.status() === 200),
      selectAllMatching.click(),
    ]);
    await expect(bar).toContainText('6 selected');
    await expect(selectAllMatching).toBeHidden();

    // Without the filter, only the records it matched stay selected.
    await filter.fill('');
    await expect(table.locator('tbody')).toContainText('Auckland');
    await expect(bar).toContainText('6 selected');
    await expect(selectAllMatching).toHaveText('Select all 15');
    await expect(rowBox('Auckland')).toBeChecked();
    await expect(rowBox('Berlin')).not.toBeChecked();
    await page.locator('body').click({ position: { x: 1, y: 1 } });
    await page.keyboard.press('End');
    await expect(rowBox('Zurich')).toBeChecked();

    const verification = page.waitForResponse(r => r.url().includes('/bulk-actions/verify-selected') && r.status() === 200);
    await table.getByRole('button', { name: 'Verify selected', exact: true }).click();
    expect((await verification).headers()['x-iridium-e2e-selected-count']).toBe('6');
  });

  test('remove selections clears the selection on every page', async ({ page }) => {
    await page.goto('/test/city?per_page=2');
    await page.waitForLoadState('load');
    const table = page.locator('[data-table-root]');
    const bar = table.locator('[data-table-selection-bar]');

    await table.locator('[data-table-select-all]').check();
    await expect(bar).toContainText('2 selected');
    await bar.getByRole('button', { name: 'Remove selections' }).click();
    await expect(bar).toBeHidden();
    await expect.poll(() => table.locator('[data-table-select-row]').evaluateAll(boxes =>
      boxes.every(box => !(box as HTMLInputElement).checked),
    )).toBe(true);
  });
});

test.describe('Table - text filter', () => {
  test('filters, clears and restores without script errors', async ({ page }) => {
    const errors: string[] = [];
    page.on('pageerror', error => errors.push(error.message));
    await gotoTable(page);

    const filter = page.locator('input[name="Region"]');
    const filtered = page.waitForResponse(r => /filter%5BRegion%5D=Kamloops|filter\[Region\]=Kamloops/.test(r.url()));
    await filter.fill('Kamloops');
    await filtered;
    await expect(page.locator('table tbody')).toContainText('Toronto');
    await expect(page.locator('table tbody')).not.toContainText('Auckland');
    // The debounce has passed and the table state holds the filter.
    await expect(page).toHaveURL(/filter%5BRegion%5D=Kamloops|filter\[Region\]=Kamloops/);
    // The chip names the filter by its label, not its key.
    await expect(page.locator('.ir-active-filter-badge[data-filter-key="Region"]')).toContainText('City region: Kamloops');

    // The field follows the state the table restores from the URL.
    await page.reload();
    await expect(page.locator('input[name="Region"]')).toHaveValue('Kamloops');

    const cleared = page.waitForResponse(r => r.url().includes('/test/city') && !/Region/.test(r.url()) && r.request().method() === 'GET');
    await page.locator('input[name="Region"]').locator('xpath=ancestor::div[contains(@class, "ir-input-wrapper")]').locator('.ir-input-clear').click();
    await cleared;
    await expect(page.locator('table tbody')).toContainText('Auckland');
    await page.waitForTimeout(600);
    expect(errors).toEqual([]);
  });
});

test.describe('Table - column widths', () => {
  test('the reset control is disabled until a column is resized', async ({ page }) => {
    const errors: string[] = [];
    page.on('pageerror', error => errors.push(error.message));
    // The row menu page's Name column is resizable.
    await page.goto('/test/city/row-menu');
    await page.waitForSelector('table tbody tr', { state: 'visible' });

    // The control sits in the columns popover, which is closed.
    const reset = page.locator('button[aria-label="Reset column widths"]');
    await expect(reset).toHaveAttribute('data-disabled', 'true');

    await page.locator('[data-table-root]').evaluate(root => {
      (window as any).Alpine.$data(root).columnWidths = { Name: 240 };
    });
    await expect(reset).not.toHaveAttribute('data-disabled');
    expect(errors).toEqual([]);
  });
});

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

// -----------------------------------------------------------------------
// Row actions menu
// -----------------------------------------------------------------------

test.describe('Table - row actions menu', () => {
  async function gotoRowMenu(page: Page) {
    const errors: string[] = [];
    page.on('pageerror', error => errors.push(error.message));
    await page.goto('/test/city/row-menu');
    await page.waitForSelector('table tbody tr', { state: 'visible' });
    return errors;
  }

  // The fixed menu's left and top, which the row menu component sets.
  function menuPosition(menu: Locator) {
    return menu.evaluate(element => {
      const style = getComputedStyle(element);
      return { left: parseFloat(style.left), top: parseFloat(style.top) };
    });
  }

  test('opens where the row was right-clicked', async ({ page }) => {
    const errors = await gotoRowMenu(page);
    const cell = page.locator('table tbody tr').nth(1).locator('td', { hasText: 'Berlin' });
    const box = (await cell.boundingBox())!;
    await cell.click({ button: 'right', position: { x: 10, y: 5 } });

    const menu = page.locator('.ir-table-context-menu');
    await expect(menu).toBeVisible();
    // The menu opens two pixels right of and below the pointer.
    const position = await menuPosition(menu);
    expect(Math.abs(position.left - (box.x + 12))).toBeLessThanOrEqual(1);
    expect(Math.abs(position.top - (box.y + 7))).toBeLessThanOrEqual(1);
    expect(errors).toEqual([]);
  });

  test('opens next to its trigger', async ({ page }) => {
    const errors = await gotoRowMenu(page);
    const trigger = page.locator('table tbody tr').nth(1).locator('[data-menu-position]');
    const box = (await trigger.boundingBox())!;
    await trigger.click();

    const menu = page.locator('.ir-table-context-menu');
    await expect(menu).toBeVisible();
    // Placed below the trigger, not at the page's top left.
    await expect.poll(async () => (await menuPosition(menu)).top).toBeGreaterThanOrEqual(box.y + box.height - 1);
    expect((await menuPosition(menu)).top).toBeLessThan(box.y + box.height + 16);

    const pinned = page.waitForResponse(r => r.url().includes('/grouped-actions/2/'));
    await menu.getByText('Pin').click();
    expect((await (await pinned).allHeaders())['x-iridium-e2e-pinned']).toBe('2');
    expect(errors).toEqual([]);
  });

  // Any htmx swap on the page used to close the menu. A stored notification
  // arriving over SSE refreshes the bell's count with a swap, which closed a
  // context menu the user was reading.
  test('stays open when a notification arrives', async ({ page }) => {
    const errors = await gotoRowMenu(page);
    await page.waitForFunction(() => {
      const root = document.querySelector('[x-data="global_sse"]');
      return root !== null && (window as any).Alpine?.$data?.(root)?.connected === true;
    }, undefined, { timeout: 15_000 });
    const cell = page.locator('table tbody tr').nth(1).locator('td', { hasText: 'Berlin' });
    await cell.click({ button: 'right', position: { x: 10, y: 5 } });
    const menu = page.locator('.ir-table-context-menu');
    await expect(menu).toBeVisible();

    const countRefreshed = page.waitForResponse(response => response.url().includes('/count'));
    const status = await page.evaluate(async () => {
      const response = await fetch('/e2e/persisted-notifications?title=Heads%20up', { method: 'POST' });
      return response.status;
    });
    expect(status).toBeLessThan(300);
    await countRefreshed;
    // Let the count's swap finish before checking.
    await page.waitForTimeout(300);

    await expect(menu).toBeVisible();
    expect(errors).toEqual([]);
  });
});
