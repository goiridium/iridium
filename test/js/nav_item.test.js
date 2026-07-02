import test from 'node:test';
import assert from 'node:assert/strict';

import createNavItem from '../../static/js/components/nav_item.js';

test('top navigation toggle opens and closes its flyout', () => {
    const previousAlpine = globalThis.Alpine;
    const previousDocument = globalThis.document;
    let activePath = '';
    const nav = {
        isFlyoutOpen(path) { return activePath === path; },
        openFlyoutFor(path) { activePath = path; },
        closeFlyout() { activePath = ''; },
    };
    globalThis.Alpine = { store: () => nav };
    globalThis.document = { querySelector: () => ({ dataset: { side: 'top' } }) };

    try {
        const item = createNavItem();
        item.parentUrl = '/events';
        item.$nextTick = () => {};

        item.toggle();
        assert.equal(activePath, '/events');

        item.toggle();
        assert.equal(activePath, '');
    } finally {
        globalThis.Alpine = previousAlpine;
        globalThis.document = previousDocument;
    }
});

test('top navigation flyout is positioned below its trigger', () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const flyout = { offsetWidth: 220, style: {} };
    globalThis.document = { querySelector: () => ({ dataset: { side: 'top' } }) };
    globalThis.window = { innerWidth: 1000, innerHeight: 700 };

    try {
        const item = createNavItem();
        item.$el = {
            querySelector: () => flyout,
            getBoundingClientRect: () => ({ left: 900, right: 980, top: 10, bottom: 50 }),
        };

        item.positionFlyout();

        assert.equal(flyout.style.left, '772px');
        assert.equal(flyout.style.top, '54px');
        assert.equal(flyout.style.right, 'auto');
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
    }
});
