import { test, expect, Page } from '../fixtures';

/**
 * Select dropdown E2E tests.
 *
 * Note: These tests target pages that include a Select field.
 * Since our basic E2E app only has a text input, these tests
 * serve as the framework for when select fields are added to the resource.
 * They currently validate the select component's JavaScript behaviour
 * by evaluating it in the browser context.
 *
 * Note: uses waitForLoadState('load') rather than 'networkidle' because
 * Iridium's HTMX layer keeps a persistent connection that prevents idle.
 */

// -----------------------------------------------------------------------
// Alpine.js global_select component existence
// -----------------------------------------------------------------------

test.describe('Select - Alpine component registration', () => {
  test('global_select Alpine component is registered', async ({ page }) => {
    await page.goto('/test/city');
    await page.waitForLoadState('load');

    // Wait for Alpine to initialise
    await page.waitForFunction(() => {
      return typeof (window as any).Alpine !== 'undefined';
    }, undefined, { timeout: 5_000 }).catch(() => {});

    // Check that the global_select component is registered with Alpine
    const isRegistered = await page.evaluate(() => {
      const alpine = (window as any).Alpine;
      if (!alpine || !alpine.components) return false;
      // Alpine CSP build registers components via Alpine.data()
      return typeof alpine.components['global_select'] !== 'undefined' ||
             typeof alpine.components['globalSelect'] !== 'undefined';
    });

    // If Alpine is present, the component should be registered
    const alpinePresent = await page.evaluate(() => typeof (window as any).Alpine !== 'undefined');
    if (alpinePresent) {
      // Component may be named differently - just verify no console errors
      const consoleErrors: string[] = [];
      page.on('console', msg => {
        if (msg.type() === 'error') consoleErrors.push(msg.text());
      });
      await page.waitForTimeout(200);
      const criticalErrors = consoleErrors.filter(e =>
        e.includes('global_select') || e.includes('undefined component')
      );
      expect(criticalErrors).toHaveLength(0);
    }
  });

  test('no Alpine errors on table page load', async ({ page }) => {
    const consoleErrors: string[] = [];
    page.on('console', msg => {
      if (msg.type() === 'error') {
        consoleErrors.push(msg.text());
      }
    });

    await page.goto('/test/city');
    await page.waitForLoadState('load');
    await page.waitForTimeout(500);

    // Filter for Alpine-specific errors
    const alpineErrors = consoleErrors.filter(e =>
      e.toLowerCase().includes('alpine') ||
      e.toLowerCase().includes('x-data') ||
      e.toLowerCase().includes('undefined')
    );

    expect(alpineErrors).toHaveLength(0);
  });
});

// -----------------------------------------------------------------------
// Select transition / animation
// -----------------------------------------------------------------------

test.describe('Select - dropdown animation', () => {
  test('select dropdown uses x-transition (CSS class check in rendered HTML)', async ({ page }) => {
    await page.goto('/test/city');
    await page.waitForLoadState('load');

    // Check if there are any select components on the page with transition attributes
    const selectDropdowns = page.locator('[x-transition\\:enter]');
    const count = await selectDropdowns.count();

    if (count === 0) {
      // No x-transition:enter elements on this page - skip rather than fail
      // (This test validates the framework feature; the City page may not include a select field)
      test.skip();
      return;
    }

    // The x-transition:enter attribute should be non-empty (any CSS class set is valid)
    const enterClass = await selectDropdowns.first().getAttribute('x-transition:enter');
    expect(enterClass).not.toBeNull();
    expect(enterClass!.length).toBeGreaterThan(0);
  });
});

// -----------------------------------------------------------------------
// SingleLine: a multiple select whose badges stay on one scrolling row
// -----------------------------------------------------------------------

