import test from 'node:test';
import assert from 'node:assert/strict';

import createTable from '../../static/js/components/table.js';

function mountTable({ defaultPerPage, perPage, search = '' }) {
    const previousWindow = globalThis.window;
    const urls = [];
    globalThis.window = {
        location: { pathname: '/events', search },
        history: { replaceState(_state, _title, url) { urls.push(url); } },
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
        dispatch(name, detail) { rootListeners.get(name)({ detail }); },
        restore() { globalThis.window = previousWindow; },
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
