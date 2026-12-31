import { test, expect, Page } from '../fixtures';

/**
 * The table footer holds the record total, the page-size select and the
 * paginator. With the select centred in a three-column grid, the paginator
 * still showed its page numbers once the whole footer was 640px wide, though
 * it only had half the footer minus the select: the select covered the
 * previous-page button, and on a phone it covered the record total.
 *
 * At every width, the three parts must sit side by side or wrap, never
 * overlap, and every visible paginator button must stay inside the footer.
 *
 * The select sits in the footer's centre. Below 560px it followed the record
 * total instead, so on a tablet it stood over 100px off to the left.
 */

type Box = { x: number; y: number; width: number; height: number };

function overlaps(a: Box, b: Box): boolean {
  return a.x < b.x + b.width - 1 && b.x < a.x + a.width - 1 && a.y < b.y + b.height - 1 && b.y < a.y + a.height - 1;
}

async function visibleBoxes(page: Page, selector: string): Promise<Box[]> {
  return page.locator(selector).evaluateAll(elements =>
    elements
      .filter(element => {
        const style = getComputedStyle(element);
        const rect = element.getBoundingClientRect();
        return style.display !== 'none' && style.visibility !== 'hidden' && rect.width > 0 && rect.height > 0;
      })
      .map(element => {
        const rect = element.getBoundingClientRect();
        return { x: rect.x, y: rect.y, width: rect.width, height: rect.height };
      }),
  );
}

for (const width of [360, 560, 760, 1000, 1400]) {
  test(`footer parts never overlap at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    // Two cities per page gives enough pages for a full paginator.
    await page.goto('/test/city?per_page=2&page=4');
    await page.waitForLoadState('load');
    const footer = page.locator('.ir-table-footer').first();
    await expect(footer).toBeVisible();

    const [total] = await visibleBoxes(page, '.ir-table-footer >> nth=0 >> .ir-table-footer-info > span');
    const [select] = await visibleBoxes(page, '.ir-table-footer >> nth=0 >> .ir-table-footer-center .ir-select');
    const buttons = await visibleBoxes(page, '.ir-table-footer >> nth=0 >> .ir-paginator-list > li');
    const footerBox = (await footer.boundingBox())!;
    expect(total, 'record total').toBeTruthy();
    expect(select, 'page-size select').toBeTruthy();
    expect(buttons.length, 'paginator buttons').toBeGreaterThan(1);

    expect(overlaps(total, select), 'the select covers the record total').toBe(false);
    for (const button of buttons) {
      expect(overlaps(button, select), 'the select covers a paginator button').toBe(false);
      expect(overlaps(button, total), 'a paginator button covers the record total').toBe(false);
      expect(button.x, 'a paginator button starts outside the footer').toBeGreaterThanOrEqual(footerBox.x - 1);
      expect(button.x + button.width, 'a paginator button ends outside the footer').toBeLessThanOrEqual(footerBox.x + footerBox.width + 1);
    }
  });
}

// How far the middle of the page-size select is from the footer's.
async function offCentre(page: Page): Promise<number> {
  const footer = (await page.locator('.ir-table-footer').first().boundingBox())!;
  const select = (await page.locator('.ir-table-footer >> nth=0 >> .ir-table-footer-center .ir-select').boundingBox())!;
  return Math.abs(footer.x + footer.width / 2 - (select.x + select.width / 2));
}

for (const width of [340, 390, 480, 560, 640, 768, 1000, 1600]) {
  test(`the page-size select sits in the footer's centre at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.goto('/test/city?per_page=2&page=4');
    await page.waitForLoadState('load');
    expect(await offCentre(page)).toBeLessThan(2);
  });
}

test('a long record total takes a second line beside the centred select', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 900 });
  await page.goto('/test/city?per_page=2&page=4');
  await page.waitForLoadState('load');
  const label = page.locator('.ir-table-footer-info > span').first();
  const lineHeight = (await label.boundingBox())!.height;
  await label.evaluate(el => { el.textContent = 'Records: 1,234,567'; });

  const [total] = await visibleBoxes(page, '.ir-table-footer >> nth=0 >> .ir-table-footer-info > span');
  const [select] = await visibleBoxes(page, '.ir-table-footer >> nth=0 >> .ir-table-footer-center .ir-select');
  expect(total.height, 'the total takes more lines').toBeGreaterThan(lineHeight * 1.5);
  expect(overlaps(total, select), 'the select covers the record total').toBe(false);
  expect(await offCentre(page)).toBeLessThan(2);
  for (const button of await visibleBoxes(page, '.ir-table-footer >> nth=0 >> .ir-paginator-list > li')) {
    expect(overlaps(button, total), 'a paginator button covers the record total').toBe(false);
    expect(overlaps(button, select), 'the select covers a paginator button').toBe(false);
  }
});
