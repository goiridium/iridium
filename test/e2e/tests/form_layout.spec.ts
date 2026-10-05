import { test, expect, Page } from '../fixtures';

/**
 * Form layout E2E tests.
 *
 * These tests exercise the Iridium form grid system: column spans, nested
 * grids/cards, textarea rows attribute, and responsive layout attributes.
 *
 * The test form lives at /test/city/layout and is a 2-column grid with:
 *   - Name          - ColumnSpanFull (spans both columns)
 *   - Population    - default span (1 column)
 *   - Logo URL      - default span (1 column)
 *   - Description   - ColumnSpanFull textarea with rows=4
 *   - Card section  - ColumnSpanFull, contains Notes textarea + disabled Population
 */

const LAYOUT_URL = '/test/city/layout';

async function gotoLayout(page: Page) {
  await page.goto(LAYOUT_URL);
  await page.waitForLoadState('load');
  await page.waitForSelector('form', { timeout: 10_000 });
}

// -----------------------------------------------------------------------
// Form grid structure
// -----------------------------------------------------------------------

test.describe('Form layout - grid structure', () => {
  test('form element has 2-column grid class', async ({ page }) => {
    await gotoLayout(page);

    const form = page.locator('form').first();
    const cls = await form.getAttribute('class');
    // FixedColumns(2) → grid-cols-2 applied at all breakpoints
    expect(cls).toContain('grid-cols-2');
  });

  test('each field is wrapped in a data-grid-item div', async ({ page }) => {
    await gotoLayout(page);

    const gridItems = page.locator('form > [data-grid-item]');
    // Name, Population, Logo, Description, Card = 5 top-level grid items
    const count = await gridItems.count();
    expect(count).toBeGreaterThanOrEqual(5);
  });
});

// -----------------------------------------------------------------------
// Column spans
// -----------------------------------------------------------------------

test.describe('Form layout - column spans', () => {
  test('full-width Name field spans both columns', async ({ page }) => {
    await gotoLayout(page);

    // Name input's parent grid-item should have a full-span class.
    // ColumnSpanFull() with a 2-col grid → col-span-2
    const nameItem = page.locator('[data-grid-item]:has(input[name="Name"])').first();
    const cls = await nameItem.getAttribute('class');
    expect(cls).toMatch(/col-span-2/);
  });

  test('Population field uses default single-column span', async ({ page }) => {
    await gotoLayout(page);

    // Population without explicit ColumnSpan → col-span-1 (the default)
    const popItem = page.locator('[data-grid-item]:has(input[name="Population"])').first();
    const cls = await popItem.getAttribute('class');
    expect(cls).toMatch(/col-span-1/);
  });

  test('Logo field uses default single-column span', async ({ page }) => {
    await gotoLayout(page);

    const logoItem = page.locator('[data-grid-item]:has(input[name="Logo"])').first();
    const cls = await logoItem.getAttribute('class');
    expect(cls).toMatch(/col-span-1/);
  });

  test('Description textarea spans full width', async ({ page }) => {
    await gotoLayout(page);

    const descItem = page.locator('[data-grid-item]:has(textarea[name="Description"])').first();
    const cls = await descItem.getAttribute('class');
    expect(cls).toMatch(/col-span-2/);
  });
});

// -----------------------------------------------------------------------
// Card section (nested layout)
// -----------------------------------------------------------------------

test.describe('Form layout - card section', () => {
  test('card section renders with data-form-card attribute', async ({ page }) => {
    await gotoLayout(page);

    const card = page.locator('[data-form-card]').first();
    await expect(card).toBeVisible();
  });

  test('card header shows the label', async ({ page }) => {
    await gotoLayout(page);

    const header = page.locator('[data-form-card-header]').first();
    const text = await header.textContent();
    expect(text).toContain('Additional Details');
  });

  test('card content area is a grid', async ({ page }) => {
    await gotoLayout(page);

    const cardContent = page.locator('[data-form-card-content]').first();
    const cls = await cardContent.getAttribute('class');
    // SchemaColumnsFixed(2) → grid-cols-2
    expect(cls).toMatch(/grid-cols-2/);
  });

  test('card contains the Notes textarea', async ({ page }) => {
    await gotoLayout(page);

    const notes = page.locator('[data-form-card] textarea[name="Notes"]');
    await expect(notes).toBeVisible();
  });

  test('card contains a disabled Population input', async ({ page }) => {
    await gotoLayout(page);

    const pop = page.locator('[data-form-card] input[name="ArchivedPopulation"]');
    await expect(pop).toBeVisible();
    await expect(pop).toBeDisabled();
  });

  test('card wrapper spans full width of parent grid', async ({ page }) => {
    await gotoLayout(page);

    // The grid-item wrapping the card should span both columns
    const cardWrapper = page.locator('[data-grid-item]:has([data-form-card])').first();
    const cls = await cardWrapper.getAttribute('class');
    expect(cls).toMatch(/col-span-2/);
  });
});

