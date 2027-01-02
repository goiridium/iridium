import test from 'node:test';
import assert from 'node:assert/strict';

import createTable from '../../static/js/components/table.js';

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
        assert.equal(request.options.push, 'false');
        assert.equal(request.options.values.live_refresh, undefined);
        assert.equal(table.loading, false);
        assert.equal(table.shouldShowSkeleton, false);
    } finally {
        globalThis.htmx = previousHtmx;
    }
});

test('filter changes coalesce behind an active table reload and use the latest state', async () => {
    const previousHtmx = globalThis.htmx;
    const requests = [];
    globalThis.htmx = {
        ajax(method, url, options) {
            let resolve;
            const promise = new Promise(done => { resolve = done; });
            requests.push({ method, url, options, resolve });
            return promise;
        },
    };

    try {
        const table = createTable();
        table.isInfinite = true;
        table.feId = 'channels';
        table.basePath = '/channels/';
        table.$nextTick = callback => callback();
        table.updateBrowserURL = () => {};
        table.reconcileTable = () => {};
        table.resumeQueuedBackgroundRefresh = () => false;

        table.setFilter('HeadEnds', 'edmonton');
        table.setFilter('HeadEnds', 'red-deer');
        table.setFilter('HeadEnds', 'kamloops');

        assert.equal(requests.length, 1);
        assert.equal(requests[0].options.values['filter[HeadEnds]'], 'edmonton');
        assert.equal(table.tableReloadQueued, true);

        requests[0].resolve();
        await Promise.resolve();
        await Promise.resolve();

        assert.equal(requests.length, 2);
        assert.equal(requests[1].options.values['filter[HeadEnds]'], 'kamloops');
        assert.equal(table.tableReloadQueued, false);
        assert.equal(table.tableReloadInFlight, true);

        requests[1].resolve();
        await Promise.resolve();
        await Promise.resolve();

        assert.equal(table.tableReloadInFlight, false);
    } finally {
        globalThis.htmx = previousHtmx;
    }
});

test('a filter reload waits for an active live refresh and then replaces page one', () => {
    const previousHtmx = globalThis.htmx;
    let request;
    globalThis.htmx = {
        ajax(method, url, options) {
            request = { method, url, options };
            return new Promise(() => {});
        },
    };

    try {
        const table = createTable();
        table.isInfinite = true;
        table.feId = 'channels';
        table.basePath = '/channels/';
        table.backgroundRefreshInFlight = true;
        table.$nextTick = callback => callback();
        table.updateBrowserURL = () => {};

        table.setFilter('HeadEnds', 'red-deer');

        assert.equal(request, undefined);
        assert.equal(table.tableReloadQueued, true);

        table.finishBackgroundRefresh();

        assert.equal(request.url, '/channels/table/data');
        assert.equal(request.options.target, '#table-content-channels');
        assert.equal(request.options.values['filter[HeadEnds]'], 'red-deer');
        assert.equal(table.tableReloadInFlight, true);
    } finally {
        globalThis.htmx = previousHtmx;
    }
});

test('table reload requests defer the skeleton behind the loading delay', () => {
    const table = createTable();
    table.feId = 'events';
    let loadingStarts = 0;
    table.startLoading = () => { loadingStarts++; };
    const trigger = {
        id: 'table-content-events',
        hasAttribute: () => false,
        closest: () => null,
    };

    table.handleTableBeforeRequest({ detail: { ctx: { sourceElement: trigger } } });

    assert.equal(loadingStarts, 1);
    assert.equal(table.shouldShowSkeleton, false);
});

test('startLoading reveals the skeleton only after the delay elapses', () => {
    const previousSetTimeout = globalThis.setTimeout;
    const previousClearTimeout = globalThis.clearTimeout;
    let fireDelay;
    globalThis.setTimeout = callback => {
        fireDelay = callback;
        return 1;
    };
    globalThis.clearTimeout = () => {};

    try {
        const table = createTable();
        table.startLoading();

        assert.equal(table.loading, false);
        assert.equal(table.shouldShowSkeleton, false);

        fireDelay();

        assert.equal(table.loading, true);
        assert.equal(table.shouldShowSkeleton, true);
    } finally {
        globalThis.setTimeout = previousSetTimeout;
        globalThis.clearTimeout = previousClearTimeout;
    }
});

test('header action HTMX requests do not start table loading state', () => {
    const table = createTable();
    table.feId = 'events';
    let loadingStarts = 0;
    table.startLoading = () => { loadingStarts++; };
    const headerActionTrigger = {
        id: 'test-action',
        hasAttribute: () => false,
        closest: selector => selector === '.ir-table-topbar' ? {} : null,
    };

    table.handleTableBeforeRequest({ detail: { ctx: { sourceElement: headerActionTrigger } } });

    assert.equal(table.shouldShowSkeleton, false);
    assert.equal(loadingStarts, 0);
});

test('unrelated HTMX swaps do not stop an active infinite-row loader', () => {
    const table = createTable();
    table.feId = 'events';
    table.loading = true;
    table.infiniteRequestInFlight = true;

    table.handleTableAfterSwap({ detail: { ctx: { target: { id: 'event-modal' } } } });

    assert.equal(table.loading, true);
    assert.equal(table.infiniteRequestInFlight, true);
});

test('live refresh waits for an active infinite page request', () => {
    const table = createTable();
    table.isInfinite = true;
    table.infiniteRequestInFlight = true;
    let refreshes = 0;
    table.triggerTableUpdate = () => { refreshes++; };

    table.refreshInBackground();

    assert.equal(refreshes, 0);
    assert.equal(table.backgroundRefreshInFlight, false);
    assert.equal(table.backgroundRefreshQueued, true);
});

test('older table responses are rejected before they can swap', () => {
    const table = createTable();
    table.tableRequestGeneration = 3;
    let prevented = false;
    const detail = {
        ctx: {
            response: { headers: new Headers({ 'X-Iridium-Table-Generation': '2' }) },
        },
    };

    table.handleTableBeforeSwap({ detail, preventDefault() { prevented = true; } });

    assert.equal(prevented, true);
    assert.equal(table.consumeRejectedTableGeneration(2), true);
});

test('the newest table response is allowed to swap', () => {
    const table = createTable();
    table.tableRequestGeneration = 3;
    const detail = {
        ctx: {
            response: { headers: new Headers({ 'X-Iridium-Table-Generation': '3' }) },
        },
    };
    let prevented = false;

    table.handleTableBeforeSwap({ detail, preventDefault() { prevented = true; } });

    assert.equal(prevented, false);
    assert.equal(table.latestAppliedTableGeneration, 3);
});

test('compound sort priority is sent explicitly', () => {
    const table = createTable();
    table.sorts = { StartsAt: 'desc', Status: 'asc' };

    const params = table.getServerParams();

    assert.equal(params['sort[StartsAt]'], 'desc');
    assert.equal(params['sort[Status]'], 'asc');
    assert.equal(params.sort_order, 'StartsAt,Status');
});

test('single-sort mode replaces the previous column sort', () => {
    const table = createTable();
    table.multiSort = false;

    table.toggleSort('StartsAt');
    table.toggleSort('Status');

    assert.deepEqual(table.sorts, { Status: 'asc' });
    assert.equal(table.getServerParams()['sort[StartsAt]'], undefined);
    assert.equal(table.getServerParams()['sort[Status]'], 'asc');

    table.toggleSort('Status');
    assert.deepEqual(table.sorts, { Status: 'desc' });
    table.toggleSort('Status');
    assert.deepEqual(table.sorts, {});
});

test('single-sort mode keeps the first priority when existing state has multiple sorts', () => {
    const table = createTable();
    table.multiSort = false;
    table.sorts = { StartsAt: 'desc', Status: 'asc' };

    const params = table.getServerParams();

    assert.equal(params['sort[StartsAt]'], 'desc');
    assert.equal(params['sort[Status]'], undefined);
    assert.equal(params.sort_order, 'StartsAt');
});

test('managed table settle ignores unrelated HTMX swaps', () => {
    const table = createTable();
    const managedTarget = {};
    table._managedTableSettleTarget = managedTarget;

    assert.equal(table.consumeManagedTableSettle({}), false);
    assert.equal(table._managedTableSettleTarget, managedTarget);
    assert.equal(table.consumeManagedTableSettle(managedTarget), true);
    assert.equal(table._managedTableSettleTarget, null);
});

test('automatic infinite table height remains stable after initial measurement', () => {
    const table = createTable();
    table.isInfinite = true;
    table.infiniteTableHeight = 442;
    table.$refs = {};
    table.$nextTick = () => assert.fail('existing height should not be measured again');

    table.updateInfiniteTableHeight();

    assert.equal(table.infiniteTableHeight, 442);
});

