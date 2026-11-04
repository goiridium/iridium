import { test, expect, Page } from '../fixtures';

/**
 * Key-value field E2E tests. Its rows are repeater rows: add, remove and
 * reorder travel as structural commands in `_iridium_meta` through the live
 * route, and the server re-renders the rows in their new order.
 *
 * The fixture form (`/test/city/key-value`) is a create form seeded with
 * three pairs (attr-a colour=red, attr-b size=L, attr-c fit=slim).
 */

const KEY_VALUE_URL = '/test/city/key-value';
const LIVE_ROUTE_SUFFIX = '/form/live';
const ROOT = '[data-field-key-value][data-repeater-name="Attributes"]';

async function gotoKeyValue(page: Page) {
    await page.goto(KEY_VALUE_URL);
    await page.waitForFunction(
        selector => document.querySelectorAll(`${selector} [data-repeater-card]`).length === 3,
        ROOT,
        { timeout: 10_000 },
    );
    // Let the form's first self-sync settle, then wait for Alpine to bind the
    // rows' handlers, so a click never lands on a node about to be replaced.
    await page.evaluate(() => new Promise<void>(resolve => {
        document.body.addEventListener('htmx:after:settle', () => setTimeout(resolve, 50), { once: true });
        setTimeout(resolve, 3000);
    }));
    await page.waitForFunction(
        selector => {
            const el = document.querySelector(selector);
            return Boolean(el && (window as any).Alpine?.$data(el)?.removeItem);
        },
        ROOT,
        { timeout: 10_000 },
    );
}

function rowIDs(page: Page) {
    return page.locator(`${ROOT} [data-repeater-card]`).evaluateAll(rows =>
        rows.map(row => row.getAttribute('data-repeater-item-id') || ''),
    );
}

function keys(page: Page) {
    return page.locator(`${ROOT} input[name$=".Key"]`).evaluateAll(inputs =>
        inputs.map(input => (input as HTMLInputElement).value),
    );
}

function submittedMeta(response: { request(): { postData(): string | null } }): Record<string, unknown> {
    const body = response.request().postData() || '';
    const match = body.match(/name="_iridium_meta"\r\n\r\n([\s\S]*?)\r\n--/);
    return JSON.parse(match ? match[1] : '{}');
}

function liveResponse(page: Page) {
    return page.waitForResponse(response =>
        response.url().includes(LIVE_ROUTE_SUFFIX) && response.request().method() === 'POST',
    );
}

test('shows each pair as a row of a key and a value under the column headings', async ({ page }) => {
    await gotoKeyValue(page);

    const root = page.locator(ROOT);
    await expect(root.locator('.ir-key-value-heading')).toHaveText(['Key', 'Value']);
    expect(await keys(page)).toEqual(['colour', 'size', 'fit']);
    await expect(root.locator('input[name="Attributes[1].Value"]')).toHaveValue('L');
    // Each input keeps a label for assistive technology.
    await expect(root.getByLabel('Key').first()).toHaveValue('colour');
});

test('adding a row appends an empty pair through the live route', async ({ page }) => {
    await gotoKeyValue(page);

    const response = liveResponse(page);
    await page.locator(`${ROOT} [data-key-value-add]`).click();
    expect((await response).status()).toBe(200);
    expect(submittedMeta(await response).commands).toEqual([{ type: 'add', path: 'Attributes' }]);

    await expect.poll(() => keys(page)).toEqual(['colour', 'size', 'fit', '']);
    await expect(page.getByText(/can no longer be continued/i)).toHaveCount(0);
});

test('removing a row drops its pair through the live route', async ({ page }) => {
    await gotoKeyValue(page);

    const response = liveResponse(page);
    await page.locator(`${ROOT} [data-repeater-card]`).nth(0).locator('[data-repeater-remove]').click();
    expect((await response).status()).toBe(200);
    expect(submittedMeta(await response).commands).toEqual([{ type: 'remove', path: 'Attributes', item_id: 'attr-a' }]);

    await expect.poll(() => rowIDs(page)).toEqual(['attr-b', 'attr-c']);
    expect(await keys(page)).toEqual(['size', 'fit']);
});

test('dragging a row reorders the pairs through the live route', async ({ page }) => {
    await gotoKeyValue(page);

    const root = page.locator(ROOT);
    const handle = root.locator('[data-repeater-card]').nth(0).locator('[data-repeater-handle]');
    const rows = root.locator('.ir-key-value-rows');
    await rows.scrollIntoViewIfNeeded();
    const handleBox = await handle.boundingBox();
    const rowsBox = await rows.boundingBox();
    if (!handleBox || !rowsBox) throw new Error('key-value rows are not laid out');

    const response = liveResponse(page);
    // Drag the first row's handle to just above the list's bottom edge, so it
    // lands after the last row.
    await page.mouse.move(handleBox.x + handleBox.width / 2, handleBox.y + handleBox.height / 2);
    await page.mouse.down();
    await page.mouse.move(handleBox.x + handleBox.width / 2, rowsBox.y + rowsBox.height - 4, { steps: 25 });
    await page.mouse.up();

    expect((await response).status()).toBe(200);
    expect(submittedMeta(await response).commands).toEqual([
        { type: 'reorder', path: 'Attributes', order: ['attr-b', 'attr-c', 'attr-a'] },
    ]);
    await expect.poll(() => keys(page)).toEqual(['size', 'fit', 'colour']);
});

test('a key an earlier row uses is refused on submit', async ({ page }) => {
    await gotoKeyValue(page);

    const root = page.locator(ROOT);
    await root.locator('input[name="Attributes[2].Key"]').fill('colour');
    await Promise.all([
        page.waitForResponse(response => response.url().includes('/form/action') && response.request().method() === 'POST'),
        page.locator('form.ir-form button[type="submit"]').click(),
    ]);

    const rowsWithMessages = root.locator('[data-repeater-card]').filter({ hasText: 'This key is already used' });
    await expect(rowsWithMessages).toHaveCount(1);
    await expect(rowsWithMessages).toHaveAttribute('data-repeater-item-id', 'attr-c');
});
