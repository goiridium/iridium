import test from 'node:test';
import assert from 'node:assert/strict';

import { registerHtmxAlpineProcessing } from '../../static/js/utils/htmx_alpine.js';

test('reprocesses swapped content after Alpine has evaluated dynamic htmx attributes', () => {
    const listeners = new Map();
    const processed = [];
    let flushAlpine;
    const root = { isConnected: true };
    const documentRef = {
        body: {
            addEventListener(name, handler) { listeners.set(name, handler); },
            removeEventListener(name, handler) { listeners.delete(name, handler); },
        },
    };
    const Alpine = {
        nextTick(callback) { flushAlpine = callback; },
    };
    const htmx = {
        process(element) { processed.push(element); },
    };

    const unregister = registerHtmxAlpineProcessing(Alpine, htmx, documentRef);
    listeners.get('htmx:after:settle')({ detail: { newContent: [root] }, target: root });

    assert.deepEqual(processed, []);
    flushAlpine();
    assert.deepEqual(processed, [root]);

    unregister();
    assert.equal(listeners.has('htmx:after:settle'), false);
});