test('automatic infinite table height schedules only one initial measurement', async () => {
    const table = createTable();
    table.isInfinite = true;
    let measurements = 0;
    table.measureInfiniteTableHeight = () => { measurements++; };

    table.updateInfiniteTableHeight();
    table.updateInfiniteTableHeight();
    assert.equal(table.infiniteTableHeightMeasurementPending, true);
    await Promise.resolve();

    assert.equal(measurements, 1);
});

function infiniteWrapper({ visible = true, headerHeight = 40, rowHeight = 30, rowCount = 15, rowHeights = null, emptyRowHeight = 0, scrollbarHeight = 0 } = {}) {
    const rect = height => ({ getBoundingClientRect: () => ({ height: visible ? height : 0 }) });
    const rows = (rowHeights ?? Array(rowCount).fill(rowHeight)).map(rect);
    return {
        offsetHeight: 500,
        clientHeight: 500 - scrollbarHeight,
        getClientRects: () => (visible ? [{}] : []),
        querySelector: selector => {
            if (selector === 'thead') return rect(headerHeight);
            return selector === '.ir-table-empty-row' && emptyRowHeight ? rect(emptyRowHeight) : null;
        },
        querySelectorAll: () => rows,
    };
}

test('automatic infinite table height is measured before the browser paints', async () => {
    const table = createTable();
    table.isInfinite = true;
    table.perPage = 10;
    table.$refs = { tableScrollWrapper: infiniteWrapper() };
    // Alpine's $nextTick waits for a timer, which lets the uncapped table paint.
    table.$nextTick = () => assert.fail('a visible table should not wait for a timer');

    table.updateInfiniteTableHeight();
    await Promise.resolve();

    assert.equal(table.infiniteTableHeight, 40 + 30 * 10 + 2);
    assert.equal(table.infiniteTableHeightMeasurementPending, false);
});

test('automatic infinite table height fits rows of different heights', async () => {
    // Only some rows have a button, which makes them taller; the first has none.
    const heightFor = async rowHeights => {
        const table = createTable();
        table.isInfinite = true;
        table.perPage = 10;
        table.$refs = { tableScrollWrapper: infiniteWrapper({ rowHeights }) };
        table.updateInfiniteTableHeight();
        await Promise.resolve();
        return table.infiniteTableHeight;
    };

    assert.equal(await heightFor([37, 37, 53, 37, 52.5]), Math.ceil(40 + 216.5 + 2));
    // Only the first ten rows are shown; the rest wait below the edge.
    assert.equal(await heightFor([37, 53, 37, 53, 37, 53, 37, 53, 37, 53, 200, 200]), 40 + 450 + 2);
});

test('automatic infinite table height leaves room for a horizontal scrollbar', async () => {
    const heightFor = async options => {
        const table = createTable();
        table.isInfinite = true;
        table.perPage = 10;
        table.$refs = { tableScrollWrapper: infiniteWrapper({ ...options, scrollbarHeight: 11 }) };
        table.updateInfiniteTableHeight();
        await Promise.resolve();
        return table.infiniteTableHeight;
    };

    assert.equal(await heightFor({ rowCount: 5 }), 40 + 30 * 5 + 11 + 2);
    assert.equal(await heightFor({ rowCount: 0, emptyRowHeight: 116 }), 40 + 116 + 11);
});

test('an infinite table that never lays out gets an estimated height', async () => {
    const table = createTable();
    table.isInfinite = true;
    table.perPage = 10;
    table.$refs = { tableScrollWrapper: infiniteWrapper({ visible: false, rowCount: 5 }) };
    table.$nextTick = callback => callback();

    table.updateInfiniteTableHeight();
    await Promise.resolve();

    assert.equal(table.infiniteTableHeight, 40 + 44 * 5 + 2);
});

