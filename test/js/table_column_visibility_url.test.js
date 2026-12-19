import test from 'node:test';
import assert from 'node:assert/strict';

import createTable from '../../static/js/components/table.js';

function mountTable({ hiddenColumns, defaultHiddenColKeys }) {
    const previousWindow = globalThis.window;
    const urls = [];
    globalThis.window = {
        location: { pathname: '/people', search: '' },
        history: { state: null, replaceState(_state, _title, url) { urls.push(url); } },
        addEventListener() {},
        removeEventListener() {},
    };
    const table = createTable();
    table.$el = {
        dataset: {
            tableConfig: JSON.stringify({
                feid: 'people',
                basePath: '/people',
                allToggleableColKeys: ['country', 'email'],
                defaultHiddenColKeys,
                initialState: { page: 1, perPage: 10, filters: {}, sorts: {}, hiddenColumns },
            }),
        },
        addEventListener() {},
    };
    table.$watch = () => {};
    table.$nextTick = callback => callback();
    table.reconcileTable = () => {};
    table.triggerTableUpdate = () => {};
    table.init();
    return { table, urls, restore() { globalThis.window = previousWindow; } };
}

// Showing the only column hidden by default left nothing hidden, so nothing
// went into the URL, and a reload or a shared link hid the column again.
test('showing every column, a column hidden by default among them, is kept in the URL', () => {
    const mounted = mountTable({ hiddenColumns: ['country'], defaultHiddenColKeys: ['country'] });
    try {
        mounted.table.hiddenColumns = [];
        mounted.table.updateBrowserURL();
        assert.match(mounted.urls.at(-1), /people_hidden_cols=(&|$)/);

        mounted.table.hiddenColumns = ['country', 'email'];
        mounted.table.updateBrowserURL();
        assert.match(mounted.urls.at(-1), /people_hidden_cols=country%2Cemail/);

        // Columns as the table sets them leave the table's defaults to apply.
        mounted.table.hiddenColumns = ['country'];
        mounted.table.updateBrowserURL();
        assert.doesNotMatch(mounted.urls.at(-1), /hidden_cols/);
    } finally {
        mounted.restore();
    }
});

test('a table with no column hidden by default keeps a hidden one in the URL, and none when all show', () => {
    const mounted = mountTable({ hiddenColumns: [], defaultHiddenColKeys: [] });
    try {
        mounted.table.hiddenColumns = ['email'];
        mounted.table.updateBrowserURL();
        assert.match(mounted.urls.at(-1), /people_hidden_cols=email/);

        mounted.table.hiddenColumns = [];
        mounted.table.updateBrowserURL();
        assert.doesNotMatch(mounted.urls.at(-1), /hidden_cols/);
    } finally {
        mounted.restore();
    }
});

// Every request carried the hidden columns, so a state the server stores
// (LoadTableStateUsing) kept the columns the table hid by default then as the
// user's choice, and a column an app added later, hidden by default, showed.
test('a request carries the hidden columns only when they differ from the defaults', () => {
    const mounted = mountTable({ hiddenColumns: ['country'], defaultHiddenColKeys: ['country'] });
    try {
        assert.equal(Object.hasOwn(mounted.table.getServerParams(), 'hidden_cols'), false);

        mounted.table.hiddenColumns = [];
        assert.equal(mounted.table.getServerParams().hidden_cols, '');

        mounted.table.hiddenColumns = ['country', 'email'];
        assert.equal(mounted.table.getServerParams().hidden_cols, 'country,email');
    } finally {
        mounted.restore();
    }
});
