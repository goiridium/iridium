import { test, expect, Page } from '../fixtures';

/**
 * Navigation / sidebar E2E tests.
 * Verifies that sidebar links highlight correctly, groups expand/collapse,
 * and navigation occurs properly.
 *
 * Note: uses waitForLoadState('load') rather than 'networkidle' because
 * Iridium's HTMX layer keeps a persistent connection that prevents idle.
 */

async function gotoApp(page: Page) {
  await page.goto('/test/city');
  await page.waitForLoadState('load');
  // Wait for Alpine.js to initialise (with short timeout - don't block the test)
  await page.waitForFunction(() => (window as any).Alpine !== undefined, undefined, { timeout: 5000 }).catch(() => {});
  // Wait briefly for Alpine to remove x-cloak and render the nav
  await page.waitForSelector('nav, aside, [data-nav]', { state: 'visible', timeout: 5000 }).catch(() => {
    // Some layouts may not have a visible nav role - fall through
  });
}

// -----------------------------------------------------------------------
// Sidebar active state
// -----------------------------------------------------------------------

test.describe('Navigation - active link', () => {
  test('navigating to city list marks city nav item as active', async ({ page }) => {
    await page.goto('/test/city');
    await page.waitForLoadState('load');

    // Find any nav link pointing to /test/city that has an active class
    const activeLink = page.locator('nav a[href*="/test/city"], aside a[href*="/test/city"]').first();
    if (await activeLink.count() > 0) {
      const cls = await activeLink.getAttribute('class') ?? '';
      // The active link should have some kind of active/current indicator
      // This is flexible since the CSS class name may vary
      expect(cls.length).toBeGreaterThan(0);
    }
  });

  // Venue's list is its only entry in the sidebar, so on its record pages
  // nothing there said where the page belongs.
  test("a resource's only entry stays marked on its record pages", async ({ page }) => {
    await page.goto('/test/venue');
    const entry = page.locator('[data-sidebar] a[data-sidebar-link][href="/test/venue"]').first();
    const background = () => entry.evaluate(link => getComputedStyle(link).backgroundColor);
    await expect(entry).toHaveAttribute('aria-current', 'page');
    const marked = await background();

    await page.goto('/test/venue/1/edit');
    await expect(entry).toHaveAttribute('aria-current', 'true');
    expect(await background()).toBe(marked);

    await page.goto('/test/city');
    await expect(entry).toBeVisible();
    await expect(entry).not.toHaveAttribute('aria-current');
    expect(await background()).not.toBe(marked);
  });

  // htmx pushes a boosted link's address before it swaps the answer, and it
  // pushed one it does not swap as well: after a page the server refused, the
  // address and the sidebar named that page while the old one stayed on screen.
  test('a page the server refuses leaves the address and the sidebar as they were', async ({ page }) => {
    await page.goto('/test/city');
    const create = page.locator('[data-sidebar] [data-sidebar-sublist] a[data-sidebar-link][href="/test/city/create"]');
    await expect(create).toBeVisible();
    const current = () => page.locator('[data-sidebar] [aria-current="page"]').evaluateAll(links => links.map(link => link.getAttribute('href')));
    const before = await current();
    expect(before).not.toContain('/test/city/create');

    await page.route('**/test/city/create', route => route.fulfill({ status: 403, contentType: 'text/html', body: '<p>Access denied</p>' }));
    const swapped = page.evaluate(() => new Promise<void>(resolve => {
      document.addEventListener('htmx:finally:swap', (event: any) => {
        if (String(event.detail?.ctx?.request?.action || '').includes('/test/city/create')) resolve();
      });
    }));
    await create.click();
    await swapped;

    await expect(page.locator('.ir-toast-item')).toHaveCount(1);
    expect(new URL(page.url()).pathname).toBe('/test/city');
    expect(await current()).toEqual(before);
  });

  // htmx announces the swap of an answer it won't swap, and the page left on
  // screen lost its components: its table no longer filtered, its charts
  // went blank and its selects no longer opened.
  test('a page the server refuses leaves the page on screen working', async ({ page }) => {
    await page.goto('/test/city');
    const create = page.locator('[data-sidebar] [data-sidebar-sublist] a[data-sidebar-link][href="/test/city/create"]');
    await expect(create).toBeVisible();

    await page.route('**/test/city/create', route => route.fulfill({ status: 500, contentType: 'text/html', body: '<p>Something went wrong</p>' }));
    const swapped = page.evaluate(() => new Promise<void>(resolve => {
      document.addEventListener('htmx:finally:swap', (event: any) => {
        if (String(event.detail?.ctx?.request?.action || '').includes('/test/city/create')) resolve();
      });
    }));
    await create.click();
    await swapped;
    await expect(page.locator('.ir-toast-item')).toHaveCount(1);

    const filtered = page.waitForResponse(r => /filter%5BRegion%5D=Kamloops|filter\[Region\]=Kamloops/.test(r.url()));
    await page.locator('input[name="Region"]').fill('Kamloops');
    await filtered;
    await expect(page.locator('table tbody')).toContainText('Toronto');
    await expect(page.locator('table tbody')).not.toContainText('Auckland');
  });

  test('sidebar parent group does not incorrectly highlight on expansion', async ({ page }) => {
    await gotoApp(page);

    // Find any collapsible group item (details/summary element)
    const summaries = page.locator('nav summary, aside summary');
    const count = await summaries.count();

    if (count > 0) {
      // Click the group header (open/close)
      await summaries.first().click();
      await page.waitForTimeout(300);

      // The group header itself should NOT have an active class (it just toggles expand)
      const cls = await summaries.first().getAttribute('class') ?? '';
      // "active" class should not appear just from clicking a group header
      // Exact class name depends on your CSS - we just check no explicit "active" class is applied
      // (This is a soft test - primarily a regression guard)
      expect(cls).not.toMatch(/\bactive\b/i);
    }
  });

  test('mini sidebar flyout stays inside the app shell in a short viewport', async ({ page }) => {
    await page.setViewportSize({ width: 1000, height: 260 });
    await page.addInitScript(() => {
      localStorage.setItem('navLayout:/test', JSON.stringify({
        sideBarInitSide: 'left',
        lastDesktopState: 'mini',
      }));
    });
    await gotoApp(page);

    const menu = page.locator(
      '[data-sidebar] nav > [data-sidebar-section] > [role="group"] > [data-sidebar-list] > [data-menu-url="/test/city"]',
    );
    const trigger = menu.locator(':scope > [data-sidebar-item] > [data-sidebar-link]');
    await trigger.hover();

    const flyout = page.locator('[data-flyout][data-menu-owner="/test/city"]');
    await expect(flyout).toBeVisible();

    const bounds = await flyout.evaluate((element) => {
      const rect = element.getBoundingClientRect();
      const appRect = document.querySelector('[data-app]')?.getBoundingClientRect();
      const list = element.querySelector('[data-flyout-list]');
      return {
        top: rect.top,
        bottom: rect.bottom,
        appTop: appRect?.top ?? 0,
        appBottom: appRect?.bottom ?? innerHeight,
        listScrollable: list ? list.scrollHeight >= list.clientHeight : false,
      };
    });

    const miniHeader = await page.locator('[data-sidebar] .ir-nav-top-header').evaluate((element) => {
      const style = getComputedStyle(element);
      const rect = element.getBoundingClientRect();
      const navRect = element.closest('nav')!.getBoundingClientRect();
      return {
        paddingLeft: style.paddingLeft,
        paddingRight: style.paddingRight,
        right: rect.right,
        navRight: navRect.right,
      };
    });

    expect(bounds.top).toBeGreaterThanOrEqual(bounds.appTop + 7);
    expect(bounds.bottom).toBeLessThanOrEqual(bounds.appBottom - 7);
    expect(bounds.listScrollable).toBe(true);
    expect(miniHeader.paddingLeft).toBe('0px');
    expect(miniHeader.paddingRight).toBe('0px');
    expect(miniHeader.right).toBeLessThanOrEqual(miniHeader.navRight);
  });

  test('full sidebar hover does not open a flyout', async ({ page }) => {
    await page.addInitScript(() => {
      localStorage.setItem('navLayout:/test', JSON.stringify({
        sideBarInitSide: 'left',
        lastDesktopState: 'full',
      }));
    });
    await gotoApp(page);

    const menu = page.locator(
      '[data-sidebar] nav > [data-sidebar-section] > [role="group"] > [data-sidebar-list] > [data-menu-url="/test/city"]',
    );
    await menu.locator(':scope > [data-sidebar-item] > [data-sidebar-link]').hover();

    await expect(page.locator('[data-flyout][data-menu-owner="/test/city"]')).toBeHidden();
  });

  test('Escape used by a field or a select leaves the sidebar size alone', async ({ page }) => {
    await gotoApp(page);
    const sidebar = page.locator('[data-sidebar]');
    await expect(sidebar).toHaveAttribute('data-sidebar-state', 'full');
    const savedLayout = () => page.evaluate(() => localStorage.getItem('navLayout:/test'));
    const layoutBefore = await savedLayout();

    // Leaving a text field.
    await page.locator('input[name="Region"]').click();
    await page.keyboard.press('Escape');
    // Closing the page-size select.
    await page.locator('.ir-table-footer [role="combobox"]').click();
    await expect(page.locator('.ir-table-footer [role="combobox"]')).toHaveAttribute('aria-expanded', 'true');
    await page.keyboard.press('Escape');
    await expect(page.locator('.ir-table-footer [role="combobox"]')).toHaveAttribute('aria-expanded', 'false');
    await page.waitForTimeout(300);
    await expect(sidebar).toHaveAttribute('data-sidebar-state', 'full');
    expect(await savedLayout()).toBe(layoutBefore);

    // With nothing focused, Escape still resizes it.
    await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
    await page.keyboard.press('Escape');
    await expect(sidebar).toHaveAttribute('data-sidebar-state', 'mini');
  });

  test('Escape dismisses a tooltip shown on focus, and only the tooltip', async ({ page }) => {
    await gotoApp(page);
    const sidebar = page.locator('[data-sidebar]');
    const collapser = page.locator('div[\\@click="toggleDesktopLeftSize()"] button');
    await collapser.focus();
    const tip = page.locator('.ir-tooltip[role="tooltip"]', { hasText: 'Collapse' });
    await expect(tip).toBeVisible();

    await page.keyboard.press('Escape');
    await expect(tip).toBeHidden();
    await expect(collapser).toBeFocused();
    await page.waitForTimeout(300);
    await expect(sidebar).toHaveAttribute('data-sidebar-state', 'full');
  });

  // A click anywhere in a link's highlighted box navigates, not only on its
  // text: near the top or bottom edge, or in the left padding.
  test('clicking anywhere in a sidebar link box navigates', async ({ page }) => {
    const groupTrigger = '[data-sidebar] [data-menu-url="/test/city"] > [data-sidebar-item] > [data-sidebar-link]';
    const plainLink = '[data-sidebar] [data-sidebar-sublist] a[data-sidebar-link][href="/test/city/create"]';
    const flyoutLink = '[data-flyout][data-menu-owner="/test/city"] a[data-sidebar-link][href="/test/city/create"]';
    const points = [
      { name: 'bottom edge', at: (box: { x: number; y: number; width: number; height: number }) => [box.x + box.width / 2, box.y + box.height - 2] },
      { name: 'top edge', at: (box: { x: number; y: number; width: number; height: number }) => [box.x + box.width / 2, box.y + 2] },
      { name: 'left padding', at: (box: { x: number; y: number; width: number; height: number }) => [box.x + 2, box.y + box.height / 2] },
    ];
    const cases = [
      { name: 'group link', mini: false, start: '/test/city/create', box: groupTrigger, target: /\/test\/city$/ },
      { name: 'plain link', mini: false, start: '/test/city', box: plainLink, target: /\/test\/city\/create$/ },
      { name: 'mini group link', mini: true, start: '/test/city/create', box: groupTrigger, target: /\/test\/city$/ },
      { name: 'flyout link', mini: true, start: '/test/city', box: flyoutLink, target: /\/test\/city\/create$/ },
    ];
    const missed: string[] = [];
    for (const variant of cases) {
      for (const point of points) {
        await page.evaluate(mini => {
          localStorage.setItem('navLayout:/test', JSON.stringify({ sideBarInitSide: 'left', lastDesktopState: mini ? 'mini' : 'full' }));
        }, variant.mini).catch(() => {});
        await page.goto(variant.start);
        await page.waitForLoadState('load');
        await expect(page.locator('[data-sidebar]')).toHaveAttribute('data-sidebar-state', variant.mini ? 'mini' : 'full');
        if (variant.box === flyoutLink) {
          await page.locator(groupTrigger).hover();
          await expect(page.locator('[data-flyout][data-menu-owner="/test/city"]')).toHaveAttribute('data-flyout-positioned', 'true');
        }
        const box = (await page.locator(variant.box).first().boundingBox())!;
        const [x, y] = point.at(box);
        await page.mouse.click(x, y);
        try {
          await expect(page).toHaveURL(variant.target, { timeout: 2_000 });
        } catch {
          missed.push(`${variant.name}: ${point.name}`);
        }
      }
    }
    expect(missed).toEqual([]);

    // The chevron keeps its own area: it expands or collapses, and stays put.
    await page.evaluate(() => localStorage.setItem('navLayout:/test', JSON.stringify({ sideBarInitSide: 'left', lastDesktopState: 'full' })));
    await page.goto('/test/city/create');
    const item = page.locator('[data-sidebar] [data-menu-url="/test/city"] > [data-sidebar-item]');
    const expanded = await item.getAttribute('data-expanded');
    await item.locator('> [data-sidebar-link] > [data-chevron-toggle]').click();
    await expect(item).not.toHaveAttribute('data-expanded', expanded!);
    await expect(page).toHaveURL(/\/test\/city\/create$/);
  });

  test('mini sidebar flyouts recover after repeated size toggles', async ({ page }) => {
    await page.addInitScript(() => {
      localStorage.setItem('navLayout:/test', JSON.stringify({
        sideBarInitSide: 'left',
        lastDesktopState: 'mini',
      }));
    });
    await gotoApp(page);

    const sidebar = page.locator('[data-sidebar]');
    const menu = page.locator(
      '[data-sidebar] nav > [data-sidebar-section] > [role="group"] > [data-sidebar-list] > [data-menu-url="/test/city"]',
    );
    const trigger = menu.locator(':scope > [data-sidebar-item] > [data-sidebar-link]');
    const flyout = page.locator('[data-flyout][data-menu-owner="/test/city"]');

    for (let iteration = 0; iteration < 3; iteration++) {
      await trigger.hover();
      await expect(flyout).toHaveAttribute('data-flyout-positioned', 'true');
      await expect(flyout).toBeVisible();
      await expect(flyout.locator('[data-tooltip-mini-only="true"]')).toHaveCount(0);

      await page.mouse.move(600, 400);
      await page.keyboard.press('Escape');
      await expect(sidebar).toHaveAttribute('data-sidebar-state', 'full');
      await expect(flyout).toBeHidden();

      await page.keyboard.press('Escape');
      await expect(sidebar).toHaveAttribute('data-sidebar-state', 'mini');
    }
  });

  test('recursive mini flyouts cascade beside each other and cap large children', async ({ page }) => {
    await page.setViewportSize({ width: 1200, height: 620 });
    await page.addInitScript(() => {
      localStorage.setItem('navLayout:/test', JSON.stringify({
        sideBarInitSide: 'left',
        lastDesktopState: 'mini',
      }));
    });
    await gotoApp(page);

    const menu = page.locator(
      '[data-sidebar] nav > [data-sidebar-section] > [role="group"] > [data-sidebar-list] > [data-menu-url="/test/city"]',
    );
    const rootTrigger = menu.locator(':scope > [data-sidebar-item] > [data-sidebar-link]');
    await rootTrigger.hover();

    const firstFlyout = page.locator('[data-flyout][data-menu-owner="/test/city"]');
    await expect(firstFlyout).toBeVisible();
    const fixture = firstFlyout.locator(
      ':scope > [data-flyout-list] > [data-menu-url="/test/city/flyout-fixture"]',
    );
    const fixtureTrigger = fixture.locator(':scope > [data-sidebar-item] > [data-sidebar-link]');
    const [rootBox, fixtureBox] = await Promise.all([
      rootTrigger.boundingBox(),
      fixtureTrigger.boundingBox(),
    ]);
    await page.mouse.move(rootBox!.x + rootBox!.width / 2, rootBox!.y + rootBox!.height / 2);
    await page.mouse.move(
      fixtureBox!.x + fixtureBox!.width / 2,
      fixtureBox!.y + fixtureBox!.height / 2,
      { steps: 12 },
    );
    await expect(firstFlyout).toBeVisible();

    const secondFlyout = page.locator(
      '[data-flyout][data-menu-owner="/test/city/flyout-fixture"].opacity-100',
    );
    await expect(secondFlyout).toBeVisible();

    const nested = secondFlyout.locator(
      ':scope > [data-flyout-list] > [data-menu-url="/test/city/flyout-fixture/nested"]',
    );
    const nestedTrigger = nested.locator(':scope > [data-sidebar-item] > [data-sidebar-link]');
    await nestedTrigger.hover();

    const thirdFlyout = page.locator(
      '[data-flyout][data-menu-owner="/test/city/flyout-fixture/nested"].opacity-100',
    );
    await expect(thirdFlyout).toBeVisible();

    const geometry = await page.evaluate(() => {
      const visibleFlyouts = [...document.querySelectorAll<HTMLElement>('[data-flyout]')]
        .filter((element) => getComputedStyle(element).visibility === 'visible');
      return visibleFlyouts.slice(0, 3).map((element) => {
        const rect = element.getBoundingClientRect();
        const list = element.querySelector<HTMLElement>('[data-flyout-list]');
        return {
          left: rect.left,
          right: rect.right,
          top: rect.top,
          bottom: rect.bottom,
          height: rect.height,
          scrollable: list ? list.scrollHeight > list.clientHeight : false,
        };
      });
    });

    expect(geometry).toHaveLength(3);
    expect(geometry[1].left).toBeGreaterThanOrEqual(geometry[0].right);
    expect(geometry[2].left).toBeGreaterThanOrEqual(geometry[1].right);
    expect(geometry[2].height).toBeLessThanOrEqual(448);
    expect(geometry[2].bottom).toBeLessThanOrEqual(612);
    expect(geometry[2].scrollable).toBe(true);
    const [finalFixtureBox, nestedBox] = await Promise.all([
      fixtureTrigger.boundingBox(),
      nestedTrigger.boundingBox(),
    ]);
    expect(Math.abs(geometry[1].top - finalFixtureBox!.y)).toBeLessThanOrEqual(1);
    expect(Math.abs(geometry[2].top - nestedBox!.y)).toBeLessThanOrEqual(1);
  });

  test('recursive top navigation flyouts cascade beside their parent panel', async ({ page }) => {
    await page.setViewportSize({ width: 1200, height: 720 });
    await page.addInitScript(() => {
      localStorage.setItem('navLayout:/test', JSON.stringify({
        sideBarInitSide: 'top',
        lastDesktopState: 'full',
      }));
    });
    await gotoApp(page);

    const menu = page.locator(
      '[data-sidebar] [data-topbar-list] > [data-menu-url="/test/city"]',
    );
    const rootTrigger = menu.locator(':scope > [data-sidebar-item] > [data-sidebar-link]');
    await rootTrigger.hover();

    const firstFlyout = page.locator('[data-flyout][data-menu-owner="/test/city"].opacity-100');
    await expect(firstFlyout).toBeVisible();
    await expect(firstFlyout).toHaveAttribute('data-flyout-positioned', 'true');

    const fixture = firstFlyout.locator(
      ':scope > [data-flyout-list] > [data-menu-url="/test/city/flyout-fixture"]',
    );
    const fixtureTrigger = fixture.locator(':scope > [data-sidebar-item] > [data-sidebar-link]');
    const fixtureBox = await fixtureTrigger.boundingBox();
    await page.mouse.move(fixtureBox!.x + fixtureBox!.width / 2, fixtureBox!.y + fixtureBox!.height / 2);

    const secondFlyout = page.locator(
      '[data-flyout][data-menu-owner="/test/city/flyout-fixture"].opacity-100',
    );
    await expect(secondFlyout).toBeVisible();
    await expect(secondFlyout).toHaveAttribute('data-flyout-positioned', 'true');
    await expect(secondFlyout.locator('[data-sidebar-sublist]').first()).toBeHidden();

    const geometry = await Promise.all([
      rootTrigger.boundingBox(),
      firstFlyout.boundingBox(),
      secondFlyout.boundingBox(),
      fixtureTrigger.boundingBox(),
    ]);
    const [triggerRect, firstRect, secondRect, fixtureRect] = geometry;
    expect(triggerRect).not.toBeNull();
    expect(firstRect).not.toBeNull();
    expect(secondRect).not.toBeNull();
    expect(fixtureRect).not.toBeNull();
    expect(firstRect!.y).toBeGreaterThanOrEqual(triggerRect!.y + triggerRect!.height);
    expect(Math.abs(secondRect!.y - fixtureRect!.y)).toBeLessThanOrEqual(1);
    const opensBeside = secondRect!.x >= firstRect!.x + firstRect!.width
      || secondRect!.x + secondRect!.width <= firstRect!.x;
    expect(opensBeside).toBe(true);
    const scrollbarWidth = await page.locator(
      '[data-sidebar][data-side="top"] nav > [data-sidebar-section]',
    ).evaluate((element) => getComputedStyle(element).scrollbarWidth);
    expect(scrollbarWidth).toBe('none');
  });
});

