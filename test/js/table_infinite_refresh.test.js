import test from 'node:test';
import assert from 'node:assert/strict';

import createTable from '../../static/js/components/table.js';

test('background refresh sends loaded depth and captures the viewport', async () => {
    const previousHtmx = globalThis.htmx;
    let request;
    globalThis.htmx = {
        ajax(method, url, options) {
            request = { method, url, options };
            return Promise.resolve();
        },
    };

    try {
        const table = createTable();
        table.isInfinite = true;
        table.feId = 'events';
        table.basePath = '/events/';
        table.infinitePageWindow = () => ({ from: 2, through: 4 });
        table.$nextTick = callback => callback();
        table.getServerParams = () => ({ per_page: 10 });
        table.captureInfiniteViewport = () => ({ rowId: '42' });
        let layoutFrozen = false;
        table.freezeLiveColumnLayout = () => { layoutFrozen = true; };
        table.syncRows = () => {};
        table.applyColumnWidths = () => {};
        table.updateInfiniteTableHeight = () => {};
        table.flashLiveUpdateIndicator = () => {};

        table.refreshInBackground();
        await Promise.resolve();

        assert.equal(request.url, '/events/table/row');
        assert.equal(request.options.target, '#table-body-events');
        assert.equal(request.options.source, '#table-body-events');
        assert.equal(request.options.swap, 'morph');
        assert.equal(request.options.values.live_refresh, 'true');
        assert.equal(request.options.values.loaded_from_page, 2);
        assert.equal(request.options.values.loaded_through_page, 4);
        assert.deepEqual(table.pendingViewportRestore, { rowId: '42' });
        assert.equal(layoutFrozen, true);
    } finally {
        globalThis.htmx = previousHtmx;
    }
});

test('ordinary table updates replace the complete data region', async () => {
    const previousHtmx = globalThis.htmx;
    let request;
    globalThis.htmx = {
        ajax(method, url, options) {
            request = { method, url, options };
            return Promise.resolve();
        },
    };

    try {
        const table = createTable();
        table.isInfinite = false;
        table.loading = true;
        table.shouldShowSkeleton = true;
        table.feId = 'events';
        table.basePath = '/events/';
        table.$nextTick = callback => callback();
        table.getServerParams = () => ({ per_page: 25 });
        table.syncRows = () => {};
        table.applyColumnWidths = () => {};
        table.updateInfiniteTableHeight = () => {};

        table.triggerTableUpdate();
        await Promise.resolve();

        assert.equal(request.url, '/events/table/data');
        assert.equal(request.options.target, '#table-content-events');
        assert.equal(request.options.source, '#table-content-events');
        assert.equal(request.options.swap, 'outerHTML');
        assert.equal(request.options.values.live_refresh, undefined);
        assert.equal(table.loading, false);
        assert.equal(table.shouldShowSkeleton, false);
    } finally {
        globalThis.htmx = previousHtmx;
    }
});

test('infinite row requests include sentinel values without changing the HTMX source', async () => {
    const previousHtmx = globalThis.htmx;
    const previousObserver = globalThis.IntersectionObserver;
    const previousDocument = globalThis.document;
    let request;
    let observeCallback;
    let sentinel;
    globalThis.htmx = {
        values(element, method) {
            assert.equal(element, sentinel);
            assert.equal(method, 'get');
            return { csv_file: 'upload-uuid' };
        },
        ajax(method, url, options) {
            request = { method, url, options };
            return Promise.resolve();
        },
    };
    globalThis.IntersectionObserver = class {
        constructor(callback) { observeCallback = callback; }
        observe() {}
        disconnect() {}
    };
    globalThis.document = { getElementById: () => null };

    try {
        sentinel = {
            dataset: {},
            setAttribute(name, value) { this.dataset[name] = value; },
        };
        const table = createTable();
        table._infiniteObservers = [];
        table.$refs = {};
        table.getServerParams = () => ({ per_page: 25 });
        table.$nextTick = callback => callback();
        table.syncRows = () => {};
        table.applyColumnWidths = () => {};
        table.updateInfiniteTableHeight = () => {};

        table.initInfiniteRow(sentinel, '25', 2, '/events/table/row');
        observeCallback([{ isIntersecting: true }]);
        await Promise.resolve();

        assert.equal(request.options.source, undefined);
        assert.equal(request.options.target, sentinel);
        assert.equal(request.options.swap, 'afterend');
        assert.deepEqual(request.options.values, { csv_file: 'upload-uuid' });
    } finally {
        globalThis.htmx = previousHtmx;
        globalThis.IntersectionObserver = previousObserver;
        globalThis.document = previousDocument;
    }
});

test('switching from infinite to paginated clears stale runtime state', () => {
    const table = createTable();
    table.isInfinite = true;
    table.shouldShowSkeleton = true;
    table.loading = true;
    table.backgroundRefreshInFlight = true;
    table.backgroundRefreshQueued = true;
    table.loadedThroughPage = 5;
    table.infiniteTableHeight = 600;
    table.$el = {
        dataset: {
            tableConfig: JSON.stringify({ infinite: false }),
        },
    };

    table.syncRuntimeConfigFromDOM();

    assert.equal(table.isInfinite, false);
    assert.equal(table.shouldShowSkeleton, false);
    assert.equal(table.loading, false);
    assert.equal(table.backgroundRefreshInFlight, false);
    assert.equal(table.backgroundRefreshQueued, false);
    assert.equal(table.loadedThroughPage, 1);
    assert.equal(table.infiniteTableHeight, null);
});

