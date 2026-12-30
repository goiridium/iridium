import test from 'node:test';
import assert from 'node:assert/strict';

import { registerSecurity } from '../../static/js/components/security.js';
import { tableStateKey } from '../../static/js/utils/table_state.js';

test('htmx 4 requests receive current CSRF and live-field headers', () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const bodyListeners = new Map();
    const documentListeners = new Map();
    const stores = new Map();

    globalThis.document = {
        querySelector() {
            return { getAttribute: () => 'csrf-initial' };
        },
        addEventListener(name, callback) {
            documentListeners.set(name, callback);
        },
        body: {
            addEventListener(name, callback) {
                bodyListeners.set(name, callback);
            },
        },
    };
    globalThis.window = { addEventListener() {} };

    const Alpine = {
        store(name, value) {
            if (value !== undefined) stores.set(name, value);
            return stores.get(name);
        },
    };

    try {
        registerSecurity(Alpine);
        const headers = {};
        bodyListeners.get('htmx:before:request')({
            detail: {
                ctx: {
                    sourceElement: { dataset: { iridiumLiveField: 'Schedule.Start' } },
                    request: { headers },
                },
            },
        });

        assert.equal(headers['X-CSRF-Token'], 'csrf-initial');
        assert.equal(headers['X-Iridium-Field'], 'Schedule.Start');

        bodyListeners.get('htmx:after:request')({
            detail: {
                ctx: {
                    response: { headers: new Headers({ 'X-CSRF-Token': 'csrf-rotated' }) },
                },
            },
        });
        assert.equal(stores.get('security').csrf, 'csrf-rotated');
        assert.equal(documentListeners.has('htmx:before:history:restore'), false);
        assert.equal(bodyListeners.has('htmx:before:history:restore'), false);
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
    }
});

test('the CSRF token is sent only to this site', () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const previousLocation = globalThis.location;
    const bodyListeners = new Map();
    const stores = new Map();

    globalThis.document = {
        querySelector() {
            return { getAttribute: () => 'csrf-initial' };
        },
        addEventListener() {},
        body: {
            addEventListener(name, callback) {
                bodyListeners.set(name, callback);
            },
        },
    };
    globalThis.window = { addEventListener() {} };
    globalThis.location = { href: 'https://admin.example.test/admin/customers', origin: 'https://admin.example.test' };
    const Alpine = {
        store(name, value) {
            if (value !== undefined) stores.set(name, value);
            return stores.get(name);
        },
    };

    const tokenFor = action => {
        const headers = {};
        bodyListeners.get('htmx:before:request')({ detail: { ctx: { request: { headers, action } } } });
        return headers['X-CSRF-Token'];
    };

    try {
        registerSecurity(Alpine);
        assert.equal(tokenFor('/admin/customers/form/action'), 'csrf-initial');
        assert.equal(tokenFor('https://admin.example.test/admin/x'), 'csrf-initial');
        assert.equal(tokenFor('https://other.example/collect'), undefined);
        assert.equal(tokenFor('//other.example/collect'), undefined);
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
        globalThis.location = previousLocation;
    }
});

// Logout left each table's saved search, filters and sorts for the next
// person on the browser; the handler only swept htmx session keys, which
// htmx 4 no longer writes.
test('logout clears the saved table states and nothing else', () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const bodyListeners = new Map();
    const documentListeners = new Map();
    const values = new Map([
        ['iridium:ir-table-state:cities', '{"version":1}'],
        ['iridium:ir-table-state:orders-7', '{"version":1}'],
        ['navLayout', '{"lastDesktopState":"mini"}'],
        ['theme', 'dark'],
    ]);
    const storage = {
        get length() { return values.size; },
        key: index => [...values.keys()][index] ?? null,
        removeItem: key => values.delete(key),
    };
    globalThis.document = {
        querySelector: () => null,
        addEventListener(name, callback) { documentListeners.set(name, callback); },
        body: { addEventListener(name, callback) { bodyListeners.set(name, callback); } },
    };
    globalThis.window = { addEventListener() {}, localStorage: storage };

    try {
        registerSecurity({ store() { return {}; } });
        bodyListeners.get('ClearHTMXSession')({});
        assert.deepEqual([...values.keys()], ['navLayout', 'theme']);

        // htmx reports the answer on document once what asked for it, such
        // as an item of a menu that has closed, has left the page.
        values.set('iridium:ir-table-state:cities', '{"version":1}');
        documentListeners.get('ClearHTMXSession')({ target: document });
        assert.deepEqual([...values.keys()], ['navLayout', 'theme']);
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
    }
});