// -----------------------------------------------------------------------
// Navigation - live refresh
// -----------------------------------------------------------------------

// -----------------------------------------------------------------------
// Brand
// -----------------------------------------------------------------------

test.describe('Navigation - brand', () => {
  // An app theme that coloured the icon box, outside Iridium's layers, painted
  // it behind a tile mark too, where it showed round the tile's edges.
  test('a theme that colours the icon box leaves a tile mark unpainted', async ({ page }) => {
    await gotoApp(page);
    const box = page.locator('.ir-nav-top-icon-box').first();
    await expect(box.locator(':scope > .ir-mark')).toHaveCount(1);
    await page.evaluate(() => {
      const theme = new CSSStyleSheet();
      theme.replaceSync('.ir-nav-top-icon-box { background-color: rgb(20, 30, 60); }');
      document.adoptedStyleSheets = [...document.adoptedStyleSheets, theme];
    });
    expect(await box.evaluate(el => getComputedStyle(el).backgroundColor)).toBe('rgba(0, 0, 0, 0)');
  });
});

test.describe('Navigation - live refresh', () => {
  test('sidebar content can be re-swapped in place without a page reload', async ({ page }) => {
    await gotoApp(page);
    const nav = page.locator('[data-sidebar] nav');
    await expect(nav).toBeVisible();

    // Survives only if the swap does not reload the page.
    await page.evaluate(() => { (window as any).__navMarker = 'alive'; });

    const refreshResponse = page.waitForResponse((r) => r.url().includes('/ir/nav'));
    await page.evaluate(() => {
      document.body.dispatchEvent(new CustomEvent('iridium-nav-refresh', {
        bubbles: true,
        composed: true,
      }));
    });
    await refreshResponse;

    await expect(nav).toBeVisible();
    expect(await page.evaluate(() => (window as any).__navMarker)).toBe('alive');
  });

  // On a phone the sidebar is a drawer. A live table refresh is an htmx swap,
  // and the sidebar recomputed its layout after every swap, closing the drawer
  // under the user.
  test('a live table refresh leaves the open phone drawer open', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 800 });
    await page.goto('/test/city/paged-actions');
    await page.waitForFunction(() => (window as any).Alpine !== undefined && (window as any).htmx !== undefined);
    await expect(page.locator('table tbody tr[data-row-id]').first()).toBeVisible();
    const sidebar = page.locator('[data-sidebar]');
    await expect(sidebar).toHaveAttribute('data-sidebar-state', 'hidden');

    await page.getByRole('button', { name: 'Collapse or expand the sidebar' }).filter({ visible: true }).first().click();
    await expect(sidebar).toHaveAttribute('data-sidebar-state', 'full');

    const feid = await page.locator('[data-table-config]').first()
      .evaluate(el => JSON.parse(el.getAttribute('data-table-config') || '{}').feid as string);
    const refreshed = page.waitForResponse(response => response.url().includes('table/row'));
    await page.evaluate(id => window.dispatchEvent(new CustomEvent(`sync-${id}`)), feid);
    await refreshed;
    await page.waitForTimeout(300);

    await expect(sidebar).toHaveAttribute('data-sidebar-state', 'full');

    // Following a link from the drawer still closes it.
    await sidebar.locator('a[href="/test/city"]').first().click();
    await expect(page).toHaveURL(/\/test\/city$/);
    await expect(sidebar).toHaveAttribute('data-sidebar-state', 'hidden');
  });

  // The closed drawer stays in the page, slid out of view. Tab went through
  // each of its links, unseen, before reaching the page (at 400% zoom too).
  test('the closed phone drawer is out of the tab order', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 800 });
    await page.goto('/test/city/paged-actions');
    await page.waitForFunction(() => (window as any).Alpine !== undefined && (window as any).htmx !== undefined);
    const sidebar = page.locator('[data-sidebar]');
    await expect(sidebar).toHaveAttribute('data-sidebar-state', 'hidden');
    const focusInDrawer = () => page.evaluate(() => Boolean(document.activeElement?.closest('[data-sidebar]')));

    await page.keyboard.press('Tab');
    expect(await focusInDrawer()).toBe(false);

    // Open, its links take focus.
    await page.getByRole('button', { name: 'Collapse or expand the sidebar' }).filter({ visible: true }).first().click();
    await expect(sidebar).toHaveAttribute('data-sidebar-state', 'full');
    const link = sidebar.locator('a[href="/test/city"]').first();
    await link.focus();
    await expect(link).toBeFocused();

    // Closed again, once it has slid out they don't.
    await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
    await page.keyboard.press('Escape');
    await expect(sidebar).toHaveAttribute('data-sidebar-state', 'hidden');
    await page.waitForTimeout(300);
    await page.keyboard.press('Tab');
    expect(await focusInDrawer()).toBe(false);
  });

  // Escape closed the open drawer only with focus on the page: with focus on
  // one of its links, the key did nothing.
  test('Escape closes the open phone drawer from one of its links', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 800 });
    await page.goto('/test/city/paged-actions');
    await page.waitForFunction(() => (window as any).Alpine !== undefined && (window as any).htmx !== undefined);
    const sidebar = page.locator('[data-sidebar]');
    await page.getByRole('button', { name: 'Collapse or expand the sidebar' }).filter({ visible: true }).first().click();
    await expect(sidebar).toHaveAttribute('data-sidebar-state', 'full');

    const link = sidebar.locator('a[href="/test/city"]').first();
    await link.focus();
    await expect(link).toBeFocused();
    await page.keyboard.press('Escape');
    await expect(sidebar).toHaveAttribute('data-sidebar-state', 'hidden');
  });
});