test('persisted infinite tables restore their user-selected height', () => {
    const previousLocalStorage = Object.getOwnPropertyDescriptor(globalThis, 'localStorage');
    const storage = new Map();
    Object.defineProperty(globalThis, 'localStorage', {
        configurable: true,
        value: {
            getItem(key) { return storage.get(key) ?? null; },
            setItem(key, value) { storage.set(key, value); },
            removeItem(key) { storage.delete(key); },
        },
    });

    try {
        const table = createTable();
        table.persistLocal = true;
        table.feId = 'events';
        table.isInfinite = true;
        table.infiniteTableHeight = 640;
        table.infiniteTableUserHeight = true;
        table.persistStateToLocalStorage();

        const restored = createTable();
        restored.feId = 'events';
        restored.isInfinite = true;

        assert.equal(restored.restoreInfiniteTableHeightFromLocalStorage(), true);
        assert.equal(restored.infiniteTableHeight, 640);
        assert.equal(restored.infiniteTableUserHeight, true);
    } finally {
        if (previousLocalStorage) Object.defineProperty(globalThis, 'localStorage', previousLocalStorage);
        else delete globalThis.localStorage;
    }
});

test('paginated tables ignore persisted infinite table heights', () => {
    const previousLocalStorage = Object.getOwnPropertyDescriptor(globalThis, 'localStorage');
    Object.defineProperty(globalThis, 'localStorage', {
        configurable: true,
        value: {
            getItem() {
                return JSON.stringify({ version: 1, state: { infiniteTableHeight: 640 } });
            },
        },
    });

    try {
        const table = createTable();
        table.feId = 'events';

        assert.equal(table.restoreInfiniteTableHeightFromLocalStorage(), false);
        assert.equal(table.infiniteTableHeight, null);
        assert.equal(table.infiniteTableUserHeight, false);
    } finally {
        if (previousLocalStorage) Object.defineProperty(globalThis, 'localStorage', previousLocalStorage);
        else delete globalThis.localStorage;
    }
});

test('paused live updates queue one refresh until resumed', () => {
    const table = createTable();
    table.liveUpdatesEnabled = false;
    let refreshes = 0;
    table.triggerTableUpdate = () => { refreshes++; };

    table.refreshInBackground();

    assert.equal(refreshes, 0);
    assert.equal(table.liveUpdatePending, true);

    table.toggleLiveUpdates();

    assert.equal(table.liveUpdatesEnabled, true);
    assert.equal(table.liveUpdatePending, false);
    assert.equal(table.backgroundRefreshInFlight, true);
    assert.equal(refreshes, 1);
});

test('SSE table syncs are accepted only by live tables', () => {
    const table = createTable();
    let refreshes = 0;
    table.refreshInBackground = () => { refreshes++; };

    table.handleLiveSync();
    assert.equal(refreshes, 0);

    table.isLive = true;
    table.handleLiveSync();
    assert.equal(refreshes, 1);

    table.isLive = false;
    table.handleRefreshTable({ detail: { sse: true } });
    assert.equal(refreshes, 1);

    table.handleRefreshTable({ detail: {} });
    assert.equal(refreshes, 2);
});

test('destroy removes stale window listeners before a table is mounted again', () => {
    const previousWindow = globalThis.window;
    const listeners = new Map();
    globalThis.window = {
        addEventListener(name, handler) {
            if (!listeners.has(name)) listeners.set(name, new Set());
            listeners.get(name).add(handler);
        },
        removeEventListener(name, handler) {
            listeners.get(name)?.delete(handler);
        },
        clearInterval() {},
        clearTimeout() {},
    };

    try {
        let refreshes = 0;
        const firstTable = createTable();
        firstTable.addWindowListener('sync-events', () => { refreshes++; });
        firstTable.destroy();

        const secondTable = createTable();
        secondTable.addWindowListener('sync-events', () => { refreshes++; });
        listeners.get('sync-events').forEach(handler => handler());

        assert.equal(refreshes, 1);
        assert.equal(listeners.get('sync-events').size, 1);
    } finally {
        globalThis.window = previousWindow;
    }
});

test('overlapping background events coalesce into one follow-up refresh', () => {
    const table = createTable();
    table.isInfinite = true;
    table.liveRefreshThrottleMs = 0;
    table.$nextTick = callback => callback();
    let refreshes = 0;
    table.triggerTableUpdate = () => { refreshes++; };

    table.refreshInBackground();
    table.refreshInBackground();

    assert.equal(refreshes, 1);
    assert.equal(table.backgroundRefreshQueued, true);

    table.finishBackgroundRefresh();

    assert.equal(refreshes, 2);
    assert.equal(table.backgroundRefreshInFlight, true);
    assert.equal(table.backgroundRefreshQueued, false);
});