// -----------------------------------------------------------------------
// Textarea rows attribute
// -----------------------------------------------------------------------

test.describe('Form layout - textarea rows', () => {
  test('Description textarea has rows=4', async ({ page }) => {
    await gotoLayout(page);

    const desc = page.locator('textarea[name="Description"]');
    const rows = await desc.getAttribute('rows');
    expect(rows).toBe('4');
  });

  test('Notes textarea has rows=3', async ({ page }) => {
    await gotoLayout(page);

    const notes = page.locator('textarea[name="Notes"]');
    const rows = await notes.getAttribute('rows');
    expect(rows).toBe('3');
  });

  test('Description textarea has placeholder text', async ({ page }) => {
    await gotoLayout(page);

    const desc = page.locator('textarea[name="Description"]');
    const placeholder = await desc.getAttribute('placeholder');
    expect(placeholder).toBe('Enter a description...');
  });
});

// -----------------------------------------------------------------------
// Side-by-side fields render in the same visual row
// -----------------------------------------------------------------------

test.describe('Form layout - visual layout', () => {
  test('Population and Logo fields are on the same visual row', async ({ page }) => {
    await gotoLayout(page);

    // Both are single-column fields inside a 2-column grid, so they should
    // share the same top offset (be on the same row).
    const popItem = page.locator('[data-grid-item]:has(input[name="Population"])').first();
    const logoItem = page.locator('[data-grid-item]:has(input[name="Logo"])').first();

    const popBox = await popItem.boundingBox();
    const logoBox = await logoItem.boundingBox();

    expect(popBox).not.toBeNull();
    expect(logoBox).not.toBeNull();

    // They should be at approximately the same vertical position (within 5px tolerance)
    expect(Math.abs(popBox!.y - logoBox!.y)).toBeLessThan(5);
  });

  test('Name field is wider than Population field', async ({ page }) => {
    await gotoLayout(page);

    const nameItem = page.locator('[data-grid-item]:has(input[name="Name"])').first();
    const popItem = page.locator('[data-grid-item]:has(input[name="Population"])').first();

    const nameBox = await nameItem.boundingBox();
    const popBox = await popItem.boundingBox();

    expect(nameBox).not.toBeNull();
    expect(popBox).not.toBeNull();

    // Full-width (col-span-2) should be roughly twice as wide as col-span-1
    expect(nameBox!.width).toBeGreaterThan(popBox!.width * 1.5);
  });
});

// -----------------------------------------------------------------------
// Labels name their controls
// -----------------------------------------------------------------------

test.describe('Form layout - labels', () => {
  test('the custom select is named by its label and a label click focuses it', async ({ page }) => {
    await page.goto('/test/city/live');
    const trigger = page.getByRole('combobox', { name: 'Region' });
    await expect(trigger).toHaveCount(1);
    await page.locator('#Region-label').click();
    await expect(trigger).toBeFocused();
  });

  test("the upload label names FilePond's file input", async ({ page }) => {
    await page.goto('/test/city/create');
    const input = page.locator('[data-name="Logo"] .filepond--browser');
    await expect(input).toHaveCount(1);
    const id = await input.getAttribute('id');
    await expect(page.locator('#Logo-label')).toHaveAttribute('for', id!);
    await expect(page.getByLabel('Logo', { exact: false }).first()).toHaveAttribute('id', id!);
  });

  test('a repeater is a group named by its label', async ({ page }) => {
    await page.goto('/test/city/repeater');
    await expect(page.getByRole('group', { name: 'Items' })).toHaveCount(1);
    await expect(page.locator('#Items-label')).not.toHaveAttribute('for', /.*/);
  });
});