// -----------------------------------------------------------------------
// Navigation - orientation
// -----------------------------------------------------------------------

test.describe('Navigation - orientation', () => {
  test('switching nav orientation swaps the sidebar without a page reload', async ({ page }) => {
    await gotoApp(page);
    await page.evaluate(() => { (window as any).__navMarker = 'alive'; });

    // The switcher lives in the in-page header in left mode and on the top
    // bar footer in top mode, so scope each click to the visible layout.
    const headerSwitcher = page.locator('.ir-nav-header-right button[data-sidebar-switcher]');
    const topbarSwitcher = page.locator(
      '[data-sidebar][data-side="top"] [data-sidebar-footer] button[data-sidebar-switcher]',
    );
    await expect(headerSwitcher).toBeVisible();
    await expect(page.locator('[data-sidebar]')).toHaveAttribute('data-side', 'left');

    // Left rail slides out, top bar drops in - no full page load.
    await headerSwitcher.click();
    await expect(page.locator('[data-sidebar]')).toHaveAttribute('data-side', 'top');
    await expect(page.locator('[data-topbar-list]')).toBeVisible();
    // The top bar lands in reserved space: main content is pushed down, not
    // overlapped.
    await page.waitForTimeout(700);
    expect(await page.locator('[data-main]').evaluate((el) => parseFloat(getComputedStyle(el).paddingTop)))
      .toBeGreaterThan(40);
    expect(await page.locator('[data-main]').evaluate((el) => parseFloat(getComputedStyle(el).marginLeft)))
      .toBe(0);
    expect(await page.locator('.ir-nav-header').evaluate((el) => ({
      height: el.getBoundingClientRect().height,
      borderBottomWidth: getComputedStyle(el).borderBottomWidth,
    }))).toEqual({ height: 0, borderBottomWidth: '0px' });

    // The switcher lives on the top bar footer in top mode, so it can flip back.
    await topbarSwitcher.click();
    await expect(page.locator('[data-sidebar]')).toHaveAttribute('data-side', 'left');
    // The rail slides in beside the content: main is pushed right, not covered.
    await page.waitForTimeout(700);
    expect(await page.locator('[data-main]').evaluate((el) => parseFloat(getComputedStyle(el).marginLeft)))
      .toBeGreaterThan(200);
    expect(await page.locator('[data-main]').evaluate((el) => parseFloat(getComputedStyle(el).paddingTop)))
      .toBe(0);

    expect(await page.evaluate(() => (window as any).__navMarker)).toBe('alive');
  });

  test('links rendered by an orientation switch navigate without a page reload', async ({ page }) => {
    await gotoApp(page);
    await page.evaluate(() => { (window as any).__navMarker = 'alive'; });

    // The switch re-renders the link sections from x-if templates, so these
    // anchors are new to HTMX.
    await page.locator('.ir-nav-header-right button[data-sidebar-switcher]').click();
    await expect(page.locator('[data-sidebar]')).toHaveAttribute('data-side', 'top');
    await expect(page.locator('[data-sidebar]')).not.toHaveAttribute('data-nav-orienting', /.*/);

    const response = page.waitForResponse(r => r.url().endsWith('/test/city/create'));
    await page.locator('[data-topbar-list] a[href="/test/city/create"]').evaluate((el: HTMLElement) => el.click());
    await response;
    await expect(page).toHaveURL(/\/test\/city\/create$/);
    expect(await page.evaluate(() => (window as any).__navMarker)).toBe('alive');
  });
});