test('live refresh bursts are throttled into one trailing request', () => {
    const previousWindow = globalThis.window;
    const previousNow = Date.now;
    let now = 1100;
    let scheduled;
    globalThis.window = {
        setTimeout(callback, delay) {
            scheduled = { callback, delay };
            return 1;
        },
    };
    Date.now = () => now;

    try {
        const table = createTable();
        table.lastLiveRefreshAt = 1000;
        table.liveRefreshThrottleMs = 400;
        let refreshes = 0;
        table.triggerTableUpdate = () => { refreshes++; };

        table.refreshInBackground();
        table.refreshInBackground();

        assert.equal(refreshes, 0);
        assert.equal(scheduled.delay, 300);

        now = 1400;
        scheduled.callback();

        assert.equal(refreshes, 1);
        assert.equal(table.backgroundRefreshInFlight, true);
    } finally {
        Date.now = previousNow;
        globalThis.window = previousWindow;
    }
});

test('viewport restoration keeps the same row at the same visual offset', () => {
    const oldAnchor = {
        dataset: { rowId: '42' },
        getBoundingClientRect: () => ({ top: 150, bottom: 194 }),
    };
    const oldWrapper = {
        scrollTop: 320,
        scrollLeft: 18,
        getBoundingClientRect: () => ({ top: 100, bottom: 500 }),
        querySelectorAll: () => [oldAnchor],
    };

    const table = createTable();
    table.$refs = { tableScrollWrapper: oldWrapper };
    const snapshot = table.captureInfiniteViewport();
    assert.deepEqual(snapshot, {
        rowId: '42',
        rowOffset: 50,
        scrollTop: 320,
        scrollLeft: 18,
    });

    const newAnchor = {
        dataset: { rowId: '42' },
        getBoundingClientRect: () => ({ top: 270, bottom: 314 }),
    };
    const newWrapper = {
        scrollTop: 0,
        scrollLeft: 0,
        scrollHeight: 1200,
        clientHeight: 400,
        getBoundingClientRect: () => ({ top: 100, bottom: 500 }),
        querySelectorAll: () => [newAnchor],
    };
    table.$refs = { tableScrollWrapper: newWrapper };
    table.pendingViewportRestore = snapshot;

    table.restoreInfiniteViewport();

    assert.equal(newWrapper.scrollTop, 120);
    assert.equal(newWrapper.scrollLeft, 18);
    assert.equal(table.pendingViewportRestore, null);
});

test('viewport restoration safely clamps when the anchor row disappeared', () => {
    const wrapper = {
        scrollTop: 0,
        scrollLeft: 0,
        scrollHeight: 700,
        clientHeight: 400,
        querySelectorAll: () => [],
    };
    const table = createTable();
    table.$refs = { tableScrollWrapper: wrapper };
    table.pendingViewportRestore = {
        rowId: 'removed',
        rowOffset: 20,
        scrollTop: 450,
        scrollLeft: 12,
    };

    table.restoreInfiniteViewport();

    assert.equal(wrapper.scrollTop, 300);
    assert.equal(wrapper.scrollLeft, 12);
});

test('infinite tables retain only the configured page window', () => {
    const previousDocument = globalThis.document;
    let rows = [1, 2, 3].flatMap(page => [1, 2].map(index => ({
        dataset: { rowId: `${page}-${index}`, infinitePage: String(page) },
        remove() { rows = rows.filter(row => row !== this); },
    })));
    globalThis.document = { getElementById: () => null };

    try {
        const table = createTable();
        table.feId = 'events';
        table.infiniteWindowMaxPages = 2;
        table.tableRoot = { querySelectorAll: () => rows };
        table.captureInfiniteViewport = () => ({ rowId: '3-1' });
        let restored;
        table.restoreInfiniteViewportSnapshot = snapshot => { restored = snapshot; };

        assert.equal(table.trimInfiniteWindow('start'), true);
        assert.deepEqual(rows.map(row => row.dataset.infinitePage), ['2', '2', '3', '3']);
        assert.equal(table.loadedFromPage, 2);
        assert.equal(table.loadedThroughPage, 3);
        assert.deepEqual(restored, { rowId: '3-1' });
    } finally {
        globalThis.document = previousDocument;
    }
});

test('scrolling backwards rebuilds the forward sentinel at the retained boundary', () => {
    const boundary = {
        dataset: { rowId: '40', infinitePage: '4' },
        setAttribute(name) { this.attributes.add(name); },
        removeAttribute(name) { this.attributes.delete(name); },
        attributes: new Set(['data-infinite-triggered']),
    };
    const table = createTable();
    table.basePath = '/events/';
    table.tableRoot = { querySelectorAll: () => [boundary] };

    table.rearmInfiniteNextBoundary();

    assert.equal(boundary.attributes.has('data-infinite-trigger'), true);
    assert.equal(boundary.attributes.has('data-infinite-triggered'), false);
    assert.equal(boundary.dataset.nextPage, '5');
    assert.equal(boundary.dataset.infiniteUrl, '/events/table/row');
});
