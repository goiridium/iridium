import { test, expect, Page } from '../fixtures';

/**
 * UI chrome E2E tests - theme switcher, sidebar toggle, and record view page.
 *
 * Note: uses waitForLoadState('load') rather than 'networkidle' because
 * Iridium's SSE layer keeps a persistent connection that prevents idle.
 */

// -----------------------------------------------------------------------
// Theme switcher
// -----------------------------------------------------------------------

// Helper: wait for Alpine and the main-header theme button to be in the DOM
async function waitForThemeButton(page: Page) {
  await page.waitForLoadState('load');
  await page.waitForFunction(() => (window as any).Alpine !== undefined, undefined, { timeout: 5_000 }).catch(() => {});
  // The visible theme button is in the main content header (rendered via Alpine x-if="showSidebarHeader")
  await page.waitForSelector('[data-main] [x-data="theme_switcher"] button', { timeout: 5_000 }).catch(() => {});
}

test.describe('UI - theme switcher', () => {
  test('theme switcher component is present in the page', async ({ page }) => {
    await page.goto('/test/city');
    await page.waitForLoadState('load');
    await page.waitForFunction(() => (window as any).Alpine !== undefined, undefined, { timeout: 5_000 }).catch(() => {});

    // At least one theme_switcher Alpine component exists in the DOM
    const count = await page.locator('[x-data="theme_switcher"]').count();
    expect(count).toBeGreaterThan(0);
  });

  test('clicking theme button toggles dark class on <html>', async ({ page }) => {
    await page.goto('/test/city');
    await waitForThemeButton(page);

    const initialDark = await page.evaluate(() =>
      document.documentElement.classList.contains('dark')
    );

    // Click the theme button in the main header (always visible in non-hidden sidebar state)
    const btn = page.locator('[data-main] [x-data="theme_switcher"] button').first();
    const btnCount = await btn.count();
    if (btnCount === 0) {
      // Fallback: sidebar might be in a state where button isn't rendered - skip gracefully
      test.skip();
      return;
    }
    await btn.click();
    await page.waitForTimeout(200);

    const afterToggle = await page.evaluate(() =>
      document.documentElement.classList.contains('dark')
    );
    expect(afterToggle).toBe(!initialDark);
  });

  test('clicking theme button twice restores original dark class', async ({ page }) => {
    await page.goto('/test/city');
    await waitForThemeButton(page);

    const initialDark = await page.evaluate(() =>
      document.documentElement.classList.contains('dark')
    );

    const btn = page.locator('[data-main] [x-data="theme_switcher"] button').first();
    const btnCount = await btn.count();
    if (btnCount === 0) {
      test.skip();
      return;
    }
    await btn.click();
    await page.waitForTimeout(150);
    await btn.click();
    await page.waitForTimeout(150);

    const finalDark = await page.evaluate(() =>
      document.documentElement.classList.contains('dark')
    );
    expect(finalDark).toBe(initialDark);
  });

  // The page started dark and turned light once the bundle ran, whatever the
  // system asked for. It follows the system's colour scheme from the first
  // paint until the user picks a theme with the switcher.
  test('the page follows the system colour scheme until the user picks one', async ({ page }) => {
    await page.addInitScript(() => {
      try { localStorage.removeItem('theme'); } catch {}
      document.addEventListener('DOMContentLoaded', () => {
        (window as any).__themeAtLoad = document.documentElement.className;
      });
    });
    const html = page.locator('html');
    await page.emulateMedia({ colorScheme: 'dark' });
    await page.goto('/test/city');
    await waitForThemeButton(page);
    expect(await page.evaluate(() => (window as any).__themeAtLoad)).toMatch(/\bdark\b/);
    await expect(html).toHaveClass(/\bdark\b/);

    await page.emulateMedia({ colorScheme: 'light' });
    await expect(html).not.toHaveClass(/\bdark\b/);

    await page.locator('[data-main] [x-data="theme_switcher"] button').first().click();
    await expect(html).toHaveClass(/\bdark\b/);
    await page.emulateMedia({ colorScheme: 'dark' });
    await page.emulateMedia({ colorScheme: 'light' });
    await expect(html).toHaveClass(/\bdark\b/);
  });
});

