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

// A page loaded from one address, with another in its address bar once the
// reader has gone back.
function fakeWindow({ loaded = '/city', address = '/city', state = { htmx: true } } = {}) {
    const body = fakeTarget();
    const windowRef = fakeTarget();
    windowRef.document = { body };
    windowRef.loads = [];
    const { pathname, search } = new URL(address, 'https://example.com');
    windowRef.location = { pathname, search, replace: url => { windowRef.loads.push(url); } };
    windowRef.history = { state };
    windowRef.performance = { getEntriesByType: () => [{ name: 'https://example.com' + loaded }] };
    windowRef.start = () => body.dispatch('htmx:after:process', { target: body });
    return windowRef;
}

test('loads the page of the address when Back reached an htmx entry before htmx started', () => {
    const windowRef = fakeWindow({ address: '/city?page=2', loaded: '/city?page=2' });
    registerEarlyHistoryRestore(windowRef);

    windowRef.dispatch('popstate', { state: { htmx: true } });
    // A fragment swapped in early is not htmx starting up.
    const fragment = {};
    windowRef.document.body.dispatch('htmx:after:process', { target: fragment });
    assert.deepEqual(windowRef.loads, []);

    windowRef.start();
    assert.deepEqual(windowRef.loads, ['/city?page=2']);
    assert.equal(windowRef.count('popstate'), 0);
    assert.equal(windowRef.document.body.count('htmx:after:process'), 0);
});

test('leaves the page alone without an early traversal', () => {
    const windowRef = fakeWindow();
    registerEarlyHistoryRestore(windowRef);

    // A fragment link (#section) pops an entry htmx did not write.
    windowRef.dispatch('popstate', { state: null });
    windowRef.start();
    assert.deepEqual(windowRef.loads, []);

    // Once htmx runs, it handles traversals itself.
    windowRef.dispatch('popstate', { state: { htmx: true } });
    windowRef.start();
    assert.deepEqual(windowRef.loads, []);
});

// On a slow connection the scripts run long after the page shows. A Back
// before that was over, and heard by nobody, once they did.
test('loads the page of the address when Back came before the scripts', () => {
    const cases = [
        [{ loaded: '/city/create', address: '/city' }, ['/city']],
        [{ loaded: '/city?page=3', address: '/city?page=2' }, ['/city?page=2']],
        [{ loaded: '/city?page=2', address: '/city?page=2' }, []],
        // The page itself wrote this address, without htmx.
        [{ loaded: '/city?from=mail', address: '/city', state: null }, []],
    ];
    for (const [page, loads] of cases) {
        const windowRef = fakeWindow(page);
        registerEarlyHistoryRestore(windowRef);
        windowRef.start();
        assert.deepEqual(windowRef.loads, loads, JSON.stringify(page));
    }
});

test('does nothing without a document', () => {
    assert.doesNotThrow(() => registerEarlyHistoryRestore(undefined)());
    assert.doesNotThrow(() => registerEarlyHistoryRestore({ addEventListener() {} })());
});
