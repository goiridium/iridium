import test from 'node:test';
import assert from 'node:assert/strict';

import createSse from '../../static/js/components/sse.js';

test('SSE waits for page load and an idle period before connecting', () => {
    const previousWindow = globalThis.window;
    const previousDocument = globalThis.document;
    const previousEventSource = globalThis.EventSource;
    const listeners = new Map();
    let idleCallback;
    let connections = 0;

    globalThis.document = { readyState: 'loading' };
    globalThis.window = {
        addEventListener(name, handler) { listeners.set(name, handler); },
        removeEventListener(name) { listeners.delete(name); },
        requestIdleCallback(callback) { idleCallback = callback; return 1; },
        cancelIdleCallback() {},
    };
    globalThis.EventSource = class {
        constructor() { connections++; }
        close() {}
    };

    try {
        const component = createSse();
        component.$el = { dataset: { sseRoute: '/events' } };
        component.init();

        assert.equal(connections, 0);
        listeners.get('load')();
        assert.equal(connections, 0);
        idleCallback();
        assert.equal(connections, 1);
        component.destroy();
    } finally {
        globalThis.window = previousWindow;
        globalThis.document = previousDocument;
        globalThis.EventSource = previousEventSource;
    }
});

test('SSE does not connect after its component is destroyed', () => {
    const previousWindow = globalThis.window;
    const previousDocument = globalThis.document;
    const listeners = new Map();

    globalThis.document = { readyState: 'loading' };
    globalThis.window = {
        addEventListener(name, handler) { listeners.set(name, handler); },
        removeEventListener(name) { listeners.delete(name); },
        clearTimeout() {},
    };

    try {
        const component = createSse();
        component.$el = { dataset: { sseRoute: '/events' } };
        component.connect = () => assert.fail('destroyed SSE component connected');
        component.init();
        const load = listeners.get('load');

        component.destroy();
        load();
    } finally {
        globalThis.window = previousWindow;
        globalThis.document = previousDocument;
    }
});