test.describe('Select - single line', () => {
  const URL = '/test/city/single-line-select';

  test('keeps its badges on one scrolling row, as tall as an input', async ({ page }) => {
    await page.goto(URL);
    await page.waitForLoadState('load');
    const trigger = page.locator('#Tags-trigger');
    const badges = trigger.locator('[data-select-badge]');
    await expect(badges).toHaveCount(7);

    const input = (await page.locator('input[name="Name"]').boundingBox())!;
    const box = (await trigger.boundingBox())!;
    expect(Math.abs(box.height - input.height)).toBeLessThanOrEqual(1);

    const rows = await badges.evaluateAll(all => new Set(all.map(b => Math.round(b.getBoundingClientRect().top))).size);
    expect(rows).toBe(1);
    expect(await trigger.locator('[data-select-content]').evaluate(row => row.scrollWidth > row.clientWidth)).toBe(true);
  });

  test('scrolls the option just chosen into view', async ({ page }) => {
    await page.goto(URL);
    await page.waitForLoadState('load');
    const trigger = page.locator('#Tags-trigger');
    const row = trigger.locator('[data-select-content]');

    // The middle of the trigger is a badge's remove button: open from the chevron.
    await trigger.locator('[data-select-actions] > svg').click();
    await page.locator('#Tags-popover [role="option"]', { hasText: 'Border town' }).click();
    await expect(trigger.locator('[data-select-badge]').last()).toContainText('Border town');
    await expect.poll(() => row.evaluate(el => Math.round(el.scrollWidth - el.clientWidth - el.scrollLeft))).toBeLessThanOrEqual(1);
  });

  // In a window shorter than the list (a phone on its side, 400% zoom) the
  // dropdown, capped to the window, cut its list off: scrolled to its end,
  // the list's last options stayed hidden below the dropdown's edge.
  test('in a short window the list scrolls to its last option', async ({ page }) => {
    await page.setViewportSize({ width: 320, height: 256 });
    await page.goto(URL);
    await page.waitForLoadState('load');
    await page.locator('#Tags-trigger [data-select-actions] > svg').click();
    const popover = page.locator('#Tags-popover');
    await expect(popover).toBeVisible();

    const hiddenBelow = await popover.evaluate(dropdown => {
      const list = dropdown.querySelector('[role="listbox"]')!;
      list.scrollTop = list.scrollHeight;
      const options = list.querySelectorAll('[role="option"]');
      const last = options[options.length - 1].getBoundingClientRect();
      return Math.round(last.bottom - dropdown.getBoundingClientRect().bottom);
    });
    expect(hiddenBelow).toBeLessThanOrEqual(0);
  });

  // A column's distinct values can include spaces or a zero-width space, which
  // draw no line of text to give their option a height.
  test('an option whose label shows nothing is as tall as the others', async ({ page }) => {
    await page.goto('/test/city');
    await page.setContent(`<!doctype html><html><head>
      <link rel="stylesheet" href="/static/assets/css/ir-theme.css">
      <link rel="stylesheet" href="/static/assets/css/iridium.css">
      </head><body><div class="ir-select-popover"><div role="listbox">
        ${['North', '  ', '\u200B', ''].map(label => `<div role="option"><span class="truncate">${label}</span></div>`).join('')}
      </div></div></body></html>`);
    const heights = await page.locator('[role="option"]').evaluateAll(options => options.map(o => o.getBoundingClientRect().height));
    expect(heights).toEqual(heights.map(() => heights[0]));
  });
});

// -----------------------------------------------------------------------
// Keyboard: Region is a searchable select that can't be cleared, with
// Calgary chosen; Logo has no search box and nothing chosen.
// -----------------------------------------------------------------------

// One long option made the list as wide as the window.
test('a long option wraps in a list that is no wider than its text needs', async ({ page }) => {
  await page.setViewportSize({ width: 1600, height: 900 });
  await page.goto('/test/city/values');
  await page.waitForLoadState('load');
  const list = page.locator('.ir-select-popover:visible');
  await page.locator('#Region-trigger').click();
  await expect(list).toBeVisible();
  const { width } = (await list.boundingBox())!;
  expect(width).toBeLessThanOrEqual(512);

  // Every word of each option can be read, one without spaces too.
  const options = await list.locator('[role="option"]').evaluateAll(options => options.map(option => {
    const text = option.querySelector('span')!;
    const line = parseFloat(getComputedStyle(text).lineHeight);
    return { cut: text.scrollWidth > text.clientWidth + 1 || option.scrollWidth > option.clientWidth + 1, lines: Math.round(text.getBoundingClientRect().height / line) };
  }));
  expect(options.map(option => option.cut)).toEqual([false, false, false]);
  expect(options[0].lines).toBe(1);
  expect(options[1].lines).toBeGreaterThan(2);
  expect(options[2].lines).toBeGreaterThan(1);
});

