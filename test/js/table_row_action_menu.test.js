import test from 'node:test';
import assert from 'node:assert/strict';

import createTableRowActionMenu from '../../static/js/components/table_row_action_menu.js';

test('HTMX actions remain mounted while a confirmation is pending', () => {
    const menu = createTableRowActionMenu();
    menu.menuOpen = true;
    let pointerWatcherStopped = false;
    menu.stopWatchingPointerForMenuClose = () => { pointerWatcherStopped = true; };
    const action = {
        closest: () => action,
    };

    menu.handleActionClick({ target: { closest: () => action } });

    assert.equal(menu.menuOpen, true);
    assert.equal(pointerWatcherStopped, true);
});

test('context menu closes after its HTMX request finishes', () => {
    const menu = createTableRowActionMenu();
    const action = {};
    menu.menuOpen = true;
    menu.$refs = { rowActionMenu: { contains: element => element === action } };
    menu.stopWatchingPointerForMenuClose = () => {};

    menu.handleActionRequestFinished({ detail: { ctx: { sourceElement: action } } });

    assert.equal(menu.menuOpen, false);
});

test('an unrelated HTMX request does not close the context menu', () => {
    const menu = createTableRowActionMenu();
    menu.menuOpen = true;
    menu.$refs = { rowActionMenu: { contains: () => false } };

    menu.handleActionRequestFinished({ detail: { ctx: { sourceElement: {} } } });

    assert.equal(menu.menuOpen, true);
});

test('cancelling a confirmation closes its originating context menu', () => {
    const menu = createTableRowActionMenu();
    const action = {};
    menu.menuOpen = true;
    menu.$refs = { rowActionMenu: { contains: element => element === action } };
    menu.stopWatchingPointerForMenuClose = () => {};

    menu.handleConfirmationCancelled({ detail: { elt: action } });

    assert.equal(menu.menuOpen, false);
});

test('cancelling another confirmation leaves the context menu open', () => {
    const menu = createTableRowActionMenu();
    menu.menuOpen = true;
    menu.$refs = { rowActionMenu: { contains: () => false } };

    menu.handleConfirmationCancelled({ detail: { elt: {} } });

    assert.equal(menu.menuOpen, true);
});

test('three-dot trigger opens the same row action menu in anchored mode', () => {
    const menu = createTableRowActionMenu();
    const anchor = { dataset: { menuPosition: 'bottom-end', menuOffset: '6' } };
    let openedMode = '';
    menu.openRowActionMenu = mode => { openedMode = mode; };

    menu.toggleAnchoredRowMenu({ currentTarget: anchor });

    assert.equal(openedMode, 'anchored');
    assert.equal(menu.menuAnchor, anchor);
    assert.equal(menu.menuPlacement, 'bottom-end');
    assert.equal(menu.menuOffset, 6);
});

// Safari ends a Mac's Ctrl+click with a click, which closed the menu it opened.
test("the click that ends a Ctrl+click is dropped, and no other is", t => {
    const { window } = globalThis;
    t.after(() => { globalThis.window = window; });
    const open = event => {
        globalThis.window = new EventTarget();
        const menu = createTableRowActionMenu();
        menu.openRowActionMenu = () => {};
        menu.openRowContextMenu({ clientX: 10, clientY: 10, currentTarget: {}, ...event });
        let reached = 0;
        globalThis.window.addEventListener('click', () => { reached++; });
        return (type, detail) => {
            reached = 0;
            globalThis.window.dispatchEvent(new CustomEvent(type, { detail, cancelable: true }));
            return reached;
        };
    };
    const [mouse, key] = [1, 0];

    let send = open({ button: 0, ctrlKey: true });
    assert.equal(send('click', key), 1, 'Enter on an item');
    assert.equal(send('click', mouse), 0, 'the click that ends it');
    assert.equal(send('click', mouse), 1, 'the one after');

    send = open({ button: 0, ctrlKey: true });
    send('pointerdown', 0);
    assert.equal(send('click', mouse), 1, 'a new press, where the browser sent no click');

    send = open({ button: 2, ctrlKey: false });
    assert.equal(send('click', mouse), 1, 'after a click of the right button');
});

test('a stale anchored-menu callback cannot restart pointer monitoring in context mode', async () => {
    const previousWindow = globalThis.window;
    globalThis.window = { dispatchEvent() {} };
    const menu = createTableRowActionMenu();
    const callbacks = [];
    let finishPositionRender;
    let watched = 0;
    menu.$nextTick = callback => {
        if (callback) {
            callbacks.push(callback);
            return Promise.resolve();
        }
        return new Promise(resolve => { finishPositionRender = resolve; });
    };
    menu.processMenuContent = () => {};
    menu.updateAnchoredPosition = async () => {};
    menu.clampContextPosition = () => {};
    menu.startAnchoredPositioning = () => {};
    menu.watchPointerForMenuClose = () => { watched++; };
    menu.stopWatchingPointerForMenuClose = () => {};

    try {
        menu.openRowActionMenu('anchored');
        menu.openRowActionMenu('context');

        // The stale anchored open never reveals its menu...
        await callbacks.shift()();
        await callbacks.shift()();
        assert.equal(watched, 0);
        assert.equal(menu.menuOpen, false);

        // ...and its position render never runs.
        const contextReveal = callbacks.shift()();
        const contextRender = callbacks.shift()();
        await Promise.resolve();
        assert.equal(watched, 0);

        finishPositionRender();
        await contextReveal;
        await contextRender;
        assert.equal(watched, 1);
    } finally {
        globalThis.window = previousWindow;
    }
});

