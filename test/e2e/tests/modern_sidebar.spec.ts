import { test, expect, Page } from '../fixtures';

/**
 * The modern sidebar style, the default (the /modern panel): collapsed until
 * the pointer rests beside it, opening over the content, pinned with its
 * button, with the content framed, and a framed swap to and from the top bar.
 */

async function gotoModern(page: Page, path = '/modern/city') {
  await page.goto(path);
  await page.waitForLoadState('load');
  await page.waitForFunction(() => document.querySelector('[data-app]')?.classList.contains('page-loaded'));
  // Start with the pointer away from the sidebar.
  await page.mouse.move(700, 400);
}

const sidebar = (page: Page) => page.locator('[data-sidebar]');
const mainLeft = (page: Page) => page.locator('[data-main]').evaluate(el => Math.round(el.getBoundingClientRect().left));

async function frameOf(page: Page) {
  return page.locator('[data-main]').evaluate(el => {
    const style = getComputedStyle(el);
    return {
      radius: parseFloat(style.borderTopLeftRadius),
      top: parseFloat(style.marginTop),
      left: parseFloat(style.marginLeft),
      right: parseFloat(style.marginRight),
      rectTop: el.getBoundingClientRect().top,
    };
  });
}

test.describe('Modern sidebar', () => {
  test('is the default: collapsed beside framed content, without the top bar', async ({ page }) => {
    await gotoModern(page);
    await expect(page.locator('[data-app]')).toHaveAttribute('data-sidebar-style', 'modern');
    await expect(sidebar(page)).toHaveAttribute('data-sidebar-state', 'mini');
    await expect(page.locator('.ir-nav-header')).toBeHidden();
    const frame = await frameOf(page);
    expect(frame.radius).toBeGreaterThan(0);
    expect(frame.top).toBe(8);
    expect(frame.right).toBe(8);
  });

  // The collapsed sidebar hides every label, and its links took their names
  // from them: a screen reader announced each one as "link".
  test('every entry of the collapsed sidebar has a name', async ({ page }) => {
    await gotoModern(page);
    await expect(sidebar(page)).toHaveAttribute('data-sidebar-state', 'mini');
    for (const role of ['link', 'button'] as const) {
      const entries = await sidebar(page).getByRole(role).count();
      expect(entries).toBeGreaterThan(0);
      expect(await sidebar(page).getByRole(role, { name: /\S/ }).count(), `named ${role}s`).toBe(entries);
    }
    await expect(sidebar(page).getByRole('link', { name: 'City', exact: true })).toHaveCount(1);

    // The top bar shows its links' labels, but never the user's name.
    await page.locator('button[data-sidebar-switcher]').first().evaluate((button: HTMLElement) => button.click());
    await expect(sidebar(page)).toHaveAttribute('data-side', 'top');
    await expect(sidebar(page).getByRole('button', { name: 'User', exact: true })).toHaveCount(1);
  });

  test('opens over the content when the pointer rests beside it, and closes when it leaves', async ({ page }) => {
    await gotoModern(page);
    const before = await mainLeft(page);
    await page.mouse.move(20, 300);
    await expect(sidebar(page)).toHaveAttribute('data-sidebar-state', 'full');
    await expect(sidebar(page)).toHaveAttribute('data-sidebar-overlay', 'true');
    expect(await mainLeft(page)).toBe(before);

    await page.mouse.move(700, 300);
    await expect(sidebar(page)).toHaveAttribute('data-sidebar-state', 'mini');
  });

  // The button fades its colours, and the collapsed sidebar kept its border's
  // colour, so every opening faded an outline in around it.
  test('the user button shows no outline while the sidebar opens', async ({ page }) => {
    await gotoModern(page);
    await page.evaluate(() => {
      const w = window as any;
      w.__outlines = [];
      w.__watching = true;
      const button = document.querySelector('[data-sidebar-footer] footer .ir-menu-button') as HTMLElement;
      const watch = () => {
        const style = getComputedStyle(button);
        if (parseFloat(style.borderTopWidth) > 0 && style.borderTopColor !== 'rgba(0, 0, 0, 0)') {
          w.__outlines.push(style.borderTopColor);
        }
        if (w.__watching) requestAnimationFrame(watch);
      };
      requestAnimationFrame(watch);
    });
    await page.mouse.move(20, 300);
    await expect(sidebar(page)).toHaveAttribute('data-sidebar-state', 'full');
    await page.waitForTimeout(400);
    const outlines = await page.evaluate(() => {
      const w = window as any;
      w.__watching = false;
      return w.__outlines;
    });
    expect(outlines).toEqual([]);
  });

  // A rail entry with sub-pages opened its flyout as the pointer arrived,
  // and it showed over the content until the sidebar opened over it.
  test('resting on a group in the rail opens the sidebar without its flyout', async ({ page }) => {
    await gotoModern(page);
    await page.evaluate(() => {
      const w = window as any;
      w.__flyouts = 0;
      w.__watching = true;
      const watch = () => {
        if (document.querySelector('[data-flyout].opacity-100')) w.__flyouts++;
        if (w.__watching) requestAnimationFrame(watch);
      };
      requestAnimationFrame(watch);
    });
    const group = await page.locator('[data-sidebar-section] [data-has-submenu]').first().boundingBox();
    await page.mouse.move(24, group!.y + 16);
    await expect(sidebar(page)).toHaveAttribute('data-sidebar-state', 'full');
    await page.waitForTimeout(300);
    const flyouts = await page.evaluate(() => {
      const w = window as any;
      w.__watching = false;
      return w.__flyouts;
    });
    expect(flyouts).toBe(0);
  });

  // The collapsed rail centred its entries in whatever width the sidebar had
  // and dropped the group headings, and the mark and the user button had
  // other places in it, so everything slid and jumped as the sidebar opened
  // and closed. The title also came back beside the mark while it narrowed.
  // An entry without an icon has its first letter in the icon's place.
  test('nothing in the rail moves while the sidebar opens and closes', async ({ page }) => {
    await gotoModern(page);
    await page.evaluate(() => {
      const w = window as any;
      document.querySelector('[data-sidebar-section] [data-sidebar-list]')!.insertAdjacentHTML('beforeend',
        '<li data-sidebar-item data-letter><a data-sidebar-link class="flex items-center"><span data-sidebar-label>Reports</span></a></li>');
      const tracked: Record<string, string> = {
        mark: '.ir-nav-top-icon-box',
        entry: '[data-sidebar-section] [data-sidebar-link] svg',
        letter: '[data-letter] [data-sidebar-label]',
        avatar: '[data-sidebar-footer] footer .ir-menu-button-avatar',
        pin: '[data-sidebar-pin]',
      };
      w.__places = {};
      w.__titleWhileCollapsed = 0;
      w.__watching = true;
      const watch = () => {
        const aside = document.querySelector('[data-sidebar]') as HTMLElement;
        const labelled = aside.dataset.sidebarState === 'full' && !aside.hasAttribute('data-sidebar-resizing');
        for (const name of Object.keys(tracked)) {
          // Once its label is back, the letter is part of it.
          if (name === 'letter' && labelled) continue;
          const r = document.querySelector(tracked[name])!.getBoundingClientRect();
          (w.__places[name] ||= new Set()).add(`${Math.round(r.left)},${Math.round(r.top)},${Math.round(r.width)}`);
        }
        const title = document.querySelector('.ir-nav-top-title') as HTMLElement;
        if (aside.dataset.sidebarState === 'mini' && title.getBoundingClientRect().width > 0 &&
            parseFloat(getComputedStyle(title).opacity) > 0) {
          w.__titleWhileCollapsed++;
        }
        if (w.__watching) requestAnimationFrame(watch);
      };
      requestAnimationFrame(watch);
    });

    await page.mouse.move(20, 300);
    await expect(sidebar(page)).toHaveAttribute('data-sidebar-state', 'full');
    await page.waitForTimeout(400);
    await page.mouse.move(700, 300);
    await expect(sidebar(page)).toHaveAttribute('data-sidebar-state', 'mini');
    await page.waitForTimeout(400);

    const seen = await page.evaluate(() => {
      const w = window as any;
      w.__watching = false;
      const places: Record<string, string[]> = {};
      for (const name of Object.keys(w.__places)) places[name] = [...w.__places[name]];
      return { places, title: w.__titleWhileCollapsed };
    });
    for (const [name, list] of Object.entries(seen.places)) expect(list, name).toHaveLength(1);
    expect(seen.title).toBe(0);
  });

  // The collapsed rail is narrower than the pin button alone, so the row at the
  // bottom took its controls for too many: as the sidebar opened, the chevron
  // for more slid in beside the pin and vanished before the controls came.
  // With more controls than fit, the last ones changed lines while the sidebar
  // was still widening.
  for (const row of ['fit', 'do not fit'] as const) {
    test(`the controls at the bottom that ${row} on one line keep still while the sidebar opens`, async ({ page }) => {
      await gotoModern(page);
      if (row === 'do not fit') {
        await page.locator('[data-sidebar-controls] [data-sidebar-actions]').evaluate(actions => {
          for (let i = 0; i < 8; i++) actions.append(document.createElement('button'));
        });
      }
      await page.evaluate(() => {
        const w = window as any;
        const controls = document.querySelector('[data-sidebar-controls]')!;
        const items = controls.querySelector('[data-sidebar-controls-items]')!;
        const more = controls.querySelector('[data-sidebar-controls-more]')!;
        const shows = (el: Element) => el.getClientRects().length > 0 && parseFloat(getComputedStyle(el).opacity) > 0.02;
        w.__places = {};
        w.__chevron = 0;
        w.__watching = true;
        const watch = () => {
          if (shows(more)) w.__chevron++;
          const list = [...items.children].flatMap(child => child.hasAttribute('data-sidebar-actions') ? [...child.children] : [child]);
          list.forEach((control, index) => {
            if (!shows(control)) return;
            const { left, top } = control.getBoundingClientRect();
            (w.__places[index] ||= new Set()).add(`${Math.round(left)},${Math.round(top)}`);
          });
          if (w.__watching) requestAnimationFrame(watch);
        };
        requestAnimationFrame(watch);
      });

      // Twice: the row could have decided wrongly as the sidebar closed, too.
      for (let i = 0; i < 2; i++) {
        await page.mouse.move(20, 300);
        await expect(sidebar(page)).toHaveAttribute('data-sidebar-state', 'full');
        await page.waitForTimeout(450);
        if (i === 0) {
          await page.mouse.move(700, 300);
          await expect(sidebar(page)).toHaveAttribute('data-sidebar-state', 'mini');
          await page.waitForTimeout(300);
        }
      }

      const seen = await page.evaluate(() => {
        const w = window as any;
        w.__watching = false;
        return { chevron: w.__chevron, places: Object.values<Set<string>>(w.__places).map(places => [...places]) };
      });
      if (row === 'fit') expect(seen.chevron, 'frames that show the chevron').toBe(0);
      else expect(seen.chevron, 'frames that show the chevron').toBeGreaterThan(0);
      expect(seen.places.length, 'controls seen').toBeGreaterThan(2);
      for (const [index, places] of seen.places.entries()) expect(places, `control ${index}`).toHaveLength(1);
    });
  }

  // Collapsed, a group's heading is a short rule that divides it from what is
  // above. The first group's divided nothing: it sat alone at the top.
  test('the first group in the rail has no rule above it', async ({ page }) => {
    await gotoModern(page);
    await expect(sidebar(page)).toHaveAttribute('data-sidebar-state', 'mini');
    const rules = await page.locator('[data-sidebar-section]').evaluate(section => {
      const first = section.querySelector('[role="group"]')!;
      section.append(first.cloneNode(true));
      return [...section.querySelectorAll('[data-sidebar-group-label]')].map(label => ({
        first: label.parentElement === section.firstElementChild,
        rule: getComputedStyle(label, '::before').content !== 'none',
      }));
    });
    expect(rules).toEqual([{ first: true, rule: false }, { first: false, rule: true }]);
  });

  // The row of controls under the user button was empty and still drew its
  // line.
  test('without its pin button the collapsed sidebar shows no row of controls', async ({ page }) => {
    await gotoModern(page);
    // HideCollapser leaves the button out.
    await page.locator('.ir-sidebar-pin').evaluate(pin => pin.closest('.ir-action-tooltip-wrapper')!.remove());
    const row = page.locator('[data-sidebar-controls]');
    const avatar = sidebar(page).getByRole('button', { name: 'User', exact: true }).locator('.ir-menu-button-avatar');
    const avatarTop = () => avatar.evaluate(el => Math.round(el.getBoundingClientRect().top));
    await expect(row).toBeHidden();
    const collapsed = await avatarTop();

    await page.mouse.move(20, 300);
    await expect(sidebar(page)).toHaveAttribute('data-sidebar-state', 'full');
    await expect(row).toBeVisible();
    expect(await avatarTop(), 'the user button stays under the pointer').toBe(collapsed);
  });

  test('a pointer passing on its way to the content does not open it', async ({ page }) => {
    await gotoModern(page);
    await page.mouse.move(20, 300);
    await page.mouse.move(400, 300);
    await page.waitForTimeout(400);
    await expect(sidebar(page)).toHaveAttribute('data-sidebar-state', 'mini');
  });

  test('the pin button keeps it open beside the content, and Escape closes it', async ({ page }) => {
    await gotoModern(page);
    await page.mouse.move(20, 300);
    await expect(sidebar(page)).toHaveAttribute('data-sidebar-state', 'full');
    await page.locator('[data-sidebar-pin]').click();
    await expect(page.locator('[data-sidebar-pin]')).toHaveAttribute('aria-pressed', 'true');

    await page.mouse.move(900, 300);
    await expect.poll(() => mainLeft(page)).toBe(256);
    await expect(sidebar(page)).toHaveAttribute('data-sidebar-state', 'full');

    // The pin's tooltip, shown while it has focus, takes an Escape of its own.
    await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
    await page.keyboard.press('Escape');
    await expect(sidebar(page)).toHaveAttribute('data-sidebar-state', 'mini');
    await expect(page.locator('[data-sidebar-pin]')).toHaveAttribute('aria-pressed', 'false');
    await expect.poll(() => mainLeft(page)).toBe(48);
  });

  // The traditional swap brought in the in-page top bar, so moving back to
  // the rail flashed it.
  test('moving to the top bar and back keeps the frame and never shows the old top bar', async ({ page }) => {
    await gotoModern(page);
    await page.evaluate(() => {
      const w = window as any;
      w.__headerSeen = false;
      const header = document.querySelector('.ir-nav-header') as HTMLElement;
      const watch = () => {
        if (getComputedStyle(header).display !== 'none' && header.getBoundingClientRect().height > 0) w.__headerSeen = true;
        requestAnimationFrame(watch);
      };
      requestAnimationFrame(watch);
    });

    await page.mouse.move(20, 300);
    await expect(sidebar(page)).toHaveAttribute('data-sidebar-state', 'full');
    await page.locator('[data-sidebar-controls] [data-sidebar-switcher]').click();
    await expect(sidebar(page)).toHaveAttribute('data-side', 'top');
    await expect(sidebar(page)).not.toHaveAttribute('data-nav-orienting');
    const top = await frameOf(page);
    expect(top.radius).toBeGreaterThan(0);
    expect(top.left).toBe(8);
    const barBottom = await page.locator('[data-sidebar] nav').evaluate(el => el.getBoundingClientRect().bottom);
    expect(top.rectTop).toBeGreaterThanOrEqual(Math.floor(barBottom));

    await page.locator('[data-sidebar-switcher]:visible').first().click();
    await expect(sidebar(page)).toHaveAttribute('data-side', 'left');
    await expect(sidebar(page)).not.toHaveAttribute('data-nav-orienting');
    const left = await frameOf(page);
    expect(left.radius).toBeGreaterThan(0);
    expect(left.top).toBe(8);

    expect(await page.evaluate(() => (window as any).__headerSeen)).toBe(false);
  });

  // The top bar slid in with its labels held back and the sidebar's footer
  // still in its row while that faded out, so its links moved three times on
  // the way in.
  test('each bar arrives laid out when the navigation changes sides', async ({ page }) => {
    await gotoModern(page);
    await page.evaluate(() => {
      const w = window as any;
      w.__layouts = { top: [], left: [] };
      w.__strays = 0;
      w.__watching = true;
      const watch = () => {
        const aside = document.querySelector('[data-sidebar]') as HTMLElement;
        const side = aside.dataset.side as 'top' | 'left';
        const bar = aside.querySelector('nav')!.getBoundingClientRect();
        const link = aside.querySelector(side === 'top' ? '[data-topbar-list] [data-sidebar-link]' : '[data-sidebar-section] [data-sidebar-link]');
        if (link) {
          const r = link.getBoundingClientRect();
          w.__layouts[side].push([r.left - bar.left, r.top - bar.top, r.width]);
        }
        for (const other of aside.querySelectorAll(`[data-nav-side]:not([data-nav-side="${side}"])`)) {
          if (getComputedStyle(other).display !== 'none') w.__strays++;
        }
        if (w.__watching) requestAnimationFrame(watch);
      };
      requestAnimationFrame(watch);
    });
    const swap = () => page.evaluate(() =>
      (window as any).Alpine.$data(document.querySelector('[x-data="global_sidebar"]')).toggleNavOrientation());

    await swap();
    await expect(sidebar(page)).toHaveAttribute('data-side', 'top');
    await expect(sidebar(page)).not.toHaveAttribute('data-nav-orienting');
    await swap();
    await expect(sidebar(page)).toHaveAttribute('data-side', 'left');
    await expect(sidebar(page)).not.toHaveAttribute('data-nav-orienting');

    const seen = await page.evaluate(() => {
      const w = window as any;
      w.__watching = false;
      return { ...w.__layouts, strays: w.__strays };
    });
    // Where the first link sits in its bar: a slide moves the bar, not the link in it.
    for (const side of ['top', 'left'] as const) {
      for (const [i, what] of ['left', 'top', 'width'].entries()) {
        const values = seen[side].map((row: number[]) => row[i]);
        expect(Math.max(...values) - Math.min(...values), `${side} bar, link ${what}`).toBeLessThan(1);
      }
    }
    expect(seen.strays).toBe(0);
  });

  test('controls kept in sight show in the collapsed sidebar, labelled once it opens', async ({ page }) => {
    await gotoModern(page);
    const guide = page.locator('[data-sidebar-priority] [aria-label="Guide"]');
    const bell = page.locator('[data-sidebar-priority] .ir-persisted-notifications-entry');
    await expect(guide).toBeVisible();
    await expect(bell).toBeVisible();
    await expect(page.locator('[data-sidebar-controls] [aria-label="Guide"]')).toHaveCount(0);
    await expect(page.locator('[data-sidebar-controls] .ir-persisted-notifications-trigger')).toHaveCount(0);

    // On the sidebar links' icon column.
    const iconLeft = (selector: string) =>
      page.locator(selector).first().evaluate(el => Math.round(el.getBoundingClientRect().left));
    const column = await iconLeft('[data-sidebar-section] [data-sidebar-link] svg');
    expect(await iconLeft('[data-sidebar-priority] [aria-label="Guide"] svg')).toBe(column);
    expect(await iconLeft('[data-sidebar-priority] .ir-persisted-notifications-entry svg')).toBe(column);

    const label = (entry: typeof guide) => entry.evaluate(el => {
      const after = getComputedStyle(el, '::after');
      return after.display === 'none' ? '' : after.content;
    });
    expect(await label(guide)).toBe('');
    await page.mouse.move(20, 300);
    await expect(sidebar(page)).toHaveAttribute('data-sidebar-state', 'full');
    await expect.poll(() => label(guide)).toBe('"Guide"');
    expect(await label(bell)).toBe('"Notifications"');
  });

  // The drawer lies over the page. A dialog opened from its user menu was
  // behind it, and a swipe across an open dialog slid the drawer over it.
  test("a phone's drawer and a dialog keep out of each other's way", async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 800 });
    await gotoModern(page);
    await page.getByRole('button', { name: 'Collapse or expand the sidebar' }).filter({ visible: true }).first().click();
    await expect(sidebar(page)).toHaveAttribute('data-sidebar-state', 'full');

    await sidebar(page).locator('.ir-menu-button').filter({ visible: true }).click();
    await page.getByRole('menuitem', { name: 'Send feedback' }).click();
    const dialog = page.getByRole('dialog', { name: 'Send feedback' });
    await expect(dialog).toBeVisible();
    await expect(sidebar(page)).toHaveAttribute('data-sidebar-state', 'hidden');
    // Nothing covers the field.
    await dialog.getByLabel('Feedback').click();
    await page.keyboard.type('Very good');

    await dialog.evaluate(element => {
      const send = (type: string, x: number) => element.dispatchEvent(Object.assign(new Event(type, { bubbles: true }), {
        touches: type === 'touchstart' ? [{ clientX: x, clientY: 120 }] : [],
        changedTouches: [{ clientX: x, clientY: 120 }],
      }));
      send('touchstart', 60);
      send('touchend', 300);
    });
    await page.waitForTimeout(300);
    await expect(sidebar(page)).toHaveAttribute('data-sidebar-state', 'hidden');
    await expect(dialog.getByLabel('Feedback')).toHaveValue('Very good');
  });

  test('phones keep the top bar and drawer, without the frame', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 800 });
    await gotoModern(page);
    await expect(page.locator('.ir-nav-header')).toBeVisible();
    expect((await frameOf(page)).radius).toBe(0);
  });
});
