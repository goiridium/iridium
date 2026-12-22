import { test, expect, Page } from '../fixtures';

/**
 * The top bar and the left rail: how the swap between them ends, the fades on
 * a top bar with more links than fit, and what the rail shows for an entry
 * without an icon. Runs in WebKit as well, where the swap used to replay its
 * last slide, and where a letter is measured by another engine.
 */

async function gotoTopBar(page: Page) {
  await page.goto('/test/city');
  await page.waitForFunction(() => (window as any).Alpine !== undefined);
  await page.locator('.ir-nav-header-right button[data-sidebar-switcher]').click();
  await expect(page.locator('[data-sidebar]')).toHaveAttribute('data-side', 'top');
  await expect(page.locator('[data-sidebar]')).not.toHaveAttribute('data-nav-orienting', /.*/);
}

test.describe('Navigation - orientation', () => {
  // Safari started the sidebar's CSS transitions, switched back on as the swap
  // ended, from the values the swap had held under its animations: the rail
  // jumped back off screen and slid in a second time.
  test('the rail slides in once when the top bar swaps back to it', async ({ page }) => {
    await gotoTopBar(page);
    await page.evaluate(() => {
      const w = window as any;
      const sidebar = document.querySelector('[data-sidebar]')!;
      const nav = sidebar.querySelector('nav')!;
      w.__railX = [];
      const sample = () => {
        w.__railX.push({
          x: nav.getBoundingClientRect().x,
          left: sidebar.getAttribute('data-side') === 'left',
          orienting: sidebar.hasAttribute('data-nav-orienting'),
        });
        if (w.__railX.length < 400) requestAnimationFrame(sample);
      };
      requestAnimationFrame(sample);
    });
    await page.locator('[data-sidebar][data-side="top"] [data-sidebar-footer] button[data-sidebar-switcher]').click();
    await expect(page.locator('[data-sidebar]')).toHaveAttribute('data-side', 'left');
    await expect(page.locator('[data-sidebar]')).not.toHaveAttribute('data-nav-orienting', /.*/);
    await page.waitForTimeout(600);

    // The swap ends before its last frame is sampled, so when frames are slow
    // the rail is still short of its place in the one before.
    const samples: { x: number; left: boolean; orienting: boolean }[] = await page.evaluate(() => (window as any).__railX);
    const after = samples.filter(s => s.left && !s.orienting).map(s => Math.round(s.x));
    expect(after.length).toBeGreaterThan(0);
    expect(Math.min(...after), 'the rail is in its place once the swap has ended').toBeGreaterThanOrEqual(-1);
  });

  test('the top bar links fade at each end that has more beyond it', async ({ page }) => {
    await page.setViewportSize({ width: 1000, height: 700 });
    await gotoTopBar(page);
    const section = page.locator('[data-sidebar][data-side="top"] nav > [data-sidebar-section]');
    const fades = async (scrollLeft: number) => section.evaluate(async (el, left) => {
      el.scrollLeft = left;
      await new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)));
      const style = getComputedStyle(el);
      return [style.getPropertyValue('--ir-topbar-fade-start').trim(), style.getPropertyValue('--ir-topbar-fade-end').trim()];
    }, scrollLeft);

    // Links that fit show no fade.
    expect(await fades(0)).toEqual(['0px', '0px']);

    // Enough links to run under the actions.
    await section.evaluate(el => {
      const list = el.querySelector('[data-topbar-list]')!;
      const items = Array.from(list.children);
      for (let i = 0; i < 6; i++) items.forEach(item => list.appendChild(item.cloneNode(true)));
    });
    expect(await fades(0)).toEqual(['0px', '48px']);
    expect(await fades(200)).toEqual(['48px', '48px']);
    expect(await fades(100_000)).toEqual(['48px', '0px']);
  });
});

test.describe('Navigation - rail', () => {
  // Playwright's own style for a screenshot, in WebKit.
  test.use({ allowedPageProblems: [/^CSP violation: style-src-elem inline$/] });

  const link = (name: string) =>
    `<a data-sidebar-link class="flex items-center"><span data-sidebar-label>${name}</span></a>`;
  // A group's row: its label is a link or, for a group without a page of its
  // own, a button.
  const groupLink = (name: string) =>
    `<div data-sidebar-link data-has-chevron class="flex items-center"><a class="flex flex-1 items-center gap-2 min-w-0"><span data-sidebar-label>${name}</span></a><button data-chevron-toggle></button></div>`;
  const groupButton = (name: string) =>
    `<button data-sidebar-link data-has-chevron><span data-sidebar-label class="flex-1 min-w-0 text-left">${name}</span><span data-chevron-toggle></span></button>`;

  // The modern style's rail showed an unlabelled dot for an entry without an
  // icon, and the traditional one left the entry out. WebKit gives a
  // ::first-letter no box to measure, so this compares pictures: an entry
  // looks like one named by its first letter alone.
  for (const panel of ['modern', 'test']) {
    test(`an entry without an icon shows its first letter in the ${panel} panel's rail`, async ({ page }) => {
      await page.addInitScript(key => {
        localStorage.setItem(key, JSON.stringify({ sideBarInitSide: 'left', lastDesktopState: 'mini' }));
      }, `navLayout:/${panel}`);
      await page.goto(`/${panel}/city`);
      await page.waitForFunction(() => document.querySelector('[data-app]')?.classList.contains('page-loaded'));
      await page.evaluate(() => document.fonts.ready);
      await page.mouse.move(700, 400);
      await expect(page.locator('[data-sidebar]')).toHaveAttribute('data-sidebar-state', 'mini');
      const iconColumn = await page.locator('[data-sidebar-list] [data-sidebar-link] svg').first()
        .evaluate(icon => icon.getBoundingClientRect().left + icon.getBoundingClientRect().width / 2);

      const clip = await page.locator('[data-sidebar-list]').first().evaluate(list => {
        list.insertAdjacentHTML('afterbegin', '<li data-sidebar-item data-tried></li>');
        const box = list.getBoundingClientRect();
        return { x: box.left, y: box.top, width: box.width, height: 32 };
      });
      const picture = async (row: string) => {
        const label = await page.locator('[data-tried]').evaluate((item, row) => {
          item.innerHTML = row;
          const label = item.querySelector('[data-sidebar-label]')!;
          const box = label.getBoundingClientRect();
          return { centre: box.left + box.width / 2, align: getComputedStyle(label).textAlign, row: item.getBoundingClientRect().height };
        }, row);
        expect(label, row).toEqual({ centre: iconColumn, align: 'center', row: 32 });
        return (await page.screenshot({ clip, caret: 'initial' })).toString('base64');
      };

      const reports = await picture(link('Reports'));
      const blank = await picture(link('&nbsp;'));
      expect(reports === blank, 'Reports shows something').toBe(false);
      for (const row of [link('R'), link('reports'), groupLink('Reports'), groupButton('Reports')]) {
        expect(await picture(row) === reports, `${row} shows R`).toBe(true);
      }
      // First letters of more than one rune, of other scripts, and with the
      // punctuation in front of them.
      for (const [name, first] of [
        ['École', 'É'],
        ['E\u0301cole', 'É'],
        ['🚀 Launches', '🚀'],
        ['👩‍💻 Developers', '👩‍💻'],
        ['注文', '注'],
        ['الطلبات', 'ا'],
        ['(Archived) Orders', '(A'],
      ]) {
        const shown = await picture(link(name));
        expect(shown === blank, `${name} shows something`).toBe(false);
        expect(shown === await picture(link(first)), `${name} shows ${first}`).toBe(true);
      }
    });
  }
});
