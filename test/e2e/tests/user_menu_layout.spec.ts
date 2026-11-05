import { test, expect } from '../fixtures';

/**
 * The sidebar's user menu button stacks the user's name over an optional
 * description. Without a description, the name sat at the top of the button,
 * above the avatar's centre line. The name, and the name with its
 * description, are now centred vertically on the avatar.
 */

function markup(description: string | null): string {
  const handle = description === null ? '' : `<span class="ir-menu-button-handle">${description}</span>`;
  return `<!doctype html><html><head>
    <link rel="stylesheet" href="/static/assets/css/ir-theme.css">
    <link rel="stylesheet" href="/static/assets/css/iridium.css">
    </head><body>
    <div style="width: 256px">
      <footer>
        <div class="ir-menu">
          <button class="ir-menu-button">
            <span class="ir-menu-button-avatar ir-menu-button-avatar-fallback">A</span>
            <span class="ir-menu-button-text">
              <span class="ir-menu-button-username">admin</span>
              ${handle}
            </span>
            <div class="ir-menu-button-icon"></div>
          </button>
        </div>
      </footer>
    </div>
    </body></html>`;
}

async function centres(page: import('@playwright/test').Page, description: string | null) {
  await page.setContent(markup(description));
  return page.evaluate(() => {
    const mid = (sel: string) => {
      const r = document.querySelector(sel)!.getBoundingClientRect();
      return { top: r.top, bottom: r.bottom, mid: r.top + r.height / 2 };
    };
    return {
      avatar: mid('.ir-menu-button-avatar'),
      name: mid('.ir-menu-button-username'),
      handle: document.querySelector('.ir-menu-button-handle') ? mid('.ir-menu-button-handle') : null,
    };
  });
}

test.beforeEach(async ({ page }) => {
  await page.goto('/test/city');
});

test('a name without a description is centred on the avatar', async ({ page }) => {
  const { avatar, name } = await centres(page, null);
  expect(Math.abs(name.mid - avatar.mid), 'the name sits level with the avatar').toBeLessThan(1);
});

test('a name with a description is centred on the avatar as a block', async ({ page }) => {
  const { avatar, name, handle } = await centres(page, 'admin@example.com');
  const blockMid = (name.top + handle!.bottom) / 2;
  expect(Math.abs(blockMid - avatar.mid), 'name and description sit level with the avatar').toBeLessThan(1);
  expect(handle!.top, 'the description is below the name').toBeGreaterThanOrEqual(name.bottom - 1);
});
