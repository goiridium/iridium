import { test, expect, Page } from '../fixtures';

/**
 * The colour field (test/e2e/server/resources/city_colour.go).
 */
async function gotoColour(page: Page) {
  await page.goto('/test/city/colour');
  await page.waitForFunction(() => (window as any).Alpine !== undefined && (window as any).htmx !== undefined);
}

function label(page: Page, name: string) {
  return page.locator(`input[name="${name}"]`).locator('xpath=following-sibling::span[1]');
}

test.describe('Colour', () => {
  // The field showed its stored text (#FF8800) while the browser keeps and
  // submits #ff8800, and a read-only colour holding #FF8800 refused every
  // request of its form as a changed value ("This form can no longer be
  // continued").
  test('an upper-case colour shows and submits as the browser keeps it', async ({ page }) => {
    await gotoColour(page);
    const live = page.waitForResponse(response => response.url().includes('/form/live'));
    await page.locator('input[name="Name"]').fill('Halifax');
    expect((await live).status()).toBe(200);
    await expect(label(page, 'Description')).toHaveText('#ff8800');
  });
});