test('row action menu mounts hidden so its enter transition can play', () => {
    const previousWindow = globalThis.window;
    globalThis.window = { dispatchEvent() {} };
    const menu = createTableRowActionMenu();
    const callbacks = [];
    menu.$nextTick = callback => {
        callbacks.push(callback);
        return Promise.resolve();
    };
    menu.processMenuContent = () => {};
    menu.clampContextPosition = () => {};
    menu.stopWatchingPointerForMenuClose = () => {};

    try {
        menu.openRowActionMenu('context');

        assert.equal(menu.menuRendered, true);
        assert.equal(menu.menuOpen, false);

        callbacks.shift()();
        assert.equal(menu.menuOpen, true);
    } finally {
        globalThis.window = previousWindow;
    }
});

test('the menu position is an object binding the CSP build can apply', () => {
    const menu = createTableRowActionMenu();
    menu.menuX = 5;
    menu.menuY = 7;

    assert.deepEqual(menu.menuPositionStyle(), { left: '5px', top: '7px' });
});

// A row menu with its row and teleported menu element, open in context mode.
function openRowMenu() {
    const menu = createTableRowActionMenu();
    const row = {};
    const menuElement = {};
    menu.$el = row;
    menu.$refs = { rowActionMenu: menuElement };
    menu.menuOpen = true;
    menu.menuMode = 'context';
    menu.stopWatchingPointerForMenuClose = () => {};
    return { menu, row, menuElement };
}

const element = (...contained) => ({ contains: node => contained.includes(node) });

test('a swap elsewhere on the page leaves the row menu open', () => {
    const { menu } = openRowMenu();

    menu.closeWhenSwapReplacesMenu({ detail: { tasks: [{ target: element() }], ctx: { target: element() } } });

    assert.equal(menu.menuOpen, true);
});

test('a swap that replaces the row or the menu closes it', () => {
    for (const replaced of ['row', 'menu']) {
        const { menu, row, menuElement } = openRowMenu();
        const target = element(replaced === 'row' ? row : menuElement);

        menu.closeWhenSwapReplacesMenu({ detail: { tasks: [{ target: element() }, { target }] } });

        assert.equal(menu.menuOpen, false, replaced);
    }
});

// An infinite table loads rows beside the ones it has, into the same tbody as
// the row whose menu is open, without replacing it.
test('rows added beside the row leave its menu open', () => {
    for (const style of ['beforeend', 'afterbegin']) {
        const { menu, row } = openRowMenu();

        menu.closeWhenSwapReplacesMenu({ detail: { tasks: [{ target: element(row), swapSpec: { style } }], ctx: { target: element(row) } } });

        assert.equal(menu.menuOpen, true, style);
    }

    const { menu, row } = openRowMenu();
    menu.closeWhenSwapReplacesMenu({ detail: { tasks: [{ target: element(row), swapSpec: { style: 'innerHTML' } }] } });
    assert.equal(menu.menuOpen, false, 'rows that replace the row close its menu');
});

test('a swap whose targets cannot be read still closes the row menu', () => {
    const { menu } = openRowMenu();

    menu.closeWhenSwapReplacesMenu({ detail: {} });

    assert.equal(menu.menuOpen, false);
});

// A shut menu's items aren't in the page, so the key of one did nothing.
test("an item's shortcut runs it from a shut row menu, which stays unseen until the item is done", () => {
    for (const [kind, usesHtmx] of [['a request', true], ['a link', false]]) {
        const menu = createTableRowActionMenu();
        const callbacks = [];
        const clicked = [];
        let removals = 0;
        const item = (name, dataset, props = {}) => ({
            dataset, disabled: false, getAttribute: () => null,
            closest: selector => (usesHtmx && selector.includes('[hx-post]') ? {} : null),
            click() { clicked.push(name); },
            ...props,
        });
        const items = [
            item('pin', { shortcutKey: 'P' }),
            item('disabled', { shortcutKey: 'D' }, { disabled: true }),
            item('delete', { shortcutKey: 'D' }),
        ];
        menu.$nextTick = callback => callbacks.push(callback);
        menu.$refs = { rowActionMenu: { querySelectorAll: () => items, contains: el => items.includes(el) } };
        menu.processMenuContent = () => {};
        menu.scheduleRenderRemoval = () => { removals++; };

        menu.runItemShortcut({ key: 'd' });
        assert.equal(menu.menuRendered, true, kind);
        assert.deepEqual(clicked, [], `${kind}: clicked before the menu was in the page`);
        callbacks.forEach(callback => callback());

        assert.deepEqual(clicked, ['delete'], kind);
        assert.equal(menu.menuOpen, false, `${kind}: the menu opened`);
        assert.equal(removals, usesHtmx ? 0 : 1, kind);
        if (usesHtmx) menu.handleActionRequestFinished({ detail: { ctx: { sourceElement: items[2] } } });
        assert.equal(removals, 1, `${kind}: the menu stayed in the page`);
    }
});
