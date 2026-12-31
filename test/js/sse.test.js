import test, { mock } from 'node:test';
import assert from 'node:assert/strict';

import createSse from '../../static/js/components/sse.js';
import { RESYNC_EVENT } from '../../static/js/utils/live_components.js';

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

// The bell's count and list ask the server again when they hear this. They
// weren't told after a spell without a stream, so a notification sent while
// the tab was hidden stayed out of the count.
const BELL = 'persisted-notifications-changed';

// Each open tab held an EventSource, and over HTTP/1.1 a browser allows six
// connections per site: the seventh tab never loaded. A hidden tab now closes
// its stream and reconnects, with no retry delay, when it's shown again.
function sseEnvironment({ visibility = 'visible', syncable = [] } = {}) {
    const windowListeners = new Map();
    const documentListeners = new Map();
    const dispatched = [];
    const sources = [];
    const toasts = [];
    const documentRef = {
        readyState: 'complete',
        visibilityState: visibility,
        addEventListener(name, handler) { documentListeners.set(name, handler); },
        removeEventListener(name) { documentListeners.delete(name); },
        querySelectorAll: selector => (selector === '[data-syncable][id]' ? syncable.map(id => ({ id })) : []),
        body: { dispatchEvent(event) { dispatched.push(event.type); } },
    };
    const windowRef = {
        addEventListener(name, handler) { windowListeners.set(name, handler); },
        removeEventListener(name) { windowListeners.delete(name); },
        dispatchEvent(event) { toasts.push(event); },
        // The first connection is scheduled on a timer: run it at once.
        setTimeout: callback => { callback(); return 1; },
        clearTimeout() {},
    };
    class FakeEventSource {
        constructor(url) {
            this.url = url;
            this.readyState = 0;
            this.closed = false;
            sources.push(this);
        }
        close() { this.closed = true; this.readyState = 2; }
    }
    return { documentRef, windowRef, FakeEventSource, windowListeners, documentListeners, dispatched, sources, toasts };
}

function withSseEnvironment(env, run) {
    const previous = [globalThis.window, globalThis.document, globalThis.EventSource];
    globalThis.window = env.windowRef;
    globalThis.document = env.documentRef;
    globalThis.EventSource = env.FakeEventSource;
    const component = createSse();
    component.$el = { dataset: { sseRoute: '/events' } };
    try {
        run(component);
    } finally {
        component.destroy();
        [globalThis.window, globalThis.document, globalThis.EventSource] = previous;
    }
}

test('a hidden tab closes its stream and reconnects at once when shown', () => {
    const env = sseEnvironment({ syncable: ['table-cities'] });
    withSseEnvironment(env, component => {
        component.init();
        env.sources[0].onopen();
        assert.deepEqual(env.dispatched, [], 'the first connection needs no catch-up');

        env.documentRef.visibilityState = 'hidden';
        env.documentListeners.get('visibilitychange')();
        assert.equal(env.sources[0].closed, true);
        assert.equal(component.source, null);

        env.documentRef.visibilityState = 'visible';
        env.documentListeners.get('visibilitychange')();
        assert.equal(env.sources.length, 2, 'reconnected without waiting for a retry delay');
        env.sources[1].onopen();
        assert.deepEqual(env.dispatched, ['sync-table-cities', BELL], 'what the page shows is refreshed');
        assert.equal(env.toasts.length, 0, 'no connection toasts for a pause');
    });
});

// A request the stream asked for is refused in silence once the page's user has
// signed out in another tab, and doesn't keep a session going. The bell's went
// as the reader's own, so a page they hadn't touched told them to log in.
test('all that a page refreshes after a spell without a stream goes as the stream asking', () => {
    const env = sseEnvironment({ syncable: ['table-cities'] });
    const asked = [];
    env.documentRef.body.dispatchEvent = ({ type, detail }) => asked.push([type, detail?.sse]);
    withSseEnvironment(env, component => {
        component.handleSseMessage({ type: 'iridium-resync' });
        assert.deepEqual(asked, [['sync-table-cities', true], [BELL, true]]);
    });
});

// "Leave site?", then Stay: the page carries on. Its stream had been closed
// when the browser asked, and nothing opened it again.
test('a page that stays at "Leave site?" keeps its stream', () => {
    const env = sseEnvironment();
    withSseEnvironment(env, component => {
        component.init();
        env.sources[0].onopen();
        env.windowListeners.get('beforeunload')?.({});
        assert.equal(env.sources[0].closed, false, 'the stream is still open');
        assert.equal(component.connected, true);
    });
});

