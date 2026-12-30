import test from 'node:test';
import assert from 'node:assert/strict';

import createTable from '../../static/js/components/table.js';

function mountTable({ defaultPerPage, perPage, search = '', historyState = null, stored = null }) {
    const previousWindow = globalThis.window;
    const previousStorage = globalThis.localStorage;
    globalThis.localStorage = { getItem: () => JSON.stringify(stored && { version: 1, state: stored }), setItem() {} };
    const urls = [];
    const states = [];
    globalThis.window = {
        location: { pathname: '/events', search },
        history: {
            state: historyState,
            replaceState(state, _title, url) { states.push(state); urls.push(url); },
        },
        addEventListener() {},
        removeEventListener() {},
    };
    const rootListeners = new Map();
    const table = createTable();
    table.$el = {
        dataset: {
            tableConfig: JSON.stringify({
                feid: 'events',
                basePath: '/events',
                defaultPerPage,
                perPageSizes: [25, 10, 50],
                persistLocal: stored !== null,
                initialState: { page: 1, perPage, filters: {}, sorts: {} },
            }),
        },
        addEventListener(name, handler) { rootListeners.set(name, handler); },
    };
    table.$watch = () => {};
    table.$nextTick = callback => callback();
    table.reconcileTable = () => {};
    table.triggerTableUpdate = () => {};
    table.init();
    return {
        table,
        urls,
        states,
        dispatch(name, detail) { rootListeners.get(name)({ detail }); },
        restore() {
            globalThis.window = previousWindow;
            globalThis.localStorage = previousStorage;
        },
    };
}

test('a page size other than the table default is always sent and kept in the URL', () => {
    const mounted = mountTable({ defaultPerPage: 25, perPage: 25 });
    try {
        const { table } = mounted;
        assert.equal(table.perPage, 25);
        assert.equal(table.getServerParams().per_page, 25);

        // The select reports its keys as strings.
        mounted.dispatch('table-pagination:change', { perPage: '10' });

        assert.equal(table.perPage, 10);
        assert.equal(table.page, 1);
        assert.equal(table.getServerParams().per_page, 10);
        assert.match(mounted.urls.at(-1), /events_per_page=10/);

        mounted.dispatch('table-pagination:change', { perPage: '25' });

        assert.equal(table.getServerParams().per_page, 25);
        assert.doesNotMatch(mounted.urls.at(-1), /per_page/);
    } finally {
        mounted.restore();
    }
});

// The server shows its default instead of a size the table doesn't offer. The
// page does the same with a saved one, or its pager would count pages of the
// wrong size.
test('a saved page size the table no longer offers gives way to the default', () => {
    for (const [saved, shown] of [[7, 25], [50, 50]]) {
        const mounted = mountTable({ defaultPerPage: 25, perPage: 25, stored: { page: 1, perPage: saved } });
        try {
            assert.equal(mounted.table.perPage, shown);
            assert.equal(mounted.table.getServerParams().per_page, shown);
        } finally {
            mounted.restore();
        }
    }
});

// Selected row ids were written into the URL but never read back, and went
// stale because selecting rows doesn't rewrite it.
test('the URL carries no selected row ids, and drops a stale one', () => {
    const mounted = mountTable({ defaultPerPage: 25, perPage: 25, search: '?events_selected=3,4' });
    try {
        mounted.table.selectedRows = ['7', '8'];
        mounted.table.updateBrowserURL();
        assert.doesNotMatch(mounted.urls.at(-1), /selected/);
    } finally {
        mounted.restore();
    }
});

// htmx joins an array value with commas, so an id containing a comma
// reached the server as two ids.
test('selected row ids are sent as one JSON array', () => {
    const mounted = mountTable({ defaultPerPage: 25, perPage: 25 });
    try {
        mounted.table.selectedRows = ['Smith, J', 'Lee'];
        const vals = JSON.parse(mounted.table.getSelectedRowsJSON());
        assert.equal(typeof vals.ids, 'string');
        assert.deepEqual(JSON.parse(vals.ids), ['Smith, J', 'Lee']);
    } finally {
        mounted.restore();
    }
});

test('rewriting the URL keeps the history entry state htmx restores from', () => {
    // htmx only restores an entry on Back while its state says htmx wrote it.
    const historyState = { htmx: true };
    const mounted = mountTable({ defaultPerPage: 25, perPage: 25, historyState });
    try {
        mounted.dispatch('table-pagination:change', { perPage: '10' });

        assert.match(mounted.urls.at(-1), /events_per_page=10/);
        assert.equal(mounted.states.at(-1), historyState);
    } finally {
        mounted.restore();
    }
});
