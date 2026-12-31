import { test, expect, Locator, Page } from '../fixtures';

// An action menu is moved to the end of the page, away from its trigger, so
// Tab alone never reached it. Enter or an arrow on the trigger opens it at an
// item, the arrows, Home and End move between its items, Escape gives focus
// back to the trigger and Tab moves on from the trigger.

// The triggers say they open a menu, so each menu says it is one and its items
// say they are its items. A screen reader passes the arrow keys to a menu, and
// kept them for itself in what it read as a list of buttons.
test('a row menu, its submenus and the user menu are menus of menu items', async ({ page }) => {
  const trigger = await rowMenuTrigger(page);
  await trigger.click();
  const rowMenu = page.locator('.ir-table-context-menu');
  // A menu without a title is named after its trigger.
  const panel = rowMenu.getByRole('menu', { name: 'Row actions', exact: true });
  await expect(panel.getByRole('menuitem', { name: 'Pin', exact: true })).toBeVisible();
  await expect(rowMenu.locator('.ir-menu-item:not([role="menuitem"])')).toHaveCount(0);
  await expect(rowMenu.locator('.ir-menu-separator:not([role="separator"])')).toHaveCount(0);

  const setStatus = panel.getByRole('menuitem', { name: 'Set status' });
  await expect(setStatus).toHaveAttribute('aria-haspopup', 'menu');
  await setStatus.click();
  await expect(rowMenu.getByRole('menu', { name: 'Set status' }).getByRole('menuitem', { name: 'Draft' })).toBeVisible();

  await page.goto('/modern/city');
  await page.locator('.ir-menu-button').first().click();
  const userMenu = page.locator('.ir-menu-popover').getByRole('menu', { name: 'User', exact: true });
  await expect(userMenu.getByRole('menuitem', { name: 'Profile' })).toBeVisible();
});

test("a menu opened by a right click is named after the row's button too", async ({ page }) => {
  const trigger = await rowMenuTrigger(page);
  await page.locator('table tbody tr').first().click({ button: 'right' });
  const menu = page.locator('.ir-table-context-menu').getByRole('menu', { name: 'Row actions', exact: true });
  await expect(menu.getByRole('menuitem', { name: 'Pin', exact: true })).toBeVisible();
  await expect(trigger).toHaveAttribute('aria-expanded', 'false');
});

async function rowMenuTrigger(page: Page) {
  await page.goto('/test/city/row-menu');
  await page.waitForSelector('table tbody tr', { state: 'visible' });
  const row = page.locator('table tbody tr').first();
  test.skip(await row.getAttribute('data-row-id') !== '1', 'the first row is not city 1');
  return row.getByRole('button', { name: 'Row actions' });
}

test('a row menu opens from the keyboard at its first item and moves between its items', async ({ page }) => {
  const trigger = await rowMenuTrigger(page);
  await expect(trigger).toHaveAttribute('aria-haspopup', 'menu');
  await expect(trigger).toHaveAttribute('aria-expanded', 'false');

  await trigger.focus();
  await page.keyboard.press('Enter');
  const menu = page.locator('.ir-table-context-menu');
  await expect(menu.getByRole('menuitem', { name: 'Pin', exact: true })).toBeFocused();
  await expect(trigger).toHaveAttribute('aria-expanded', 'true');

  await page.keyboard.press('ArrowDown');
  await expect(menu.getByRole('menuitem', { name: 'Set status' })).toBeFocused();
  await page.keyboard.press('End');
  await expect(menu.getByRole('menuitem', { name: 'Danger zone' })).toBeFocused();
  await page.keyboard.press('ArrowDown');
  await expect(menu.getByRole('menuitem', { name: 'Pin', exact: true })).toBeFocused();
  await page.keyboard.press('ArrowUp');
  await expect(menu.getByRole('menuitem', { name: 'Danger zone' })).toBeFocused();
  await page.keyboard.press('Home');
  await expect(menu.getByRole('menuitem', { name: 'Pin', exact: true })).toBeFocused();

  await page.keyboard.press('Escape');
  await expect(menu).toHaveCount(0);
  await expect(trigger).toBeFocused();
  await expect(trigger).toHaveAttribute('aria-expanded', 'false');
});

