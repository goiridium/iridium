import test from 'node:test';
import assert from 'node:assert/strict';

import { parseBadgeCount, pulseBadge, registerBadgePulse } from '../../static/js/utils/badge_pulse.js';

test('parseBadgeCount reads the badge value', () => {
    assert.equal(parseBadgeCount({ querySelector: () => null }), 0);
    assert.equal(parseBadgeCount({ querySelector: () => ({ textContent: '3' }) }), 3);
    assert.equal(parseBadgeCount({ querySelector: () => ({ textContent: '99+' }) }), 100);
    assert.equal(parseBadgeCount({ querySelector: () => ({ textContent: 'abc' }) }), 0);
});

test('pulseBadge adds and removes the pulse class', () => {
    const previousSetTimeout = globalThis.setTimeout;
    const previousClearTimeout = globalThis.clearTimeout;
    let fireTimer;
    globalThis.setTimeout = callback => {
        fireTimer = callback;
        return 1;
    };
    globalThis.clearTimeout = () => {};

    const classes = new Set();
    const badge = {
        offsetWidth: 0,
        classList: {
            add: c => classes.add(c),
            remove: c => classes.delete(c),
        },
    };

    try {
        pulseBadge(badge);
        assert.equal(classes.has('ir-badge-pulse'), true);

        fireTimer();
        assert.equal(classes.has('ir-badge-pulse'), false);
    } finally {
        globalThis.setTimeout = previousSetTimeout;
        globalThis.clearTimeout = previousClearTimeout;
    }
});

test('badge pulses only when the count increases', () => {
    const previousSetTimeout = globalThis.setTimeout;
    const previousClearTimeout = globalThis.clearTimeout;
    const previousMutationObserver = globalThis.MutationObserver;
    globalThis.setTimeout = () => 1;
    globalThis.clearTimeout = () => {};

    let observerCallback = null;
    globalThis.MutationObserver = class {
        constructor(callback) {
            observerCallback = callback;
        }
        observe() {}
    };

    const classes = new Set();
    const badge = {
        textContent: '0',
        offsetWidth: 0,
        classList: {
            add: c => classes.add(c),
            remove: c => classes.delete(c),
        },
    };
    const count = {
        querySelector: () => badge,
        closest: () => count,
    };
    const root = { querySelectorAll: () => [count] };

    try {
        registerBadgePulse(root);

        badge.textContent = '2';
        observerCallback([{ target: count, addedNodes: [], removedNodes: [] }]);
        assert.equal(classes.has('ir-badge-pulse'), true);

        badge.textContent = '1';
        classes.delete('ir-badge-pulse');
        observerCallback([{ target: count, addedNodes: [], removedNodes: [] }]);
        assert.equal(classes.has('ir-badge-pulse'), false);

        badge.textContent = '3';
        observerCallback([{ target: count, addedNodes: [], removedNodes: [] }]);
        assert.equal(classes.has('ir-badge-pulse'), true);
    } finally {
        globalThis.setTimeout = previousSetTimeout;
        globalThis.clearTimeout = previousClearTimeout;
        globalThis.MutationObserver = previousMutationObserver;
    }
});

test('badge observer ignores unrelated mutations', () => {
    const previousMutationObserver = globalThis.MutationObserver;
    let observerCallback = null;
    globalThis.MutationObserver = class {
        constructor(callback) {
            observerCallback = callback;
        }
        observe() {}
    };

    let scans = 0;
    const root = {
        querySelectorAll: selector => {
            assert.equal(selector, '.ir-persisted-notifications-count');
            scans += 1;
            return [];
        },
    };

    try {
        registerBadgePulse(root);
        observerCallback([{ target: { closest: () => null }, addedNodes: [], removedNodes: [] }]);
        assert.equal(scans, 1);
    } finally {
        globalThis.MutationObserver = previousMutationObserver;
    }
});
