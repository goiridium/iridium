import { test, expect, Page } from '../fixtures';

/**
 * Repeater E2E tests - covers structural commands (add/remove/duplicate/
 * reorder) flowing through the encrypted form-state protocol: each command
 * travels in `_iridium_meta`, the complete control set is replayed from the
 * DOM, and the server response renews the checkpoint and re-renders the
 * repeater in the new order.
 *
 * The fixture form (`/test/city/repeater`) is a create form seeded with
 * three items (item-a/first, item-b/second, item-c/third).
 */

const REPEATER_URL = '/test/city/repeater';
const LIVE_ROUTE_SUFFIX = '/form/live';
const ITEMS_ROOT = '[data-field-repeater][data-repeater-name="Items"]';

async function gotoRepeater(page: Page, url = REPEATER_URL, expectedCards = 3) {
    await page.goto(url);
    await page.waitForSelector('[data-repeater-card]', { state: 'visible', timeout: 10_000 });
    await page.waitForFunction(
        ({ selector, count }) => document.querySelectorAll(`${selector} [data-repeater-card]`).length === count,
        { selector: ITEMS_ROOT, count: expectedCards },
        { timeout: 10_000 },
    );
    // Alpine binds the card buttons' @click handlers during hydration;
    // clicking before the repeater component is live drops the command.
    await page.waitForFunction(
        selector => {
            const el = document.querySelector(selector);
            return Boolean(el && (el.__x || window.Alpine?.$data(el)?.removeItem));
        },
        ITEMS_ROOT,
        { timeout: 10_000 },
    );
    // The form self-sync response morphs the form once after hydration.
    // Let the first htmx settle complete so the click never lands on a node
    // that is about to be replaced before Alpine rebinds its handlers.
    await page.evaluate(() => new Promise<void>(resolve => {
        const settle = () => setTimeout(resolve, 50);
        document.body.addEventListener('htmx:after:settle', settle, { once: true });
        setTimeout(resolve, 3000);
    }));
    await page.waitForFunction(
        selector => {
            const el = document.querySelector(selector);
            return Boolean(el && (el.__x || window.Alpine?.$data(el)?.removeItem));
        },
        ITEMS_ROOT,
        { timeout: 10_000 },
    );
}

test('deleting the first card keeps validation on the edited second card', async ({ page }) => {
    await gotoRepeater(page, '/test/city/repeater-validation', 1);

    const items = page.locator(ITEMS_ROOT);
    for (const count of [2, 3]) {
        const response = page.waitForResponse(result =>
            result.url().includes(LIVE_ROUTE_SUFFIX) && result.request().method() === 'POST',
        );
        await items.getByRole('button', { name: 'Add item', exact: true }).click();
        expect((await response).status()).toBe(200);
        await expect(items.locator('[data-repeater-card]')).toHaveCount(count);
    }

    await items.locator('[data-repeater-card]').nth(1).locator('input[name="Items[1].Name"]').fill('TEST');
    const response = page.waitForResponse(result =>
        result.url().includes(LIVE_ROUTE_SUFFIX) && result.request().method() === 'POST',
    );
    await items.locator('[data-repeater-card]').first().locator('[data-repeater-remove]').click();
    expect((await response).status()).toBe(200);

    await expect(items.locator('[data-repeater-card]')).toHaveCount(2);
    await expect(items.locator('[data-repeater-card]').first().locator('input[name="Items[0].Name"]')).toHaveValue('TEST');
    await expect(items.locator('[data-repeater-card]').last().locator('input[name="Items[1].Name"]')).toHaveValue('');
    await expect(items.getByText('This field is required.')).toHaveCount(0);
});

function cardItemIDs(page: Page) {
    return page.locator(`${ITEMS_ROOT} [data-repeater-card]`).evaluateAll(cards =>
        cards.map(card => card.getAttribute('data-repeater-item-id') || ''),
    );
}