// Back to a page the browser kept: it was hidden as it left, and is shown
// again as it was. Its stream comes back and catches up.
test('a page shown again from the page cache reconnects and catches up', () => {
    const env = sseEnvironment({ syncable: ['table-cities'] });
    withSseEnvironment(env, component => {
        component.init();
        env.sources[0].onopen();
        env.windowListeners.get('beforeunload')?.({});
        env.windowListeners.get('pagehide')?.({ persisted: true });
        env.documentRef.visibilityState = 'hidden';
        env.documentListeners.get('visibilitychange')();
        assert.equal(env.sources[0].closed, true, 'a page that leaves closes its stream');

        env.documentRef.visibilityState = 'visible';
        env.documentListeners.get('visibilitychange')();
        env.windowListeners.get('pageshow')?.({ persisted: true });
        assert.equal(env.sources.length, 2, 'one new stream');
        env.sources[1].onopen();
        assert.deepEqual(env.dispatched, ['sync-table-cities', BELL], 'what the page shows is refreshed');
    });
});

test('a page that leaves without being hidden still closes its stream, and reconnects when shown again', () => {
    const env = sseEnvironment();
    withSseEnvironment(env, component => {
        component.init();
        env.sources[0].onopen();
        env.windowListeners.get('pagehide')?.({ persisted: true });
        assert.equal(env.sources[0].closed, true);
        env.windowListeners.get('pageshow')?.({ persisted: true });
        assert.equal(env.sources.length, 2);
    });
});

test('a tab opened in the background connects when it is first shown', () => {
    const env = sseEnvironment({ visibility: 'hidden' });
    withSseEnvironment(env, component => {
        component.init();
        assert.equal(env.sources.length, 0);
        env.documentRef.visibilityState = 'visible';
        env.documentListeners.get('visibilitychange')();
        assert.equal(env.sources.length, 1);
    });
});

// A page's stream opens once the page has loaded. What another user changed
// after the page was read and before that was never told to it.
test("a page's first stream asks for the changes since the page was requested", () => {
    const env = sseEnvironment({ syncable: ['table-cities'] });
    withSseEnvironment(env, component => {
        component.$el.dataset.sseSince = '1798729007890';
        component.init();
        assert.equal(env.sources[0].url, '/events?since=1798729007890');
        env.sources[0].onopen();
        assert.deepEqual(env.dispatched, [], 'the stream brings what it missed');

        env.documentRef.visibilityState = 'hidden';
        env.documentListeners.get('visibilitychange')();
        env.documentRef.visibilityState = 'visible';
        env.documentListeners.get('visibilitychange')();
        assert.equal(env.sources[1].url, '/events');
        env.sources[1].onopen();
        assert.deepEqual(env.dispatched, ['sync-table-cities', BELL], 'a later one refreshes everything');
    });
});

test('a page first shown long after it was requested refreshes everything', () => {
    const env = sseEnvironment({ visibility: 'hidden', syncable: ['table-cities'] });
    withSseEnvironment(env, component => {
        component.$el.dataset.sseSince = '1798729007890';
        component.init();
        env.documentRef.visibilityState = 'visible';
        env.documentListeners.get('visibilitychange')();
        assert.equal(env.sources[0].url, '/events');
        env.sources[0].onopen();
        assert.deepEqual(env.dispatched, ['sync-table-cities', BELL]);
    });
});

test('coming back online after the retries gave up reconnects', () => {
    const env = sseEnvironment({ syncable: ['table-cities'] });
    withSseEnvironment(env, component => {
        component.init();
        component.reconnectAttempts = component.maxReconnectAttempts;
        env.sources[0].onerror();
        assert.equal(env.sources.length, 1, 'no more retries');
        const finalToast = env.toasts.at(-1).detail.id;
        assert.ok(finalToast);

        env.windowListeners.get('online')();
        assert.equal(env.sources.length, 2);
        env.sources[1].onopen();
        assert.ok(env.toasts.some(event => event.type === 'toast-burn' && event.detail.id === finalToast));
        assert.deepEqual(env.dispatched, ['sync-table-cities', BELL]);
    });
});

test('a resync message refreshes every live component on the page', () => {
    const env = sseEnvironment({ syncable: ['table-cities', 'widget-stats'] });
    withSseEnvironment(env, component => {
        component.handleSseMessage({ type: RESYNC_EVENT, payload: null });
        assert.deepEqual(env.dispatched, ['sync-table-cities', 'sync-widget-stats', BELL]);
    });
});

