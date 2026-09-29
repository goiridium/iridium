import test from 'node:test';
import assert from 'node:assert/strict';

import { registerEarlyHistoryRestore } from '../../static/js/utils/history_restore.js';

function fakeTarget() {
    const listeners = new Map();
    return {
        addEventListener(type, handler) {
            listeners.set(type, [...(listeners.get(type) || []), handler]);
        },
        removeEventListener(type, handler) {
            listeners.set(type, (listeners.get(type) || []).filter(h => h !== handler));
        },
        dispatch(type, event) {
            (listeners.get(type) || []).forEach(handler => handler(event));
        },
        count(type) {
            return (listeners.get(type) || []).length;
        },
    };
}

function fakeWindow() {
    const body = fakeTarget();
    const windowRef = fakeTarget();
    windowRef.document = { body };
    windowRef.reloads = 0;
    windowRef.location = { reload: () => { windowRef.reloads += 1; } };
    return windowRef;
}

test('reloads when Back reached an htmx entry before htmx started', () => {
    const windowRef = fakeWindow();
    registerEarlyHistoryRestore(windowRef);

    windowRef.dispatch('popstate', { state: { htmx: true } });
    // A fragment swapped in early is not htmx starting up.
    const fragment = {};
    windowRef.document.body.dispatch('htmx:after:process', { target: fragment });
    assert.equal(windowRef.reloads, 0);

    windowRef.document.body.dispatch('htmx:after:process', { target: windowRef.document.body });
    assert.equal(windowRef.reloads, 1);
    assert.equal(windowRef.count('popstate'), 0);
    assert.equal(windowRef.document.body.count('htmx:after:process'), 0);
});

test('leaves the page alone without an early traversal', () => {
    const windowRef = fakeWindow();
    registerEarlyHistoryRestore(windowRef);

    // A fragment link (#section) pops an entry htmx did not write.
    windowRef.dispatch('popstate', { state: null });
    windowRef.document.body.dispatch('htmx:after:process', { target: windowRef.document.body });
    assert.equal(windowRef.reloads, 0);

    // Once htmx runs, it handles traversals itself.
    windowRef.dispatch('popstate', { state: { htmx: true } });
    windowRef.document.body.dispatch('htmx:after:process', { target: windowRef.document.body });
    assert.equal(windowRef.reloads, 0);
});

test('does nothing without a document', () => {
    assert.doesNotThrow(() => registerEarlyHistoryRestore(undefined)());
    assert.doesNotThrow(() => registerEarlyHistoryRestore({ addEventListener() {} })());
});
