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
