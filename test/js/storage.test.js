import test from 'node:test';
import assert from 'node:assert/strict';

import { browserStorage, readStorage, writeStorage } from '../../static/js/utils/storage.js';
import { guardBlockedStorage } from '../../static/js/utils/storage_guard.js';
import { registerDarkMode } from '../../static/js/utils/dark_mode.js';
import { registerThemeSwitcher } from '../../static/js/utils/theme.js';

// A browser that blocks site data throws a SecurityError on any read of
// window.localStorage.
function blockedWindow() {
    const windowRef = {};
    // Configurable and enumerable, as the browser's own property is.
    Object.defineProperty(windowRef, 'localStorage', {
        configurable: true,
        enumerable: true,
        get() {
            const error = new Error('The operation is insecure.');
            error.name = 'SecurityError';
            throw error;
        },
    });
    return windowRef;
}

test('blocked storage reads as missing and writes do nothing', () => {
    const windowRef = blockedWindow();
    assert.equal(browserStorage(windowRef), null);
    assert.equal(readStorage('theme', browserStorage(windowRef)), null);
    assert.equal(writeStorage('theme', 'dark', browserStorage(windowRef)), false);

    const throwing = {
        getItem() { throw new Error('denied'); },
        setItem() { throw new Error('full'); },
    };
    assert.equal(readStorage('theme', throwing), null);
    assert.equal(writeStorage('theme', 'dark', throwing), false);
});

// Alpine's CSP build reads every global as it loads; a throwing
// localStorage stopped it before any Iridium code ran.
test('storage that throws is replaced before Alpine loads', () => {
    const blocked = blockedWindow();
    assert.deepEqual(guardBlockedStorage(blocked), ['localStorage']);
    assert.doesNotThrow(() => Object.getOwnPropertyNames(blocked).forEach(name => blocked[name]));
    assert.equal(blocked.localStorage, undefined);
    assert.equal(browserStorage(blocked), null);

    const working = { localStorage: { getItem: () => 'dark' }, sessionStorage: {} };
    assert.deepEqual(guardBlockedStorage(working), []);
    assert.equal(readStorage('theme', browserStorage(working)), 'dark');
});

test('dark mode and the theme switcher start with blocked storage', () => {
    const previousWindow = globalThis.window;
    const previousDocument = globalThis.document;
    const classes = new Set();
    let darkMode;
    globalThis.window = blockedWindow();
    globalThis.document = {
        documentElement: {
            dataset: {},
            classList: {
                toggle(name, enabled) {
                    if (enabled) classes.add(name);
                    else classes.delete(name);
                },
                add() {},
                remove() {},
            },
        },
        getElementById() { return null; },
    };
    const Alpine = {
        store(name, value) {
            if (name === 'darkMode') darkMode = value;
        },
        data() {},
    };

    try {
        registerDarkMode(Alpine);
        assert.doesNotThrow(() => darkMode.init());
        assert.equal(darkMode.on, false);
        assert.equal(classes.has('light'), true);
        darkMode.on = false;
        assert.doesNotThrow(() => darkMode.toggle());
        assert.equal(darkMode.on, true);

        // The default storage argument used to read window.localStorage.
        assert.doesNotThrow(() => registerThemeSwitcher(Alpine, { documentRef: globalThis.document, windowRef: globalThis.window }));
    } finally {
        globalThis.window = previousWindow;
        globalThis.document = previousDocument;
    }
});
