import test from 'node:test';
import assert from 'node:assert/strict';

import createMenu from '../../static/js/components/menu.js';

test('panel menu HTMX actions remain mounted while confirmation is pending', () => {
    const menu = createMenu();
    menu.dropdownOpen = true;
    let pointerWatcherStopped = false;
    menu.pointerDistanceCloser = {
        stop() { pointerWatcherStopped = true; },
    };
    const action = {
        closest: () => action,
    };

    menu.handleActionClick({ target: { closest: () => action } });

    assert.equal(menu.dropdownOpen, true);
    assert.equal(pointerWatcherStopped, true);
});

test('panel menu closes after its HTMX action request finishes', () => {
    const menu = createMenu();
    const action = {};
    menu.dropdownOpen = true;
    menu.$refs = { menuPopover: { contains: element => element === action } };
    menu.pointerDistanceCloser = { stop() {} };

    menu.handleActionRequestFinished({ detail: { ctx: { sourceElement: action } } });

    assert.equal(menu.dropdownOpen, false);
});

test('panel menu closes when its action confirmation is cancelled', () => {
    const menu = createMenu();
    const action = {};
    menu.dropdownOpen = true;
    menu.$refs = { menuPopover: { contains: element => element === action } };
    menu.pointerDistanceCloser = { stop() {} };

    menu.handleConfirmationCancelled({ detail: { elt: action } });

    assert.equal(menu.dropdownOpen, false);
});

test('panel menu stays mounted during its leave transition', () => {
    const previousSetTimeout = globalThis.setTimeout;
    const previousClearTimeout = globalThis.clearTimeout;
    let finishLeave;
    globalThis.setTimeout = callback => {
        finishLeave = callback;
        return 1;
    };
    globalThis.clearTimeout = () => {};

    try {
        const menu = createMenu();
        menu.dropdownOpen = true;
        menu.menuRendered = true;
        menu.pointerDistanceCloser = { stop() {} };

        menu.closeMenu();

        assert.equal(menu.dropdownOpen, false);
        assert.equal(menu.menuRendered, true);
        finishLeave();
        assert.equal(menu.menuRendered, false);
    } finally {
        globalThis.setTimeout = previousSetTimeout;
        globalThis.clearTimeout = previousClearTimeout;
    }
});

test('panel menu mounts hidden so its enter transition can play', () => {
    const previousWindow = globalThis.window;
    globalThis.window = { dispatchEvent() {} };
    const menu = createMenu();
    const callbacks = [];
    menu.$nextTick = callback => {
        callbacks.push(callback);
        return Promise.resolve();
    };
    menu.processMenuContent = () => {};

    try {
        menu.toggleMenu();

        assert.equal(menu.menuRendered, true);
        assert.equal(menu.dropdownOpen, false);

        callbacks.shift()();
        assert.equal(menu.dropdownOpen, true);
    } finally {
        globalThis.window = previousWindow;
    }
});

test('panel menu does not reopen after a close invalidates its pending mount', () => {
    const previousWindow = globalThis.window;
    globalThis.window = { dispatchEvent() {} };
    const menu = createMenu();
    const callbacks = [];
    menu.$nextTick = callback => callbacks.push(callback);
    menu.processMenuContent = () => {};

    try {
        menu.toggleMenu();
        menu.closeMenu();
        callbacks.forEach(callback => callback());

        assert.equal(menu.dropdownOpen, false);
    } finally {
        globalThis.window = previousWindow;
    }
});

function swapTarget(...inside) {
    return { contains: element => inside.includes(element) };
}

function openPanelMenu() {
    const menu = createMenu();
    const root = {};
    const popover = {};
    menu.$el = root;
    menu.$refs = { menuPopover: popover };
    menu.dropdownOpen = true;
    menu.pointerDistanceCloser = { stop() {} };
    return { menu, root, popover };
}

test('a swap elsewhere on the page, like a live widget poll, leaves the panel menu open', () => {
    const { menu } = openPanelMenu();

    menu.closeWhenSwapReplacesMenu({ detail: { tasks: [{ target: swapTarget() }], ctx: { target: swapTarget() } } });

    assert.equal(menu.dropdownOpen, true);
});

test('a swap that replaces the panel menu or its popover closes it', () => {
    for (const replaced of ['root', 'popover']) {
        const { menu, root, popover } = openPanelMenu();

        menu.closeWhenSwapReplacesMenu({
            detail: { tasks: [{ target: swapTarget() }, { target: swapTarget(replaced === 'root' ? root : popover) }] },
        });

        assert.equal(menu.dropdownOpen, false, replaced);
    }
});

test('a swap whose targets cannot be read still closes the panel menu', () => {
    const { menu } = openPanelMenu();

    menu.closeWhenSwapReplacesMenu({ detail: {} });

    assert.equal(menu.dropdownOpen, false);
});

// A shut menu's items aren't in the page, so the key of one did nothing.
test("an item's shortcut runs it from a shut panel menu, which stays unseen until the item is done", () => {
    for (const [kind, usesHtmx] of [['a request', true], ['a link', false]]) {
        const menu = createMenu();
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
        menu.$refs = { menuPopover: { querySelectorAll: () => items, contains: el => items.includes(el) } };
        menu.processMenuContent = () => {};
        menu.scheduleMenuRemoval = () => { removals++; };

        menu.runItemShortcut({ key: 'd' });
        assert.equal(menu.menuRendered, true, kind);
        assert.deepEqual(clicked, [], `${kind}: clicked before the menu was in the page`);
        callbacks.forEach(callback => callback());

        assert.deepEqual(clicked, ['delete'], kind);
        assert.equal(menu.dropdownOpen, false, `${kind}: the menu opened`);
        assert.equal(removals, usesHtmx ? 0 : 1, kind);
        if (usesHtmx) menu.handleActionRequestFinished({ detail: { ctx: { sourceElement: items[2] } } });
        assert.equal(removals, 1, `${kind}: the menu stayed in the page`);
    }
});

// The key of an item that opens a submenu did nothing.
test("a submenu's shortcut opens it, in the panel menu that opens for it", () => {
    for (const wasOpen of [true, false]) {
        const menu = createMenu();
        const steps = [];
        const trigger = {
            dataset: { shortcutKey: 'M' }, disabled: false, getAttribute: () => null,
            closest: selector => (selector === '[data-submenu-trigger]' ? trigger : null),
            click() { steps.push('clicked'); },
        };
        menu.dropdownOpen = wasOpen;
        menu.$nextTick = callback => callback();
        menu.$refs = { menuPopover: { querySelectorAll: () => [trigger] } };
        menu.processMenuContent = () => {};
        menu.scheduleMenuRemoval = () => steps.push('removed');
        menu.openMenu = item => steps.push(item === trigger ? 'opened at it' : 'opened');

        menu.runItemShortcut({ key: 'm' });
        assert.deepEqual(steps, wasOpen ? ['clicked'] : ['opened at it']);
    }
});