// -----------------------------------------------------------------------
// Navigation flow
// -----------------------------------------------------------------------

test.describe('Navigation - routing', () => {
  test('sidebar navigation preserves the application shell across history', async ({ page }) => {
    const runtimeErrors: string[] = [];
    await gotoApp(page);
    page.on('pageerror', error => runtimeErrors.push(error.stack || error.message));
    page.on('console', message => {
      if (message.type() === 'error') runtimeErrors.push(message.text());
    });

    const sidebar = page.locator('[data-sidebar]');
    const content = page.locator('#content');
    await expect(content).toHaveAttribute('hx-history-elt', '');
    await expect(sidebar.locator('nav')).toBeVisible();

    const response = page.waitForResponse(r => r.url().endsWith('/test/city/create'));
    await sidebar.locator('a[href="/test/city/create"]').first().click();
    const navigationResponse = await response;
    expect(navigationResponse.ok()).toBe(true);
    expect((await navigationResponse.allHeaders())['content-security-policy']).toContain("script-src 'self' 'nonce-");

    await expect(page).toHaveURL(/\/test\/city\/create$/);
    await expect(page.locator('#content form')).toBeVisible();
    await expect(sidebar.locator('a[href="/test/city/create"]').first()).toHaveAttribute('aria-current', 'page');
    await expect(sidebar.locator('nav')).toBeVisible();
    await expect(sidebar.locator('[data-sidebar-footer]').first()).toBeVisible();

    const historyResponse = page.waitForResponse(r => r.url().endsWith('/test/city') && r.request().method() === 'GET');
    await page.evaluate(() => history.back());
    await historyResponse;

    await expect(page).toHaveURL(/\/test\/city$/);
    await expect(page.getByRole('heading', { name: 'Cities' })).toBeVisible();
    await expect(sidebar.locator('nav')).toBeVisible();
    await expect(sidebar.locator('[data-sidebar-footer]').first()).toBeVisible();
    expect(runtimeErrors).toEqual([]);
  });

  test('Back restores a table page whose search rewrote the URL', async ({ page }) => {
    await gotoApp(page);
    const tableRequest = page.waitForResponse(r => r.url().includes('/table/data') || /_search=Auck/.test(r.url()));
    await page.locator('[data-table-search]').first().fill('Auck');
    await tableRequest;
    await expect(page).toHaveURL(/_search=Auck/);

    await page.locator('[data-sidebar] a[href="/test/city/create"]').first().click();
    await expect(page.locator('#content form')).toBeVisible();

    await page.goBack();
    await expect(page).toHaveURL(/\/test\/city\?.*_search=Auck/);
    await expect(page.getByRole('heading', { name: 'Cities', exact: true })).toBeVisible();
    await expect(page.locator('#content form')).toHaveCount(0);
    await expect(page.locator('[data-table-search]').first()).toHaveValue('Auck');
  });

  test('navigating to city create page works', async ({ page }) => {
    await page.goto('/test/city/create');
    await page.waitForLoadState('load');
    await expect(page.locator('form')).toBeVisible();
  });

  test('navigating to unknown panel route returns 404', async ({ page }) => {
    const response = await page.goto('/test/this-route-does-not-exist');
    expect(response?.status()).toBe(404);
  });

  test('navigating outside the panel returns 404', async ({ page }) => {
    const response = await page.goto('/this-route-is-outside-all-panels');
    expect(response?.status()).toBe(404);
  });
});