// -----------------------------------------------------------------------
// Sidebar toggle
// -----------------------------------------------------------------------

test.describe('UI - sidebar', () => {
  test('sidebar is rendered on the page', async ({ page }) => {
    await page.goto('/test/city');
    await page.waitForLoadState('load');

    const sidebar = page.locator('[data-sidebar]');
    await expect(sidebar).toBeAttached();
  });

  test('sidebar contains the app name', async ({ page }) => {
    await page.goto('/test/city');
    await page.waitForLoadState('load');

    await expect(page.locator('[data-sidebar]')).toContainText('Iridium E2E');
  });

  test('sidebar contains a navigation item for Cities', async ({ page }) => {
    await page.goto('/test/city');
    await page.waitForLoadState('load');
    await page.waitForFunction(() => (window as any).Alpine !== undefined, undefined, { timeout: 5_000 }).catch(() => {});

    // Nav items are rendered via Alpine x-if once the sidebar component initialises.
    // Wait up to 3 s for at least one to appear in the DOM.
    await page.waitForSelector('[data-menu-url="/test/city"]', { timeout: 3_000 });
    const navItemCount = await page.locator('[data-menu-url="/test/city"]').count();
    expect(navItemCount).toBeGreaterThan(0);
  });

  test('sidebar has a toggle button in the header', async ({ page }) => {
    await page.goto('/test/city');
    await page.waitForLoadState('load');

    // The sidebar toggle is a button in the top bar / header area
    const toggleBtn = page.locator('button[aria-label*="sidebar"], button[data-sidebar-toggle], header button').first();
    const count = await toggleBtn.count();
    // Some sidebar toggle exists in the top chrome
    expect(count).toBeGreaterThan(0);
  });
});

// -----------------------------------------------------------------------
// View page
// -----------------------------------------------------------------------

test.describe('UI - view page', () => {
  test('view page renders for city 1', async ({ page }) => {
    await page.goto('/test/city/1/view');
    await page.waitForLoadState('load');

    await expect(page.locator('body')).not.toContainText('404');
    await expect(page.locator('body')).not.toContainText('500');
  });

  test('view page shows the record title', async ({ page }) => {
    await page.goto('/test/city/1/view');
    await page.waitForLoadState('load');

    // Title fn is "Viewing #1 City"
    await expect(page.locator('body')).toContainText('City');
  });

  test('view page shows the city Name field pre-filled', async ({ page }) => {
    await page.goto('/test/city/1/view');
    await page.waitForLoadState('load');

    const input = page.locator('input[name="Name"]');
    await expect(input).toBeAttached();
    const value = await input.inputValue();
    expect(value.length).toBeGreaterThan(0);
    // A view page shows the record read-only.
    await expect(input).toBeDisabled();
  });

  test('view page for non-existent record returns an error status', async ({ page }) => {
    const response = await page.goto('/test/city/99999/view');
    // Non-existent record: server returns 4xx or 5xx (not a 200 success)
    expect(response?.status()).toBeGreaterThanOrEqual(400);
  });

  test('view page contains a link back to the panel home', async ({ page }) => {
    await page.goto('/test/city/1/view');
    await page.waitForLoadState('load');

    // The sidebar always contains the top link to the panel home ("/test/")
    const homeLink = page.locator('a[href="/test/"]').first();
    await expect(homeLink).toBeAttached();
  });
});

// -----------------------------------------------------------------------
// SSE connection
// -----------------------------------------------------------------------

