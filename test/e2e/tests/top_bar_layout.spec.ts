import { test, expect, Page } from '../fixtures';

/**
 * The panel's top bar holds the app's header actions, then the theme switcher
 * and the notification bell. It keeps one line: what doesn't fit goes into its
 * "More" menu. The /bar panel has five actions, "New order" marked Priority,
 * each answering with an X-Iridium-E2E-Bar header naming itself.
 */
const BAR = '.ir-nav-header-right';
const moreButton = (page: Page) => page.getByRole('button', { name: 'More', exact: true });
const menu = (page: Page) => page.locator('#ir-header-more');

// The names of the bar's controls on the page, and of those in its menu.
async function controls(page: Page) {
  return page.evaluate(() => {
    const names = (selector: string) => Array.from(document.querySelectorAll<HTMLElement>(selector))
      .filter(item => Array.from(item.children).some(child => child.getClientRects().length > 0))
      .map(item => item.querySelector('button')!)
      .map(button => button.getAttribute('aria-label') ?? Array.from(button.childNodes)
        .filter(node => node.nodeType === Node.TEXT_NODE).map(node => node.textContent!.trim()).join(''));
    return {
      bar: names('.ir-nav-header-right > .ir-nav-header-item'),
      menu: names('#ir-header-more > .ir-nav-header-item'),
    };
  });
}

async function gotoBar(page: Page, width: number, height = 800) {
  await page.setViewportSize({ width, height });
  await page.goto('/bar/regions/north');
  await expect(page.locator(BAR)).toBeVisible();
}

const answersAs = (page: Page, name: string) =>
  page.waitForResponse(response => response.headers()['x-iridium-e2e-bar'] === name);

test.describe('The "More" menu', () => {
  for (const [width, inMenu] of [
    [320, ['Invite', 'Export everything', 'Reset', 'Help']],
    [390, ['Invite', 'Export everything', 'Reset']],
    [1280, []],
  ] as [number, string[]][]) {
    test(`at ${width}px the bar is one line, with ${inMenu.length || 'no'} controls in the menu`, async ({ page }) => {
      await gotoBar(page, width);
      const { menu: folded, bar } = await controls(page);
      expect(folded).toEqual(inMenu);
      // Nothing is lost, and the bell is where it always is.
      expect(bar.length + folded.length).toBe(width < 768 ? 7 : 8);
      expect(bar.at(-1)).toBe('Open notifications');
      await expect(moreButton(page)).toHaveCount(inMenu.length > 0 ? 1 : 0);

      const header = (await page.locator('.ir-nav-header').boundingBox())!;
      expect(header.height).toBe(57);
      for (const button of await page.locator(`${BAR} > .ir-nav-header-item button:visible`).all()) {
        const box = (await button.boundingBox())!;
        expect(box.x).toBeGreaterThanOrEqual(0);
        expect(box.x + box.width).toBeLessThanOrEqual(width);
      }
      // Nothing makes the page scroll sideways.
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
    });
  }

  test('an action in the menu runs, and the menu closes', async ({ page }) => {
    await gotoBar(page, 390);
    await moreButton(page).click();
    await expect(moreButton(page)).toHaveAttribute('aria-expanded', 'true');
    const invite = menu(page).getByRole('button', { name: 'Invite' });
    await expect(invite).toBeVisible();
    await Promise.all([answersAs(page, 'invite'), invite.click()]);
    await expect(menu(page)).toBeHidden();
  });

  test('an action that asks first keeps its place until it is answered', async ({ page }) => {
    await gotoBar(page, 390);
    await moreButton(page).click();
    await menu(page).getByRole('button', { name: 'Export everything' }).click();
    const dialog = page.locator('.ir-dialog[open]');
    await expect(dialog.getByText('Export every region?')).toBeVisible();
    await expect(menu(page)).toBeVisible();
    await dialog.getByRole('button', { name: 'Cancel' }).click();
    await expect(menu(page)).toBeHidden();
    await expect(moreButton(page)).toBeFocused();

    await moreButton(page).click();
    await menu(page).getByRole('button', { name: 'Export everything' }).click();
    await Promise.all([
      answersAs(page, 'export'),
      dialog.getByRole('button', { name: 'Export everything' }).click(),
    ]);
    await expect(menu(page)).toBeHidden();
  });

  test("an action's shortcut works while the menu is shut", async ({ page }) => {
    await gotoBar(page, 390);
    await expect(menu(page)).toBeHidden();
    await Promise.all([answersAs(page, 'invite'), page.keyboard.press('i')]);
    await expect(menu(page)).toBeHidden();
  });

  test('a control with only an icon shows its name in the menu', async ({ page }) => {
    await gotoBar(page, 320);
    await moreButton(page).click();
    const shown = await menu(page).getByRole('button', { name: 'Help' }).evaluate(button => {
      const icon = button.querySelector('svg')!.getBoundingClientRect();
      const { content } = getComputedStyle(button, '::after');
      return { content, iconWidth: icon.width, iconStart: icon.left - button.getBoundingClientRect().left };
    });
    expect(shown.content).toBe('"Help"');
    expect(shown.iconWidth).toBe(16);
    expect(shown.iconStart).toBe(8);
  });

  test('the keyboard opens the menu, moves through it and leaves it', async ({ page }) => {
    await gotoBar(page, 320);
    await moreButton(page).focus();
    await page.keyboard.press('Enter');
    const item = (name: string) => menu(page).getByRole('button', { name });
    await expect(item('Invite')).toBeFocused();
    await page.keyboard.press('ArrowDown');
    await expect(item('Export everything')).toBeFocused();
    await page.keyboard.press('End');
    await expect(item('Help')).toBeFocused();
    await page.keyboard.press('Escape');
    await expect(menu(page)).toBeHidden();
    await expect(moreButton(page)).toBeFocused();

    // Tab goes on from the menu as from the bar. Leaving it shuts it.
    await page.keyboard.press('ArrowDown');
    await expect(item('Invite')).toBeFocused();
    await page.keyboard.press('Shift+Tab');
    await expect(moreButton(page)).toBeFocused();
    await expect(menu(page)).toBeVisible();
    await page.keyboard.press('Shift+Tab');
    await expect(page.getByRole('button', { name: 'Open notifications' })).toBeFocused();
    await expect(menu(page)).toBeHidden();
  });

  // RevealTopBar collapses the bar once the pointer is below it, which is where
  // the menu opens.
  test('a bar that comes out when wanted stays out while the menu is open', async ({ page }) => {
    await page.setViewportSize({ width: 800, height: 800 });
    await page.goto('/bar/regions/north?reveal');
    const height = () => page.locator('.ir-nav-header').evaluate(bar => bar.getBoundingClientRect().height);
    await expect(page.locator(BAR)).toBeAttached();
    await expect.poll(height).toBe(0);

    await page.mouse.move(500, 4);
    await expect.poll(height).toBe(57);
    await moreButton(page).click();
    const reset = menu(page).getByRole('button', { name: 'Reset' });
    await expect(reset).toBeVisible();
    await reset.hover();
    expect((await reset.boundingBox())!.y).toBeGreaterThan(57);
    const answered = answersAs(page, 'reset');
    await reset.click();
    await answered;

    // The menu shut with the click, and the bar goes with it.
    await expect(menu(page)).toBeHidden();
    await page.mouse.move(500, 600);
    await expect.poll(height).toBe(0);
  });

  test('a wider window brings the controls back, in their order', async ({ page }) => {
    await gotoBar(page, 1280);
    const { bar } = await controls(page);
    await page.setViewportSize({ width: 800, height: 800 });
    await expect(moreButton(page)).toBeVisible();
    await moreButton(page).click();
    await expect(menu(page)).toBeVisible();
    await page.setViewportSize({ width: 1280, height: 800 });
    await expect(moreButton(page)).toBeHidden();
    await expect(menu(page)).toBeHidden();
    expect(await controls(page)).toEqual({ bar, menu: [] });
  });
});

