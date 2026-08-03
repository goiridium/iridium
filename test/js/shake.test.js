import test from 'node:test';
import assert from 'node:assert/strict';

import { shakeElement } from '../../static/js/utils/shake.js';

test('shakeElement adds and removes the shake class', () => {
    const previousSetTimeout = globalThis.setTimeout;
    const previousClearTimeout = globalThis.clearTimeout;
    let fireTimer;
    globalThis.setTimeout = callback => {
        fireTimer = callback;
        return 1;
    };
    globalThis.clearTimeout = () => {};

    const classes = new Set();
    const element = {
        offsetWidth: 0,
        classList: {
            add: c => classes.add(c),
            remove: c => classes.delete(c),
        },
    };

    try {
        shakeElement(element);

        assert.equal(classes.has('ir-shake'), true);

        fireTimer();
        assert.equal(classes.has('ir-shake'), false);
    } finally {
        globalThis.setTimeout = previousSetTimeout;
        globalThis.clearTimeout = previousClearTimeout;
    }
});

test('shakeElement is a no-op without an element', () => {
    shakeElement(null);
});