function submittedMeta(response: { request(): { postData(): string | null } }): Record<string, unknown> {
    const body = response.request().postData() || '';
    const match = body.match(/name="_iridium_meta"\r\n\r\n([\s\S]*?)\r\n--/);
    return JSON.parse(match ? match[1] : '{}');
}

test('reordering a repeater card persists the new order through the live route', async ({ page }) => {
    await gotoRepeater(page);

    expect(await cardItemIDs(page)).toEqual(['item-a', 'item-b', 'item-c']);

    const items = page.locator(ITEMS_ROOT);
    const handle = items.locator('[data-repeater-card]').nth(0).locator('[data-repeater-handle]');
    const container = items.locator('.ir-repeater-container');

    await container.scrollIntoViewIfNeeded();
    const handleBox = await handle.boundingBox();
    const containerBox = await container.boundingBox();
    if (!handleBox || !containerBox) throw new Error('repeater cards are not laid out');

    const liveResponse = page.waitForResponse(response =>
        response.url().includes(LIVE_ROUTE_SUFFIX) && response.request().method() === 'POST',
    );

    // Drag the first card's handle to just above the container's bottom edge
    // so Alpine Sort inserts it after the final card.
    await page.mouse.move(handleBox.x + handleBox.width / 2, handleBox.y + handleBox.height / 2);
    await page.mouse.down();
    await page.mouse.move(containerBox.x + containerBox.width / 2, containerBox.y + containerBox.height - 4, { steps: 25 });
    await page.mouse.up();

    const response = await liveResponse;
    expect(response.status()).toBe(200);

    const meta = submittedMeta(response);
    expect(meta.commands).toEqual([{ type: 'reorder', path: 'Items', order: ['item-b', 'item-c', 'item-a'] }]);

    await expect.poll(() => cardItemIDs(page)).toEqual(['item-b', 'item-c', 'item-a']);

    // The accepted response renewed the checkpoint without an invalid-state error.
    await expect(page.getByText(/can no longer be continued/i)).toHaveCount(0);
    const revision = await page.locator('form').evaluate(form => Number(form.dataset?.iridiumStateRevision || 0));
    expect(revision).toBeGreaterThan(0);
});

test('keeps the dragged fallback card under Sortable movement control', async ({ page }) => {
    await gotoRepeater(page);

    const handle = page.locator(ITEMS_ROOT).locator('[data-repeater-card]').nth(0).locator('[data-repeater-handle]');
    const handleBox = await handle.boundingBox();
    if (!handleBox) throw new Error('repeater handle is not laid out');

    const startX = handleBox.x + handleBox.width / 2;
    const startY = handleBox.y + handleBox.height / 2;
    await page.mouse.move(startX, startY);
    await page.mouse.down();

    try {
        // Cross the fallback tolerance without moving far enough to reorder.
        await page.mouse.move(startX + 8, startY + 8, { steps: 3 });
        await page.waitForSelector('.sortable-fallback', { state: 'attached' });

        const fallbackTransition = await page.locator('.sortable-fallback').evaluate(element =>
            getComputedStyle(element).transition,
        );
        expect(fallbackTransition).toBe('none');
    } finally {
        await page.mouse.up();
    }
});

test('removing a repeater card persists through the live route', async ({ page }) => {
    await gotoRepeater(page);

    const removeButton = page.locator(ITEMS_ROOT).locator('[data-repeater-card]').nth(0).locator('[data-repeater-remove]');
    const liveResponse = page.waitForResponse(response =>
        response.url().includes(LIVE_ROUTE_SUFFIX) && response.request().method() === 'POST',
    );

    await removeButton.click();
    const response = await liveResponse;
    expect(response.status()).toBe(200);

    const meta = submittedMeta(response);
    expect(meta.commands).toEqual([{ type: 'remove', path: 'Items', item_id: 'item-a' }]);

    await expect.poll(() => cardItemIDs(page)).toEqual(['item-b', 'item-c']);
    await expect(page.getByText(/can no longer be continued/i)).toHaveCount(0);
});

