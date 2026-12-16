import { test, expect, Page } from '../fixtures';

/**
 * A refused save opens whatever hides the problem. The form at
 * /test/city/errors keeps its required fields, Name and Region, in two of its
 * three tabs (test/e2e/server/resources/city_errors.go).
 */
async function gotoErrors(page: Page) {
  await page.goto('/test/city/errors');
  await page.waitForFunction(() => (window as any).Alpine !== undefined && (window as any).htmx !== undefined);
  await expect(page.locator('input[name="Name"]')).toBeVisible();
}

const tab = (page: Page, name: string) => page.locator('#content [role="tab"]', { hasText: name });
const submit = (page: Page) => page.locator('#content button[type="submit"]').click();

/** Sends the form whatever the browser thinks of it, so the server answers. */
const skipBrowserChecks = (page: Page) =>
  page.evaluate(() => { document.querySelector<HTMLFormElement>('#content form')!.noValidate = true; });

test.describe('A refused save', () => {
  // Every tab with a problem opened itself, so the last one stayed open and
  // the first problem was passed over.
  test('opens the first tab the browser finds a problem in', async ({ page }) => {
    await gotoErrors(page);
    await tab(page, 'Notes').click();
    await submit(page);
    await expect(tab(page, 'Basics')).toHaveAttribute('aria-selected', 'true');
    await page.waitForTimeout(200);
    await expect(tab(page, 'Basics')).toHaveAttribute('aria-selected', 'true');
    // The browser shows its message beside the field it focuses. It found
    // none to focus while the field's tab was still closed, so the tab opened
    // without a word about why.
    await expect(page.locator('input[name="Name"]')).toBeFocused();
  });

  test('opens the first tab the server finds a problem in', async ({ page }) => {
    await gotoErrors(page);
    await tab(page, 'Notes').click();
    await skipBrowserChecks(page);
    await submit(page);
    await expect(page.locator('.ir-validation-message')).toHaveCount(2);
    await expect(tab(page, 'Basics')).toHaveAttribute('aria-selected', 'true');
    await page.waitForTimeout(200);
    await expect(tab(page, 'Basics')).toHaveAttribute('aria-selected', 'true');
    // Focus was looked for before the opened tab was showing, and went nowhere.
    await expect(page.locator('input[name="Name"]')).toBeFocused();
  });

  // A message that is still there from the last refusal opened nothing the
  // second time: the save seemed to do nothing at all.
  test('opens the tab again when the same save is refused again', async ({ page }) => {
    await gotoErrors(page);
    await skipBrowserChecks(page);
    await submit(page);
    await expect(page.locator('.ir-validation-message')).toHaveCount(2);

    await tab(page, 'Notes').click();
    await expect(page.locator('.ir-validation-message').first()).toBeHidden();
    await skipBrowserChecks(page);
    await submit(page);
    await expect(tab(page, 'Basics')).toHaveAttribute('aria-selected', 'true');
    await expect(page.locator('input[name="Name"]')).toBeFocused();
  });
});
