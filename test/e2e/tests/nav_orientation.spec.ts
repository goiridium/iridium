import { test, expect, Page } from '../fixtures';

/**
 * The top bar and the left rail: how the swap between them ends, and the
 * fades on a top bar with more links than fit. Runs in WebKit as well, where
 * the swap used to replay its last slide.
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

    const samples: { x: number; left: boolean; orienting: boolean }[] = await page.evaluate(() => (window as any).__railX);
    const arrived = samples.findIndex(s => s.left && s.orienting && s.x >= -1);
    expect(arrived, 'the rail reaches its place during the swap').toBeGreaterThan(-1);
    const later = samples.slice(arrived).map(s => Math.round(s.x));
    expect(Math.min(...later), 'the rail stays in place once it has arrived').toBeGreaterThanOrEqual(-1);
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
