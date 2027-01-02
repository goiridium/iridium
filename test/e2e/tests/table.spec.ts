import { test, expect, Locator, Page } from '../fixtures';
import { ringCutBy } from '../support/focus_ring';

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

  test('rows appear at full opacity rather than fading in', async ({ page }) => {
    // Record the lowest opacity the rows show on any frame they are painted.
    await page.addInitScript(() => {
      (window as any).__lowestRowOpacity = 1;
      const tick = () => {
        const body = document.querySelector('.ir-table-body');
        const shown = (document.querySelector('[data-main]')?.getBoundingClientRect().height ?? 0) > 0;
        if (shown && body) {
          const opacity = Number(getComputedStyle(body).opacity);
          (window as any).__lowestRowOpacity = Math.min((window as any).__lowestRowOpacity, opacity);
        }
        requestAnimationFrame(tick);
      };
      requestAnimationFrame(tick);
    });

    for (const url of [TABLE_URL, '/test/city/infinite']) {
      await page.goto(url);
      await expect(page.locator('table tbody tr[data-row-id]').first()).toBeVisible();
      await page.waitForTimeout(300);
      expect(await page.evaluate(() => (window as any).__lowestRowOpacity), url).toBe(1);

      await page.evaluate(() => { (window as any).__lowestRowOpacity = 1; });
      const other = url === TABLE_URL ? '/test/city/infinite' : TABLE_URL;
      await page.locator(`[data-sidebar] a[href="${other}"]`).click();
      await expect(page.locator('table tbody tr[data-row-id]').first()).toBeVisible();
      await page.waitForTimeout(300);
      expect(await page.evaluate(() => (window as any).__lowestRowOpacity), `navigating to ${other}`).toBe(1);
    }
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

  // The chip list scrolls sideways, so it clips what is drawn outside it, and
  // it was as tall as its chips: a focused chip's ring was cut off above, below
  // and at the list's start.
  test("a focused filter chip's ring has room to be seen", async ({ page }) => {
    await gotoTable(page);
    const filtered = page.waitForResponse(r => /filter%5BRegion%5D=Kamloops|filter\[Region\]=Kamloops/.test(r.url()));
    await page.locator('input[name="Region"]').fill('Kamloops');
    await filtered;
    const chip = page.locator('.ir-active-filter-badge[data-filter-key="Region"]');
    await expect(chip).toBeVisible();
    // A focused chip draws its 3px ring and, around it, the base focus
    // outline, 2px wide and 2px out. The bar clips the chips while it opens.
    await expect.poll(() => ringCutBy(chip, 4)).toEqual([]);
  });

  // A chip drew Iridium's base focus outline around its own ring: two
  // indicators, where a button draws only the ring.
  test('a focused filter chip draws one focus ring, as a button does', async ({ page }) => {
    await gotoTable(page);
    const filtered = page.waitForResponse(r => /filter%5BRegion%5D=Kamloops|filter\[Region\]=Kamloops/.test(r.url()));
    await page.locator('input[name="Region"]').fill('Kamloops');
    await filtered;
    const chip = page.locator('.ir-active-filter-badge[data-filter-key="Region"]');
    await chip.focus();
    const look = await chip.evaluate(element => {
      const style = getComputedStyle(element);
      return { focusVisible: element.matches(':focus-visible'), outline: style.outlineStyle, ring: /0px 0px 0px 3px/.test(style.boxShadow) };
    });
    expect(look).toEqual({ focusVisible: true, outline: 'none', ring: true });
  });

  // In forced colours, as Windows high contrast uses, the browser drops every
  // shadow, so a chip that drew only its ring showed no focus there.
  test('a focused filter chip shows its focus in forced colours', async ({ page }) => {
    await page.emulateMedia({ forcedColors: 'active' });
    await gotoTable(page);
    const filtered = page.waitForResponse(r => /filter%5BRegion%5D=Kamloops|filter\[Region\]=Kamloops/.test(r.url()));
    await page.locator('input[name="Region"]').fill('Kamloops');
    await filtered;
    const chip = page.locator('.ir-active-filter-badge[data-filter-key="Region"]');
    await chip.focus();
    const outline = await chip.evaluate(element => {
      const style = getComputedStyle(element);
      return { focusVisible: element.matches(':focus-visible'), style: style.outlineStyle, width: style.outlineWidth, offset: style.outlineOffset };
    });
    expect(outline).toEqual({ focusVisible: true, style: 'solid', width: '2px', offset: '2px' });
    await expect.poll(() => ringCutBy(chip, 4)).toEqual([]);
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

test.describe('Table - lists', () => {
  // A venue's Tags are a list.
  test('a badge column shows a badge for each item, on one line', async ({ page }) => {
    await page.goto('/test/venue');
    const list = page.locator('tr[data-row-id="1"] td[data-col-key="Tags"] .ir-table-cell-badges');
    const badges = list.locator('> *');
    await expect(badges).toHaveText(['waterfront', 'all ages', 'licensed bar']);
    const boxes = () => badges.evaluateAll(all => all.map(badge => badge.getBoundingClientRect()).map(box => ({ left: box.left, right: box.right, top: box.top })));
    const wide = await boxes();
    for (let i = 1; i < wide.length; i++) {
      expect(wide[i].top).toBe(wide[0].top);
      expect(wide[i].left).toBeGreaterThan(wide[i - 1].right + 2);
    }

    // A list too long for its cell is cut, as a long text is.
    await list.evaluate(element => { (element as HTMLElement).style.width = '100px'; });
    const narrow = await boxes();
    expect(narrow.map(box => box.top)).toEqual(Array(3).fill(narrow[0].top));
    expect(await list.evaluate(element => element.scrollWidth > element.clientWidth && getComputedStyle(element).textOverflow === 'ellipsis')).toBe(true);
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

  // A click on a disabled button goes to the element around it, which opened
  // the menu. So did a right-click on the row.
  test('stays shut while its trigger is disabled', async ({ page }) => {
    const errors = await gotoRowMenu(page);
    const row = page.locator('table tbody tr', { hasText: 'Jakarta' });
    const trigger = row.getByRole('button', { name: 'Row actions' });
    await expect(trigger).toBeDisabled();
    const settled = () => page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));

    await trigger.scrollIntoViewIfNeeded();
    const box = (await trigger.boundingBox())!;
    await page.mouse.click(box.x + box.width / 2, box.y + box.height / 2);
    await settled();
    expect(await page.locator('.ir-table-context-menu').count(), 'menus after a click on the button').toBe(0);

    await row.locator('td', { hasText: 'Jakarta' }).click({ button: 'right', position: { x: 10, y: 5 } });
    await settled();
    expect(await page.locator('.ir-table-context-menu').count(), 'menus after a right-click on the row').toBe(0);
    expect(errors).toEqual([]);
  });

  // It opens beside the pointer, so a mouse on its way to it can pass over the
  // rows around. The menu closed at the first of them, and at the first move at
  // all once the row's trigger had opened it.
  for (const [when, first] of [['', false], [" after the row's trigger was used", true]] as const) {
    test(`opened by right-click${when}, stays until the mouse is well away`, async ({ page }) => {
      await page.setViewportSize({ width: 1280, height: 900 });
      const errors = await gotoRowMenu(page);
      const row = page.locator('table tbody tr').nth(1);
      const menu = page.locator('.ir-table-context-menu');
      if (first) {
        await row.locator('[data-menu-position]').click();
        await expect(menu).toBeVisible();
        await page.keyboard.press('Escape');
        await expect(menu).toHaveCount(0);
      }
      const cell = (await row.locator('td', { hasText: 'Berlin' }).boundingBox())!;
      const [x, y] = [cell.x + 30, cell.y + cell.height / 2];
      await page.mouse.click(x, y, { button: 'right' });
      await expect(menu).toHaveAttribute('data-menu-mode', 'context');
      await expect(menu).toHaveCSS('opacity', '1');

      const rowUnder = (left: number, top: number) => page.evaluate(([left, top]) =>
        document.elementFromPoint(left, top)?.closest('tr[data-row-id]')?.getAttribute('data-row-id'), [left, top]);
      const own = await rowUnder(x - 6, y);
      for (const [left, top] of [[x - 6, y], [x - 6, y - cell.height], [x - 6, y + cell.height]]) {
        await page.mouse.move(left, top, { steps: 5 });
        expect(await rowUnder(left, top) === own, 'the mouse is on the row of the menu').toBe(top === y);
        await expect(menu).toHaveAttribute('data-menu-mode', 'context');
      }
      const pin = (await menu.getByText('Pin').boundingBox())!;
      await page.mouse.move(pin.x + pin.width / 2, pin.y + pin.height / 2, { steps: 5 });
      await expect(menu).toHaveAttribute('data-menu-mode', 'context');

      const box = (await menu.boundingBox())!;
      await page.mouse.move(box.x, box.y + box.height + 120, { steps: 5 });
      await expect(menu).toHaveCount(0);

      await page.mouse.click(x, y, { button: 'right' });
      await expect(menu).toHaveCSS('opacity', '1');
      await page.mouse.move(x - 6, y + cell.height, { steps: 5 });
      const pinned = page.waitForResponse(r => r.url().includes('/grouped-actions/2/'));
      await menu.getByText('Pin').click();
      expect((await (await pinned).allHeaders())['x-iridium-e2e-pinned']).toBe('2');
      expect(errors).toEqual([]);
    });
  }

  // The menu was measured before it was shown and taken for 160px tall, so a
  // taller one opened low on the page ran off its bottom, where its own
  // scrolling couldn't bring the last items back.
  test('a long menu opened by right-click stays in the window and scrolls', async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 600 });
    const errors = await gotoRowMenu(page);
    const menu = page.locator('.ir-table-context-menu');
    const panel = menu.locator('.ir-menu-panel');
    // The page's items, many times over.
    await page.evaluate(() => {
      new MutationObserver(() => {
        const items = document.querySelector('.ir-table-context-menu .ir-menu-panel');
        if (!items || items.querySelector('[data-test-filler]')) return;
        const first = items.querySelector('.ir-menu-submenu')!;
        for (let i = 0; i < 40; i++) {
          const filler = first.cloneNode(true) as HTMLElement;
          filler.dataset.testFiller = String(i);
          items.prepend(filler);
        }
      }).observe(document.body, { childList: true });
    });
    const cell = page.locator('table tbody tr').nth(4).locator('td').first();
    await cell.click({ button: 'right', position: { x: 10, y: 5 } });
    await expect(menu).toBeVisible();
    await expect(menu.locator('[data-test-filler]')).toHaveCount(40);

    const inWindow = async () => {
      const box = (await panel.boundingBox())!;
      return box.y >= 0 && box.y + box.height <= page.viewportSize()!.height;
    };
    await expect.poll(inWindow).toBe(true);
    const last = menu.getByRole('menuitem', { name: 'Danger zone' }).or(menu.getByRole('menuitem', { name: 'Set status' })).last();
    await panel.hover();
    await page.mouse.wheel(0, 5000);
    await expect(last).toBeInViewport({ ratio: 1 });

    // A window made smaller while the menu is open keeps it inside too.
    await page.setViewportSize({ width: 1280, height: 420 });
    await expect.poll(inWindow).toBe(true);
    expect(errors).toEqual([]);
  });

  // Opened from its trigger, a menu taller than the room above and below the
  // trigger took the side that ran over least and started above the window
  // (a short window, a phone on its side, 400% zoom), its first items out
  // of reach.
  test('a long menu opened from its trigger stays in the window', async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 420 });
    const errors = await gotoRowMenu(page);
    const menu = page.locator('.ir-table-context-menu');
    const panel = menu.locator('.ir-menu-panel');
    await page.evaluate(() => {
      new MutationObserver(() => {
        const items = document.querySelector('.ir-table-context-menu .ir-menu-panel');
        if (!items || items.querySelector('[data-test-filler]')) return;
        const first = items.querySelector('.ir-menu-submenu')!;
        for (let i = 0; i < 12; i++) {
          const filler = first.cloneNode(true) as HTMLElement;
          filler.dataset.testFiller = String(i);
          items.prepend(filler);
        }
      }).observe(document.body, { childList: true });
    });
    const trigger = page.locator('table tbody tr').nth(2).locator('[data-menu-position]');
    await trigger.scrollIntoViewIfNeeded();
    await trigger.click();
    await expect(menu).toBeVisible();
    await expect(menu.locator('[data-test-filler]')).toHaveCount(12);

    await expect.poll(async () => {
      const box = (await panel.boundingBox())!;
      return box.y >= 0 && box.y + box.height <= page.viewportSize()!.height;
    }).toBe(true);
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

// -----------------------------------------------------------------------
// Row actions menu: submenus
// -----------------------------------------------------------------------

test.describe('Table - row menu submenus', () => {
  async function openRowMenu(page: Page, rowIndex: number) {
    const errors: string[] = [];
    page.on('pageerror', error => errors.push(error.message));
    await page.goto('/test/city/row-menu');
    await page.waitForSelector('table tbody tr', { state: 'visible' });
    const row = page.locator('table tbody tr').nth(rowIndex);
    const rowId = await row.getAttribute('data-row-id');
    await row.locator('[data-menu-position]').click();
    const menu = page.locator('.ir-table-context-menu');
    await expect(menu).toBeVisible();
    return { errors, rowId, menu };
  }

  // A submenu's panel, found by its own back row (panels nest).
  const submenuOf = (page: Page, label: string) =>
    page.locator('[data-submenu-back]', { hasText: label }).locator('xpath=..');

  // Holds the row menu at the end of its entrance for a second with the
  // transition's classes still on, as on a busy machine where the timer that
  // takes them off runs late: the transition lasts longer, but its transform
  // jumps to the end. The page's CSP wants its nonce.
  async function holdRowMenuEntrance(page: Page) {
    await page.evaluate(() => {
      const style = document.createElement('style');
      style.nonce = Array.from(document.scripts).find(script => script.nonce)?.nonce ?? '';
      style.textContent = '.ir-table-context-menu.transition { transition-property: opacity !important; transition-duration: 1s !important; }';
      document.head.append(style);
    });
  }

  // Opens Set status from the keyboard, which doesn't wait for the menu to
  // settle as a pointer would, and checks the menu was still animating in.
  async function openStatusWhileMenuAnimates(page: Page, menu: Locator) {
    await menu.getByRole('menuitem', { name: 'Set status' }).focus();
    await page.keyboard.press('ArrowRight');
    const status = submenuOf(page, 'Set status');
    await expect(status).toBeVisible();
    expect(await menu.evaluate(root => getComputedStyle(root).scale)).not.toBe('none');
    // Then let it finish: the root keeps no transform.
    await expect(menu).toHaveCSS('scale', 'none');
    return status;
  }

  test('a submenu opens beside the menu on hover and runs its item', async ({ page }) => {
    const errors: string[] = [];
    page.on('pageerror', error => errors.push(error.message));
    await page.goto('/test/city/row-menu');
    await page.waitForSelector('table tbody tr', { state: 'visible' });
    const row = page.locator('table tbody tr').nth(1);
    const rowId = await row.getAttribute('data-row-id');
    // Right-click near the left, so the submenu has room on the right.
    await row.locator('td', { hasText: 'Berlin' }).click({ button: 'right', position: { x: 10, y: 5 } });
    const menu = page.locator('.ir-table-context-menu');
    await expect(menu).toBeVisible();
    await menu.getByRole('menuitem', { name: 'Set status' }).hover();
    const status = submenuOf(page, 'Set status');
    await expect(status).toBeVisible();

    const menuBox = (await menu.locator('.ir-menu-panel').boundingBox())!;
    const statusBox = (await status.boundingBox())!;
    expect(statusBox.x).toBeGreaterThanOrEqual(menuBox.x + menuBox.width - 1);
    // Its back row only shows on a phone.
    await expect(status.locator('[data-submenu-back]').first()).toBeHidden();

    const ran = page.waitForResponse(r => r.url().includes('/menu-actions/status/menu-actions/live'));
    await status.getByRole('menuitem', { name: 'Live' }).click();
    const headers = await (await ran).allHeaders();
    expect(headers['x-iridium-e2e-menu-item']).toBe('status/live');
    expect(headers['x-iridium-e2e-pinned']).toBe(rowId);
    await expect(menu).toBeHidden();
    await expect(status).toBeHidden();
    expect(errors).toEqual([]);
  });

  // While the menu animates in, its transform makes it the containing block of
  // the submenu's fixed panel. A submenu opened then was placed against the
  // wrong box: beside the menu it could land off the screen, and over it on a
  // phone it jumped to the screen's corner when the animation ended.
  test('a submenu opened while the menu animates in opens beside it', async ({ page }) => {
    const errors: string[] = [];
    page.on('pageerror', error => errors.push(error.message));
    await page.goto('/test/city/row-menu');
    await page.waitForSelector('table tbody tr', { state: 'visible' });
    await holdRowMenuEntrance(page);
    // Right-click near the left, so the submenu has room on the right.
    await page.locator('table tbody tr').nth(1).locator('td', { hasText: 'Berlin' }).click({ button: 'right', position: { x: 10, y: 5 } });
    const menu = page.locator('.ir-table-context-menu');
    await expect(menu).toBeVisible();
    const status = await openStatusWhileMenuAnimates(page, menu);

    const menuBox = (await menu.locator('.ir-menu-panel').boundingBox())!;
    const triggerBox = (await menu.getByRole('menuitem', { name: 'Set status' }).boundingBox())!;
    const statusBox = (await status.boundingBox())!;
    expect(statusBox.x).toBeGreaterThanOrEqual(menuBox.x + menuBox.width - 1);
    expect(statusBox.x).toBeLessThanOrEqual(menuBox.x + menuBox.width + 16);
    expect(Math.abs(statusBox.y - triggerBox.y)).toBeLessThanOrEqual(16);
    expect(errors).toEqual([]);
  });

  test('on a phone a submenu opened while the menu animates in covers it', async ({ page }) => {
    await page.setViewportSize({ width: 375, height: 740 });
    const errors: string[] = [];
    page.on('pageerror', error => errors.push(error.message));
    await page.goto('/test/city/row-menu');
    await page.waitForSelector('table tbody tr', { state: 'visible' });
    await holdRowMenuEntrance(page);
    await page.locator('table tbody tr').nth(1).locator('[data-menu-position]').click();
    const menu = page.locator('.ir-table-context-menu');
    await expect(menu).toBeVisible();
    const status = await openStatusWhileMenuAnimates(page, menu);

    const panelBox = (await menu.locator('.ir-menu-panel').boundingBox())!;
    const statusBox = (await status.boundingBox())!;
    expect(Math.abs(statusBox.x - panelBox.x) + Math.abs(statusBox.y - panelBox.y) + Math.abs(statusBox.width - panelBox.width)).toBeLessThanOrEqual(1);
    expect(errors).toEqual([]);
  });

  test('crossing another item on the way into a submenu keeps it open', async ({ page }) => {
    const { errors, menu } = await openRowMenu(page, 1);
    await menu.getByRole('menuitem', { name: 'Set status' }).hover();
    const status = submenuOf(page, 'Set status');
    await expect(status).toBeVisible();
    // Brush the next item, then reach the submenu before the close delay.
    // hover() waits for steady frames first, longer than that on a busy
    // machine, so the places are found while the pointer rests on the trigger.
    await page.waitForTimeout(400);
    const middleOf = async (item: Locator) => {
      const box = (await item.boundingBox())!;
      return [box.x + box.width / 2, box.y + box.height / 2] as const;
    };
    const next = await middleOf(menu.getByRole('menuitem', { name: 'Pin', exact: true }));
    const inside = await middleOf(status.getByRole('menuitem', { name: 'Draft' }));
    await page.mouse.move(...next);
    await page.mouse.move(...inside);
    await page.waitForTimeout(400);
    await expect(status).toBeVisible();

    // Resting on another item closes it.
    await menu.getByRole('menuitem', { name: 'Pin', exact: true }).hover();
    await expect(status).toBeHidden();
    await expect(menu).toBeVisible();
    expect(errors).toEqual([]);
  });

  test('nested submenus work from the keyboard', async ({ page }) => {
    const { errors, menu } = await openRowMenu(page, 1);
    const trigger = menu.getByRole('menuitem', { name: 'Set status' });
    await trigger.focus();
    await page.keyboard.press('ArrowRight');
    const status = submenuOf(page, 'Set status');
    await expect(status).toBeVisible();
    await expect(trigger).toHaveAttribute('aria-expanded', 'true');
    await expect(status.getByRole('menuitem', { name: 'Draft' })).toBeFocused();

    await page.keyboard.press('ArrowDown');
    await page.keyboard.press('ArrowDown');
    await expect(status.getByRole('menuitem', { name: 'More' })).toBeFocused();
    await page.keyboard.press('Enter');
    const more = submenuOf(page, 'More');
    await expect(more.getByRole('menuitem', { name: 'Archived' })).toBeFocused();

    // Left goes back a level and leaves the outer submenu open.
    await page.keyboard.press('ArrowLeft');
    await expect(more).toBeHidden();
    await expect(status.getByRole('menuitem', { name: 'More' })).toBeFocused();
    await page.keyboard.press('ArrowRight');
    await expect(more.getByRole('menuitem', { name: 'Archived' })).toBeFocused();
    const ran = page.waitForResponse(r => r.url().includes('/menu-actions/more/menu-actions/archived'));
    await page.keyboard.press('Enter');
    expect((await (await ran).allHeaders())['x-iridium-e2e-menu-item']).toBe('status/more/archived');
    expect(errors).toEqual([]);
  });

  test('a submenu opens to the left when the right has no room', async ({ page }) => {
    const errors: string[] = [];
    page.on('pageerror', error => errors.push(error.message));
    await page.goto('/test/city/row-menu');
    await page.waitForSelector('table tbody tr', { state: 'visible' });
    const viewport = page.viewportSize()!;
    // A right-click near the right edge: the menu is clamped inside the
    // window, with no room for a submenu on its right.
    await page.locator('table tbody tr').nth(1).click({ button: 'right', position: { x: 10, y: 5 } });
    const menu = page.locator('.ir-table-context-menu');
    await expect(menu).toBeVisible();
    await page.evaluate(width => {
      const root = document.querySelector('.ir-table-context-menu') as HTMLElement;
      root.style.left = `${width - root.offsetWidth - 8}px`;
    }, viewport.width);

    await menu.getByRole('menuitem', { name: 'Set status' }).hover();
    const status = submenuOf(page, 'Set status');
    await expect(status).toBeVisible();
    const menuBox = (await menu.locator('.ir-menu-panel').boundingBox())!;
    const statusBox = (await status.boundingBox())!;
    expect(statusBox.x + statusBox.width).toBeLessThanOrEqual(menuBox.x + 1);
    expect(errors).toEqual([]);
  });

  test('a trigger whose Can refuses the row is not shown', async ({ page }) => {
    const first = await openRowMenu(page, 0);
    test.skip(first.rowId !== '1', 'the first row is not city 1');
    await expect(first.menu.getByRole('menuitem', { name: 'Danger zone' })).toBeVisible();

    // A closed menu fades out where it was before it goes. Playwright's retry
    // could scroll the next trigger out from under it and open the next menu
    // while it was still there, and the locators below would find both.
    await page.keyboard.press('Escape');
    await expect(first.menu).toHaveCount(0);
    const second = page.locator('table tbody tr').nth(1);
    await second.locator('[data-menu-position]').click();
    const menu = page.locator('.ir-table-context-menu');
    await expect(menu.getByRole('menuitem', { name: 'Set status' })).toBeVisible();
    await expect(menu.getByRole('menuitem', { name: 'Danger zone' })).toHaveCount(0);
  });

  test('on a phone a submenu replaces the menu, with a row back', async ({ page }) => {
    await page.setViewportSize({ width: 375, height: 740 });
    const { errors, menu } = await openRowMenu(page, 1);
    const panel = menu.locator('.ir-menu-panel');
    await menu.getByRole('menuitem', { name: 'Set status' }).click();
    const status = submenuOf(page, 'Set status');
    await expect(status).toBeVisible();
    await expect(panel).toHaveCSS('visibility', 'hidden');
    // Once the menu has finished opening, the submenu sits exactly over it.
    await expect.poll(async () => {
      const panelBox = (await panel.boundingBox())!;
      const statusBox = (await status.boundingBox())!;
      return Math.abs(statusBox.x - panelBox.x) + Math.abs(statusBox.y - panelBox.y) + Math.abs(statusBox.width - panelBox.width);
    }).toBeLessThanOrEqual(1);

    await status.locator('[data-submenu-back]').first().click();
    await expect(status).toBeHidden();
    await expect(panel).toHaveCSS('visibility', 'visible');
    await expect(menu).toBeVisible();
    expect(errors).toEqual([]);
  });

  // It replaces the menu rather than opening beside it, so like the menu it
  // stays open when a mouse leaves it. It used to close a moment later, even
  // when the mouse came straight back.
  test('on a phone a submenu stays open when the mouse leaves it', async ({ page }) => {
    await page.setViewportSize({ width: 375, height: 740 });
    const { errors, menu } = await openRowMenu(page, 1);
    await menu.getByRole('menuitem', { name: 'Set status' }).click();
    const status = submenuOf(page, 'Set status');
    await expect(status).toBeVisible();

    // Out of it and straight back, then wait past the delay that closes a
    // submenu beside its menu.
    const box = (await status.boundingBox())!;
    const outside = box.y + box.height + 20 < page.viewportSize()!.height ? box.y + box.height + 10 : box.y - 10;
    await page.mouse.move(box.x + box.width / 2, outside);
    await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
    await page.waitForTimeout(600);
    await expect(status).toBeVisible();

    // Its back row still closes it.
    await status.locator('[data-submenu-back]').first().click();
    await expect(status).toBeHidden();
    await expect(menu).toBeVisible();
    expect(errors).toEqual([]);
  });
});

test.describe('Table - live toggle', () => {
  // Alpine removes data-live-enabled when updates are paused, and the rule
  // that hollowed a paused dot matched data-live-enabled="false", so a
  // paused dot kept a grey fill.
  test('a paused dot is hollow, and fills again when resumed', async ({ page }) => {
    await page.goto('/test/city/paged-actions');
    const toggle = page.locator('.ir-table-live-update-toggle');
    const fill = () => toggle.locator('.ir-table-live-update-dot').evaluate(dot => getComputedStyle(dot).backgroundColor);
    await expect(toggle).toHaveAttribute('aria-pressed', 'true');
    const live = await fill();
    expect(live).not.toBe('rgba(0, 0, 0, 0)');

    await toggle.click();
    await expect(toggle).toHaveAttribute('aria-pressed', 'false');
    await expect.poll(fill).toBe('rgba(0, 0, 0, 0)');

    await toggle.click();
    await expect(toggle).toHaveAttribute('aria-pressed', 'true');
    await expect.poll(fill).toBe(live);
  });

  // A screen reader reads the toggle's name, not its tooltip or the colour of
  // its dot.
  test('the toggle\'s name says when an update is waiting', async ({ page }) => {
    await page.goto('/test/city/paged-actions');
    const toggle = page.locator('.ir-table-live-update-toggle');
    await expect(toggle).toHaveAccessibleName('Pause live table updates');
    await toggle.click();
    await expect(toggle).toHaveAccessibleName('Resume live table updates');

    await page.evaluate(() => window.dispatchEvent(new CustomEvent('refresh-table', { detail: { sse: true } })));
    await expect(toggle).toHaveAccessibleName('Live updates paused; an update is waiting. Click to resume.');

    await toggle.click();
    await expect(toggle).toHaveAccessibleName('Pause live table updates');
  });
});
