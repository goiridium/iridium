import { test, expect, Locator, Page, e2eFilesRoot, e2eTempPath } from '../fixtures';
import * as fs from 'fs';
import * as path from 'path';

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

/** The WCAG contrast of an element's text with the colours behind it. */
function contrast(text: Locator): Promise<number> {
    return text.evaluate(element => {
        const pixel = document.createElement('canvas').getContext('2d', { willReadFrequently: true })!;
        const paint = (colour: string) => {
            pixel.fillStyle = colour;
            pixel.fillRect(0, 0, 1, 1);
            const [r, g, b] = Array.from(pixel.getImageData(0, 0, 1, 1).data, value => {
                const channel = value / 255;
                return channel <= 0.04045 ? channel / 12.92 : ((channel + 0.055) / 1.055) ** 2.4;
            });
            return 0.2126 * r + 0.7152 * g + 0.0722 * b;
        };
        const behind: string[] = [];
        for (let el: Element | null = element; el; el = el.parentElement) behind.unshift(getComputedStyle(el).backgroundColor);
        const background = ['white', ...behind].map(paint).pop()!;
        const colour = paint(getComputedStyle(element).color);
        return (Math.max(background, colour) + 0.05) / (Math.min(background, colour) + 0.05);
    });
}

// Text of 10 px needs the contrast of any small text, 4.5 to 1.
test('a row\'s number is easy to read in light and dark', async ({ page }) => {
    await gotoRepeater(page);
    const number = page.locator(`${ITEMS_ROOT} [data-repeater-display-index]`).first();
    for (const dark of [false, true]) {
        await page.evaluate(on => document.documentElement.classList.toggle('dark', on), dark);
        expect(await contrast(number), dark ? 'dark' : 'light').toBeGreaterThanOrEqual(4.5);
    }
});

// A repeater in one of several columns on a phone is about 60 px wide.
test('a row in a narrow column keeps its field inside it', async ({ page }) => {
    await page.goto('/test/city');
    for (const [width, padding] of [[60, 0], [300, 24]]) {
        await page.setContent(`<!doctype html><html><head>
          <link rel="stylesheet" href="/static/assets/css/ir-theme.css">
          <link rel="stylesheet" href="/static/assets/css/iridium.css">
          </head><body><div style="width: ${width}px"><div class="ir-repeater-container"><div class="ir-repeater-item">
          <div data-repeater-toolbar></div>
          <div data-repeater-content class="grid-cols-1"><div><input style="width: 100%"></div></div>
          </div></div></div></body></html>`);
        const [row, field] = await page.evaluate(() => ['.ir-repeater-item', 'input'].map(selector => {
            const { left, right } = document.querySelector(selector)!.getBoundingClientRect();
            return { left, right };
        }));
        expect(field.right, `${width}px`).toBeLessThan(row.right);
        expect(field.right - field.left, `${width}px`).toBeGreaterThan(width / 3);
        // One pixel is the row's border.
        if (padding) expect(field.left - row.left).toBe(padding + 1);
    }
});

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