// A full page load after someone signs in or out elsewhere (on a site Iridium
// shares its sign-in with) carries no ClearHTMXSession. The page names its
// user; table states saved for someone else go, and states saved before an
// owner was recorded are kept.
test('a page for another user clears the saved table states', () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const values = new Map();
    const storage = {
        get length() { return values.size; },
        key: index => [...values.keys()][index] ?? null,
        getItem: key => values.get(key) ?? null,
        setItem: (key, value) => values.set(key, String(value)),
        removeItem: key => values.delete(key),
    };
    let owner = 'mark-a';
    globalThis.document = {
        querySelector: selector => selector === 'meta[name="iridium-owner"]'
            ? { getAttribute: () => owner }
            : null,
        addEventListener() {},
        body: { addEventListener() {} },
    };
    globalThis.window = { addEventListener() {}, localStorage: storage };
    const load = () => registerSecurity({ store() { return {}; } });

    try {
        values.set('iridium:ir-table-state:cities', '{"version":1}');
        load();
        assert.equal(values.get('iridium:ir-table-state:cities'), '{"version":1}', 'states from before an owner was recorded are kept');
        assert.equal(values.get('iridium:ir-table-state-owner'), 'mark-a');

        load();
        assert.ok(values.has('iridium:ir-table-state:cities'), 'the same user keeps their states');

        owner = '';
        values.set('theme', 'dark');
        load();
        assert.ok(!values.has('iridium:ir-table-state:cities'), 'a guest does not see the last user\'s states');
        assert.equal(values.get('theme'), 'dark');
        assert.equal(values.get('iridium:ir-table-state-owner'), '');
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
    }
});

// Local storage is the origin's, so two apps on one, such as an admin panel
// and a portal behind one proxy, share it. Each page gives its app's cookie
// prefix, which names the table states it saves: neither app reads the
// other's, or clears them as another user's.
test('two apps on one origin keep their saved table states apart', () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const values = new Map([
        ['iridium:table-state:orders', '{"version":1}'],
        ['iridium:table-state-owner', 'mark-of-either'],
        ['theme', 'dark'],
    ]);
    const storage = {
        get length() { return values.size; },
        key: index => [...values.keys()][index] ?? null,
        getItem: key => values.get(key) ?? null,
        setItem: (key, value) => values.set(key, String(value)),
        removeItem: key => values.delete(key),
    };
    const bodyListeners = new Map();
    let app;
    const open = (prefix, owner) => {
        app = { 'meta[name="iridium-app"]': prefix, 'meta[name="iridium-owner"]': owner };
        registerSecurity({ store() { return {}; } });
    };
    globalThis.document = {
        querySelector: selector => Object.hasOwn(app, selector) ? { getAttribute: () => app[selector] } : null,
        addEventListener() {},
        body: { addEventListener(name, callback) { bodyListeners.set(name, callback); } },
    };
    globalThis.window = { addEventListener() {}, localStorage: storage };

    try {
        // What the apps shared is nobody's, and goes.
        open('admin-', 'admin-mark');
        assert.deepEqual([...values.keys()], ['theme', 'iridium:admin-table-state-owner']);
        values.set(tableStateKey('orders'), 'the admin\'s search');

        open('portal-', 'portal-mark');
        assert.equal(storage.getItem(tableStateKey('orders')), null, 'the portal reads the admin panel\'s state');
        values.set(tableStateKey('orders'), 'the portal\'s search');

        open('admin-', 'admin-mark');
        assert.equal(storage.getItem(tableStateKey('orders')), 'the admin\'s search');
        bodyListeners.get('ClearHTMXSession')({});
        assert.deepEqual([...values.keys()].sort(), ['iridium:portal-table-state-owner', 'iridium:portal-table-state:orders', 'theme']);
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
    }
});

