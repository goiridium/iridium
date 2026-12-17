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
        let captureOptions;
        table.captureInfiniteViewport = options => {
            captureOptions = options;
            return { rowId: '42' };
        };
        let layoutFrozen = false;
        table.freezeLiveColumnLayout = () => { layoutFrozen = true; };
        table.syncRows = () => {};
        table.applyColumnWidths = () => {};
        table.updateInfiniteTableHeight = () => {};
        table.reconcileTable = () => {};
        table.flashLiveUpdateIndicator = () => {};

        table.refreshInBackground();
        await Promise.resolve();

        assert.equal(request.url, '/events/table/row');
        assert.equal(request.options.target, '#table-body-events');
        assert.equal(request.options.source, '#table-body-events');
        assert.equal(request.options.swap, 'outerMorph');
        assert.equal(request.options.push, 'false');
        assert.equal(request.options.values.live_refresh, 'true');
        assert.equal(request.options.values.loaded_from_page, 2);
        assert.equal(request.options.values.loaded_through_page, 4);
        assert.equal(request.options.values.request_generation, 1);
        assert.deepEqual(table.pendingViewportRestore, { rowId: '42' });
        assert.deepEqual(captureOptions, { preserveTop: true });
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
        assert.equal(request.options.push, 'false');
        assert.equal(request.options.values.live_refresh, undefined);
        assert.equal(table.loading, false);
        assert.equal(table.shouldShowSkeleton, false);
    } finally {
        globalThis.htmx = previousHtmx;
    }
});