test('the up arrow opens a row menu at its last item, and Tab leaves it as if it followed its trigger', async ({ page, browserName }) => {
  test.skip(browserName === 'webkit', "Safari's own Tab passes over buttons and links");
  const trigger = await rowMenuTrigger(page);
  // Where Tab goes from the trigger with the menu closed.
  await trigger.focus();
  await page.keyboard.press('Tab');
  await page.evaluate(() => document.activeElement?.setAttribute('data-e2e-after-trigger', ''));

  await trigger.focus();
  await page.keyboard.press('ArrowUp');
  const menu = page.locator('.ir-table-context-menu');
  await expect(menu.getByRole('menuitem', { name: 'Danger zone' })).toBeFocused();
  await page.keyboard.press('Tab');
  await expect(menu).toHaveCount(0);
  await expect(page.locator('[data-e2e-after-trigger]')).toBeFocused();

  await trigger.focus();
  await page.keyboard.press('ArrowDown');
  await expect(page.locator('.ir-table-context-menu').getByRole('menuitem', { name: 'Pin', exact: true })).toBeFocused();
  await page.keyboard.press('Shift+Tab');
  await expect(page.locator('.ir-table-context-menu')).toHaveCount(0);
  await expect(trigger).toBeFocused();
});

test('the user menu opens from the keyboard at its first item', async ({ page }) => {
  await page.goto('/modern/city');
  const trigger = page.locator('.ir-menu-button').first();
  await expect(trigger).toHaveAttribute('aria-haspopup', 'menu');
  await expect(trigger).toHaveAttribute('aria-expanded', 'false');

  await trigger.focus();
  await page.keyboard.press('Enter');
  const menu = page.locator('.ir-menu-popover');
  await expect(menu.getByRole('menuitem', { name: 'Profile' })).toBeFocused();
  await expect(trigger).toHaveAttribute('aria-expanded', 'true');

  await page.keyboard.press('Escape');
  await expect(menu).toHaveCount(0);
  await expect(trigger).toBeFocused();
  await expect(trigger).toHaveAttribute('aria-expanded', 'false');
});

test('Escape closes a menu one level at a time, each back to what opened it', async ({ page }) => {
  const trigger = await rowMenuTrigger(page);
  await trigger.focus();
  await page.keyboard.press('Enter');
  const menu = page.locator('.ir-table-context-menu');
  await expect(menu.getByRole('menuitem', { name: 'Pin', exact: true })).toBeFocused();
  await page.keyboard.press('ArrowDown');
  await expect(menu.getByRole('menuitem', { name: 'Set status' })).toBeFocused();
  await page.keyboard.press('ArrowRight');
  await expect(menu.getByRole('menuitem', { name: 'Draft' })).toBeFocused();

  await page.keyboard.press('Escape');
  await expect(menu.getByRole('menuitem', { name: 'Draft' })).toBeHidden();
  await expect(menu.getByRole('menuitem', { name: 'Set status' })).toBeFocused();
  await expect(menu.getByRole('menuitem', { name: 'Set status' })).toHaveAttribute('aria-expanded', 'false');

  await page.keyboard.press('Escape');
  await expect(menu).toHaveCount(0);
  await expect(trigger).toBeFocused();
});

// The mouse stays where it was left while a key opens something. The first
// nudge of it closed what the key had opened.
for (const { name, path, open, part } of [
  {
    name: 'a row menu', path: '/test/city/row-menu',
    open: async (page: Page) => { await page.getByRole('button', { name: 'Row actions' }).first().focus(); await page.keyboard.press('Enter'); },
    part: '.ir-table-context-menu',
  },
  {
    name: 'a submenu', path: '/test/city/shortcuts',
    open: async (page: Page) => { await page.locator('tbody tr[data-row-id]').nth(1).press('m'); },
    part: '[data-submenu-panel][data-open]',
  },
  {
    name: 'the user menu', path: '/modern/city',
    open: async (page: Page) => { await page.locator('.ir-menu-button').first().press('Enter'); },
    part: '.ir-menu-popover',
  },
  {
    name: "a select's list", path: '/test/city/select-filters',
    open: async (page: Page) => { await page.getByRole('combobox', { name: 'Region' }).press('Enter'); },
    part: '[data-popover]:has([role="listbox"])',
  },
  {
    name: 'a calendar', path: '/test/city/date-filter',
    open: async (page: Page) => { await page.locator('input[data-name="Founded"]').press('ArrowDown'); },
    part: '.flatpickr-calendar.open',
  },
  {
    name: 'the Filters popup', path: '/test/city/date-filter',
    open: async (page: Page) => { await page.locator('button[aria-label="Filters"]').press('Enter'); },
    part: '.ir-filter-popover-content:has-text("Filters")',
  },
]) {
  test(`${name} opened by a key stays until the mouse has been on it and left`, async ({ page }) => {
    await page.goto(path);
    await page.waitForSelector('table tbody tr', { state: 'visible' });
    await page.mouse.move(700, 650);
    await open(page);
    const opened = page.locator(part);
    await expect(opened).toBeVisible();

    await page.mouse.move(702, 650);
    // Closing takes less than this.
    await page.waitForTimeout(300);
    await expect(opened).toBeVisible();

    await opened.hover();
    await page.mouse.move(700, 650);
    // On a busy machine the submenu under the mouse has had time to open too.
    await expect(opened.first()).toBeHidden();
  });
}