test('the arrow keys on a card\'s drag handle move it', async ({ page }) => {
    await gotoRepeater(page);
    const items = page.locator(ITEMS_ROOT);
    const card = (id: string) => items.locator(`[data-repeater-item-id="${id}"]`);
    const handle = card('item-a').getByRole('button', { name: 'use the up and down arrows' });
    const commands: unknown[] = [];

    // The answer to the first move waits for the second one, as on a slow
    // server, and shows the cards as they were in between.
    let release = () => {};
    const released = new Promise<void>(resolve => { release = resolve; });
    await page.route(`**${LIVE_ROUTE_SUFFIX}`, async route => {
        commands.push(submittedMeta({ request: () => route.request() }).commands);
        if (commands.length === 1) await released;
        await route.continue();
    });

    await handle.focus();
    await page.keyboard.press('ArrowUp');
    await expect(items.getByRole('status'), 'the first card has nowhere to go').toHaveText('');
    await page.keyboard.press('ArrowDown');
    await expect(items.getByRole('status')).toHaveText('Moved to position 2 of 3');
    await expect(card('item-a').locator('[data-repeater-display-index]')).toHaveText('2');
    await expect.poll(() => commands.length).toBe(1);
    await page.keyboard.press('ArrowDown');
    release();

    await expect.poll(() => commands).toEqual([
        [{ type: 'reorder', path: 'Items', order: ['item-b', 'item-a', 'item-c'] }],
        [{ type: 'reorder', path: 'Items', order: ['item-b', 'item-c', 'item-a'] }],
    ]);
    await expect.poll(() => page.locator('form').evaluate(form => Number(form.dataset.iridiumStateRevision))).toBe(3);
    expect(await cardItemIDs(page)).toEqual(['item-b', 'item-c', 'item-a']);
    await expect(handle).toBeFocused();
    await expect(items.getByRole('status')).toHaveText('Moved to position 3 of 3');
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

/** "Edit tracks" has the rows Ann, Bob and Cy, each with one of every field. */
test.describe('rows with every field', () => {
    const rows = (page: Page) => page.locator('[data-repeater-name="Tracks"] [data-repeater-card]');
    const cell = (row: Locator, field: string) => row.locator(`[data-field-key="${field}"]`);
    const toggle = (row: Locator) => row.locator('[data-repeater-toggle]');
    /** Picks an option in a row's select, clicking beside the chosen badges. */
    // The list of the select chosen in before can still be fading out.
    async function choose(row: Locator, field: string, option: string) {
        const trigger = cell(row, field).locator('.ir-select-trigger');
        await trigger.click({ position: { x: 4, y: 4 } });
        const list = row.page().locator(`[id="${await trigger.getAttribute('aria-controls')}"]`);
        await list.getByRole('option', { name: option }).click();
        await row.page().keyboard.press('Escape');
        await expect(list).toBeHidden();
    }
    const storedTracks = async (page: Page) => (await (await page.request.get('/e2e/album')).json()).Tracks;

    async function gotoTracks(page: Page) {
        await page.goto('/test/album/1/tracks');
        // The upload fields load last: each row then shows its stored file.
        await expect(rows(page).locator('.filepond--item[data-filepond-item-state="idle"]')).toHaveCount(3, { timeout: 10_000 });
        const ids = await rows(page).evaluateAll(cards => cards.map(card => card.getAttribute('data-repeater-item-id')));
        const [ann, bob, cy] = ids.map(id => page.locator(`[data-repeater-name="Tracks"] [data-repeater-item-id="${id}"]`));
        return { ann, bob, cy };
    }

    /** Holds the requests to a route until release() is called. */
    async function hold(page: Page, route: string) {
        let release = () => {};
        const released = new Promise<void>(resolve => { release = resolve; });
        await page.route(route, async request => {
            await released;
            await request.continue();
        });
        return release;
    }

    async function save(page: Page) {
        expect((await submitForm(page)).status()).toBe(200);
        return storedTracks(page);
    }

    /** The name a stored sheet was uploaded with. */
    function sheetName(id: string) {
        return fs.readdirSync(path.join(e2eFilesRoot(), 'storage', 'albums')).find(name => name.startsWith(id))?.slice(id.length + 1);
    }

    // Alpine started the copy's components again and the form's styles didn't
    // reach it: a select's value showed twice, and a slider lost its look.
    test('the copy of a row that follows the pointer looks like the row', async ({ page }) => {
        const { ann } = await gotoTracks(page);
        await cell(ann, 'Key').locator('select').selectOption('a');
        const handle = (await ann.locator('[data-repeater-handle]').boundingBox())!;
        await page.mouse.move(handle.x + handle.width / 2, handle.y + handle.height / 2);
        await page.mouse.down();
        await page.mouse.move(handle.x + handle.width / 2 + 8, handle.y + handle.height / 2 + 8, { steps: 4 });
        await expect(page.locator('.sortable-fallback')).toBeVisible();

        const differences = await ann.evaluate(async row => {
            await new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)));
            const look = (root: Element) => Array.from(root.querySelectorAll('*'), element => {
                const { display, fontSize, appearance } = getComputedStyle(element);
                const { offsetWidth, offsetHeight, value } = element as HTMLInputElement;
                return `${element.tagName} ${offsetWidth}x${offsetHeight} ${display} ${fontSize} ${appearance} ${value}`;
            });
            const shown = look(row);
            const copied = look(document.querySelector('.sortable-fallback')!);
            return shown.length === copied.length
                ? shown.flatMap((element, index) => (element === copied[index] ? [] : [`${element} -> ${copied[index]}`]))
                : [`${shown.length} elements, ${copied.length} in the copy`];
        });
        await page.mouse.up();
        expect(differences).toEqual([]);
    });

    // A row's ids and names hold its position. When a row was removed, added or
    // moved, every row after it was given the elements of the row that used to
    // be in its place: its collapsed state, the focus in it and its uploads.
    test('a collapsed row stays the collapsed one', async ({ page }) => {
        const { ann, bob, cy } = await gotoTracks(page);
        await toggle(bob).click();

        await ann.locator('[data-repeater-duplicate]').click();
        await expect(rows(page)).toHaveCount(4);
        const states = () => rows(page).locator('[data-repeater-toggle]')
            .evaluateAll(toggles => toggles.map(button => button.getAttribute('aria-expanded')));
        expect(await states()).toEqual(['true', 'true', 'false', 'true']);

        await ann.locator('[data-repeater-remove]').click();
        await expect(rows(page)).toHaveCount(3);
        await expect(toggle(bob)).toHaveAttribute('aria-expanded', 'false');
        await expect(toggle(cy)).toHaveAttribute('aria-expanded', 'true');
        expect(await states()).toEqual(['true', 'false', 'true']);
    });

    test('a dragged row takes its open or collapsed state with it', async ({ page }) => {
        const { ann, bob, cy } = await gotoTracks(page);
        for (const row of [ann, bob]) {
            await toggle(row).click();
            await expect(cell(row, 'Name')).toBeHidden();
        }

        const live = page.waitForResponse(r => r.url().includes(LIVE_ROUTE_SUFFIX) && r.request().method() === 'POST');
        const from = (await cy.locator('[data-repeater-handle]').boundingBox())!;
        const to = (await ann.boundingBox())!;
        await page.mouse.move(from.x + from.width / 2, from.y + from.height / 2);
        await page.mouse.down();
        await page.mouse.move(to.x + 40, to.y + 4, { steps: 25 });
        await page.mouse.up();
        expect((await live).status()).toBe(200);

        await expect(cell(cy, 'Name').locator('input')).toHaveAttribute('name', 'Tracks[0].Name');
        await expect(toggle(cy)).toHaveAttribute('aria-expanded', 'true');
        await expect(toggle(ann)).toHaveAttribute('aria-expanded', 'false');
        await expect(toggle(bob)).toHaveAttribute('aria-expanded', 'false');
    });

    test('typing in a row goes on while one above it is removed', async ({ page }) => {
        const { ann, cy } = await gotoTracks(page);
        const answer = await hold(page, '**/form/live**');
        await ann.locator('[data-repeater-remove]').click();
        const name = cell(cy, 'Name').locator('input');
        await name.fill('Cyn');
        answer();
        await expect(rows(page)).toHaveCount(2);

        await page.keyboard.type('thia');
        await expect(name).toBeFocused();
        await expect(name).toHaveValue('Cynthia');
        expect((await save(page)).map((track: { Name: string }) => track.Name)).toEqual(['Bob', 'Cynthia']);
    });

    for (const [command, names] of Object.entries({ remove: ['Bob', 'Cy'], duplicate: ['Ann', 'Ann', 'Bob', 'Cy'] })) {
        test(`a file still uploading stays in its row through a ${command} above it`, async ({ page }) => {
            const { ann, bob } = await gotoTracks(page);
            const upload = await hold(page, '**/form/upload**');
            const file = e2eTempPath('bob-new.txt');
            fs.writeFileSync(file, 'new');
            const sent = page.waitForRequest(r => r.url().includes('/form/upload') && r.method() === 'POST');
            await cell(bob, 'Sheet').locator('.filepond--browser').setInputFiles(file);
            await sent;

            await ann.locator(`[data-repeater-${command}]`).click();
            await expect(rows(page)).toHaveCount(names.length);
            upload();
            await expect(page.locator('.filepond--item[data-filepond-item-state="processing-complete"]')).toHaveCount(1, { timeout: 10_000 });
            await expect(cell(bob, 'Sheet').locator('.filepond--file-info-main', { hasText: 'bob-new.txt' })).toBeVisible();

            const tracks = await save(page);
            expect(tracks.map((track: { Name: string }) => track.Name)).toEqual(names);
            expect(tracks.map((track: { Sheet: string }) => sheetName(track.Sheet)))
                .toEqual(names.map(name => (name === 'Bob' ? 'bob-new.txt' : `${name}.txt`)));
        });
    }

    test('what is chosen in a row while one above it is removed is saved there', async ({ page }) => {
        const before = await storedTracks(page);
        const { ann, bob } = await gotoTracks(page);
        const answer = await hold(page, '**/form/live**');
        await ann.locator('[data-repeater-remove]').click();
        await cell(bob, 'Mood').locator('input[value="c"]').check();
        await choose(bob, 'Genre', 'Alpha');
        await choose(bob, 'Tags', 'Alpha');
        await cell(bob, 'Key').locator('select').selectOption('b');
        await cell(bob, 'Volume').locator('input').fill('77');
        await cell(bob, 'Live').locator('input[type="checkbox"]').uncheck({ force: true });
        answer();
        await expect(rows(page)).toHaveCount(2);

        const tracks = await save(page);
        expect(tracks).toHaveLength(2);
        expect(tracks[0]).toMatchObject({
            Name: 'Bob', Mood: 'c', Genre: 'a', Tags: ['b', 'c', 'a'], Key: 'b', Volume: 77, Live: false, Sheet: before[1].Sheet,
        });
        expect(tracks[1]).toMatchObject({ ...before[2], Recorded: expect.anything() });
    });

    test('what is chosen in a row after one above it is removed is saved there', async ({ page }) => {
        const { ann, bob, cy } = await gotoTracks(page);
        await ann.locator('[data-repeater-remove]').click();
        await expect(rows(page)).toHaveCount(2);
        await choose(cy, 'Tags', 'Beta');
        const file = e2eTempPath('cy-new.txt');
        fs.writeFileSync(file, 'new');
        await cell(cy, 'Sheet').locator('.filepond--browser').setInputFiles(file);
        await expect(cell(cy, 'Sheet').locator('.filepond--item[data-filepond-item-state="processing-complete"]')).toHaveCount(1, { timeout: 10_000 });
        await expect(cell(bob, 'Sheet').locator('.filepond--file-info-main')).toHaveText('Bob.txt');

        const tracks = await save(page);
        expect(tracks.map((track: { Sheet: string }) => sheetName(track.Sheet))).toEqual(['Bob.txt', 'cy-new.txt']);
        expect(tracks.map((track: { Tags: string[] }) => track.Tags)).toEqual([['b', 'c'], ['c', 'a', 'b']]);
    });

    // The copy had the row's new sheet, but its box was empty. Undoing the
    // upload in the row deleted it for both, and the save was refused.
    test('a row and its copy each have a new file of their own', async ({ page }) => {
        const { ann } = await gotoTracks(page);
        const file = e2eTempPath('ann-new.txt');
        fs.writeFileSync(file, 'new');
        await cell(ann, 'Sheet').locator('.filepond--browser').setInputFiles(file);
        await expect(cell(ann, 'Sheet').locator('.filepond--item[data-filepond-item-state="processing-complete"]')).toHaveCount(1, { timeout: 10_000 });
        await ann.locator('[data-repeater-duplicate]').click();
        await expect(rows(page)).toHaveCount(4);
        await expect(cell(rows(page).nth(1), 'Sheet').locator('.filepond--file-info-main')).toHaveText(['ann-new.txt'], { timeout: 10_000 });

        await cell(ann, 'Sheet').locator('.filepond--action-revert-item-processing').click();
        await expect(cell(ann, 'Sheet').locator('.filepond--file-info-main')).toHaveText(['Ann.txt']);
        const tracks = await save(page);
        expect(tracks.map((track: { Sheet: string }) => sheetName(track.Sheet))).toEqual(['Ann.txt', 'ann-new.txt', 'Bob.txt', 'Cy.txt']);
    });
});
