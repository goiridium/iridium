import { test, expect, Page } from '../fixtures';

/**
 * Display field E2E tests. The showcase (`/test/venue/1/view`) is a view page
 * of every display field on an in-memory venue; `/test/venue/1/edit` puts
 * display fields beside inputs.
 */

const VIEW_URL = '/test/venue/1/view';
const EDIT_URL = '/test/venue/1/edit';

function field(page: Page, label: string) {
    return page.locator('.ir-display').filter({
        has: page.locator('.ir-field-label', { hasText: new RegExp(`^\\s*${label}\\s*$`) }),
    }).first().locator('.ir-display-value').first();
}

test.describe('display fields', () => {
    test('a view page shows every kind of display field and no inputs', async ({ page }) => {
        await page.goto(VIEW_URL);

        await expect(field(page, 'Name')).toHaveText('Harbourfront Hall');
        await expect(field(page, 'Capacity')).toHaveText('2,750 seats');
        await expect(field(page, 'From')).toHaveText('CA$64.50');
        await expect(field(page, 'Opened')).toHaveText('12 Jun 1998');
        await expect(field(page, 'Status').locator('.ir-badge-primary')).toHaveText('Open');
        await expect(field(page, 'Tags').locator('.ir-badge-outline')).toHaveCount(3);
        await expect(field(page, 'Step-free access').locator('.ir-display-icon')).toHaveAttribute('data-tone', 'success');
        await expect(field(page, 'Rating').locator('.ir-display-icon[data-tone="warning"]')).toHaveCount(4);
        await expect(field(page, 'Website').locator('a')).toHaveAttribute('rel', 'noopener noreferrer');
        await expect(field(page, 'Logo').locator('img')).toHaveAttribute('data-circular', '');
        await expect(field(page, 'Gallery').locator('img')).toHaveCount(3);
        await expect(field(page, 'Brand colour')).toContainText('#1e3a8a');
        await expect(page.locator('.ir-display-key-value tbody tr')).toHaveCount(3);
        await expect(page.locator('.ir-display-repeater-item')).toHaveCount(3);

        // A view page holds nothing to edit or submit.
        await expect(page.locator('form input:not([type="hidden"]), form textarea, form select')).toHaveCount(0);
        await expect(page.locator('[data-repeater-remove], [data-repeater-handle]')).toHaveCount(0);
    });

    test('empty values show their placeholders', async ({ page }) => {
        await page.goto('/test/venue/3/view');

        await expect(field(page, 'Website')).toHaveText('No website');
        await expect(field(page, 'Website')).toHaveAttribute('data-empty', '');
        await expect(field(page, 'Facts')).toHaveCount(0);
        await expect(page.getByText('No facts recorded')).toBeVisible();
        await expect(page.getByText('No upcoming events')).toBeVisible();
    });

    test('a copyable value copies on click', async ({ page, context, browserName }) => {
        test.skip(browserName !== 'chromium', 'clipboard permissions are Chromium-only');
        await context.grantPermissions(['clipboard-read', 'clipboard-write']);
        await page.goto(VIEW_URL);

        await field(page, 'Code').locator('button.ir-display-copy').click();

        await expect.poll(() => page.evaluate(() => navigator.clipboard.readText())).toBe('#hfh-01');
    });

    test('display fields sit beside inputs and a save keeps their values', async ({ page }) => {
        const failures: string[] = [];
        page.on('response', (response) => {
            if (response.request().method() === 'POST' && response.status() >= 400) {
                failures.push(`${response.status()} ${response.url()}`);
            }
        });
        page.on('pageerror', (error) => failures.push(error.message));

        await page.goto(EDIT_URL);
        await expect(field(page, 'Status').locator('.ir-badge-primary')).toHaveText('Open');
        await expect(page.locator('.ir-display-key-value tbody tr')).toHaveCount(3);
        await expect(page.locator('.ir-display-repeater-item')).toHaveCount(3);

        await page.locator('input[name="Name"]').fill('Harbourfront Hall East');
        await page.locator('textarea[name="Notes"]').fill('Box office opens at noon.');
        const saved = page.waitForResponse((response) => response.request().method() === 'POST' && response.url().includes('/action'));
        await page.getByRole('button', { name: /save|submit/i }).first().click();
        expect((await saved).status()).toBe(200);

        // The edit form, as it stands after the save, still shows them.
        await expect(field(page, 'Code')).toHaveText('#hfh-01');
        await expect(page.locator('.ir-display-key-value tbody tr')).toHaveCount(3);

        await page.goto(VIEW_URL);
        await expect(field(page, 'Name')).toHaveText('Harbourfront Hall East');
        await expect(field(page, 'Notes')).toHaveText('Box office opens at noon.');
        await expect(field(page, 'Code')).toHaveText('#hfh-01');
        await expect(field(page, 'Status').locator('.ir-badge-primary')).toHaveText('Open');
        await expect(field(page, 'Opened')).toHaveText('12 Jun 1998');
        await expect(field(page, 'Step-free access').locator('.ir-display-icon')).toHaveAttribute('data-tone', 'success');
        await expect(field(page, 'Brand colour')).toContainText('#1e3a8a');
        await expect(page.locator('.ir-display-key-value tbody tr')).toHaveCount(3);
        await expect(page.locator('.ir-display-repeater-item')).toHaveCount(3);
        await expect(page.locator('.ir-display-repeater-item').first()).toContainText('Lakeside Strings');
        expect(failures).toEqual([]);

        // Put the shared fixture back for the other specs.
        await page.goto(EDIT_URL);
        await page.locator('input[name="Name"]').fill('Harbourfront Hall');
        await page.locator('textarea[name="Notes"]').fill('');
        const restored = page.waitForResponse((response) => response.request().method() === 'POST' && response.url().includes('/action'));
        await page.getByRole('button', { name: /save|submit/i }).first().click();
        expect((await restored).status()).toBe(200);
        await page.goto(VIEW_URL);
        await expect(field(page, 'Name')).toHaveText('Harbourfront Hall');
        await expect(field(page, 'Notes')).toHaveText('No notes');
    });
});
