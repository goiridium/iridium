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

test('SSE forwards custom event payloads to browser listeners', () => {
    const previousDocument = globalThis.document;
    const previousCustomEvent = globalThis.CustomEvent;
    let dispatched;

    globalThis.CustomEvent = class {
        constructor(type, options) {
            this.type = type;
            Object.assign(this, options);
        }
    };
    globalThis.document = {
        body: {
            dispatchEvent(event) { dispatched = event; },
        },
    };

    try {
        createSse().handleSseMessage({
            type: 'invalidate-selection-records',
            payload: { id: '42' },
        });

        assert.equal(dispatched.type, 'invalidate-selection-records');
        assert.deepEqual(dispatched.detail, { id: '42', sse: true });
    } finally {
        globalThis.document = previousDocument;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

test('SSE expands prefix events for each matching syncable component', () => {
    const previousWindow = globalThis.window;
    const previousDocument = globalThis.document;
    const previousCustomEvent = globalThis.CustomEvent;
    const dispatched = [];
    const component = id => ({ id, hasAttribute: name => name === 'data-syncable' });

    globalThis.window = { CSS: null };
    globalThis.CustomEvent = class {
        constructor(type, options) {
            this.type = type;
            Object.assign(this, options);
        }
    };
    globalThis.document = {
        querySelectorAll() {
            return [component('events-upcoming'), component('events-past')];
        },
        body: {
            dispatchEvent(event) { dispatched.push(event); },
        },
    };

    try {
        createSse().handleSseMessage({
            type: 'fe-event-prefix',
            payload: {
                prefix: 'events-',
                eventName: 'invalidate-selection',
                detail: { id: '42' },
            },
        });

        assert.deepEqual(dispatched.map(event => event.type), [
            'invalidate-selection-events-upcoming',
            'invalidate-selection-events-past',
        ]);
        assert.deepEqual(dispatched[0].detail, { id: '42', sse: true, prefix: 'events-' });
    } finally {
        globalThis.window = previousWindow;
        globalThis.document = previousDocument;
        globalThis.CustomEvent = previousCustomEvent;
    }
});
