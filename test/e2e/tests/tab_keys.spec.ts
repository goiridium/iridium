import { test, expect, type Page } from '../fixtures';

/**
 * A strip of tabs (role="tablist") tells people with a screen reader to move
 * between its tabs with the arrows. They did nothing, and each tab was a stop
 * for Tab, so a form with eight tabs took eight presses to get past.
 * test/e2e/server/resources/city_tabs.go has every kind of strip.
 */
const tab = (page: Page, name: string) => page.getByRole('tab', { name, exact: true });

async function openTabs(page: Page, path = '') {
  await page.goto(`/test/city/tabs${path}`);
  // Alpine has bound the strips.
  await expect(page.locator('[role="tablist"] [tabindex="0"]').first()).toBeVisible();
}

// The tabs Tab stops at, a strip at a time.
const stops = (page: Page) => page.locator('[role="tablist"]:visible').evaluateAll(strips =>
  strips.map(strip => [...strip.querySelectorAll<HTMLElement>('[role="tab"]:not([tabindex="-1"]):not(:disabled)')]
    .map(tab => tab.innerText.trim())));

test.describe('Tab keys', () => {
  test("a form's tabs are one stop for Tab, and the arrows choose between them", async ({ page }) => {
    await openTabs(page);
    expect(await stops(page)).toEqual([['tabs'], ['Basics']]);

    await tab(page, 'Basics').focus();
    for (const [key, name] of [
      ['ArrowRight', 'Place'], // past the disabled tab
      ['ArrowRight', 'More'],
      ['ArrowRight', 'Basics'],
      ['ArrowLeft', 'More'],
      ['Home', 'Basics'],
      ['End', 'More'],
    ]) {
      await page.keyboard.press(key);
      await expect(tab(page, name)).toBeFocused();
      await expect(tab(page, name)).toHaveAttribute('aria-selected', 'true');
    }

    const field = page.locator('input[name="Description"]');
    await expect(field).toBeVisible();
    await page.keyboard.press('Tab');
    await expect(field).toBeFocused();
    await page.keyboard.press('Shift+Tab');
    await expect(tab(page, 'More')).toBeFocused();
  });

  test('up and down move in a vertical container, which keeps its keys from the tabs around it', async ({ page }) => {
    await openTabs(page);
    await tab(page, 'Place').click();
    await expect(tab(page, 'Area')).toBeVisible();
    await page.keyboard.press('Tab');
    await expect(tab(page, 'Area')).toBeFocused();
    await page.keyboard.press('ArrowDown');
    await expect(tab(page, 'People')).toBeFocused();
    await expect(page.locator('input[name="Population"]')).toBeVisible();
    await page.keyboard.press('ArrowRight');
    await page.keyboard.press('ArrowUp');
    await expect(tab(page, 'Area')).toBeFocused();
    await expect(tab(page, 'Place')).toHaveAttribute('aria-selected', 'true');

    // On a narrow screen it's a row like any other strip.
    await page.setViewportSize({ width: 375, height: 800 });
    await page.keyboard.press('ArrowRight');
    await expect(tab(page, 'People')).toBeFocused();
  });

  test('the arrows follow a right-to-left page', async ({ page }) => {
    await openTabs(page);
    await page.evaluate(() => { document.documentElement.dir = 'rtl'; });
    await tab(page, 'Basics').focus();
    await page.keyboard.press('ArrowLeft');
    await expect(tab(page, 'Place')).toBeFocused();
    await page.keyboard.press('ArrowRight');
    await expect(tab(page, 'Basics')).toBeFocused();
  });

  test('a tab filter waits for Enter, and the table does not page', async ({ page }) => {
    await openTabs(page, '/filtered');
    const names = page.locator('table tbody tr[data-row-id] td:first-child');
    await expect(names.first()).toHaveText('Auckland');
    expect(await stops(page)).toEqual([['filtered'], ['Edmonton']]);

    await tab(page, 'Edmonton').focus();
    await page.keyboard.press('ArrowRight');
    await expect(tab(page, 'Kamloops')).toBeFocused();
    await expect(tab(page, 'Kamloops')).toHaveAttribute('aria-selected', 'false');
    await expect(names.first()).toHaveText('Auckland');

    await page.keyboard.press('Enter');
    await expect(names.first()).toHaveText('Montreal');
    await expect(tab(page, 'Kamloops')).toHaveAttribute('aria-selected', 'true');
    await page.keyboard.press('End');
    await expect(tab(page, 'Red Deer')).toBeFocused();
    await expect(names.first()).toHaveText('Montreal');

    // Tab leaves the strip, and comes back to the tab that is chosen.
    await page.keyboard.press('Tab');
    await expect(page.locator('[role="tab"]:focus')).toHaveCount(0);
    await expect.poll(() => stops(page)).toEqual([['filtered'], ['Kamloops']]);
  });

  test("a page's tab opens with Enter or Space", async ({ page }) => {
    await openTabs(page);
    await tab(page, 'tabs').focus();
    await page.keyboard.press('ArrowRight');
    await expect(tab(page, 'filtered')).toBeFocused();
    await expect(page).toHaveURL(/\/test\/city\/tabs$/);
    await page.keyboard.press('Space');
    await expect(page).toHaveURL(/\/test\/city\/tabs\/filtered$/);
    await expect(tab(page, 'filtered')).toHaveAttribute('aria-selected', 'true');
  });
});