test('an infinite table reload invalidates its row observers before yielding', async () => {
    const previousHtmx = globalThis.htmx;
    let request;
    let runUpdate;
    let observerDisconnected = false;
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
        table._infiniteObservers = [{
            disconnect() { observerDisconnected = true; },
        }];
        table.infiniteObservationQueued = true;
        table.$nextTick = callback => { runUpdate = callback; };
        table.getServerParams = () => ({ per_page: 10 });

        table.triggerTableUpdate();

        assert.equal(observerDisconnected, true);
        assert.equal(table._infiniteObservers.length, 0);
        assert.equal(table.infiniteObserverGeneration, 1);
        assert.equal(table.infiniteObservationQueued, false);
        assert.equal(request, undefined);

        runUpdate();
        await Promise.resolve();

        assert.equal(request.url, '/events/table/data');
        assert.equal(request.options.target, '#table-content-events');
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

test('infinite row requests use the sentinel as their HTMX source', async () => {
    const previousHtmx = globalThis.htmx;
    const previousObserver = globalThis.IntersectionObserver;
    const previousDocument = globalThis.document;
    let request;
    let observeCallback;
    let observerOptions;
    let sentinel;
    globalThis.htmx = {
        ajax(method, url, options) {
            request = { method, url, options };
            return Promise.resolve();
        },
    };
    globalThis.IntersectionObserver = class {
        constructor(callback, options) {
            observeCallback = callback;
            observerOptions = options;
        }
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
        assert.equal(observerOptions.rootMargin, '0px 0px 320px 0px');
        assert.equal(observerOptions.threshold, 0);
        observeCallback([{ isIntersecting: true }]);
        await Promise.resolve();

        assert.equal(request.options.source, sentinel);
        assert.equal(request.options.target, sentinel);
        assert.equal(request.options.swap, 'afterend');
        assert.equal(request.options.push, 'false');
        assert.equal(request.options.values, undefined);
        assert.equal(table.loading, false);
        assert.equal(table.loadingTimer, null);
    } finally {
        globalThis.htmx = previousHtmx;
        globalThis.IntersectionObserver = previousObserver;
        globalThis.document = previousDocument;
    }
});

test('failed infinite row requests retry with bounded exponential backoff', async () => {
    const previousHtmx = globalThis.htmx;
    const previousObserver = globalThis.IntersectionObserver;
    const previousWindow = globalThis.window;
    let observeCallback;
    let scheduled;
    let requests = 0;
    globalThis.htmx = {
        values: () => ({}),
        ajax() {
            requests++;
            return Promise.reject(new Error('server unavailable'));
        },
    };
    globalThis.IntersectionObserver = class {
        constructor(callback) { observeCallback = callback; }
        observe() {}
        disconnect() {}
    };
    globalThis.window = {
        setTimeout(callback, delay) {
            scheduled = { callback, delay };
            return 1;
        },
        clearTimeout() {},
    };

    try {
        const attributes = new Set();
        const sentinel = {
            dataset: {},
            setAttribute(name) { attributes.add(name); },
            removeAttribute(name) { attributes.delete(name); },
        };
        const table = createTable();
        table.$refs = {};
        table.getServerParams = () => ({});
        let reconciles = 0;
        table.reconcileTable = () => { reconciles++; };

        table.initInfiniteRow(sentinel, '25', 2, '/events/table/row');
        observeCallback([{ isIntersecting: true }]);
        await new Promise(resolve => setImmediate(resolve));

        assert.equal(requests, 1);
        assert.equal(reconciles, 0);
        assert.equal(attributes.has('data-infinite-triggered'), true);
        assert.equal(scheduled.delay, 1000);

        scheduled.callback();
        assert.equal(reconciles, 1);
        assert.equal(attributes.has('data-infinite-triggered'), false);

        table.scheduleInfiniteRetry(sentinel, 'data-infinite-triggered');
        assert.equal(scheduled.delay, 2000);
        table.infiniteRetryAttempts = 10;
        table.scheduleInfiniteRetry(sentinel, 'data-infinite-triggered');
        assert.equal(scheduled.delay, 30000);
    } finally {
        globalThis.htmx = previousHtmx;
        globalThis.IntersectionObserver = previousObserver;
        globalThis.window = previousWindow;
    }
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

test('infinite loading waits while a live refresh owns the table', () => {
    const previousObserver = globalThis.IntersectionObserver;
    let observeCallback;
    let loadingStarts = 0;
    globalThis.IntersectionObserver = class {
        constructor(callback) { observeCallback = callback; }
        observe() {}
        disconnect() {}
    };

    try {
        const table = createTable();
        table.backgroundRefreshInFlight = true;
        table.$refs = {};
        table.$nextTick = callback => callback();
        table.startLoading = () => { loadingStarts++; };
        let reconciles = 0;
        table.reconcileTable = () => { reconciles++; };
        const sentinel = { dataset: {}, setAttribute() {} };

        table.initInfiniteRow(sentinel, '10', 2, '/events/table/row');
        observeCallback([{ isIntersecting: true }]);

        assert.equal(loadingStarts, 0);
        assert.equal(table.infiniteRequestInFlight, false);
        assert.equal(table.infiniteObservationQueued, true);

        table.backgroundRefreshInFlight = false;
        table.resumeQueuedInfiniteObservation();
        assert.equal(reconciles, 1);
        assert.equal(table.infiniteObservationQueued, false);
    } finally {
        globalThis.IntersectionObserver = previousObserver;
    }
});

test('backward infinite loading preserves a fast scroll that reaches the top before swap', async () => {
    const previousHtmx = globalThis.htmx;
    const previousObserver = globalThis.IntersectionObserver;
    let observeCallback;
    let resolveRequest;
    const request = new Promise(resolve => { resolveRequest = resolve; });
    let requestOptions;
    globalThis.htmx = {
        values: () => ({}),
        ajax: (_method, _url, options) => {
            requestOptions = options;
            return request;
        },
    };
    globalThis.IntersectionObserver = class {
        constructor(callback) { observeCallback = callback; }
        observe() {}
        disconnect() {}
    };

    try {
        const sentinel = { setAttribute() {} };
        const table = createTable();
        table.infiniteScrollDirection = 'previous';
        table.$refs = {};
        table.tableRoot = { querySelector: () => sentinel };
        table.getServerParams = () => ({});
        table.$nextTick = callback => callback();
        table.trimInfiniteWindow = () => false;
        table.rearmInfiniteNextBoundary = () => {};
        table.reconcileTable = () => {};
        let atTop = false;
        const captureOptions = [];
        table.captureInfiniteViewport = options => {
            captureOptions.push(options);
            return { rowId: 'first', atTop };
        };
        let restored;
        table.restoreInfiniteViewportSnapshot = viewport => { restored = viewport; };

        table.initInfinitePreviousRow(sentinel, 2, '/events/table/row');
        observeCallback([{ isIntersecting: true }]);
        assert.equal(table.pendingInfinitePreviousViewport.atTop, false);
        assert.equal(requestOptions.push, 'false');

        atTop = true;
        table.handleTableBeforeSwap({
            preventDefault() {},
            detail: {
                ctx: {
                    target: sentinel,
                    response: { headers: new Headers({ 'X-Iridium-Table-Generation': '1' }) },
                },
            },
        });
        resolveRequest();
        await request;
        await Promise.resolve();

        assert.deepEqual(captureOptions, [{ preserveTop: true }, { preserveTop: true }]);
        assert.deepEqual(restored, { rowId: 'first', atTop: true });
        assert.equal(table.pendingInfinitePreviousViewport, null);
    } finally {
        globalThis.htmx = previousHtmx;
        globalThis.IntersectionObserver = previousObserver;
    }
});

// A scroll area of 40px rows below a 40px header. Its rows are where a browser
// would draw them at the current scroll position, and it counts the times the
// position is set.
function scrollArea(rowIds, scrollTop) {
    let top = scrollTop;
    const wrapper = {
        rowIds,
        writes: 0,
        get scrollTop() { return top; },
        set scrollTop(value) { wrapper.writes++; top = value; },
        scrollBy(_left, distance) { wrapper.writes++; top += distance; },
        scrollLeft: 0,
        getBoundingClientRect: () => ({ top: 0, bottom: 240 }),
        querySelector: () => ({ getBoundingClientRect: () => ({ bottom: 40 }) }),
        querySelectorAll: () => wrapper.rowIds.map((rowId, index) => {
            const rowTop = 40 + index * 40 - top;
            return { dataset: { rowId }, getBoundingClientRect: () => ({ top: rowTop, bottom: rowTop + 40 }) };
        }),
    };
    return wrapper;
}

// A live infinite table of 20 rows, scrolled to 200px and set up by init() as
// on a page. Calls back once the table has asked for a live refresh, with the
// table, its scroll area, and:
//   beforeSwap(target): the event htmx sends just before it swaps target;
//   swap(rowIds): the response's swap of the table body, as htmx makes it;
//   tick(): runs what the table left for its next tick.
function duringLiveRefresh(callback) {
    const previousHtmx = globalThis.htmx;
    const previousWindow = globalThis.window;
    globalThis.htmx = { ajax: () => new Promise(() => {}) };
    globalThis.window = {
        location: { pathname: '/events', search: '' },
        history: { replaceState() {} },
        addEventListener() {},
        removeEventListener() {},
    };
    try {
        const listeners = {};
        const table = createTable();
        table.$el = {
            dataset: { tableConfig: JSON.stringify({ feid: 'events', basePath: '/events', infinite: true, live: true }) },
            addEventListener(name, handler) { listeners[name] = handler; },
            querySelectorAll: () => [],
        };
        const wrapper = scrollArea(Array.from({ length: 20 }, (_, index) => `${index + 1}`), 200);
        table.$refs = { tableScrollWrapper: wrapper };
        table.$watch = () => {};
        table.$nextTick = () => {};
        table.infiniteTableHeight = 240;
        table.freezeLiveColumnLayout = () => {};
        table.init();

        table.$nextTick = run => run();
        table.handleLiveSync();
        let ticks = [];
        table.$nextTick = run => { ticks.push(run); };

        const tableBody = { matches: selector => selector === '#table-body-events' };
        const beforeSwap = target => listeners['htmx:before:swap']({ detail: { ctx: { target } }, preventDefault() {} });
        const swap = rowIds => {
            beforeSwap(tableBody);
            wrapper.rowIds = rowIds;
            listeners['htmx:after:settle']({ target: tableBody });
        };
        const tick = () => {
            const due = ticks;
            ticks = [];
            due.forEach(run => run());
        };
        callback({ table, wrapper, beforeSwap, swap, tick });
    } finally {
        globalThis.htmx = previousHtmx;
        globalThis.window = previousWindow;
    }
}

test('a live refresh keeps the place the reader scrolled to while it was on its way', () => {
    for (const scrolledTo of [530, 90]) {
        duringLiveRefresh(({ wrapper, swap, tick }) => {
            wrapper.scrollTop = scrolledTo;
            // The refresh brings a row above the ones in view.
            swap(['new', ...wrapper.rowIds]);
            tick();

            assert.equal(wrapper.scrollTop, scrolledTo + 40);
        });
    }
});

// A tick later, the browser could have painted the rows out of place, or
// moved on with the reader's scrolling, which the restore would then undo.
test('a live refresh puts the reader back in the task that swaps its rows', () => {
    duringLiveRefresh(({ wrapper, swap }) => {
        wrapper.scrollTop = 530;
        swap(['new', ...wrapper.rowIds]);

        assert.equal(wrapper.scrollTop, 570);
    });
});

test('a reader who reaches the top while a live refresh is on its way stays there', () => {
    duringLiveRefresh(({ wrapper, swap, tick }) => {
        wrapper.scrollTop = 0;
        swap(['new', ...wrapper.rowIds]);
        tick();

        assert.equal(wrapper.scrollTop, 0);
    });
});

// Setting the position, even to the one it has, ends a smooth scroll the
// reader started, such as the one back to the top.
test('a live refresh that moves no rows leaves the scroll position alone', () => {
    duringLiveRefresh(({ wrapper, swap, tick }) => {
        wrapper.scrollTop = 530;
        wrapper.writes = 0;
        swap([...wrapper.rowIds]);
        tick();

        assert.equal(wrapper.writes, 0);
        assert.equal(wrapper.scrollTop, 530);
    });
});

test('only the swap of the live refresh itself notes the place again', () => {
    duringLiveRefresh(({ table, wrapper, beforeSwap }) => {
        const noted = table.pendingViewportRestore;
        wrapper.scrollTop = 530;
        // An inline edit swaps one of the cells.
        beforeSwap({ matches: () => false });

        assert.equal(table.pendingViewportRestore, noted);
    });
});

test('forward prefetch stays idle while the user is scrolling towards retained rows', () => {
    const previousHtmx = globalThis.htmx;
    const previousObserver = globalThis.IntersectionObserver;
    let observeCallback;
    let requests = 0;
    globalThis.htmx = {
        values: () => ({}),
        ajax() {
            requests++;
            return Promise.resolve();
        },
    };
    globalThis.IntersectionObserver = class {
        constructor(callback) { observeCallback = callback; }
        observe() {}
        disconnect() {}
    };

    try {
        const table = createTable();
        table.loadedFromPage = 6;
        table.infiniteScrollDirection = 'previous';
        table.$refs = {};
        const sentinel = { setAttribute() {} };

        table.initInfiniteRow(sentinel, '15', 16, '/events/table/row');
        observeCallback([{ isIntersecting: true }]);

        assert.equal(requests, 0);
        assert.equal(table.infiniteRequestInFlight, false);
    } finally {
        globalThis.htmx = previousHtmx;
        globalThis.IntersectionObserver = previousObserver;
    }
});

// Back at page 1 with a full window, a forward load trimmed page 1 and the
// upper boundary loaded it straight back, in an endless request loop.
test('scrolling up at page 1 loads forward only while the window has room', () => {
    const previousHtmx = globalThis.htmx;
    const previousObserver = globalThis.IntersectionObserver;
    let observeCallback;
    const requested = [];
    globalThis.htmx = {
        values: () => ({}),
        ajax(_method, url) {
            requested.push(new URLSearchParams(url.split('?')[1]).get('page'));
            return new Promise(() => {});
        },
    };
    globalThis.IntersectionObserver = class {
        constructor(callback) { observeCallback = callback; }
        observe() {}
        disconnect() {}
    };

    try {
        const table = createTable();
        table.loadedFromPage = 1;
        table.infiniteScrollDirection = 'previous';
        table.$refs = {};
        table.getServerParams = () => ({});
        table.startLoading = () => {};
        let pages = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10];
        table.infinitePageWindow = () => ({ pages, from: pages[0], through: pages[pages.length - 1] });

        table.initInfiniteRow({ setAttribute() {} }, '10', 11, '/events/table/row');
        observeCallback([{ isIntersecting: true }]);
        assert.deepEqual(requested, []);
        assert.equal(table.infiniteRequestInFlight, false);

        pages = [1, 2, 3];
        table.initInfiniteRow({ setAttribute() {} }, '3', 4, '/events/table/row');
        observeCallback([{ isIntersecting: true }]);
        assert.deepEqual(requested, ['4']);

        table.infiniteRequestInFlight = false;
        table.infiniteScrollDirection = 'next';
        pages = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10];
        table.initInfiniteRow({ setAttribute() {} }, '10', 11, '/events/table/row');
        observeCallback([{ isIntersecting: true }]);
        assert.deepEqual(requested, ['4', '11']);
    } finally {
        globalThis.htmx = previousHtmx;
        globalThis.IntersectionObserver = previousObserver;
    }
});

test('callbacks queued by a disconnected infinite observer are ignored', () => {
    const previousHtmx = globalThis.htmx;
    const previousObserver = globalThis.IntersectionObserver;
    let observeCallback;
    let requests = 0;
    globalThis.htmx = {
        values: () => ({}),
        ajax() {
            requests++;
            return Promise.resolve();
        },
    };
    globalThis.IntersectionObserver = class {
        constructor(callback) { observeCallback = callback; }
        observe() {}
        disconnect() {}
    };

    try {
        const table = createTable();
        table.$refs = {};
        const sentinel = { setAttribute() {} };

        table.initInfiniteRow(sentinel, '10', 2, '/events/table/row');
        table.disconnectInfiniteObservers();
        observeCallback([{ isIntersecting: true }]);

        assert.equal(requests, 0);
        assert.equal(table.infiniteRequestInFlight, false);
    } finally {
        globalThis.htmx = previousHtmx;
        globalThis.IntersectionObserver = previousObserver;
    }
});

test('an upper boundary is rearmed when forward loading trims its previous page', () => {
    const attributes = new Set(['data-infinite-previous-triggered']);
    const firstRow = {
        removeAttribute(name) { attributes.delete(name); },
    };
    const table = createTable();
    table.loadedFromPage = 6;
    table.infiniteRows = () => [firstRow];

    table.rearmInfinitePreviousBoundary();

    assert.equal(attributes.has('data-infinite-previous-triggered'), false);
});

test('changing scroll direction re-arms the matching infinite boundary', () => {
    const table = createTable();
    table.isInfinite = true;
    table.infiniteLastScrollTop = 600;
    table.infiniteScrollDirection = 'next';
    table.$nextTick = callback => callback();
    let reconciles = 0;
    table.reconcileTable = () => { reconciles++; };
    const wrapper = { scrollTop: 0, clientHeight: 400 };

    table.handleInfiniteScroll({ currentTarget: wrapper });

    assert.equal(table.infiniteScrollDirection, 'previous');
    assert.equal(table.infiniteLastScrollTop, 0);
    assert.equal(reconciles, 1);
});

test('scroll direction changes cannot re-arm rows during a table reload', () => {
    const table = createTable();
    table.isInfinite = true;
    table.tableReloadInFlight = true;
    table.infiniteLastScrollTop = 600;
    table.infiniteScrollDirection = 'next';
    table.$nextTick = callback => callback();
    let reconciles = 0;
    table.reconcileTable = () => { reconciles++; };

    table.handleInfiniteScroll({
        currentTarget: { scrollTop: 0, clientHeight: 400 },
    });

    assert.equal(table.infiniteScrollDirection, 'previous');
    assert.equal(reconciles, 0);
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

test('background refresh disconnects infinite observers before issuing', () => {
    const table = createTable();
    table.isInfinite = true;
    table.liveRefreshThrottleMs = 0;
    let disconnected = 0;
    table._infiniteObservers = [{ disconnect() { disconnected++; } }];
    table.triggerTableUpdate = () => {};

    table.refreshInBackground();

    assert.equal(disconnected, 1);
    assert.deepEqual(table._infiniteObservers, []);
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

test('infinite scroll top control appears after scrolling and preserves horizontal position', () => {
    const table = createTable();
    const calls = [];
    const wrapper = {
        clientHeight: 400,
        scrollTop: 250,
        scrollLeft: 35,
        scrollTo(options) { calls.push(options); },
    };
    table.isInfinite = true;
    table.$refs = { tableScrollWrapper: wrapper };

    table.handleInfiniteScroll({ currentTarget: wrapper });
    assert.equal(table.infiniteCanScrollToTop, true);

    table.scrollInfiniteTableToTop();
    assert.deepEqual(calls, [{ top: 0, left: 35, behavior: 'smooth' }]);
});

test('infinite scroll top control reloads page one after the retained window advances', () => {
    const table = createTable();
    table.isInfinite = true;
    table.loadedFromPage = 4;
    table.page = 1;
    table.$refs = { tableScrollWrapper: { scrollTop: 0, scrollLeft: 0, clientHeight: 400 } };
    let refreshes = 0;
    table.triggerTableUpdate = () => { refreshes++; };

    table.updateInfiniteScrollTopVisibility();
    table.scrollInfiniteTableToTop();

    assert.equal(table.infiniteCanScrollToTop, true);
    assert.equal(table.scrollInfiniteToTopAfterRefresh, true);
    assert.equal(refreshes, 1);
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

test('viewport restoration keeps the same row at the same visual offset', () => {
    const oldAnchor = {
        dataset: { rowId: '42' },
        getBoundingClientRect: () => ({ top: 150, bottom: 194 }),
    };
    const oldWrapper = {
        scrollTop: 320,
        scrollLeft: 18,
        getBoundingClientRect: () => ({ top: 100, bottom: 500 }),
        querySelector: () => ({ getBoundingClientRect: () => ({ bottom: 140 }) }),
        querySelectorAll: () => [oldAnchor],
    };

    const table = createTable();
    table.$refs = { tableScrollWrapper: oldWrapper };
    const snapshot = table.captureInfiniteViewport();
    assert.deepEqual(snapshot, {
        rowId: '42',
        rowOffset: 10,
        scrollTop: 320,
        scrollLeft: 18,
        atTop: false,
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
        scrollBy(_left, distance) { this.scrollTop += distance; },
        getBoundingClientRect: () => ({ top: 100, bottom: 500 }),
        querySelector: () => ({ getBoundingClientRect: () => ({ bottom: 140 }) }),
        querySelectorAll: () => [newAnchor],
    };
    table.$refs = { tableScrollWrapper: newWrapper };
    table.pendingViewportRestore = snapshot;

    table.restoreInfiniteViewport();

    assert.equal(newWrapper.scrollTop, 120);
    assert.equal(newWrapper.scrollLeft, 18);
    assert.equal(table.pendingViewportRestore, null);
});

test('live refresh keeps an infinite table exactly at the top', () => {
    const oldRow = {
        dataset: { rowId: 'first' },
        getBoundingClientRect: () => ({ top: 140, bottom: 184 }),
    };
    const oldWrapper = {
        scrollTop: 0,
        scrollLeft: 7,
        getBoundingClientRect: () => ({ top: 100, bottom: 500 }),
        querySelector: () => ({ getBoundingClientRect: () => ({ bottom: 140 }) }),
        querySelectorAll: () => [oldRow],
    };
    const table = createTable();
    table.$refs = { tableScrollWrapper: oldWrapper };
    assert.equal(table.captureInfiniteViewport().atTop, false);
    const snapshot = table.captureInfiniteViewport({ preserveTop: true });

    const shiftedRow = {
        dataset: { rowId: 'first' },
        getBoundingClientRect: () => ({ top: 228, bottom: 272 }),
    };
    const newWrapper = {
        scrollTop: 88,
        scrollLeft: 0,
        getBoundingClientRect: () => ({ top: 100, bottom: 500 }),
        querySelector: () => ({ getBoundingClientRect: () => ({ bottom: 140 }) }),
        querySelectorAll: () => [shiftedRow],
    };
    table.$refs = { tableScrollWrapper: newWrapper };

    table.restoreInfiniteViewportSnapshot(snapshot);

    assert.equal(snapshot.atTop, true);
    assert.equal(newWrapper.scrollTop, 0);
    assert.equal(newWrapper.scrollLeft, 7);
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