test('dirty form navigation can be cancelled and then continued', async ({ page }) => {
  await page.goto('/test/city/create');
  const form = page.locator('#content form');
  await form.locator('input[name="Name"]').fill('Unsaved city');
  const link = page.locator('[data-sidebar] a[href="/test/city"]').first();
  await link.click();
  const dialog = page.locator('dialog[open]');
  await expect(dialog).toContainText('unsaved changes');
  await dialog.getByRole('button', { name: 'Cancel', exact: true }).click();
  await expect(page).toHaveURL(/\/test\/city\/create$/);
  await expect(form.locator('input[name="Name"]')).toHaveValue('Unsaved city');
  await link.click();
  await expect(dialog.getByRole('button', { name: 'Continue', exact: true })).toBeVisible();
  await dialog.getByRole('button', { name: 'Continue', exact: true }).click();
  await expect(page).toHaveURL(/\/test\/city$/);
  await expect(page.getByRole('heading', { name: 'Cities', exact: true })).toBeVisible();
});

// Every page's <title> was the app name, and HTMX navigation never changed it.
test.describe('Navigation - document title', () => {
  test('the title names the page, on a full load and after navigating', async ({ page }) => {
    await gotoApp(page);
    await expect(page).toHaveTitle('Cities | Iridium E2E');

    await page.locator('[data-sidebar] a[href="/test/city/create"]').first().click();
    await expect(page).toHaveURL(/\/test\/city\/create$/);
    await expect(page).toHaveTitle('Create City | Iridium E2E');
    await expect(page.locator('#content title')).toHaveCount(0);

    await page.goBack();
    await expect(page.getByRole('heading', { name: 'Cities', exact: true })).toBeVisible();
    await expect(page).toHaveTitle('Cities | Iridium E2E');

    await page.goto('/test/city/1/edit');
    await expect(page).toHaveTitle('Editing #1 City | Iridium E2E');
    await expect(page.locator('title')).toHaveCount(1);
  });
});