test('preserves untouched time controls across submit, remove, and add', async ({ page }) => {
    await gotoRepeater(page);

    const fixedEnd = page.locator(
        '[data-field-repeater][data-repeater-name="FixedSlots"] input[type="hidden"][name="FixedSlots[0].EndTime"]',
    );
    await expect(fixedEnd).toHaveValue(/.+/);

    const submitResponse = page.waitForResponse(response =>
        response.url().includes('/form/action') && response.request().method() === 'POST',
    );
    await page.getByRole('button', { name: 'Submit', exact: true }).click();
    expect((await submitResponse).status()).toBe(200);
    await expect(fixedEnd).toHaveValue(/.+/);

    const items = page.locator(ITEMS_ROOT);
    const removeButton = items.locator('[data-repeater-card]').last().locator('[data-repeater-remove]');
    const removeResponse = page.waitForResponse(response =>
        response.url().includes(LIVE_ROUTE_SUFFIX) && response.request().method() === 'POST',
    );
    await removeButton.click();
    expect((await removeResponse).status()).toBe(200);
    await expect(items.locator('[data-repeater-card]')).toHaveCount(2);
    const queueState = () => page.locator('form').evaluate(form => {
        const state = form as HTMLFormElement & {
            __iridiumFormStateCommands?: unknown[];
            __iridiumFormStateCoordinator?: { active?: unknown; requests?: Map<unknown, unknown>; form?: unknown };
        };
        return {
            commands: state.__iridiumFormStateCommands || [],
            active: Boolean(state.__iridiumFormStateCoordinator?.active),
            requests: state.__iridiumFormStateCoordinator?.requests?.size || 0,
        };
    });
    await expect.poll(queueState).toEqual({
        commands: [],
        active: false,
        requests: 0,
    });

    const addResponse = page.waitForResponse(response =>
        response.url().includes(LIVE_ROUTE_SUFFIX) && response.request().method() === 'POST',
    );
    await items.getByRole('button', { name: 'Add item', exact: true }).click();
    const add = await addResponse;
    expect(add.status()).toBe(200);
    expect(submittedMeta(add).commands).toEqual([{ type: 'add', path: 'Items' }]);
    await expect(items.locator('[data-repeater-card]')).toHaveCount(3);
    await expect(fixedEnd).toHaveValue(/.+/);
    await expect(page.getByText(/can no longer be continued/i)).toHaveCount(0);
    await expect(page.locator('.ir-toast-description').filter({ hasText: 'Your request was invalid or malformed' })).toHaveCount(0);
});

async function submitForm(page: Page) {
    const response = page.waitForResponse(r => r.url().includes('/form/action') && r.request().method() === 'POST');
    await page.getByRole('button', { name: 'Submit', exact: true }).click();
    return response;
}

// Adding a row, saving and saving again must not need a reload: the form the
// save answers with has to declare the row it shows. (The Go test
// TestRerenderedFormSavesAgainAfterRowChanges covers a change sent with the
// save itself.)
test('a form saved after adding a row with the button saves again', async ({ page }) => {
    await gotoRepeater(page);
    const items = page.locator(ITEMS_ROOT);
    const added = page.waitForResponse(r => r.url().includes(LIVE_ROUTE_SUFFIX) && r.request().method() === 'POST');
    await items.getByRole('button', { name: 'Add item', exact: true }).click();
    expect((await added).status()).toBe(200);
    await expect(items.locator('[data-repeater-card]')).toHaveCount(4);

    for (const value of ['fourth', 'fourth again']) {
        await items.locator('[data-repeater-card]').last().locator('input[name$=".Name"]').fill(value);
        expect((await submitForm(page)).status()).toBe(200);
    }
    await expect(page.getByText(/can no longer be continued/i)).toHaveCount(0);
});