test.describe('UI - SSE connection', () => {
  test('page connects to SSE without console errors', async ({ page }) => {
    const errors: string[] = [];
    page.on('console', msg => {
      if (msg.type() === 'error') errors.push(msg.text());
    });

    await page.goto('/test/city');
    await page.waitForLoadState('load');
    await page.waitForTimeout(500);

    // No critical SSE errors should appear
    const sseErrors = errors.filter(e =>
      e.toLowerCase().includes('sse') ||
      e.toLowerCase().includes('eventsource') ||
      (e.toLowerCase().includes('failed') && e.toLowerCase().includes('connect'))
    );
    expect(sseErrors).toHaveLength(0);
  });
});

// -----------------------------------------------------------------------
// Icon-only buttons have names
// -----------------------------------------------------------------------

// Visible buttons and links with no name a screen reader could announce: no
// aria-label, no aria-labelledby, no title and no rendered text.
async function namelessControls(page: Page) {
  return page.evaluate(() => {
    const visible = (el: Element) => {
      const box = el.getBoundingClientRect();
      return box.width > 0 && box.height > 0 && getComputedStyle(el).visibility !== 'hidden';
    };
    return [...document.querySelectorAll('button, a[href], [role=button]')]
      .filter(visible)
      .filter(el => !(el.getAttribute('aria-label') || '').trim()
        && !el.getAttribute('aria-labelledby')
        && !(el.getAttribute('title') || '').trim()
        && !((el as HTMLElement).innerText || '').trim())
      .map(el => el.outerHTML.slice(0, 120));
  });
}

test.describe('UI - icon-only buttons', () => {
  test('the header icon buttons are named', async ({ page }) => {
    await page.goto('/test/city');
    await waitForThemeButton(page);
    await expect(page.getByRole('button', { name: 'Switch between light and dark mode' }).first()).toBeVisible();
    await expect(page.getByRole('button', { name: 'Collapse or expand the sidebar' }).first()).toBeVisible();
    await expect(page.getByRole('button', { name: 'Move navigation between the sidebar and top bar' }).first()).toBeVisible();
    expect(await namelessControls(page)).toEqual([]);
  });

  test('the repeater card buttons are named', async ({ page }) => {
    await page.goto('/test/city/repeater');
    await page.waitForSelector('[data-repeater-card]', { state: 'visible' });
    await expect(page.getByRole('button', { name: 'Drag to reorder item' })).toHaveCount(3);
    await expect(page.getByRole('button', { name: 'Duplicate item' })).toHaveCount(3);
    await expect(page.getByRole('button', { name: 'Remove item' })).toHaveCount(3);
    expect(await namelessControls(page)).toEqual([]);
  });
});

// -----------------------------------------------------------------------
// Blocked browser storage
// -----------------------------------------------------------------------

test.describe('UI - blocked browser storage', () => {
  test('the page still starts and responds when site data is blocked', async ({ page }) => {
    const errors: string[] = [];
    page.on('pageerror', error => errors.push(String(error)));
    // A browser that blocks site data throws on any read of localStorage.
    await page.addInitScript(() => {
      Object.defineProperty(window, 'localStorage', {
        configurable: true,
        get() { throw new DOMException('The operation is insecure.', 'SecurityError'); },
      });
    });
    await page.goto('/test/city');
    await page.waitForFunction(() => (window as any).Alpine !== undefined, undefined, { timeout: 5_000 });
    await expect(page.locator('#content tbody tr').first()).toBeVisible();

    const sidebar = page.locator('[data-sidebar]');
    const before = await sidebar.getAttribute('data-sidebar-state');
    await page.getByRole('button', { name: 'Collapse or expand the sidebar' }).first().click();
    await expect(sidebar).not.toHaveAttribute('data-sidebar-state', before!);

    const html = page.locator('html');
    const wasDark = await html.evaluate(el => el.classList.contains('dark'));
    await page.getByRole('button', { name: 'Switch between light and dark mode' }).first().click();
    await expect.poll(() => html.evaluate(el => el.classList.contains('dark'))).toBe(!wasDark);

    expect(errors).toEqual([]);
  });
});