test('a hidden infinite table waits one tick for layout before measuring', async () => {
    const table = createTable();
    table.isInfinite = true;
    table.perPage = 10;
    const wrapper = infiniteWrapper({ visible: false });
    table.$refs = { tableScrollWrapper: wrapper };
    let waitForLayout = null;
    table.$nextTick = callback => { waitForLayout = callback; };

    table.updateInfiniteTableHeight();
    await Promise.resolve();
    assert.equal(table.infiniteTableHeight, null);
    assert.equal(table.infiniteTableHeightMeasurementPending, true);

    Object.assign(wrapper, infiniteWrapper());
    waitForLayout();

    assert.equal(table.infiniteTableHeight, 40 + 30 * 10 + 2);
    assert.equal(table.infiniteTableHeightMeasurementPending, false);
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

test('a refresh that names a table is for that table alone', () => {
    const table = createTable();
    table.feId = 'people';
    let refreshes = 0;
    table.refreshInBackground = () => { refreshes++; };

    table.handleRefreshTable({ detail: { table: 'orders' } });
    assert.equal(refreshes, 0);

    table.handleRefreshTable({ detail: { table: 'people' } });
    assert.equal(refreshes, 1);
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

test('destroy removes listeners attached to the stable table root', () => {
    const listeners = new Map();
    const table = createTable();
    table.$el = {
        addEventListener(name, handler) { listeners.set(name, handler); },
        removeEventListener(name, handler) {
            if (listeners.get(name) === handler) listeners.delete(name);
        },
    };

    table.addRootListener('htmx:after:swap', () => {});
    table.destroy();

    assert.equal(listeners.size, 0);
    assert.deepEqual(table._rootListeners, []);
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

// It waited for as long as the clock had been set back, showing old rows.
test('a live refresh does not wait for a clock that was set back', () => {
    const table = createTable();
    table.lastLiveRefreshAt = Date.now() + 3_600_000;
    let refreshes = 0;
    table.triggerTableUpdate = () => { refreshes++; };

    table.refreshInBackground();

    assert.equal(refreshes, 1);
    assert.ok(table.lastLiveRefreshAt <= Date.now(), 'the next one counts from this one');
});

function initPersistedTable(persistedState) {
    const previousLocalStorage = Object.getOwnPropertyDescriptor(globalThis, 'localStorage');
    const previousWindow = globalThis.window;
    Object.defineProperty(globalThis, 'localStorage', {
        configurable: true,
        value: {
            getItem() { return JSON.stringify({ version: 1, state: persistedState }); },
            setItem() {},
            removeItem() {},
        },
    });
    globalThis.window = {
        location: { pathname: '/events', search: '' },
        history: { replaceState() {} },
        addEventListener() {},
        removeEventListener() {},
    };

    try {
        const table = createTable();
        table.$el = {
            dataset: {
                tableConfig: JSON.stringify({
                    feid: 'events',
                    basePath: '/events',
                    infinite: true,
                    persistLocal: true,
                    filterKeys: ['status'],
                    columnLabels: { name: 'Name' },
                    initialState: { page: 1, perPage: 10, filters: {}, sorts: {} },
                }),
            },
            addEventListener() {},
        };
        table.$watch = () => {};
        table.$nextTick = () => {};
        let updates = 0;
        table.triggerTableUpdate = () => { updates += 1; };
        table.init();
        return updates;
    } finally {
        if (previousLocalStorage) Object.defineProperty(globalThis, 'localStorage', previousLocalStorage);
        else delete globalThis.localStorage;
        globalThis.window = previousWindow;
    }
}

test('restoring persisted state that matches the server render does not refetch rows', () => {
    const updates = initPersistedTable({ search: '', page: 1, perPage: 10, filters: {}, sorts: {}, hiddenColumns: [], columnOrder: [], columnWidths: { name: 120 } });

    assert.equal(updates, 0);
});

test('restoring persisted state that differs from the server render refetches rows', () => {
    const updates = initPersistedTable({ search: '', page: 1, perPage: 10, filters: { status: 'live' }, sorts: {}, hiddenColumns: [], columnOrder: [] });

    assert.equal(updates, 1);
});

// Infinite rows //
//
// A fake infinite table, laid out as a browser would lay it out: a 40px
// header, the space above the loaded rows, the rows (40px each unless heightOf
// says otherwise) and the space below, in a scroll area 440px tall whose top
// is 100px down the screen. Row n of the result has the id String(n), and
// page p holds rows (p-1)*perPage+1 to p*perPage. The table is set up by
// init() and the scroll area's x-init, as on a page; the test drives it with:
//   scroll(top): the reader scrolls there, and a scroll event follows;
//   answer(request, rows, {total, status, settled, morph, moved}): htmx's answer
//     to a request, with the swap and its events in one task, which ends with
//     settled(). With morph, the rows already there show the new ones in
//     turn, as htmx's morph matches rows by their tag. With moved, the server
//     says the loaded rows have moved. An error status, or 0 for a lost
//     connection, swaps nothing, and reported notes each one the page tells
//     the reader of;
//   show(shown): the table is hidden, as in a tab that isn't open, or shown;
//   advance(ms), tick(): run the timers due, or what waits for the next tick.
// A row's classList and getAnimations() stand in for the browser's: while
// the row has the class of a row a live update added, it has the animation
// that fades it, which keeps its currentTime.
const HEADER = 40;
const VIEW = 440;
// The class of a row a live update added, and the name of its animation.
const ADDED = 'ir-table-row-added';
const AREA_TOP = 100;

function infiniteTable({ total = 1000, perPage = 10, pages = [1, 2], heightOf = () => 40 } = {}) {
    let top = 0;
    let ticks = [];
    const writes = [];
    const requests = [];
    const rootListeners = {};
    const timers = new Map();
    let nextTimer = 1;
    const clock = { now: 1000 };
    const observers = [];
    const reported = [];
    let shown = true;

    const spaceHeight = space => (space.hidden ? 0 : Number.parseFloat(space.firstElementChild.style.height) || 0);
    const rowHeight = row => heightOf(Number(row.dataset.rowId));
    const rowsHeight = () => body.children.reduce((sum, row) => sum + rowHeight(row), 0);
    const contentHeight = () => HEADER + spaceHeight(above) + rowsHeight() + spaceHeight(below);
    const clamp = value => Math.max(0, Math.min(value, Math.max(0, contentHeight() - VIEW)));
    // What isn't on screen has no size and no place.
    const nowhere = { top: 0, bottom: 0, height: 0, left: 0, right: 0, width: 0 };
    const rect = (offset, height) => {
        if (!shown) return nowhere;
        const rectTop = AREA_TOP + offset - wrapper.scrollTop;
        return { top: rectTop, bottom: rectTop + height, height, left: 0, right: 800, width: 800 };
    };

    const row = (id, page) => {
        const classes = new Set();
        const fade = { animationName: ADDED, currentTime: 0 };
        const element = {
            dataset: { rowId: String(id), infinitePage: String(page) },
            hasAttribute: name => name === 'data-row-id' || name === 'data-infinite-page',
            classes,
            classList: {
                contains: name => classes.has(name),
                add: name => { classes.add(name); },
                remove: name => { classes.delete(name); },
            },
            getAnimations: () => (classes.has(ADDED) ? [fade] : []),
            getBoundingClientRect() {
                let offset = HEADER + spaceHeight(above);
                for (const other of body.children) {
                    if (other === element) return rect(offset, rowHeight(element));
                    offset += rowHeight(other);
                }
                return nowhere;
            },
            remove() {
                const index = body.children.indexOf(element);
                if (index >= 0) body.children.splice(index, 1);
            },
        };
        return element;
    };
    const rowsOf = (from, through) => {
        const rows = [];
        for (let page = from; page <= through; page++) {
            for (let n = (page - 1) * perPage + 1; n <= Math.min(page * perPage, total); n++) rows.push(row(n, page));
        }
        return rows;
    };
    const space = place => {
        const element = {
            dataset: { rowSpace: place },
            hidden: true,
            firstElementChild: { style: { height: '' } },
            getBoundingClientRect() {
                const offset = place === 'above' ? HEADER : HEADER + spaceHeight(above) + rowsHeight();
                return rect(offset, spaceHeight(element));
            },
        };
        return element;
    };
    const above = space('above');
    const below = space('below');
    const body = {
        id: 'table-body-events',
        children: rowsOf(pages[0], pages[1]),
        matches: selector => selector === '#table-body-events',
        getBoundingClientRect: () => rect(HEADER + spaceHeight(above), rowsHeight()),
    };
    const header = { getBoundingClientRect: () => (shown ? { top: AREA_TOP, bottom: AREA_TOP + HEADER, height: HEADER } : nowhere) };
    const attributes = { 'aria-rowcount': String(total + 1) };
    const tableElement = {
        querySelector: selector => ({
            thead: header,
            'tbody[data-row-space="above"]': above,
            'tbody.ir-table-body': body,
            'tbody[data-row-space="below"]': below,
        })[selector] ?? null,
        getAttribute: name => attributes[name] ?? null,
        setAttribute: (name, value) => { attributes[name] = String(value); },
    };
    const content = { dataset: { totalRecords: String(total) } };
    const wrapper = {
        get clientHeight() { return shown ? VIEW : 0; },
        clientTop: 0,
        scrollLeft: 0,
        isConnected: true,
        style: { setProperty() {} },
        get scrollTop() {
            if (!shown) return 0;
            top = clamp(top);
            return top;
        },
        set scrollTop(value) { if (shown) top = clamp(value); },
        get scrollHeight() { return shown ? Math.max(VIEW, contentHeight()) : 0; },
        scrollBy({ top: distance }) { writes.push({ by: distance }); top = clamp(top + distance); },
        // A smooth scroll takes its time: the test moves the reader on.
        scrollTo({ top: to, behavior }) {
            writes.push({ to, behavior });
            if (behavior !== 'smooth') top = clamp(to);
        },
        getClientRects: () => (shown ? [{}] : []),
        getBoundingClientRect: () => (shown
            ? { top: AREA_TOP, bottom: AREA_TOP + VIEW, height: VIEW, left: 0, right: 800, width: 800 }
            : nowhere),
        addEventListener() {},
        removeEventListener() {},
        querySelector: selector => (selector === 'table.ir-table' ? tableElement : null),
        closest: selector => (selector === '[data-total-records]' ? content : null),
    };

    const previous = {
        htmx: globalThis.htmx,
        window: globalThis.window,
        document: globalThis.document,
        ResizeObserver: globalThis.ResizeObserver,
        performance: Object.getOwnPropertyDescriptor(globalThis, 'performance'),
    };
    globalThis.htmx = {
        ajax(method, url, options) {
            let resolve;
            const done = new Promise(settle => { resolve = settle; });
            requests.push({ method, url, options, values: options.values, resolve });
            return done;
        },
    };
    globalThis.window = {
        location: { pathname: '/events', search: '' },
        history: { replaceState() {} },
        devicePixelRatio: 1,
        addEventListener() {},
        removeEventListener() {},
        setTimeout(callback, delay = 0) {
            const id = nextTimer++;
            timers.set(id, { callback, at: clock.now + delay });
            return id;
        },
        clearTimeout(id) { timers.delete(id); },
        setInterval: () => 0,
        clearInterval() {},
    };
    globalThis.document = { getElementById: () => null, querySelectorAll: () => [] };
    globalThis.ResizeObserver = class {
        constructor(callback) {
            this.callback = callback;
            this.targets = [];
            observers.push(this);
        }
        observe(target) { this.targets.push(target); }
        disconnect() { this.targets = []; }
    };
    Object.defineProperty(globalThis, 'performance', { value: { now: () => clock.now }, configurable: true, writable: true });

    const table = createTable();
    table.$el = {
        dataset: {
            tableConfig: JSON.stringify({
                feid: 'events', basePath: '/events', infinite: true, live: true, initialState: { perPage },
            }),
        },
        addEventListener(name, handler) { (rootListeners[name] ??= []).push(handler); },
        removeEventListener() {},
        querySelectorAll: () => [],
    };
    table.$refs = { tableScrollWrapper: wrapper };
    table.$watch = () => {};
    table.$nextTick = () => {};
    table.infiniteTableHeight = VIEW;
    table.freezeLiveColumnLayout = () => {};
    table.reconcileTable = () => {};
    table.init();
    table.$nextTick = run => { ticks.push(run); };
    // The scroll area's x-init, then the first size the browser reports.
    table.initInfiniteRows(wrapper);
    const state = () => table.infiniteRowsState();
    const resize = () => observers.filter(observer => observer.targets.includes(wrapper)).forEach(observer => observer.callback([]));
    resize();

    const emit = (name, event) => (rootListeners[name] ?? []).forEach(handler => handler(event));
    const flush = () => new Promise(resolve => setImmediate(resolve));
    const fake = {
        table, wrapper, above, below, body, content, attributes, requests, writes, clock, reported,
        state, rowsOf, row,
        show(value) {
            shown = value;
            if (shown) resize();
        },
        scroll(position) {
            wrapper.scrollTop = position;
            clock.now += 16;
            table.handleInfiniteScroll({ currentTarget: wrapper });
        },
        // The reader stops: the pause the table waits for after a scroll passes.
        rest() {
            fake.advance(table.infiniteRestMs);
        },
        advance(ms) {
            const until = clock.now + ms;
            for (;;) {
                const due = [...timers.entries()]
                    .filter(([, timer]) => timer.at <= until)
                    .sort((a, b) => a[1].at - b[1].at)[0];
                if (!due) break;
                timers.delete(due[0]);
                clock.now = Math.max(clock.now, due[1].at);
                due[1].callback();
            }
            clock.now = until;
        },
        tick() {
            const due = ticks;
            ticks = [];
            due.forEach(run => run());
        },
        // Sends htmx's htmx:before:request for a request, whose fetch then
        // waits for the test: fetch() returns what the table's fetch gives,
        // and release() lets the response through.
        beforeRequest(request) {
            let release;
            const answered = new Promise(resolve => { release = resolve; });
            const ctx = {
                sourceElement: typeof request.options.source === 'string' ? body : request.options.source,
                fetch: (url, init) => new Promise((resolve, reject) => {
                    init.signal?.addEventListener('abort', () => reject(new DOMException('aborted', 'AbortError')));
                    answered.then(() => resolve(new Response('<tr></tr>', { status: 200 })));
                }),
            };
            emit('htmx:before:request', { detail: { ctx } });
            return { fetch: () => ctx.fetch(request.url, {}), release };
        },
        async answer(request, rows, { total: newTotal = Number(content.dataset.totalRecords), status = 200, settled, morph = false, moved = false } = {}) {
            const { options } = request;
            const target = typeof options.target === 'string' ? body : options.target;
            if (status >= 200 && status < 300) {
                let prevented = false;
                const ctx = {
                    sourceElement: typeof options.source === 'string' ? body : options.source,
                    target,
                    response: {
                        status,
                        headers: new Headers({
                            'X-Iridium-Table-Total': String(newTotal),
                            'X-Iridium-Table-Generation': String(options.values.request_generation),
                            ...(moved ? { 'X-Iridium-Table-Moved': 'true' } : {}),
                        }),
                    },
                };
                const tasks = [{ fragment: { querySelectorAll: () => rows } }];
                emit('htmx:before:swap', { detail: { ctx, tasks }, preventDefault() { prevented = true; } });
                if (!prevented) {
                    if (options.swap === 'beforeend') body.children.push(...rows);
                    else if (options.swap === 'afterbegin') body.children.unshift(...rows);
                    else if (morph) {
                        // Each row there takes the next one's attributes,
                        // its classes among them.
                        rows.forEach((next, index) => {
                            const kept = body.children[index];
                            if (!kept) return body.children.push(next);
                            Object.assign(kept.dataset, next.dataset);
                            kept.classes.clear();
                        });
                        body.children.splice(rows.length);
                    } else body.children.splice(0, body.children.length, ...rows);
                    emit('htmx:after:settle', { target });
                    settled?.();
                    // htmx 4 sends after:swap once the swap has settled.
                    emit('htmx:after:swap', { detail: { ctx } });
                }
            } else {
                let stopped = false;
                const ctx = { sourceElement: target, target, response: status ? { status } : undefined };
                emit(status ? 'htmx:response:error' : 'htmx:error', { detail: { ctx }, stopPropagation() { stopped = true; } });
                if (!stopped) reported.push(status);
            }
            request.resolve();
            await flush();
        },
        emit,
        // The first row in view below the header, and its distance from there.
        firstInView() {
            const viewTop = AREA_TOP + HEADER;
            const first = body.children.find(element => element.getBoundingClientRect().bottom > viewTop);
            return first ? { id: first.dataset.rowId, offset: first.getBoundingClientRect().top - viewTop } : null;
        },
        loadedPages() {
            return [...new Set(body.children.map(element => Number(element.dataset.infinitePage)))];
        },
        restore() {
            table.teardownInfiniteRows();
            globalThis.htmx = previous.htmx;
            globalThis.window = previous.window;
            globalThis.document = previous.document;
            globalThis.ResizeObserver = previous.ResizeObserver;
            Object.defineProperty(globalThis, 'performance', previous.performance);
        },
    };
    return fake;
}

function withInfiniteTable(options, run) {
    return async () => {
        const fake = infiniteTable(options);
        try {
            await run(fake);
        } finally {
            fake.restore();
        }
    };
}

test('the spaces of an infinite table stand in for the rows that are not loaded', withInfiniteTable({}, fake => {
    // 1000 rows of 40px below a 40px header; pages 1 and 2 are loaded.
    assert.equal(fake.above.hidden, true);
    assert.equal(fake.below.hidden, false);
    assert.equal(fake.below.firstElementChild.style.height, `${98 * 400}px`);
    assert.equal(fake.wrapper.scrollHeight, HEADER + 1000 * 40);
    assert.equal(fake.attributes['aria-rowcount'], '1001');
    // The rows in view, and those just below, are loaded already.
    assert.equal(fake.requests.length, 0);
}));

test('a jump loads the rows where the reader stops in one request, once the scrolling slows', withInfiniteTable({}, async fake => {
    fake.scroll(20000);
    assert.equal(fake.requests.length, 0);

    fake.advance(100);
    assert.equal(fake.requests.length, 1);
    const [request] = fake.requests;
    assert.equal(request.url, '/events/table/row');
    assert.equal(request.options.source, fake.below);
    assert.equal(request.options.target, fake.body);
    assert.equal(request.options.swap, 'innerHTML');
    assert.equal(request.values.page, undefined);
    assert.equal(request.values.loaded_from_page, 50);
    assert.equal(request.values.loaded_through_page, 52);

    await fake.answer(request, fake.rowsOf(50, 52));
    assert.deepEqual(fake.firstInView(), { id: '501', offset: 0 });
    assert.equal(fake.wrapper.scrollTop, 20000);
    assert.equal(fake.wrapper.scrollHeight, HEADER + 1000 * 40);
    assert.equal(fake.above.firstElementChild.style.height, `${49 * 400}px`);
    assert.equal(fake.below.firstElementChild.style.height, `${48 * 400}px`);
    assert.deepEqual(fake.writes, []);
}));

test('a link to a later page opens at its first row, and rows next to the loaded ones load at once', withInfiniteTable({ pages: [50, 52] }, async fake => {
    assert.deepEqual(fake.firstInView(), { id: '491', offset: 0 });
    assert.equal(fake.wrapper.scrollTop, 49 * 400);
    // The page above is within reach of the view.
    assert.equal(fake.requests.length, 1);
    assert.equal(fake.requests[0].options.swap, 'afterbegin');
    assert.equal(fake.requests[0].options.source, fake.above);
    assert.equal(fake.requests[0].values.loaded_from_page, 49);
    assert.equal(fake.requests[0].values.loaded_through_page, 49);

    const writes = fake.writes.length;
    await fake.answer(fake.requests[0], fake.rowsOf(49, 49));
    assert.deepEqual(fake.firstInView(), { id: '491', offset: 0 });
    assert.equal(fake.writes.length, writes);

    fake.scroll(20500);
    assert.equal(fake.requests.length, 2);
    assert.equal(fake.requests[1].options.swap, 'beforeend');
    assert.equal(fake.requests[1].options.source, fake.below);
    assert.equal(fake.requests[1].values.loaded_from_page, 53);
    assert.equal(fake.requests[1].values.loaded_through_page, 54);
}));

test('rows that load above the reader leave the row they look at where it is', async () => {
    // Rows all 40px tall, and rows of which every third is twice as tall, so
    // the pages above are estimated wrongly until they load.
    for (const heightOf of [() => 40, n => (n % 3 === 0 ? 80 : 40)]) {
        await withInfiniteTable({ pages: [50, 52], heightOf }, async fake => {
            await fake.answer(fake.requests[0], fake.rowsOf(49, 49));
            // Up to 100px below the top of the loaded rows, where the page
            // above comes within reach.
            const pageTop = fake.body.children[0].getBoundingClientRect().top;
            fake.scroll(fake.wrapper.scrollTop + (pageTop - (AREA_TOP + HEADER)) + 100);
            assert.equal(fake.requests.length, 2);
            assert.equal(fake.requests[1].options.swap, 'afterbegin');
            assert.equal(fake.requests[1].values.loaded_from_page, 48);
            assert.equal(fake.requests[1].values.loaded_through_page, 48);
            const scrollTop = fake.wrapper.scrollTop;
            const length = fake.wrapper.scrollHeight;
            const before = fake.firstInView();

            await fake.answer(fake.requests[1], fake.rowsOf(48, 48));
            assert.equal(fake.body.children[0].dataset.rowId, '471');
            assert.deepEqual(fake.firstInView(), before);
            assert.equal(fake.wrapper.scrollTop, scrollTop);
            // While the reader scrolls, the scrollbar keeps its length.
            assert.equal(fake.wrapper.scrollHeight, length);
        })();
    }
});

test('a request the reader left behind is cancelled and answers nothing', withInfiniteTable({}, async fake => {
    fake.scroll(20000);
    fake.advance(100);
    const [request] = fake.requests;
    const sent = fake.beforeRequest(request);
    const response = sent.fetch();

    // The reader drags on before the rows arrive.
    fake.scroll(32000);
    const answered = await response;
    assert.equal(answered.status, 204);
    assert.equal(await answered.text(), '');

    await fake.answer(request, []);
    assert.equal(fake.requests.length, 1);
    fake.advance(100);
    assert.equal(fake.requests.length, 2);
    assert.equal(fake.requests[1].values.loaded_from_page, 80);
    assert.equal(fake.requests[1].values.loaded_through_page, 82);
    assert.equal(fake.table.infiniteRequestInFlight, true);
}));

test('a request still wanted passes its answer through', withInfiniteTable({}, async fake => {
    fake.scroll(20000);
    fake.advance(100);
    const sent = fake.beforeRequest(fake.requests[0]);
    const response = sent.fetch();
    sent.release();

    const answered = await response;
    assert.equal(answered.status, 200);
    assert.equal(await answered.text(), '<tr></tr>');
}));

test('rows that fail to load are tried again after a wait that doubles, up to 30 seconds', withInfiniteTable({}, async fake => {
    fake.scroll(500);
    assert.equal(fake.requests.length, 1);
    assert.equal(fake.requests[0].values.loaded_from_page, 3);

    await fake.answer(fake.requests[0], [], { status: 500 });
    const failedAt = fake.clock.now;
    // Scrolling on doesn't try again sooner.
    fake.scroll(510);
    fake.advance(failedAt + 999 - fake.clock.now);
    assert.equal(fake.requests.length, 1);
    fake.advance(1);
    assert.equal(fake.requests.length, 2);
    assert.equal(fake.requests[1].values.loaded_from_page, 3);

    await fake.answer(fake.requests[1], [], { status: 500 });
    fake.advance(1999);
    assert.equal(fake.requests.length, 2);
    fake.advance(1);
    assert.equal(fake.requests.length, 3);

    fake.state().retries = 10;
    await fake.answer(fake.requests[2], [], { status: 500 });
    fake.advance(29999);
    assert.equal(fake.requests.length, 3);
    fake.advance(1);
    assert.equal(fake.requests.length, 4);

    await fake.answer(fake.requests[3], fake.rowsOf(3, 4));
    assert.equal(fake.state().retries, 0);
    assert.deepEqual(fake.loadedPages(), [1, 2, 3, 4]);
}));

test('every response that loads rows says how many there are now', withInfiniteTable({}, async fake => {
    fake.scroll(500);
    await fake.answer(fake.requests[0], fake.rowsOf(3, 4), { total: 990 });

    assert.equal(fake.content.dataset.totalRecords, '990');
    assert.equal(fake.attributes['aria-rowcount'], '991');
    // The scrollbar keeps its length while the reader scrolls, and takes the
    // new one when they stop.
    assert.equal(fake.wrapper.scrollHeight, HEADER + 1000 * 40);
    fake.advance(150);
    assert.equal(fake.wrapper.scrollHeight, HEADER + 990 * 40);
}));

test('a result that ends sooner than its total said stops there', withInfiniteTable({}, async fake => {
    fake.scroll(500);
    // The rows past page 2 are gone, though the total still counts them.
    await fake.answer(fake.requests[0], []);

    assert.equal(fake.content.dataset.totalRecords, '20');
    assert.equal(fake.attributes['aria-rowcount'], '21');
    assert.equal(fake.below.hidden, true);
    assert.equal(fake.wrapper.scrollHeight, HEADER + 20 * 40);
    fake.advance(1000);
    assert.equal(fake.requests.length, 1);
}));

test('the window keeps the pages around the reader and drops the farthest', withInfiniteTable({ pages: [1, 10] }, async fake => {
    fake.scroll(3700);
    assert.equal(fake.requests.length, 1);
    assert.equal(fake.requests[0].values.loaded_from_page, 11);
    assert.equal(fake.requests[0].values.loaded_through_page, 12);
    const before = fake.firstInView();

    await fake.answer(fake.requests[0], fake.rowsOf(11, 12));
    // Ten pages of ten rows at most: the two farthest above go.
    assert.deepEqual(fake.loadedPages(), [3, 4, 5, 6, 7, 8, 9, 10, 11, 12]);
    assert.equal(fake.table.loadedFromPage, 3);
    assert.equal(fake.table.loadedThroughPage, 12);
    assert.deepEqual(fake.firstInView(), before);
    assert.equal(fake.wrapper.scrollTop, 3700);
    assert.equal(fake.wrapper.scrollHeight, HEADER + 1000 * 40);
}));

test('a reload cancels rows on their way and goes once they are gone', withInfiniteTable({}, async fake => {
    fake.scroll(500);
    const sent = fake.beforeRequest(fake.requests[0]);
    const response = sent.fetch();

    // A sort reloads the table.
    fake.table.triggerTableUpdate();
    assert.equal(fake.table.tableReloadQueued, true);
    assert.equal((await response).status, 204);

    await fake.answer(fake.requests[0], []);
    fake.tick();
    assert.equal(fake.requests.length, 2);
    assert.equal(fake.requests[1].url, '/events/table/data');
    assert.equal(fake.requests[1].options.target, '#table-content-events');
}));

// A reload brings the first page. In a table that shows more rows than that,
// the place below them stayed empty until the reader scrolled.
test('a reload asks for the rows in view beyond those that came with it', withInfiniteTable({}, async fake => {
    fake.table.triggerTableUpdate();
    fake.tick();
    assert.equal(fake.requests[0].url, '/events/table/data');

    await fake.answer(fake.requests[0], fake.rowsOf(1, 1));
    fake.tick();
    assert.equal(fake.table.tableReloadInFlight, false);
    assert.equal(fake.requests.length, 2);
    assert.equal(fake.requests[1].url, '/events/table/row');
    assert.equal(fake.requests[1].values.loaded_from_page, 2);
}));

test('rows wait while a live refresh owns the table, and load once it is done', withInfiniteTable({}, async fake => {
    fake.table.handleLiveSync();
    fake.tick();
    assert.equal(fake.requests.length, 1);

    fake.scroll(500);
    assert.equal(fake.requests.length, 1);

    await fake.answer(fake.requests[0], fake.rowsOf(1, 2));
    assert.equal(fake.requests.length, 2);
    assert.equal(fake.requests[1].url, '/events/table/row');
    assert.equal(fake.requests[1].values.live_refresh, undefined);
    assert.equal(fake.requests[1].values.loaded_from_page, 3);
}));

// Live refreshes //
//
// A live update waits while the reader scrolls, so these send it once they
// have stopped, and scroll while it is on its way.

// The table asks for one thing at a time, and a live refresh asks for every
// loaded page again: sent while the reader scrolls, it held back the rows they
// scrolled into, for as long as it took to answer.
test('a live update waits while the reader scrolls, and the rows they scroll into load first', withInfiniteTable({}, async fake => {
    // Pages 1 and 2 are loaded. Page 3 loads as the reader scrolls towards
    // it, and a live update arrives meanwhile.
    fake.scroll(300);
    assert.equal(fake.requests.length, 1);
    fake.table.handleLiveSync();
    await fake.answer(fake.requests[0], fake.rowsOf(3, 3));
    fake.tick();

    // The reader scrolls on: page 4 loads, and the refresh waits.
    fake.scroll(700);
    fake.tick();
    assert.equal(fake.requests.length, 2);
    assert.equal(fake.requests[1].values.live_refresh, undefined);
    assert.equal(fake.requests[1].values.loaded_from_page, 4);
    await fake.answer(fake.requests[1], fake.rowsOf(4, 4));
    fake.tick();
    assert.equal(fake.requests.length, 2);

    // Once they stop, it goes, for every page loaded.
    fake.rest();
    fake.tick();
    fake.tick();
    assert.equal(fake.requests.length, 3);
    assert.equal(fake.requests[2].values.live_refresh, 'true');
    assert.equal(fake.requests[2].values.loaded_from_page, 1);
    assert.equal(fake.requests[2].values.loaded_through_page, 4);
}));

// Off screen, the rows and spaces have no size, so each page that loaded left
// the reader short of the next one: a live update to a table in a tab that
// wasn't open asked for its rows hundreds of times.
test('a table that is not on screen loads no more rows after a live update, and keeps the reader\'s place', withInfiniteTable({ pages: [1, 4] }, async fake => {
    fake.scroll(530);
    fake.rest();
    const before = fake.firstInView();
    fake.show(false);
    fake.table.handleLiveSync();
    fake.tick();
    assert.equal(fake.requests.length, 1);
    await fake.answer(fake.requests[0], fake.rowsOf(1, 4));
    fake.advance(60000);
    fake.tick();
    assert.equal(fake.requests.length, 1);

    fake.show(true);
    assert.deepEqual(fake.firstInView(), before);
    // The rows below load again as the reader goes on.
    fake.scroll(1300);
    assert.equal(fake.requests.length, 2);
    assert.equal(fake.requests[1].values.loaded_from_page, 5);
}));

test('a live refresh asks for every loaded page again', withInfiniteTable({ pages: [1, 4] }, fake => {
    fake.scroll(200);
    fake.rest();
    fake.table.handleLiveSync();
    fake.tick();

    const [request] = fake.requests;
    assert.equal(request.url, '/events/table/row');
    assert.equal(request.options.target, '#table-body-events');
    assert.equal(request.options.source, '#table-body-events');
    assert.equal(request.options.swap, 'outerMorph');
    assert.equal(request.options.push, 'false');
    assert.equal(request.values.live_refresh, 'true');
    assert.equal(request.values.loaded_from_page, 1);
    assert.equal(request.values.loaded_through_page, 4);
    assert.equal(fake.table.backgroundRefreshInFlight, true);
}));

// Rows are loaded by their place in the result. A row removed above moved the
// rest up by one, so the next rows left one out, and a row added there showed
// one twice, until a live refresh.
test('rows that load say which loaded row they have to join', withInfiniteTable({ pages: [50, 52] }, async fake => {
    fake.scroll(490 * 40);
    assert.equal(fake.requests.length, 1);
    assert.equal(fake.requests[0].values.loaded_through_page, 49);
    assert.equal(fake.requests[0].values.row_after, '491');
    assert.equal('row_before' in fake.requests[0].values, false);
    await fake.answer(fake.requests[0], fake.rowsOf(49, 49));

    fake.scroll(515 * 40);
    assert.equal(fake.requests.length, 2);
    assert.equal(fake.requests[1].values.loaded_from_page, 53);
    assert.equal(fake.requests[1].values.row_before, '520');
    assert.equal('row_after' in fake.requests[1].values, false);
    await fake.answer(fake.requests[1], fake.rowsOf(53, fake.requests[1].values.loaded_through_page));

    // Rows elsewhere join none.
    fake.scroll(100);
    fake.advance(200);
    assert.equal(fake.requests.length, 3);
    assert.equal(fake.requests[2].values.loaded_from_page, 1);
    assert.equal('row_before' in fake.requests[2].values, false);
    assert.equal('row_after' in fake.requests[2].values, false);
}));

for (const [name, answer] of Object.entries({
    // The server found another row where the last loaded one was.
    'that no longer join the loaded ones': { rows: () => [], options: { moved: true } },
    // The last loaded row is still in its place, but the third is now among
    // the rows below it.
    'that bring a loaded one again': { rows: fake => [fake.row(3, 3), ...fake.rowsOf(3, 3).slice(1)], options: {} },
})) {
    test(`rows ${name} are left out, and all of them load again at once`, withInfiniteTable({}, async fake => {
        fake.table.liveUpdatesEnabled = false;
        fake.table.lastLiveRefreshAt = Date.now();
        fake.scroll(500);
        assert.equal(fake.requests.length, 1);
        await fake.answer(fake.requests[0], answer.rows(fake), answer.options);
        assert.deepEqual(fake.loadedPages(), [1, 2]);
        assert.equal(fake.body.children.length, 20);

        // It waits neither for the reader to stop nor for a while after the
        // last live update, and pausing those doesn't hold it back: these are
        // the rows the reader scrolls into.
        fake.tick();
        assert.equal(fake.requests.length, 2);
        const { values } = fake.requests[1];
        assert.equal(values.live_refresh, 'true');
        assert.equal(values.loaded_from_page, 1);
        assert.equal(values.loaded_through_page, 4);
        assert.equal('row_before' in values, false);

        await fake.answer(fake.requests[1], fake.rowsOf(1, 4));
        assert.deepEqual(fake.loadedPages(), [1, 2, 3, 4]);
        fake.rest();
        fake.tick();
        assert.equal(fake.requests.length, 2);

        // The rows after them load as before.
        fake.scroll(900);
        assert.equal(fake.requests.length, 3);
        assert.equal(fake.requests[2].values.row_before, '40');
    }));
}

test('while the rows that moved cannot load again, only a jump loads rows', withInfiniteTable({}, async fake => {
    fake.scroll(500);
    await fake.answer(fake.requests[0], [], { moved: true });
    fake.tick();
    await fake.answer(fake.requests[1], [], { status: 503 });

    // Rows next to the loaded ones would leave one out, or repeat one.
    fake.scroll(540);
    fake.scroll(600);
    assert.equal(fake.requests.length, 2);

    // Rows elsewhere replace every loaded one.
    fake.scroll(20000);
    fake.advance(200);
    assert.equal(fake.requests.length, 3);
    assert.equal(fake.requests[2].values.live_refresh, undefined);
    const { loaded_from_page: from, loaded_through_page: through } = fake.requests[2].values;
    await fake.answer(fake.requests[2], fake.rowsOf(from, through));
    fake.scroll(20000 + (through - from) * 400);
    assert.equal(fake.requests.at(-1).values.loaded_from_page, through + 1);
}));

test('a refresh for rows that moved keeps to the window, and to what the reader selected', withInfiniteTable({ pages: [1, 10] }, async fake => {
    // The table finds its rows through its root, as on a page.
    fake.table.tableRoot.querySelectorAll = selector => (selector.includes('tr[data-row-id]') ? [...fake.body.children] : []);
    fake.table.selectedRows = ['5', '55'];
    fake.scroll(3700);
    await fake.answer(fake.requests[0], [], { moved: true });
    fake.tick();
    const { values } = fake.requests[1];
    assert.equal(values.loaded_from_page, 3);
    assert.equal(values.loaded_through_page, 12);

    // Row 55 is gone. Row 5 is only no longer loaded, and pages 11 and 12 are
    // new to the table, not to the result.
    const rows = fake.rowsOf(3, 12).filter(row => row.dataset.rowId !== '55');
    await fake.answer(fake.requests[1], rows, { morph: true });
    assert.deepEqual(fake.table.selectedRows, ['5']);
    assert.deepEqual(highlighted(fake.body.children), []);
}));

// The place is noted again in the task that swaps the rows, and the reader
// is put back there in that task: a tick later, the browser could have painted
// the rows out of place, or moved on with the reader's scrolling, which
// putting them back would undo.
test('a live refresh keeps the place the reader scrolled to while it was on its way', async () => {
    for (const scrolledTo of [530, 90]) {
        await withInfiniteTable({ pages: [1, 4] }, async fake => {
            fake.scroll(200);
            fake.rest();
            fake.table.handleLiveSync();
            fake.tick();
            fake.scroll(scrolledTo);
            const before = fake.firstInView();

            // The refresh brings a row above the ones in view.
            assert.equal(fake.requests.length, 1);
            assert.equal(fake.requests[0].values.live_refresh, 'true');
            await fake.answer(fake.requests[0], [fake.row('new', 1), ...fake.rowsOf(1, 4)]);

            assert.equal(fake.wrapper.scrollTop, scrolledTo + 40);
            assert.deepEqual(fake.firstInView(), before);
        })();
    }
});

test('a live refresh puts the reader back in the task that swaps its rows', withInfiniteTable({ pages: [1, 4] }, async fake => {
    fake.scroll(200);
    fake.rest();
    fake.table.handleLiveSync();
    fake.tick();
    fake.scroll(530);

    let inTheSwap = null;
    await fake.answer(fake.requests[0], [fake.row('new', 1), ...fake.rowsOf(1, 4)], {
        settled: () => { inTheSwap = fake.wrapper.scrollTop; },
    });

    assert.equal(inTheSwap, 570);
}));

test('a reader who reaches the top while a live refresh is on its way stays there', withInfiniteTable({ pages: [1, 4] }, async fake => {
    fake.scroll(200);
    fake.rest();
    fake.table.handleLiveSync();
    fake.tick();
    fake.scroll(0);

    assert.equal(fake.requests.length, 1);
    await fake.answer(fake.requests[0], [fake.row('new', 1), ...fake.rowsOf(1, 4)]);

    assert.equal(fake.wrapper.scrollTop, 0);
    assert.deepEqual(fake.firstInView(), { id: 'new', offset: 0 });
}));

// Setting the position, even to the one it has, ends a smooth scroll the
// reader started, such as Home's.
test('a live refresh that moves no rows leaves the scroll position alone', withInfiniteTable({ pages: [1, 4] }, async fake => {
    fake.scroll(530);
    fake.rest();
    fake.table.handleLiveSync();
    fake.tick();

    assert.equal(fake.requests.length, 1);
    assert.equal(fake.requests[0].values.live_refresh, 'true');
    await fake.answer(fake.requests[0], fake.rowsOf(1, 4));

    assert.deepEqual(fake.writes, []);
    assert.equal(fake.wrapper.scrollTop, 530);
}));

// Safari moves the view before it sends the scroll event. A table that settled
// in between took the difference for rows that had moved, and scrolled back.
test('a scroll whose event is still to come is not undone when the table settles', withInfiniteTable({ pages: [1, 4] }, fake => {
    fake.scroll(530);
    fake.wrapper.scrollTop = 650;
    fake.rest();
    assert.deepEqual(fake.writes, []);
    assert.equal(fake.wrapper.scrollTop, 650);

    // It is a scroll like any other, so the table settles a pause later.
    let settled = 0;
    const place = fake.table.placeInfiniteRows;
    fake.table.placeInfiniteRows = function (options) {
        settled += 1;
        return place.call(this, options);
    };
    fake.rest();
    assert.equal(settled, 1);
    assert.equal(fake.wrapper.scrollTop, 650);
}));

test('only the swap of the table itself notes the place again', withInfiniteTable({ pages: [1, 4] }, fake => {
    fake.scroll(200);
    fake.rest();
    fake.table.handleLiveSync();
    fake.tick();
    const noted = fake.state().place;
    fake.wrapper.scrollTop = 530;

    // An inline edit swaps one of the cells.
    fake.emit('htmx:before:swap', { detail: { ctx: { target: { matches: () => false } } }, preventDefault() {} });
    assert.equal(fake.state().place, noted);

    fake.emit('htmx:before:swap', { detail: { ctx: { target: fake.body } }, preventDefault() {} });
    assert.notEqual(fake.state().place, noted);
}));

// The rows on screen are old until a refresh goes through. One that failed left
// them so until the next update, which could be hours away.
test('a live refresh that fails is tried again after a wait that doubles, up to 30 seconds', withInfiniteTable({ pages: [1, 3] }, async fake => {
    fake.table.liveRefreshThrottleMs = 0;
    fake.table.handleLiveSync();
    fake.tick();
    // The server is restarting, the connection is lost, there were too many
    // requests: each may pass.
    for (const [index, [status, wait]] of [[500, 1000], [0, 2000], [429, 4000], [503, 8000]].entries()) {
        assert.equal(fake.requests.length, index + 1);
        assert.equal(fake.requests[index].values.live_refresh, 'true');
        await fake.answer(fake.requests[index], [], { status });
        fake.advance(wait - 1);
        fake.tick();
        assert.equal(fake.requests.length, index + 1);
        fake.advance(1);
        fake.tick();
    }
    // The reader hears of the first one only.
    assert.deepEqual(fake.reported, [500]);

    fake.table.backgroundRefreshRetries = 10;
    await fake.answer(fake.requests[4], [], { status: 500 });
    fake.advance(29999);
    fake.tick();
    assert.equal(fake.requests.length, 5);
    fake.advance(1);
    fake.tick();
    assert.equal(fake.requests.length, 6);

    // Once one goes through, it is over, and the next failure starts anew.
    await fake.answer(fake.requests[5], fake.rowsOf(1, 3));
    fake.advance(60000);
    fake.tick();
    assert.equal(fake.requests.length, 6);
    fake.table.handleLiveSync();
    fake.tick();
    await fake.answer(fake.requests[6], [], { status: 500 });
    assert.deepEqual(fake.reported, [500, 500]);
    fake.advance(1000);
    fake.tick();
    assert.equal(fake.requests.length, 8);
}));

test('a live refresh refused for good is not tried again', withInfiniteTable({ pages: [1, 3] }, async fake => {
    fake.table.handleLiveSync();
    fake.tick();
    await fake.answer(fake.requests[0], [], { status: 403 });
    fake.advance(60000);
    fake.tick();
    assert.equal(fake.requests.length, 1);
    assert.deepEqual(fake.reported, [403]);
}));

test('a live refresh answered with an error leaves the table loading rows and refreshing', withInfiniteTable({ pages: [1, 3] }, async fake => {
    fake.scroll(200);
    fake.rest();
    fake.table.handleLiveSync();
    fake.tick();

    await fake.answer(fake.requests[0], [], { status: 500 });
    assert.equal(fake.table.backgroundRefreshInFlight, false);
    assert.equal(fake.table._managedTableSettleTarget, null);

    fake.scroll(900);
    assert.equal(fake.requests.length, 2);
    assert.equal(fake.requests[1].values.loaded_from_page, 4);
    await fake.answer(fake.requests[1], fake.rowsOf(4, 5));

    fake.table.liveRefreshThrottleMs = 0;
    fake.rest();
    fake.table.handleLiveSync();
    fake.tick();
    assert.equal(fake.requests.length, 3);
    assert.equal(fake.requests[2].values.live_refresh, 'true');
}));

// Rows a live update adds //
//
// A live update highlights the rows it adds for a moment, so the reader sees
// why the rows below them moved. A row keeps its fade through the next
// update, even when the morph shows it in another element.

const highlighted = rows => rows.filter(row => row.classList.contains(ADDED)).map(row => row.dataset.rowId);
const fadedFor = (rows, id) => rows.find(row => row.dataset.rowId === id)?.getAnimations()[0]?.currentTime;

test('a live update highlights the rows it adds, and not the rows the reader scrolls into', withInfiniteTable({ pages: [1, 4] }, async fake => {
    // The table finds its rows through its root, as on a page.
    fake.table.tableRoot.querySelectorAll = selector => (selector.includes('tr[data-row-id]') ? [...fake.body.children] : []);
    fake.scroll(200);
    fake.rest();
    fake.table.handleLiveSync();
    fake.tick();

    // A row is added at the top, above the reader.
    assert.equal(fake.requests.length, 1);
    await fake.answer(fake.requests[0], [fake.row('new', 1), ...fake.rowsOf(1, 4)], { morph: true });
    assert.deepEqual(highlighted(fake.body.children), ['new']);
    assert.equal(fadedFor(fake.body.children, 'new'), 0);

    // The reader scrolls on, into rows that load.
    fake.advance(200);
    fake.scroll(1300);
    const load = fake.requests.find(request => request.values.live_refresh === undefined && request.values.loaded_from_page === 5);
    assert.ok(load, 'the rows below load');
    await fake.answer(load, fake.rowsOf(5, 5));
    assert.equal(fake.body.children.length, 51);
    assert.deepEqual(highlighted(fake.body.children), ['new']);

    // The fade is over.
    fake.advance(1300);
    assert.deepEqual(highlighted(fake.body.children), []);
}));

// A paginated live table: its rows are in its body, which a live refresh
// morphs, and a reload puts new rows in its place.
function pagedLiveTable(ids) {
    const clock = { now: 1000 };
    const timers = new Map();
    let nextTimer = 1;
    const requests = [];
    const row = id => {
        const classes = new Set();
        const fade = { animationName: ADDED, currentTime: 0 };
        return {
            dataset: { rowId: String(id) },
            classes,
            classList: {
                contains: name => classes.has(name),
                add: name => { classes.add(name); },
                remove: name => { classes.delete(name); },
            },
            getAnimations: () => (classes.has(ADDED) ? [fade] : []),
        };
    };
    const body = { id: 'table-body-records', children: ids.map(row) };
    const previous = {
        htmx: globalThis.htmx,
        window: globalThis.window,
        performance: Object.getOwnPropertyDescriptor(globalThis, 'performance'),
    };
    globalThis.htmx = {
        ajax(method, url, options) {
            let resolve;
            const done = new Promise(settle => { resolve = settle; });
            requests.push({ url, options, resolve });
            return done;
        },
    };
    globalThis.window = {
        location: { pathname: '/records', search: '' },
        history: { replaceState() {} },
        setTimeout(callback, delay = 0) {
            const id = nextTimer++;
            timers.set(id, { callback, at: clock.now + delay });
            return id;
        },
        clearTimeout(id) { timers.delete(id); },
    };
    Object.defineProperty(globalThis, 'performance', { value: { now: () => clock.now }, configurable: true, writable: true });

    const table = createTable();
    table.feId = 'records';
    table.basePath = '/records/';
    table.isLive = true;
    table.liveRefreshThrottleMs = 0;
    table.$nextTick = run => run();
    table.getServerParams = () => ({});
    table.freezeLiveColumnLayout = () => {};
    table.applyColumnWidths = () => {};
    table.reconcileTable = () => {};
    table.tableRoot = { querySelectorAll: selector => (selector.includes('tr[data-row-id]') ? [...body.children] : []) };

    return {
        table, body, requests, row,
        // A live update, answered with these rows.
        async liveUpdate(next) {
            table.handleLiveSync();
            const request = requests[requests.length - 1];
            assert.equal(request.options.values.live_refresh, 'true');
            next.forEach((id, index) => {
                const kept = body.children[index];
                if (!kept) return body.children.push(row(id));
                kept.dataset.rowId = String(id);
                kept.classes.clear();
            });
            body.children.splice(next.length);
            table.handleTableAfterSwap({ detail: { ctx: { target: body } } });
            request.resolve();
            await new Promise(resolve => setImmediate(resolve));
        },
        // The reader sorts, and the table's content is replaced.
        reload(next) {
            body.children = next.map(row);
            table.handleTableAfterSwap({ detail: { ctx: { target: { id: 'table-content-records' } } } });
        },
        advance(ms) {
            const until = clock.now + ms;
            for (;;) {
                const due = [...timers.entries()].filter(([, timer]) => timer.at <= until).sort((a, b) => a[1].at - b[1].at)[0];
                if (!due) break;
                timers.delete(due[0]);
                clock.now = Math.max(clock.now, due[1].at);
                due[1].callback();
            }
            clock.now = until;
        },
        restore() {
            globalThis.htmx = previous.htmx;
            globalThis.window = previous.window;
            Object.defineProperty(globalThis, 'performance', previous.performance);
        },
    };
}

test('a live update highlights the rows it adds to a page, and a sort forgets them', async () => {
    const paged = pagedLiveTable([1, 2, 3, 4, 5]);
    try {
        // A row is added among the first page's, and one leaves for the next.
        await paged.liveUpdate([1, 2, 'new', 3, 4]);
        assert.deepEqual(highlighted(paged.body.children), ['new']);
        assert.equal(fadedFor(paged.body.children, 'new'), 0);

        // Another is added at the top while the first still fades. The morph
        // shows every row in the element below, and each row's fade goes on
        // from where it was.
        paged.advance(600);
        await paged.liveUpdate(['newer', 1, 2, 'new', 3]);
        assert.deepEqual(highlighted(paged.body.children), ['newer', 'new']);
        assert.equal(fadedFor(paged.body.children, 'newer'), 0);
        assert.equal(fadedFor(paged.body.children, 'new'), 600);

        // A live update that adds nothing leaves the fading rows as they are.
        paged.advance(100);
        await paged.liveUpdate(['newer', 1, 2, 'new', 3]);
        assert.deepEqual(highlighted(paged.body.children), ['newer', 'new']);
        assert.equal(fadedFor(paged.body.children, 'new'), 700);

        // The reader sorts: the rows it brings are not highlighted, and an
        // update that follows highlights only what it adds.
        paged.reload(['new', 'newer', 1, 2, 3]);
        assert.deepEqual(highlighted(paged.body.children), []);
        await paged.liveUpdate(['new', 'newer', 1, 'newest', 2]);
        assert.deepEqual(highlighted(paged.body.children), ['newest']);

        // Each fade ends after a second and a half.
        paged.advance(1499);
        assert.deepEqual(highlighted(paged.body.children), ['newest']);
        paged.advance(1);
        assert.deepEqual(highlighted(paged.body.children), []);
    } finally {
        paged.restore();
    }
});

test('a row that moves up from the next page is not highlighted as added', async () => {
    const paged = pagedLiveTable([1, 2, 3, 4, 5]);
    try {
        // Row 2 is deleted, and row 6 fills the page.
        await paged.liveUpdate([1, 3, 4, 5, 6]);
        assert.deepEqual(highlighted(paged.body.children), []);

        // Row 3 is deleted as another is added: only that one is highlighted.
        await paged.liveUpdate([1, 'new', 4, 5, 6]);
        assert.deepEqual(highlighted(paged.body.children), ['new']);
        paged.advance(200);
        await paged.liveUpdate([1, 'new', 5, 6, 7]);
        assert.deepEqual(highlighted(paged.body.children), ['new']);
        assert.equal(fadedFor(paged.body.children, 'new'), 200);

        // None of the rows shown before is left, so nothing says which are new.
        await paged.liveUpdate([20, 21, 22]);
        assert.deepEqual(highlighted(paged.body.children), []);
    } finally {
        paged.restore();
    }
});

test('a live update highlights nothing while the app turns motion down', async () => {
    const paged = pagedLiveTable([1, 2, 3]);
    const previousDocument = globalThis.document;
    globalThis.document = { documentElement: { dataset: { iridiumAnimationMode: 'reduced' } } };
    try {
        await paged.liveUpdate([1, 'calm', 2]);
        assert.deepEqual(highlighted(paged.body.children), []);

        // At its full setting, the next row added is highlighted.
        globalThis.document.documentElement.dataset.iridiumAnimationMode = 'full';
        paged.advance(500);
        await paged.liveUpdate([1, 'calm', 'new', 2]);
        assert.deepEqual(highlighted(paged.body.children), ['new']);
    } finally {
        globalThis.document = previousDocument;
        paged.restore();
    }
});

// Keys //

test('end goes straight to the last row, and loads it at once when it is not loaded', withInfiniteTable({}, async fake => {
    assert.equal(fake.table.scrollInfiniteTableToEdge('end'), true);
    assert.deepEqual(fake.writes, [{ to: HEADER + 1000 * 40 - VIEW, behavior: 'instant' }]);
    assert.equal(fake.requests.length, 1);
    assert.equal(fake.requests[0].options.swap, 'innerHTML');
    assert.equal(fake.requests[0].values.loaded_from_page, 99);
    assert.equal(fake.requests[0].values.loaded_through_page, 100);

    await fake.answer(fake.requests[0], fake.rowsOf(99, 100));
    const last = fake.body.children[fake.body.children.length - 1];
    assert.equal(last.dataset.rowId, '1000');
    assert.equal(last.getBoundingClientRect().bottom, AREA_TOP + VIEW);
    assert.equal(fake.writes.length, 1);
}));

test('end scrolls smoothly to a last row that is loaded', withInfiniteTable({ total: 30, pages: [1, 3] }, fake => {
    assert.equal(fake.table.scrollInfiniteTableToEdge('end'), true);
    assert.deepEqual(fake.writes, [{ to: HEADER + 30 * 40 - VIEW, behavior: 'smooth' }]);
    assert.equal(fake.requests.length, 0);
}));

test('home goes straight to the first row, and loads it at once when it is not loaded', withInfiniteTable({ pages: [50, 52] }, async fake => {
    await fake.answer(fake.requests[0], fake.rowsOf(49, 49));
    fake.writes.length = 0;

    assert.equal(fake.table.scrollInfiniteTableToEdge('top'), true);
    assert.deepEqual(fake.writes, [{ to: 0, behavior: 'instant' }]);
    assert.equal(fake.requests.length, 2);
    assert.equal(fake.requests[1].options.swap, 'innerHTML');
    assert.equal(fake.requests[1].values.loaded_from_page, 1);
    assert.equal(fake.requests[1].values.loaded_through_page, 2);

    await fake.answer(fake.requests[1], fake.rowsOf(1, 2));
    assert.equal(fake.wrapper.scrollTop, 0);
    assert.deepEqual(fake.firstInView(), { id: '1', offset: 0 });
    assert.equal(fake.above.hidden, true);
}));

test('home keeps going when a live refresh moves the rows on its way', withInfiniteTable({ pages: [1, 4] }, async fake => {
    fake.scroll(600);
    fake.rest();
    // A live refresh is on its way when the reader presses Home.
    fake.table.handleLiveSync();
    fake.tick();
    assert.equal(fake.requests.length, 1);
    assert.equal(fake.table.scrollInfiniteTableToEdge('top'), true);
    assert.deepEqual(fake.writes, [{ to: 0, behavior: 'smooth' }]);
    // Part way there, it brings a row above the ones in view.
    fake.scroll(400);
    await fake.answer(fake.requests[0], [fake.row('new', 1), ...fake.rowsOf(1, 4)]);

    // Moving the rows back ended the smooth scroll, so it starts again.
    assert.deepEqual(fake.writes.slice(1), [{ by: 40 }, { to: 0, behavior: 'smooth' }]);
}));

test('keyboard navigation starts at the rows wholly in view', withInfiniteTable({ pages: [1, 3] }, fake => {
    // Row 6 is cut off by the header; rows 7 to 15 are wholly in view.
    fake.scroll(210);
    const rows = fake.body.children;

    assert.equal(rows[fake.table.infiniteRowInView(rows, 1)].dataset.rowId, '7');
    assert.equal(rows[fake.table.infiniteRowInView(rows, -1)].dataset.rowId, '15');
}));
