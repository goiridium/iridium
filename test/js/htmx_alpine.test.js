import test from 'node:test';
import assert from 'node:assert/strict';

import { registerHtmxAlpineProcessing } from '../../static/js/utils/htmx_alpine.js';

test('reprocesses swapped content after Alpine has evaluated dynamic htmx attributes', () => {
    const listeners = new Map();
    const processed = [];
    let flushAlpine;
    const root = { isConnected: true, matches() { return true; } };
    const documentRef = {
        body: {
            addEventListener(name, handler) { listeners.set(name, handler); },
            removeEventListener(name, handler) { listeners.delete(name, handler); },
        },
    };
    const Alpine = {
        nextTick(callback) { flushAlpine = callback; },
        initTree(element) { processed.push(['alpine', element]); },
    };
    const htmx = {
        process(element) { processed.push(['htmx', element]); },
    };

    const unregister = registerHtmxAlpineProcessing(Alpine, htmx, documentRef);
    listeners.get('htmx:after:settle')({ detail: { newContent: [root] }, target: root });

    assert.deepEqual(processed, []);
    flushAlpine();
    assert.deepEqual(processed, [['htmx', root], ['alpine', root]]);

    unregister();
    assert.equal(listeners.has('htmx:before:settle'), false);
    assert.equal(listeners.has('htmx:after:settle'), false);
});

test('initialises Alpine before HTMX settles swapped component roots', () => {
    const listeners = new Map();
    const processed = [];
    const root = { isConnected: true, matches() { return true; } };
    const documentRef = {
        body: {
            addEventListener(name, handler) { listeners.set(name, handler); },
            removeEventListener(name) { listeners.delete(name); },
        },
    };
    const Alpine = {
        nextTick() {},
        initTree(element) { processed.push(['alpine', element]); },
    };
    const htmx = {
        process(element) { processed.push(['htmx', element]); },
    };

    const unregister = registerHtmxAlpineProcessing(Alpine, htmx, documentRef);
    listeners.get('htmx:before:settle')({ detail: { newContent: [root] }, target: root });

    assert.deepEqual(processed, [['htmx', root], ['alpine', root]]);
    unregister();
});

test('does not register when Alpine cannot initialise swapped trees', () => {
    const listeners = new Map();
    const documentRef = {
        body: {
            addEventListener(name, handler) { listeners.set(name, handler); },
            removeEventListener(name) { listeners.delete(name); },
        },
    };

    const unregister = registerHtmxAlpineProcessing(
        { nextTick() {} },
        { process() {} },
        documentRef,
    );

    assert.equal(listeners.has('htmx:after:settle'), false);
    unregister();
});
