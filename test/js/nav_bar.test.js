import test from 'node:test';
import assert from 'node:assert/strict';

import createNavBar from '../../static/js/components/nav_bar.js';

test('links cloned by an orientation swap are processed by HTMX', () => {
    const previousWindow = globalThis.window;
    const processed = [];
    const watchers = {};
    globalThis.window = { addEventListener() {}, htmx: { process: el => processed.push(el) } };
    try {
        const nav = createNavBar();
        nav.$el = { isConnected: true };
        nav.$watch = (key, callback) => { watchers[key] = callback; };
        nav.$nextTick = callback => callback();
        nav.init();

        watchers.showTopContent(true);

        assert.deepEqual(processed, [nav.$el]);
    } finally {
        globalThis.window = previousWindow;
    }
});

// The drawer lies over the page, so a modal opened from it (the user menu's
// "Change password") was behind it.
test("a phone's drawer closes for a link and for a modal", () => {
    const previous = { window: globalThis.window, Alpine: globalThis.Alpine };
    const listeners = new Map();
    let mobile = true;
    globalThis.window = { addEventListener: (name, listener) => listeners.set(name, listener) };
    globalThis.Alpine = { store: () => ({ isMobile: () => mobile }) };
    try {
        const nav = createNavBar();
        nav.$watch = () => {};
        nav.init();
        for (const name of ['iridium:nav-link-click', 'iridium:modal-opened']) {
            nav.sidebarState = 'full';
            mobile = true;
            listeners.get(name)?.();
            assert.equal(nav.sidebarState, 'hidden', name);
            nav.sidebarState = 'full';
            mobile = false;
            listeners.get(name)?.();
            assert.equal(nav.sidebarState, 'full', `${name}: a desktop's sidebar stays`);
        }
    } finally {
        globalThis.window = previous.window;
        globalThis.Alpine = previous.Alpine;
    }
});
