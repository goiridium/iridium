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

test('deselecting one visible row clears the select all checkbox', () => {
    const selectAll = { checked: true, indeterminate: false };
    const rows = ['1', '2', '3'];
    const table = createTable();
    table.selectedRows = [...rows];
    table.tableRoot = {
        querySelector: () => selectAll,
        querySelectorAll: () => rows.map(rowId => ({ dataset: { rowId } })),
    };

    table.deselectRow('2');

    assert.deepEqual(table.selectedRows, ['1', '3']);
    assert.equal(selectAll.checked, false);
});

test('syncing rows preserves selections that are no longer rendered', () => {
    const table = createTable();
    table.selectedRows = ['1', '2', '4'];
    table._infiniteObservers = [];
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
    assert.deepEqual(table.selectedRows, ['1', '2', '4']);
});

test('changing pages, search, or filters preserves selected rows', () => {
    globalThis.window = { dispatchEvent() {} };
    const table = createTable();
    table.selectedRows = ['1', '4'];
    table.filters = { status: 'active' };
    table.page = 3;
    table.$nextTick = callback => callback();
    table.updateAndRefresh = () => {};

    table.setPage(2);
    table.setSearch('archived');
    assert.deepEqual(table.selectedRows, ['1', '4']);

    table.setFilter('status', 'archived');
    assert.deepEqual(table.selectedRows, ['1', '4']);

    table.clearFilter('status');
    assert.deepEqual(table.selectedRows, ['1', '4']);
    delete globalThis.window;
});

test('live selection invalidation removes only the specified rows', () => {
    globalThis.window = {
        location: { search: '', pathname: '/records' },
        history: { replaceState() {} },
    };
    const selectAll = { checked: true, indeterminate: false };
    const table = createTable();
    table.isLive = true;
    table.feId = 'records';
    table.selectedRows = ['1', '2', '3'];
    table.tableRoot = {
        querySelector: () => selectAll,
        querySelectorAll: () => ['1', '2', '3'].map(rowId => ({ dataset: { rowId } })),
    };

    table.handleLiveSelectionInvalidation({ detail: { id: '2' } });

    assert.deepEqual(table.selectedRows, ['1', '3']);
    assert.equal(selectAll.checked, false);
    assert.equal(selectAll.indeterminate, true);
    assert.equal(table.selectedRowCount, 2);
    delete globalThis.window;
});

test('selection invalidation is ignored by tables that are not live', () => {
    const table = createTable();
    table.selectedRows = ['1', '2'];

    table.handleLiveSelectionInvalidation({ detail: { ids: ['1', '2'] } });

    assert.deepEqual(table.selectedRows, ['1', '2']);
});

test('left and right arrow keys move between paginated table pages', () => {
	globalThis.document = { querySelectorAll: () => [{}] };
	const table = createTable();
	table.page = 2;
	table.tableRoot = {
		querySelector: selector => ({ disabled: selector === '.paginator-btn-prev' ? false : false }),
	};
	const event = key => ({
		key,
		target: {},
		preventDefault() { this.prevented = true; },
	});

	const right = event('ArrowRight');
	table.handlePaginationKeydown(right);
	assert.equal(table.page, 3);
	assert.equal(right.prevented, true);

	const left = event('ArrowLeft');
	table.handlePaginationKeydown(left);
	assert.equal(table.page, 2);
	assert.equal(left.prevented, true);
	delete globalThis.document;
});

test('pagination arrow keys ignore editable controls and disabled boundaries', () => {
	globalThis.document = { querySelectorAll: () => [{}] };
	const table = createTable();
	table.page = 1;
	table.tableRoot = {
		querySelector: () => ({ disabled: true }),
	};

	table.handlePaginationKeydown({
		key: 'ArrowRight',
		target: { closest: selector => selector.startsWith('input') ? {} : null },
		preventDefault() { throw new Error('editable controls must keep arrow keys'); },
	});
	table.handlePaginationKeydown({
		key: 'ArrowLeft',
		target: {},
		preventDefault() { throw new Error('disabled pagination must keep arrow keys'); },
	});

    assert.equal(table.page, 1);
    delete globalThis.document;
});

test('successful bulk actions clear selected rows and reset select all', () => {
    globalThis.window = {
        location: { search: '', pathname: '/records' },
        history: { replaceState() {} },
    };
    const selectAll = { checked: true, indeterminate: true };
    const table = createTable();
    table.selectedRows = ['1', '2'];
    table.tableRoot = { querySelector: () => selectAll };
    const bulkActions = { closest: () => table.tableRoot };

    table.handleBulkActionRequestFinished({
        detail: {
            successful: true,
            elt: { closest: selector => selector === '.ir-table-bulk-actions' ? bulkActions : null },
        },
    });

    assert.deepEqual(table.selectedRows, []);
    assert.equal(selectAll.checked, false);
    assert.equal(selectAll.indeterminate, false);
    delete globalThis.window;
});

test('row sync clears a stale select all checkbox after table content refreshes', () => {
    const selectAll = { checked: true, indeterminate: true };
    const table = createTable();
    table.selectedRows = [];
    table._infiniteObservers = [];
    table.tableRoot = {
        querySelector: () => selectAll,
        querySelectorAll: () => [{ dataset: { rowId: '11' } }],
    };

    table.syncRows();

    assert.equal(selectAll.checked, false);
    assert.equal(selectAll.indeterminate, false);
});

test('failed bulk actions keep selected rows selected', () => {
    const table = createTable();
    table.selectedRows = ['1', '2'];

    table.handleBulkActionRequestFinished({
        detail: {
            successful: false,
            elt: { closest: () => ({}) },
        },
    });

    assert.deepEqual(table.selectedRows, ['1', '2']);
});
