import { test, expect, Page } from '../fixtures';

/**
 * A narrow table's top bar was a column: its filter buttons on one line and
 * its header actions and search on the next, even when the search would have
 * fitted beside a lone filter button, and an empty header-actions slot pushed
 * the search in by a gap. A pinned filter too wide to share a line left the
 * live toggle alone above it.
 *
 * The top bar is now one row that wraps only when it must: the search takes
 * what is left of the line, up to 20rem, and moves to a line of its own only
 * when less than 10rem is left; the header actions and the search keep to the
 * end of the row; in a narrow table a pinned filter fills its line.
 */

type Options = { width: number; buttons?: number; live?: boolean; action?: boolean; actions?: string[]; pinned?: boolean };

function topBar({ width, buttons = 1, live = false, action = false, actions = [], pinned = false }: Options): string {
  const button = (name: string) =>
    `<div class="ir-filter-popover"><button class="ir-filter-popover-trigger" data-part="${name}">F</button></div>`;
  return `<!doctype html><html><head>
    <link rel="stylesheet" href="/static/assets/css/ir-theme.css">
    <link rel="stylesheet" href="/static/assets/css/iridium.css">
    </head><body class="p-6">
    <div class="ir-table-container" style="width: ${width}px">
      <div class="ir-table-topbar">
        <div class="ir-table-topbar-filters">
          ${Array.from({ length: buttons }, (_, i) => button(`button-${i}`)).join('')}
          ${live ? '<span class="ir-table-live-update-tooltip" data-part="live"><button class="ir-table-live-update-toggle"><span class="ir-table-live-update-dot"></span></button></span>' : ''}
          ${pinned ? `<div data-part="pinned"><div class="ir-field-wrapper">
            <div class="ir-field-label-row"><label class="ir-field-label">Day</label></div>
            <div class="ir-input-wrapper"><input class="ir-input" type="text" size="30" value="2026-11-15"></div>
          </div></div>` : ''}
        </div>
        <div class="ir-table-topbar-actions">
          <div class="ir-table-header-actions-slot">${action ? '<button class="ir-btn-outline" data-part="action">Settings</button>' : ''}${actions.map(label => `<button class="ir-btn-outline" data-part="${label}">${label}</button>`).join('')}</div>
          <div class="ir-table-search" data-part="search"><div class="ir-field-wrapper"><div class="ir-field-wrapper-inline">
            <div class="ir-input-wrapper"><input class="ir-input" type="text" placeholder="Search"></div>
          </div></div></div>
        </div>
      </div>
    </div>
    </body></html>`;
}

type Box = { left: number; right: number; top: number; bottom: number; width: number };

async function layout(page: Page, options: Options): Promise<Record<string, Box> & { bar: Box }> {
  await page.setContent(topBar(options));
  return page.evaluate(() => {
    const box = (element: Element) => {
      const r = element.getBoundingClientRect();
      return { left: r.left, right: r.right, top: r.top, bottom: r.bottom, width: r.width };
    };
    const parts: Record<string, Box> = {};
    document.querySelectorAll('[data-part]').forEach(element => {
      parts[element.getAttribute('data-part')!] = box(element);
    });
    const bar = document.querySelector('.ir-table-topbar')!;
    const style = getComputedStyle(bar);
    const inner = box(bar);
    inner.left += parseFloat(style.paddingLeft);
    inner.right -= parseFloat(style.paddingRight);
    inner.width = inner.right - inner.left;
    return { ...parts, bar: inner } as Record<string, Box> & { bar: Box };
  });
}

const sameLine = (a: Box, b: Box) => Math.abs((a.top + a.bottom) / 2 - (b.top + b.bottom) / 2) < 2;

test.beforeEach(async ({ page }) => {
  await page.setViewportSize({ width: 1400, height: 800 });
  await page.goto('/test/city');
});

