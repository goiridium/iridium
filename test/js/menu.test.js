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

test('a submenu trigger or back row leaves the menu open', () => {
    const menu = createMenu();
    menu.dropdownOpen = true;
    let pointerWatcherStopped = false;
    menu.pointerDistanceCloser = { stop() { pointerWatcherStopped = true; } };
    const previousSetTimeout = globalThis.setTimeout;
    let scheduled = false;
    globalThis.setTimeout = () => { scheduled = true; return 1; };
    try {
        for (const attribute of ['data-submenu-trigger', 'data-submenu-back']) {
            const button = {
                closest: () => button,
                matches: selector => selector.includes(`[${attribute}]`),
            };
            menu.handleActionClick({ target: button });
        }
    } finally {
        globalThis.setTimeout = previousSetTimeout;
    }
    assert.equal(scheduled, false, 'no close-all was scheduled');
    assert.equal(pointerWatcherStopped, false);
    assert.equal(menu.dropdownOpen, true);
});
