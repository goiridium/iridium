import { test, expect, Page } from '../fixtures';

/**
 * Keyboard shortcut E2E tests on /test/city/shortcuts: a header action with the
 * shortcut N, a bulk action with Shift+A, a row action with the shortcut E and
 * a row menu whose items have shortcuts, next to the table search; and on
 * /test/city/two-tables, whose tables each have a header action with the
 * shortcut N.
 * Each action answers with an X-Iridium-E2E-Shortcut header naming itself.
 */

const URL = '/test/city/shortcuts';

// Collects the actions the page's shortcut requests ran, in order.
function recordShortcutActions(page: Page): string[] {
  const ran: string[] = [];
  page.on('response', (response) => {
    const name = response.headers()['x-iridium-e2e-shortcut'];
    if (name) ran.push(name);
  });
  return ran;
}

async function gotoShortcuts(page: Page) {
  await page.goto(URL);
  await page.waitForLoadState('load');
  await page.waitForSelector('table tbody tr', { state: 'visible' });
}

// Nothing is expected to happen, so give a request time to show up first.
async function settle(page: Page) {
  await page.waitForTimeout(400);
}

test.describe('Keyboard shortcuts', () => {
  test('a plain-letter shortcut fires on the page, not while typing in a field', async ({ page }) => {
    const ran = recordShortcutActions(page);
    await gotoShortcuts(page);

    const search = page.locator('[data-table-search]').first();
    await search.click();
    await page.keyboard.type('n');
    await settle(page);
    expect(ran).toEqual([]);
    await expect(search).toHaveValue('n');

    await search.fill('');
    await page.locator('h1, h2').first().click();
    await Promise.all([
      page.waitForResponse((r) => r.headers()['x-iridium-e2e-shortcut'] === 'new'),
      page.keyboard.press('n'),
    ]);
    expect(ran).toEqual(['new']);
  });

  // Ticking a row leaves focus on its box, and a shortcut without Ctrl, Cmd or
  // Alt took the box for a field being typed in: the bulk action's key did
  // nothing until a click elsewhere.
  test("a bulk action's shortcut runs with focus on the boxes just ticked", async ({ page }) => {
    const ran = recordShortcutActions(page);
    await gotoShortcuts(page);
    const boxes = page.locator('table tbody tr input[type="checkbox"]');
    for (const box of [boxes.nth(0), boxes.nth(1)]) {
      await box.focus();
      await page.keyboard.press('Space');
      await expect(box).toBeChecked();
    }
    await expect(boxes.nth(1)).toBeFocused();

    await page.keyboard.press('Shift+A');
    await expect.poll(() => ran).toEqual(['archive-2']);
  });

  test('a shortcut ignores Ctrl it does not name', async ({ page }) => {
    const ran = recordShortcutActions(page);
    await gotoShortcuts(page);
    await page.locator('h1, h2').first().click();

    await page.keyboard.press('Control+n');
    await settle(page);
    expect(ran).toEqual([]);
  });

  test('a row action shortcut acts on the focused row only', async ({ page }) => {
    const ran = recordShortcutActions(page);
    await gotoShortcuts(page);
    const rows = page.locator('table tbody tr[data-row-id]');
    expect(await rows.count()).toBeGreaterThan(1);

    const search = page.locator('[data-table-search]').first();

    // A clicked row has focus: its action runs once, on that row only, and
    // the key is not typed into the table search.
    const second = rows.nth(1);
    const id = await second.getAttribute('data-row-id');
    await second.locator('td').first().click();
    await Promise.all([
      page.waitForResponse((r) => r.headers()['x-iridium-e2e-shortcut'] === `edit-${id}`),
      page.keyboard.press('e'),
    ]);
    await settle(page);
    expect(ran).toEqual([`edit-${id}`]);
    await expect(search).toHaveValue('');

    // No row has focus: no row action runs, and the key goes to the search.
    await page.locator('h1').first().click();
    await page.keyboard.press('e');
    await settle(page);
    expect(ran).toEqual([`edit-${id}`]);
    await expect(search).toHaveValue('e');
  });

  // Every button listened for its own key, so one press of N ran New in both
  // tables.
  test('a shortcut two tables share runs in the one that has focus, else in the first', async ({ page }) => {
    const ran = recordShortcutActions(page);
    const hints: string[] = [];
    page.on('console', message => {
      if (message.text().includes('shortcut')) hints.push(message.text());
    });
    await page.goto('/test/city/two-tables');
    const west = page.locator('[data-table-root]').nth(1);
    await expect(west.locator('tbody tr[data-row-id]').first()).toBeVisible();

    await page.keyboard.press('n');
    await expect.poll(() => ran).toEqual(['new-east']);
    await settle(page);
    expect(ran).toEqual(['new-east']);

    await west.locator('tbody tr[data-row-id] td').first().click();
    await page.keyboard.press('n');
    await expect.poll(() => ran).toEqual(['new-east', 'new-west']);
    await settle(page);
    expect(ran).toEqual(['new-east', 'new-west']);

    // The console says so once, on a page in development.
    expect(hints).toHaveLength(1);
    expect(hints[0]).toContain('the shortcut N belongs to 2 buttons');
  });

  // A shut menu's items aren't in the page, so the key shown beside one did
  // nothing until the menu was open.
  test("a menu item's shortcut runs it on the focused row, with the menu open or shut", async ({ page }) => {
    const ran = recordShortcutActions(page);
    await gotoShortcuts(page);
    const row = page.locator('table tbody tr[data-row-id]').nth(1);
    const id = await row.getAttribute('data-row-id');
    const menu = page.locator('.ir-menu-popover');
    const search = page.locator('[data-table-search]').first();

    await row.locator('td').first().click();
    await page.keyboard.press('d');
    await expect.poll(() => ran).toEqual([`duplicate-${id}`]);
    await expect(menu).toHaveCount(0);
    // An item of a submenu.
    await page.keyboard.press('u');
    await expect.poll(() => ran).toEqual([`duplicate-${id}`, `up-${id}`]);
    await expect(menu).toHaveCount(0);

    // Open, the item runs once, and one in a shut submenu runs too.
    for (const [key, name] of [['d', 'Duplicate'], ['u', 'Move']]) {
      ran.length = 0;
      await row.getByRole('button', { name: 'Row actions' }).focus();
      await page.keyboard.press('Enter');
      await expect(menu.getByRole('menuitem', { name, exact: name === 'Move' })).toBeVisible();
      await expect(menu.getByRole('menuitem', { name: 'Duplicate' })).toBeFocused();
      await page.keyboard.press(key);
      await expect(menu).toHaveCount(0);
      await settle(page);
      expect(ran).toEqual([`${name === 'Move' ? 'up' : 'duplicate'}-${id}`]);
    }
    await expect(search).toHaveValue('');

    // No row has focus: the key goes to the search.
    ran.length = 0;
    await page.locator('h1').first().click();
    await page.keyboard.press('d');
    await expect(search).toHaveValue('d');
    await settle(page);
    expect(ran).toEqual([]);
  });

  // An item that opens a submenu showed its key, which did nothing.
  test('the shortcut of an item with a submenu opens the submenu, with the menu open or shut', async ({ page }) => {
    const ran = recordShortcutActions(page);
    await gotoShortcuts(page);
    const row = page.locator('table tbody tr[data-row-id]').nth(1);
    const id = await row.getAttribute('data-row-id');
    const menu = page.locator('.ir-menu-popover');
    const item = (name: string) => menu.getByRole('menuitem', { name, exact: true });

    await row.locator('td').first().click();
    await page.keyboard.press('m');
    await expect(item('Seen')).toBeFocused();
    await expect(item('Mark M')).toHaveAttribute('aria-expanded', 'true');
    // Escape goes back as from a submenu opened by hand.
    await page.keyboard.press('Escape');
    await expect(item('Mark M')).toBeFocused();
    await expect(item('Seen')).toBeHidden();
    await page.keyboard.press('m');
    await expect(item('Seen')).toBeFocused();
    await page.keyboard.press('Escape');
    await page.keyboard.press('Escape');
    await expect(menu).toHaveCount(0);

    // One in a submenu opens that submenu too.
    await page.keyboard.press('l');
    await expect(item('Today')).toBeFocused();
    await expect(item('Seen')).toBeVisible();
    expect(ran).toEqual([]);
    await page.keyboard.press('Enter');
    await expect.poll(() => ran).toEqual([`today-${id}`]);
  });

  test("a menu item's shortcut asks for its confirmation and opens its form with the menu shut", async ({ page }) => {
    const ran = recordShortcutActions(page);
    await gotoShortcuts(page);
    const row = page.locator('table tbody tr[data-row-id]').nth(1);
    const id = await row.getAttribute('data-row-id');
    const menu = page.locator('.ir-menu-popover');
    const confirm = page.locator('dialog[open]').getByRole('button', { name: 'Remove' });

    await row.locator('td').first().click();
    await page.keyboard.press('r');
    await expect(confirm).toBeVisible();
    await expect(menu).toBeHidden();
    await page.keyboard.press('Escape');
    await expect(confirm).toBeHidden();
    await expect(menu).toHaveCount(0);
    expect(ran).toEqual([]);

    // The row still has focus, so the key works again.
    await page.keyboard.press('r');
    await confirm.click();
    await expect.poll(() => ran).toEqual([`remove-${id}`]);
    await expect(menu).toHaveCount(0);

    await row.locator('td').first().click();
    await page.keyboard.press('w');
    await expect(page.locator('#global-modal [role="dialog"] input[name="Notes"]')).toBeVisible();
    await expect(menu).toHaveCount(0);
  });

  test("a user menu item's shortcut runs it with the menu shut", async ({ page }) => {
    const ran = recordShortcutActions(page);
    await page.goto('/modern/city');
    await expect(page.locator('.ir-menu-button').first()).toBeVisible();
    await page.keyboard.press('Alt+p');
    await expect.poll(() => ran).toEqual(['profile']);
    await expect(page.locator('.ir-menu-popover')).toHaveCount(0);
  });

  test('while a modal is open, the page behind it does not answer shortcuts', async ({ page }) => {
    const ran = recordShortcutActions(page);
    await gotoShortcuts(page);

    // A modal form action opens the global modal over the page.
    await page.getByRole('button', { name: 'Add note' }).click();
    const dialog = page.locator('#global-modal [role="dialog"]');
    await expect(dialog).toBeVisible();
    await expect(dialog.locator('input[name="Notes"]')).toBeVisible();

    // Typing into the modal's field, and pressing the key on the modal itself.
    await dialog.locator('input[name="Notes"]').fill('');
    await dialog.locator('input[name="Notes"]').pressSequentially('nnn');
    await expect(dialog.locator('input[name="Notes"]')).toHaveValue('nnn');
    await dialog.click({ position: { x: 5, y: 5 } });
    await page.keyboard.press('n');
    await settle(page);
    expect(ran).toEqual([]);
  });
});