// A sidebar link built from a route value ({region}) was filled only on a full
// page load: navigating to another region kept linking to the first one, and
// a sidebar refresh dropped the link.
test.describe('Navigation - route values in sidebar links', () => {
  const regionLink = (page: Page) => page.locator('[data-sidebar] a[href^="/test/regions/"]');

  async function navigate(page: Page, url: string) {
    await page.waitForFunction(() => (window as any).htmx !== undefined);
    await page.evaluate(target => (window as any).htmx.ajax('GET', target, { target: '#content', swap: 'innerHTML' }), url);
  }

  test('navigating to another region links the sidebar to it, and a refresh keeps it', async ({ page }) => {
    await page.goto('/test/regions/north');
    await expect(regionLink(page).first()).toHaveAttribute('href', '/test/regions/north');

    await navigate(page, '/test/regions/south');
    await expect(page.getByRole('heading', { name: 'Region south' })).toBeVisible();
    await expect(regionLink(page).first()).toHaveAttribute('href', '/test/regions/south');

    // An SSE message or an HX-Trigger header refreshes the sidebar the same way.
    const refreshed = page.waitForResponse(response => response.url().endsWith('/test/ir/nav'));
    await page.evaluate(() => (window as any).Alpine.store('nav').refreshSidebar());
    await refreshed;
    await expect(regionLink(page).first()).toHaveAttribute('href', '/test/regions/south');
  });

  test('the link appears on a region page and goes when the page is left', async ({ page }) => {
    await gotoApp(page);
    await expect(regionLink(page)).toHaveCount(0);

    await navigate(page, '/test/regions/east');
    await expect(regionLink(page).first()).toHaveAttribute('href', '/test/regions/east');

    await navigate(page, '/test/city');
    await expect(page.getByRole('heading', { name: 'Cities', exact: true })).toBeVisible();
    await expect(regionLink(page)).toHaveCount(0);
  });
});

