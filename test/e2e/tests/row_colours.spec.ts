import { test, expect, Page } from '../fixtures';

/**
 * Rows coloured with RowBackgroundColorFn (test/e2e/server/resources/city_row_colours.go):
 * Auckland is light (#fde68a) and gets dark text, Berlin is dark (#1e3a8a)
 * and gets light text, and Calgary is a translucent tint that keeps the
 * theme's text colour.
 */

async function gotoRowColours(page: Page, scheme: 'light' | 'dark') {
  await page.addInitScript(() => {
    try { localStorage.removeItem('theme'); } catch {}
  });
  await page.emulateMedia({ colorScheme: scheme });
  await page.goto('/test/city/row-colours');
  if (scheme === 'dark') await expect(page.locator('html')).toHaveClass(/\bdark\b/);
  else await expect(page.locator('html')).not.toHaveClass(/\bdark\b/);
  await expect(page.locator('tbody tr[data-row-colored]')).toHaveCount(3);
}

function row(page: Page, name: string) {
  return page.locator('tbody tr[data-row-colored]').filter({ hasText: name });
}

// The computed colour of a CSS colour value, as the page resolves it.
async function resolvedColour(page: Page, value: string) {
  return page.evaluate(value => {
    const probe = document.createElement('span');
    probe.style.color = value;
    document.body.append(probe);
    const colour = getComputedStyle(probe).color;
    probe.remove();
    return colour;
  }, value);
}

test.describe('Row colours', () => {
  for (const scheme of ['light', 'dark'] as const) {
    // A link button and an outline badge kept the theme's link and text
    // colour: near-black on Berlin's dark blue in the light theme, and
    // near-white on Auckland's yellow in the dark theme, where they could
    // not be read.
    test(`link buttons and outline badges use a coloured row's text colour (${scheme})`, async ({ page }) => {
      await gotoRowColours(page, scheme);
      for (const name of ['Auckland', 'Berlin']) {
        const tr = row(page, name);
        const textColour = await tr.evaluate(el => getComputedStyle(el).color);
        await expect(tr.locator('.ir-btn-link')).toHaveCSS('color', textColour);
        await expect(tr.locator('.ir-badge-outline')).toHaveCSS('color', textColour);
      }
      // A tint keeps the theme's colours.
      const calgary = row(page, 'Calgary');
      await expect(calgary.locator('.ir-btn-link')).toHaveCSS('color', await resolvedColour(page, 'var(--primary)'));
      await expect(calgary.locator('.ir-badge-outline')).toHaveCSS('color', await resolvedColour(page, 'var(--foreground)'));
    });
  }
});