// The Filters popup takes the focus a moment after it opens, and again after
// the list or the calendar in it has closed. The rest of the page is hidden then.
const holdsFocus = (button: Locator) => expect(button).toHaveAttribute('aria-hidden', 'true');

test('Escape closes a list or a calendar in the Filters popup, and then the popup', async ({ page }) => {
  await page.goto('/test/city/date-filter');
  const button = page.locator('button[aria-label="Filters"]');
  const popup = page.locator('.ir-filter-popover-content', { hasText: 'Filters' });
  await button.click();
  await holdsFocus(button);
  for (const [box, part] of [
    [popup.getByRole('combobox', { name: 'Region' }), page.getByRole('listbox')],
    [popup.locator('input[data-name="Inspected"]'), page.locator('.flatpickr-calendar.open')],
  ]) {
    await box.click();
    await expect(part).toBeVisible();
    await page.keyboard.press('Escape');
    await expect(part).toBeHidden();
    await expect(button).toHaveAttribute('aria-expanded', 'true');
    await expect(box).toBeFocused();
    await holdsFocus(button);
  }
  await page.keyboard.press('Escape');
  await expect(button).toHaveAttribute('aria-expanded', 'false');
  await expect(popup).toBeHidden();
});

// The popup gave the focus to its button as a calendar opened in it, so the
// arrow keys did nothing there and Enter closed the popup.
test('a date can be picked by keys in the Filters popup', async ({ page }) => {
  await page.goto('/test/city/date-filter');
  const button = page.locator('button[aria-label="Filters"]');
  await button.press('Enter');
  await holdsFocus(button);
  const box = page.locator('.ir-filter-popover-content input[data-name="Inspected"]');
  const calendar = page.locator('.flatpickr-calendar.open');
  await box.press('ArrowDown');
  await expect(calendar).toBeVisible();
  await expect(box).toBeFocused();
  await page.keyboard.press('ArrowDown');
  await expect(calendar.locator('.flatpickr-day:focus')).toHaveCount(1);
  await page.keyboard.press('Enter');
  await expect(calendar).toHaveCount(0);
  await expect(box).not.toHaveValue('');

  await holdsFocus(button);
  await page.keyboard.press('Escape');
  await expect(button).toHaveAttribute('aria-expanded', 'false');
  await expect(button).toBeFocused();
});

// A row's menu knew its row only until its button had opened it.
test('a menu opened by a right click closes once the mouse has left its row', async ({ page }) => {
  const trigger = await rowMenuTrigger(page);
  const row = page.locator('table tbody tr').first();
  const menu = page.locator('.ir-table-context-menu');
  for (const before of ['a row whose button was not used', 'a row whose button was used']) {
    await test.step(before, async () => {
      await row.locator('td').first().click({ button: 'right' });
      await expect(menu).toBeVisible();
      // To the page's heading at once, over no other row.
      await page.locator('[data-main] h1').hover();
      await expect(menu).toHaveCount(0);
    });
    await trigger.click();
    await expect(menu).toBeVisible();
    await page.keyboard.press('Escape');
    await expect(menu).toHaveCount(0);
  }
});

// Safari sends a click once the button of a Ctrl+click is let go, unlike for
// any other right click. It closed the menu that the press had opened.
test("a Mac's Ctrl+click opens a row's menu, which stays when the button is let go", async ({ page }) => {
  test.skip(process.platform !== 'darwin', 'Ctrl+click is a right click on a Mac only');
  await rowMenuTrigger(page);
  await page.evaluate(() => {
    (window as any).clicks = 0;
    document.addEventListener('click', () => { (window as any).clicks++; }, true);
  });
  const cell = page.locator('table tbody tr').nth(1).locator('td', { hasText: 'Berlin' });
  await cell.hover();
  await page.keyboard.down('Control');
  await page.mouse.down();
  const menu = page.locator('.ir-table-context-menu');
  await expect(menu).toBeVisible();
  await page.mouse.up();
  await page.keyboard.up('Control');
  // Closing takes less than this.
  await page.waitForTimeout(300);
  await expect(menu).toBeVisible();
  expect(await page.evaluate(() => (window as any).clicks), 'the row gets no click').toBe(0);

  const pinned = page.waitForResponse(r => r.url().includes('/grouped-actions/2/'));
  await menu.getByText('Pin').click();
  expect((await (await pinned).allHeaders())['x-iridium-e2e-pinned']).toBe('2');
});