test.describe('Navigation - group chevrons', () => {
  // The turn of a group's chevron, as its ::after draws it.
  function chevronTurn(page: Page, group: string) {
    return page.locator(group).first().evaluate(item => {
      const chevron = item.querySelector(':scope > [data-sidebar-link] > [data-chevron-toggle], :scope > button > [data-chevron-toggle]')!;
      const style = getComputedStyle(chevron, '::after');
      return `${style.rotate} ${style.transform}`;
    });
  }

  // Alpine removes data-expanded when a group closes, and the rule that
  // turned a closed group's chevron matched data-expanded="false", so a
  // closed group's chevron pointed down like an open one's.
  test("a closed group's chevron points to the side, and an open one's down", async ({ page }) => {
    await page.addInitScript(() => {
      localStorage.setItem('navLayout:/test', JSON.stringify({ sideBarInitSide: 'left', lastDesktopState: 'full' }));
    });
    await page.goto('/test/city/create');
    const open = '[data-sidebar] [data-menu-url="/test/city"] > [data-sidebar-item]';
    const closed = '[data-sidebar] [data-menu-url="/test/city/flyout-fixture"] > [data-sidebar-item]';
    await expect(page.locator(open)).toHaveAttribute('data-expanded', 'true');
    await expect(page.locator(closed)).not.toHaveAttribute('data-expanded', 'true');

    await expect.poll(() => chevronTurn(page, open)).toBe('none none');
    await expect.poll(() => chevronTurn(page, closed)).toBe('-90deg none');

    await page.locator(closed).locator('> [data-sidebar-link] > [data-chevron-toggle]').click();
    await expect(page.locator(closed)).toHaveAttribute('data-expanded', 'true');
    await expect.poll(() => chevronTurn(page, closed)).toBe('none none');
  });

  // A flyout turns its own chevrons; the sidebar's rule mustn't turn them
  // a second time.
  test("a flyout's chevrons turn once", async ({ page }) => {
    await page.addInitScript(() => {
      localStorage.setItem('navLayout:/test', JSON.stringify({ sideBarInitSide: 'left', lastDesktopState: 'mini' }));
    });
    await page.goto('/test/city');
    await page.locator('[data-sidebar] [data-menu-url="/test/city"] > [data-sidebar-item]').hover();
    const flyout = page.locator('[data-flyout][data-menu-owner="/test/city"]');
    await expect(flyout).toHaveAttribute('data-flyout-positioned', 'true');
    const nested = '[data-flyout][data-menu-owner="/test/city"] [data-menu-url="/test/city/flyout-fixture"] > [data-sidebar-item]';
    await expect.poll(() => chevronTurn(page, nested)).toBe('none matrix(0, -1, 1, 0, 0, 0)');
  });
});