// An app that replaces the bar's view may leave the menu out.
function markup(actions: string[]): string {
  const button = (name: string, label: string, className = 'ir-btn') =>
    `<button class="${className}" data-part="${name}">${label}</button>`;
  return `<!doctype html><html><head>
    <link rel="stylesheet" href="/static/assets/css/ir-theme.css">
    <link rel="stylesheet" href="/static/assets/css/iridium.css">
    </head><body>
    <header class="ir-nav-header"><div class="ir-nav-header-actions">
      <div class="ir-nav-header-left">${button('collapser', '=', 'ir-btn-sm-ghost')}</div>
      <div class="ir-nav-header-centre"></div>
      <div class="ir-nav-header-right">
        ${actions.map((label, i) => button(`action-${i}`, label)).join('')}
        ${button('theme', 'T', 'ir-btn-ghost')}
        ${button('bell', 'B', 'ir-btn-ghost')}
      </div>
    </div></header>
    </body></html>`;
}

async function layout(page: import('@playwright/test').Page, actions: string[]) {
  await page.setContent(markup(actions));
  return page.evaluate(() => {
    const parts: Record<string, DOMRect> = {};
    document.querySelectorAll<HTMLElement>('[data-part]').forEach(element => {
      parts[element.dataset.part!] = element.getBoundingClientRect();
    });
    return { parts, header: document.querySelector('header')!.getBoundingClientRect() };
  });
}

test.beforeEach(async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 700 });
  await page.goto('/test/city');
});

test('header actions that don\'t fit on a phone leave the bell on the screen', async ({ page }) => {
  const { parts, header } = await layout(page, ['Invite', 'Export everything to a spreadsheet']);
  for (const [name, box] of Object.entries(parts)) {
    expect(box.left, `${name} starts on the screen`).toBeGreaterThanOrEqual(0);
    expect(box.right, `${name} ends on the screen`).toBeLessThanOrEqual(375);
    expect(box.bottom, `${name} sits inside the bar`).toBeLessThanOrEqual(header.bottom);
  }
});

test('a top bar whose actions fit stays one line high', async ({ page }) => {
  const { parts, header } = await layout(page, ['Invite']);
  expect(header.height).toBe(57);
  expect(Math.abs(parts['action-0'].top - parts.bell.top)).toBeLessThan(1);
});