// A table polled every two seconds kept its page's session alive for as long
// as the page stayed open, whether or not anybody was there: the server took
// each poll for something the person did.
test('a request the page makes by itself says so', () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const previousLocation = globalThis.location;
    const previousNow = Date.now;
    const bodyListeners = new Map();
    const windowListeners = new Map();
    let now = 1_000_000;
    Date.now = () => now;
    globalThis.document = {
        querySelector: () => null,
        addEventListener() {},
        body: { addEventListener(name, callback) { bodyListeners.set(name, callback); } },
    };
    globalThis.window = {
        addEventListener(name, callback, options) { windowListeners.set(name, { callback, options }); },
    };
    globalThis.location = { href: 'https://admin.example.test/admin/orders', origin: 'https://admin.example.test' };

    const isMarked = (action = '/admin/orders/table/data', sourceEvent = undefined) => {
        const headers = {};
        bodyListeners.get('htmx:before:request')({ detail: { ctx: { sourceEvent, request: { headers, action } } } });
        return headers['X-Iridium-Background'] === 'true';
    };
    const person = (name, isTrusted = true) => windowListeners.get(name).callback({ type: name, isTrusted });

    try {
        registerSecurity({ store() { return {}; } });
        assert.equal(isMarked(), true, 'a poll on a page nobody has touched');

        for (const name of ['pointerdown', 'click', 'keydown', 'input', 'change', 'wheel', 'drop', 'popstate']) {
            now += 60_000;
            assert.equal(isMarked(), true, `a poll a minute before ${name}`);
            person(name);
            assert.equal(isMarked(), false, `the request ${name} makes`);
            now += 4_000;
            assert.equal(isMarked(), false, `a request 4 seconds after ${name}`);
            now += 2_000;
            assert.equal(isMarked(), true, `a poll 6 seconds after ${name}`);
            assert.equal(windowListeners.get(name).options?.capture, true, `${name} counts when a component stops it`);
        }

        now += 60_000;
        person('input', false);
        assert.equal(isMarked(), true, 'an event a script dispatches is not the person');
        assert.equal(isMarked('https://other.example/collect'), false, 'another site is not told');

        person('click');
        assert.equal(isMarked(), false);
        assert.equal(isMarked(undefined, { detail: { sse: true } }), true, 'a live refresh is never the person');
    } finally {
        Date.now = previousNow;
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
        globalThis.location = previousLocation;
    }
});

// The page took the token of whoever came after its user, so the first save
// was refused even once that user had signed in again.
test('a page keeps its token when its user is gone, until the person acts', () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const bodyListeners = new Map();
    const stores = new Map();
    globalThis.document = {
        querySelector: selector => selector === 'meta[name="csrf-token"]' ? { getAttribute: () => 'ada' } : null,
        addEventListener() {},
        body: { addEventListener(name, callback) { bodyListeners.set(name, callback); } },
    };
    globalThis.window = { addEventListener() {} };
    const answered = (sourceEvent, status, headers = {}) => bodyListeners.get('htmx:after:request')({
        detail: {
            ctx: {
                sourceEvent,
                request: { headers: { 'X-CSRF-Token': 'ada' } },
                response: { status, headers: new Headers({ 'X-CSRF-Token': 'guest', ...headers }) },
            },
        },
    });

    try {
        registerSecurity({
            store(name, value) {
                if (value !== undefined) stores.set(name, value);
                return stores.get(name);
            },
        });
        answered({ type: 'sync-order-form', detail: { sse: true, resync: true } }, 403);
        assert.equal(stores.get('security').csrf, 'ada');
        answered({ type: 'submit' }, 200, { 'HX-Redirect': '/login', 'X-Iridium-Sign-In': 'true' });
        assert.equal(stores.get('security').csrf, 'ada', 'the page may stay for its user to sign in again');
        answered({ type: 'submit' }, 403);
        assert.equal(stores.get('security').csrf, 'guest');
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
    }
});