test('a narrow table keeps its search beside a lone filter button', async ({ page }) => {
  const parts = await layout(page, { width: 350 });
  expect(sameLine(parts['button-0'], parts.search), 'the search shares the filter button\'s line').toBe(true);
  expect(parts.search.left - parts['button-0'].right, 'an empty header-actions slot adds no gap').toBeLessThan(9);
  expect(Math.abs(parts.search.right - parts.bar.right), 'the search fills the rest of the line').toBeLessThan(1);
});

test('a search with less than 10rem left moves to a line of its own', async ({ page }) => {
  const parts = await layout(page, { width: 350, buttons: 2, live: true, action: true });
  expect(sameLine(parts['button-0'], parts.action), 'the header action stays on the first line').toBe(true);
  expect(Math.abs(parts.action.right - parts.bar.right), 'at its end').toBeLessThan(1);
  expect(parts.search.top, 'the search is below the buttons').toBeGreaterThanOrEqual(parts['button-0'].bottom);
  expect(Math.abs(parts.search.width - parts.bar.width), 'and fills its line').toBeLessThan(1);
});

test('a narrow table keeps the live toggle beside a pinned filter', async ({ page }) => {
  const parts = await layout(page, { width: 350, buttons: 0, live: true, pinned: true });
  expect(parts.pinned.top, 'the pinned filter shares the live toggle\'s line').toBeLessThan(parts.live.bottom);
  expect(parts.pinned.right).toBeLessThanOrEqual(parts.bar.right + 1);
});

// It was centred on the line, which a filter's label makes taller than its
// buttons, so it floated above them.
test('the live toggle stays level with the buttons beside a labelled filter', async ({ page }) => {
  for (const pinned of [false, true]) {
    const parts = await layout(page, { width: 1000, live: true, pinned });
    expect(sameLine(parts['button-0'], parts.live)).toBe(true);
  }
});

test('a wide table keeps everything on one line, the search at its end', async ({ page }) => {
  const parts = await layout(page, { width: 1000, buttons: 2, live: true, action: true });
  for (const name of ['button-1', 'live', 'action']) {
    expect(sameLine(parts['button-0'], parts[name]), `${name} on the first line`).toBe(true);
  }
  expect(sameLine(parts['button-0'], parts.search), 'the search on the first line').toBe(true);
  expect(Math.abs(parts.search.right - parts.bar.right), 'at its end').toBeLessThan(1);
  expect(parts.search.width, 'no wider than 20rem').toBeLessThanOrEqual(321);
});

// Header actions stayed on one line whatever its width, so in a narrow table,
// or on a phone, the last of them hung outside the card or off the screen.
test('header actions too wide for a narrow table wrap inside it', async ({ page }) => {
  const actions = ['New person', 'Export everything to a spreadsheet', 'Delete all'];
  const parts = await layout(page, { width: 350, actions });
  for (const name of actions) {
    expect(parts[name].left, `${name} starts inside the table`).toBeGreaterThanOrEqual(parts.bar.left - 1);
    expect(parts[name].right, `${name} ends inside the table`).toBeLessThanOrEqual(parts.bar.right + 1);
  }
  expect(parts.search.top, 'the search is below them').toBeGreaterThanOrEqual(parts['Delete all'].bottom);
});

// One action wider than the line set the width of them all, so on a small
// phone even the short ones reached past the card.
test('a header action too long for its line wraps its own label', async ({ page }) => {
  const actions = ['New person', 'Export everything to a spreadsheet', 'Delete all'];
  const parts = await layout(page, { width: 260, actions });
  for (const name of actions) {
    expect(parts[name].right, `${name} ends inside the table`).toBeLessThanOrEqual(parts.bar.right + 1);
    expect(parts[name].left, `${name} starts inside the table`).toBeGreaterThanOrEqual(parts.bar.left - 1);
  }
  const height = (box: Box) => box.bottom - box.top;
  expect(height(parts[actions[1]]), 'over two lines').toBeGreaterThan(height(parts['New person']));
  expect(height(parts['New person']), 'a short one keeps its height').toBe(36);
});