// The server ends a stream whose authorization changed (the session expired,
// the user lost access) after asking the page to reconnect: the page opens a
// new stream at once, without the connection toasts, and catches up, which
// takes a page whose session has gone to the sign-in page.
test('a reconnect message opens a new stream quietly and catches up', () => {
    const env = sseEnvironment({ syncable: ['table-cities'] });
    withSseEnvironment(env, component => {
        component.init();
        env.sources[0].onopen();
        env.sources[0].onmessage({ data: JSON.stringify({ type: 'iridium-reconnect', payload: null }) });
        assert.equal(env.sources[0].closed, true, 'the old stream is closed before it ends');
        assert.equal(env.sources.length, 2, 'reconnected without waiting for a retry delay');
        env.sources[1].onopen();
        assert.deepEqual(env.dispatched, ['sync-table-cities', BELL], 'what the page shows is refreshed');
        assert.equal(env.toasts.length, 0, 'no connection toasts');
    });
});

// Two pages whose panels have different users, open side by side, asked each
// other to reconnect without end: the requests one caught up with changed the
// browser's user, which ends the other's stream.
test('a page asked to reconnect again and again waits between two times', () => {
    const env = sseEnvironment({ syncable: ['table-cities'] });
    const reconnect = { data: JSON.stringify({ type: 'iridium-reconnect', payload: null }) };
    mock.timers.enable({ apis: ['setTimeout', 'Date'], now: 1_000_000 });
    try {
        withSseEnvironment(env, component => {
            component.init();
            env.sources[0].onopen();
            env.sources[0].onmessage(reconnect);
            env.sources[1].onopen();
            env.sources[1].onmessage(reconnect);
            assert.equal(env.sources[1].closed, true, 'the ended stream is closed, so it is no lost connection');
            assert.equal(env.sources.length, 2, 'the second new stream waits');
            mock.timers.tick(9_999);
            assert.equal(env.sources.length, 2);
            mock.timers.tick(1);
            assert.equal(env.sources.length, 3, 'and opens');
            env.sources[2].onopen();
            assert.deepEqual(env.dispatched, ['sync-table-cities', BELL, 'sync-table-cities', BELL]);

            mock.timers.tick(60_000);
            env.sources[2].onmessage(reconnect);
            assert.equal(env.sources.length, 4, 'asked much later, it opens one at once');
            assert.equal(env.toasts.length, 0);
        });
    } finally {
        mock.timers.reset();
    }
});

// The "connection lost" toast asks for no close button (dismissable: false,
// it closes itself on reconnect), but notifyUser dropped the option, so it
// showed an X.
test('notifyUser passes on whether the toast can be dismissed', () => {
    const previousWindow = globalThis.window;
    const events = [];
    globalThis.window = { dispatchEvent: event => events.push(event) };
    const previousCustomEvent = globalThis.CustomEvent;
    globalThis.CustomEvent ??= class { constructor(type, init) { this.type = type; this.detail = init?.detail; } };

    try {
        createSse().notifyUser({ type: 'warning', message: 'Connection lost', dismissable: false, mustBeDismissed: true });
        assert.equal(events.length, 1);
        assert.equal(events[0].detail.dismissable, false);
    } finally {
        globalThis.window = previousWindow;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

// config.HideConnectionNotifications: an app in a phone's web view loses its
// stream each time it goes to the background, so it can turn the toasts off.
// The stream still reconnects and catches up.
test('with connection notifications off, a dropped stream reconnects without toasts', () => {
    const env = sseEnvironment({ syncable: ['table-cities'] });
    env.documentRef.documentElement = { dataset: { iridiumConnectionNotifications: 'off' } };
    withSseEnvironment(env, component => {
        component.init();
        env.sources[0].onopen();
        env.sources[0].onerror();
        assert.ok(component.reconnectTimeout, 'it schedules a retry');
        clearTimeout(component.reconnectTimeout);
        component.connect();
        env.sources[1].onopen();
        assert.deepEqual(env.dispatched, ['sync-table-cities', BELL], 'what the page shows is refreshed');

        // Retries that give up show no "Connection failed" either.
        component.reconnectAttempts = component.maxReconnectAttempts;
        env.sources[1].onerror();
        assert.equal(env.sources.length, 2, 'no more retries');
        assert.deepEqual(env.toasts.filter(e => e.type === 'notify'), [], 'no connection toasts');
    });
});
