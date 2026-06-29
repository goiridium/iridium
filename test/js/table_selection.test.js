import test from 'node:test';
import assert from 'node:assert/strict';

import createTable from '../../static/js/components/table.js';

test('select all visible rows does not duplicate existing selections', () => {
    const table = createTable();
    table.rowIds = ['stale'];
    table.selectedRows = ['1', '2'];
    table.tableRoot = {
        querySelectorAll(selector) {
            assert.equal(selector, 'tr[data-row-id]');
            return ['1', '2', '3'].map(rowId => ({ dataset: { rowId } }));
        },
    };

    table.toggleSelectAllVisibleRows();

    assert.deepEqual(table.rowIds, ['1', '2', '3']);
    assert.deepEqual(table.selectedRows, ['1', '2', '3']);
    assert.equal(table.selectedRowCount, 3);
});

test('syncing rows removes selections that are no longer rendered', () => {
    const table = createTable();
    table.selectedRows = ['1', '2', '2', '4'];
    table._infiniteObservers = [];
    table.updateBrowserURL = () => {};
    table.tableRoot = {
        querySelectorAll(selector) {
            if (selector === 'tr[data-row-id]') {
                return [
                    { dataset: { rowId: '2' } },
                    { dataset: { rowId: '3' } },
                ];
            }
            return [];
        },
    };

    table.syncRows();

    assert.deepEqual(table.rowIds, ['2', '3']);
    assert.deepEqual(table.selectedRows, ['2']);
});
