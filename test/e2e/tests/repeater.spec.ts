import { test, expect, Page } from '@playwright/test';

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

async function gotoRepeater(page: Page) {
    await page.goto(REPEATER_URL);
    await page.waitForSelector('[data-repeater-card]', { state: 'visible', timeout: 10_000 });
    await page.waitForFunction(
        () => document.querySelectorAll('[data-repeater-card]').length === 3,
        { timeout: 10_000 },
    );
    // Alpine binds the card buttons' @click handlers during hydration;
    // clicking before the repeater component is live drops the command.
    await page.waitForFunction(
        () => {
            const el = document.querySelector('[data-field-repeater]');
            return Boolean(el && (el.__x || window.Alpine?.$data(el)?.removeItem));
        },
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
        () => {
            const el = document.querySelector('[data-field-repeater]');
            return Boolean(el && (el.__x || window.Alpine?.$data(el)?.removeItem));
        },
        { timeout: 10_000 },
    );
}

function cardItemIDs(page: Page) {
    return page.locator('[data-repeater-card]').evaluateAll(cards =>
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

    const handle = page.locator('[data-repeater-card]').nth(0).locator('[data-repeater-handle]');
    const container = page.locator('.ir-repeater-container');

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

    const handle = page.locator('[data-repeater-card]').nth(0).locator('[data-repeater-handle]');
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

    const removeButton = page.locator('[data-repeater-card]').nth(0).locator('[data-repeater-remove]');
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
