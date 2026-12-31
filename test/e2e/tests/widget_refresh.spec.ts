import { test, expect, Page } from '../fixtures';

/**
 * Widgets rendered again one at a time (ctx.RefreshWidget), on a page of a
 * table of cities, their number, a form that adds one and a form of notes
 * (test/e2e/server/resources/city_widget_refresh.go).
 */
const number = (page: Page) => page.locator('[data-widget$="/number"] .ir-stat-widget-description');
const rows = (page: Page) => page.locator('[data-widget$="/cities"] tbody tr[data-row-id]');
const form = (page: Page, widget: string) => page.locator(`[data-widget$="/${widget}"] form.ir-form`);

async function gotoWidgets(page: Page) {
  await page.goto('/test/city/widget-refresh');
  await expect(rows(page).filter({ hasText: 'Calgary' })).toHaveCount(1);
}

/** The widgets asked for on their own, by the end of their routes. */
function refreshes(page: Page) {
  const asked: string[] = [];
  page.on('request', request => {
    const route = new URL(request.url()).pathname.match(/widget-refresh\/(.*\/(iridium-widget|table\/row|table\/data))$/)?.[1];
    if (route) asked.push(route);
  });
  return asked;
}

test('a save refreshes the widgets it names and leaves the rest of the page alone', async ({ page }) => {
  await gotoWidgets(page);
  // The text counts up to the number as the page opens; the attribute has it from the start.
  const before = Number(await number(page).getAttribute('data-count-to'));
  const city = `Moncton ${Date.now()}`;

  // A search, and a choice in the other form: a reload would lose the choice.
  await page.locator('#refreshed-cities-search').fill('Moncton');
  await expect(rows(page).filter({ hasText: 'Calgary' })).toHaveCount(0);
  const region = form(page, 'notes').locator('[x-data="global_select"] [x-ref="trigger"]');
  await region.click();
  await page.getByRole('option', { name: 'Kamloops' }).click();
  await expect(region).toContainText('Kamloops');
  await form(page, 'notes').locator('textarea').fill('Half written');

  const asked = refreshes(page);
  await form(page, 'add').locator('input[name="Name"]').fill(city);
  await form(page, 'add').getByRole('button', { name: 'Submit' }).click();

  await expect(rows(page).filter({ hasText: city })).toHaveCount(1);
  await expect(number(page)).toHaveText(String(before + 1));
  await expect(rows(page).filter({ hasText: 'Calgary' }), 'the table keeps its search').toHaveCount(0);
  await expect(region).toContainText('Kamloops');
  await expect(form(page, 'notes').locator('textarea')).toHaveValue('Half written');
  await expect(form(page, 'add').locator('input[name="Name"]'), 'the form is ready for the next city').toHaveValue('');
  expect(asked.sort()).toEqual(['cities/table/row', 'number/iridium-widget']);
});

test('a widget that is hidden from the user now leaves the page, and nothing is reported', async ({ page }) => {
  await gotoWidgets(page);
  await page.getByRole('button', { name: 'Hide the cities' }).click();

  await expect(number(page)).toHaveCount(0);
  await expect(page.locator('[data-widget$="/cities"] table')).toHaveCount(0);
  await expect(form(page, 'notes')).toBeVisible();
  await expect(page.locator('.ir-toast-content[data-toast-type="error"]')).toHaveCount(0);
});