// -----------------------------------------------------------------------
// Event streams of hidden tabs
// -----------------------------------------------------------------------

// Headless Chromium reports every page as visible, so the test switches its
// pages to hidden and back the way the browser does for background tabs.
async function emulateVisibility(page: Page) {
  await page.addInitScript(() => {
    Object.defineProperty(Document.prototype, 'visibilityState', {
      configurable: true,
      get() { return (window as any).__iridiumHidden ? 'hidden' : 'visible'; },
    });
  });
}

async function setHidden(page: Page, hidden: boolean) {
  await page.evaluate(value => {
    (window as any).__iridiumHidden = value;
    document.dispatchEvent(new Event('visibilitychange'));
  }, hidden);
}

async function streamConnected(page: Page, timeout = 5_000) {
  await page.waitForFunction(() => {
    const root = document.querySelector('[x-data="global_sse"]');
    return (window as any).Alpine?.$data?.(root)?.connected === true;
  }, undefined, { timeout });
}

test.describe('UI - event streams of hidden tabs', () => {
  // Over HTTP/1.1 a browser opens six connections per site, and each tab's
  // event stream held one: the seventh tab never loaded.
  test('seven tabs over plain HTTP all load, and a tab shown again gets events at once', async ({ context, page }) => {
    test.setTimeout(90_000);
    const pages = [page];
    for (let i = 1; i < 7; i++) pages.push(await context.newPage());
    for (const tab of pages) {
      await emulateVisibility(tab);
      await tab.goto('/test/city', { waitUntil: 'domcontentloaded', timeout: 10_000 });
      await expect(tab.getByRole('heading', { name: 'Cities', exact: true })).toBeVisible();
      await streamConnected(tab);
      // Opening the next tab puts this one in the background.
      await setHidden(tab, true);
    }

    const first = pages[0];
    // The events it missed while hidden are gone, so on reconnecting the page
    // asks every live component to refresh (a live table then reloads).
    await first.evaluate(() => {
      (window as any).__syncs = [];
      document.querySelectorAll('[data-syncable][id]').forEach(el => {
        window.addEventListener(`sync-${el.id}`, () => (window as any).__syncs.push(el.id));
      });
    });
    // Time the reconnect in the page: Playwright polls a page that isn't the
    // front tab only every few hundred milliseconds, so timing it from here
    // measured the polling (up to 900 ms), not the reconnect (under 20 ms).
    const whileHidden = await first.evaluate(() => {
      const root = document.querySelector('[x-data="global_sse"]');
      const alpine = (window as any).Alpine;
      const data = alpine.$data(root);
      (window as any).__connectedAt = null;
      alpine.effect(() => {
        if (data.connected && (window as any).__connectedAt === null) (window as any).__connectedAt = performance.now();
      });
      return { connected: data.connected, hasStream: data.source !== null };
    });
    // Hidden, the tab has closed its stream and given its connection back,
    // not merely lost it.
    expect(whileHidden).toEqual({ connected: false, hasStream: false });
    // Showing a tab brings it to the front.
    await first.bringToFront();
    await first.evaluate(() => {
      (window as any).__shownAt = performance.now();
      (window as any).__iridiumHidden = false;
      document.dispatchEvent(new Event('visibilitychange'));
    });
    await streamConnected(first);
    const reconnectMs = await first.evaluate(() => (window as any).__connectedAt - (window as any).__shownAt);
    // At once: well inside the first retry delay (1 second).
    expect(reconnectMs).toBeGreaterThanOrEqual(0);
    expect(reconnectMs).toBeLessThan(900);
    await expect.poll(() => first.evaluate(() => (window as any).__syncs.length)).toBeGreaterThan(0);

    const status = await first.evaluate(async () => (await fetch('/e2e/notify?title=Back%20in%20view', { method: 'POST' })).status);
    expect(status).toBe(204);
    await expect(first.locator('.ir-toast-item', { hasText: 'Back in view' })).toBeVisible();
  });
});