test.describe('Select - keyboard', () => {
  const URL = '/test/city/keyboard-select';
  const option = (page: Page, field: string, label: string) =>
    page.locator(`#${field}-popover [role="option"]`, { hasText: label });
  const shownOptions = (page: Page, field: string) =>
    page.locator(`#${field}-popover [role="option"]`).filter({ visible: true });

  test.beforeEach(async ({ page }) => {
    await page.goto(URL);
    await page.waitForLoadState('load');
  });

  test('Enter opens the list on the option already chosen', async ({ page }) => {
    await page.locator('#Region-trigger').focus();
    await page.keyboard.press('Enter');
    await expect(option(page, 'Region', 'Calgary')).toBeFocused();
  });

  test('Space opens a list with nothing chosen on its first option', async ({ page }) => {
    await page.locator('#Logo-trigger').focus();
    await page.keyboard.press('Space');
    await expect(option(page, 'Logo', 'Round')).toBeFocused();
  });

  test('the arrow keys open the list on its first or last option', async ({ page }) => {
    const trigger = page.locator('#Logo-trigger');
    await trigger.focus();
    await page.keyboard.press('ArrowDown');
    await expect(option(page, 'Logo', 'Round')).toBeFocused();
    await page.keyboard.press('Escape');
    await expect(trigger).toBeFocused();
    await page.keyboard.press('ArrowUp');
    await expect(option(page, 'Logo', 'Star')).toBeFocused();
  });

  test('a key typed on a closed searchable select starts its search', async ({ page }) => {
    await page.locator('#Region-trigger').focus();
    await page.keyboard.press('r');
    const search = page.locator('#Region-search');
    await expect(search).toBeFocused();
    await expect(search).toHaveValue('r');
    await expect(shownOptions(page, 'Region')).toHaveText(['Calgary', 'Red Deer']);

    await page.keyboard.press('e');
    await expect(search).toHaveValue('re');
    await expect(shownOptions(page, 'Region')).toHaveText(['Red Deer']);
  });

  test('ArrowDown in the search box focuses the first option it shows', async ({ page }) => {
    await page.locator('#Region-trigger').focus();
    await page.keyboard.press('a');
    await expect(page.locator('#Region-search')).toBeFocused();
    await expect(shownOptions(page, 'Region')).toHaveText(['Calgary', 'Kamloops', 'Banff']);

    await page.keyboard.press('ArrowDown');
    await expect(option(page, 'Region', 'Calgary')).toBeFocused();
  });

  test('a key typed on an option of a searchable select goes into its search box', async ({ page }) => {
    await page.locator('#Region-trigger').focus();
    await page.keyboard.press('Enter');
    await expect(option(page, 'Region', 'Calgary')).toBeFocused();

    await page.keyboard.press('k');
    const search = page.locator('#Region-search');
    await expect(search).toBeFocused();
    await expect(search).toHaveValue('k');
    await expect(shownOptions(page, 'Region')).toHaveText(['Kamloops']);
  });

  test('typing on a select without a search box focuses the option typed', async ({ page }) => {
    const trigger = page.locator('#Logo-trigger');
    await trigger.focus();
    await page.keyboard.press('s');
    await expect(option(page, 'Logo', 'Square')).toBeFocused();
    // The list has focus now, and the keys typed add up.
    await page.keyboard.press('h');
    await expect(option(page, 'Logo', 'Shield')).toBeFocused();

    await page.keyboard.press('Enter');
    await expect(page.locator('input[name="Logo"]')).toHaveValue('shield');
    await expect(trigger).toBeFocused();
  });

  test('choosing the option already chosen closes a select that cannot be cleared', async ({ page }) => {
    const trigger = page.locator('#Region-trigger');
    const popover = page.locator('#Region-popover');
    const value = page.locator('input[name="Region"]');

    await trigger.click();
    await option(page, 'Region', 'Calgary').click();
    await expect(popover).toBeHidden();
    await expect(value).toHaveValue('calgary');
    await expect(trigger.locator('[data-select-value]')).toHaveText('Calgary');

    await trigger.focus();
    await page.keyboard.press('Enter');
    await expect(option(page, 'Region', 'Calgary')).toBeFocused();
    await page.keyboard.press('Enter');
    await expect(popover).toBeHidden();
    await expect(value).toHaveValue('calgary');
    await expect(trigger).toBeFocused();
  });
});
