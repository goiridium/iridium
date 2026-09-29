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

test('clicking a selectable row toggles its selection', () => {
    const table = createTable();
    const row = {
        dataset: { rowId: '42' },
        hasAttribute: () => false,
    };
    const event = {
        currentTarget: row,
        target: { closest: () => null },
        shiftKey: false,
    };

    table.selectTableRow(event);
    assert.deepEqual(table.selectedRows, ['42']);

    table.selectTableRow(event);
    assert.deepEqual(table.selectedRows, []);
});

test('click-to-select waits for a possible double-click before committing selection', async () => {
    const dispatched = [];
    const table = createTable();
    table.rowDoubleClickDelayMs = 10;
    const row = {
        dataset: { rowId: '42' },
        hasAttribute: name => name === 'data-row-double-click' || name === 'data-row-click-to-select',
        dispatchEvent: event => dispatched.push(event.type),
    };
    const click = {
        currentTarget: row,
        target: { closest: () => null },
        shiftKey: false,
        preventDefault() {},
        stopImmediatePropagation() {},
    };

    table.selectTableRow(click);
    assert.deepEqual(table.selectedRows, []);
    table.selectTableRow(click);
    assert.deepEqual(table.selectedRows, []);

    table.doubleClickTableRow({
        currentTarget: row,
        target: row,
        shiftKey: false,
        preventDefault() {},
        stopPropagation() {},
    });
    await new Promise(resolve => setTimeout(resolve, 20));

    assert.deepEqual(table.selectedRows, []);
    assert.deepEqual(dispatched, ['row-double-click']);
});

test('a delayed row selection cannot select a row removed by a table swap', async () => {
    const table = createTable();
    table.rowDoubleClickDelayMs = 10;
    const row = {
        dataset: { rowId: '42' },
        isConnected: true,
        hasAttribute: () => true,
    };
    table.tableRoot = {
        contains: element => element === row,
    };

    table.selectTableRow({
        currentTarget: row,
        target: { closest: () => null },
        shiftKey: false,
    });
    table.handleTableBeforeSwap({ detail: { ctx: { target: table.tableRoot } } });
    row.isConnected = false;
    await new Promise(resolve => setTimeout(resolve, 20));

    assert.deepEqual(table.selectedRows, []);
});

test('separate clicks on a row toggle selection back and forth', async () => {
    const table = createTable();
    table.rowDoubleClickDelayMs = 10;
    const row = {
        dataset: { rowId: '42' },
        hasAttribute: () => true,
    };
    const click = {
        currentTarget: row,
        target: { closest: () => null },
        shiftKey: false,
    };

    table.selectTableRow(click);
    assert.deepEqual(table.selectedRows, []);
    await new Promise(resolve => setTimeout(resolve, 20));
    assert.deepEqual(table.selectedRows, ['42']);

    table.selectTableRow(click);
    assert.deepEqual(table.selectedRows, ['42']);
    await new Promise(resolve => setTimeout(resolve, 20));
    assert.deepEqual(table.selectedRows, []);

    table.selectTableRow(click);
    assert.deepEqual(table.selectedRows, []);
    await new Promise(resolve => setTimeout(resolve, 20));
    assert.deepEqual(table.selectedRows, ['42']);
});

test('single and double click operations do not both run on a double-click', async () => {
    const dispatched = [];
    const table = createTable();
    table.rowDoubleClickDelayMs = 10;
    const row = {
        dataset: { rowId: '42' },
        hasAttribute: name => name === 'data-row-double-click',
        querySelector: selector => selector === '[data-row-click-target]' ? {
            dispatchEvent: event => dispatched.push(event.type),
        } : {
            dispatchEvent: event => dispatched.push(event.type),
        },
    };
    const click = {
        currentTarget: row,
        target: { closest: () => null },
        shiftKey: false,
        preventDefault() {},
        stopImmediatePropagation() {},
    };

    table.clickTableRow(click);
    assert.deepEqual(dispatched, []);

    table.doubleClickTableRow({
        currentTarget: row,
        target: row,
        shiftKey: false,
        preventDefault() {},
        stopPropagation() {},
    });
    await new Promise(resolve => setTimeout(resolve, 20));

    assert.deepEqual(dispatched, ['row-double-click']);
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

test('row reconciliation restores replacement checkboxes from retained selections', () => {
    const selectAll = { checked: false, indeterminate: false };
    const selectedControl = { checked: false };
    const unselectedControl = { checked: true };
    const table = createTable();
    table.selectedRows = ['1', '3'];
    table._infiniteObservers = [];
    table.tableRoot = {
        querySelector: selector => selector === '[data-table-select-all]' ? selectAll : null,
        querySelectorAll(selector) {
            if (selector === 'tr[data-row-id]') {
                return [
                    { dataset: { rowId: '1' }, querySelector: () => selectedControl },
                    { dataset: { rowId: '2' }, querySelector: () => unselectedControl },
                ];
            }
            return [];
        },
    };

    table.syncRows();

    assert.equal(selectedControl.checked, true);
    assert.equal(unselectedControl.checked, false);
    assert.equal(selectAll.checked, false);
    assert.equal(selectAll.indeterminate, true);
    assert.deepEqual(table.selectedRows, ['1', '3']);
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

test('live refresh removes selections for rows that disappear from the refreshed data', () => {
    globalThis.window = {
        location: { search: '', pathname: '/records' },
        history: { replaceState() {} },
    };
    const table = createTable();
    const selectAll = { checked: true, indeterminate: false };
    table.feId = 'records';
    table.selectedRows = ['1', '2', 'off-page'];
    table.pendingLiveSelectionRowIds = ['1', '2'];
    table.tableRoot = {
        querySelector: () => selectAll,
        querySelectorAll: () => [{ dataset: { rowId: '2' } }],
    };

    table.handleTableAfterSwap({
        detail: { ctx: { target: { id: 'table-body-records' } } },
    });

    assert.deepEqual(table.selectedRows, ['2', 'off-page']);
    assert.equal(table.pendingLiveSelectionRowIds, null);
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

test('pagination arrow keys follow the rendered page when client state is stale', () => {
	globalThis.document = { querySelectorAll: () => [{}] };
	const table = createTable();
	// The server moved an out-of-range page 5 back to page 3 and rendered
	// previous/next for pages 2 and 4.
	table.page = 5;
	table.tableRoot = {
		querySelector: selector => ({
			disabled: false,
			dataset: { page: selector === '.paginator-btn-prev' ? '2' : '4' },
		}),
	};
	const event = key => ({ key, target: {}, preventDefault() {} });

	table.handlePaginationKeydown(event('ArrowLeft'));
	assert.equal(table.page, 2);
	table.handlePaginationKeydown(event('ArrowRight'));
	assert.equal(table.page, 4);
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

test('up and down arrows navigate rendered table rows', () => {
    const previousDocument = globalThis.document;
    const table = createTable();
    const focused = [];
    const rows = ['1', '2', '3'].map(rowId => ({
        dataset: { rowId },
        focus() { focused.push(rowId); },
        scrollIntoView() {},
    }));
    table.tableRoot = {
        querySelectorAll: selector => selector === 'tbody tr[data-row-id]' ? rows : [],
    };
    globalThis.document = { querySelectorAll: () => [table.tableRoot] };
    const event = key => ({
        key,
        target: {},
        preventDefault() { this.defaultPrevented = true; },
    });

    try {
        table.handleRowNavigationKeydown(event('ArrowDown'));
        assert.equal(table.activeRowId, '1');

        table.handleRowNavigationKeydown(event('ArrowDown'));
        assert.equal(table.activeRowId, '2');

        table.handleRowNavigationKeydown(event('ArrowUp'));
        assert.equal(table.activeRowId, '1');
        assert.deepEqual(focused, ['1', '2', '1']);
    } finally {
        globalThis.document = previousDocument;
    }
});

test('space selects the active row and enter runs its click operation', () => {
    const previousDocument = globalThis.document;
    const table = createTable();
    let clicks = 0;
    const row = {
        dataset: { rowId: '42' },
        hasAttribute: name => name === 'data-row-selectable',
        getAttribute: name => name === 'hx-trigger' ? 'row-click' : null,
        click() { clicks++; },
    };
    table.tableRoot = {
        querySelectorAll: selector => selector === 'tbody tr[data-row-id]' ? [row] : [],
    };
    table.activeRowId = '42';
    globalThis.document = { querySelectorAll: () => [table.tableRoot] };
    const event = key => ({
        key,
        target: {},
        preventDefault() { this.defaultPrevented = true; },
    });

    try {
        table.handleRowNavigationKeydown(event(' '));
        assert.deepEqual(table.selectedRows, ['42']);

        table.handleRowNavigationKeydown(event('Enter'));
        assert.equal(clicks, 1);
    } finally {
        globalThis.document = previousDocument;
    }
});

test('typing while navigating rows moves input into the table search', () => {
    const previousDocument = globalThis.document;
    let focused = false;
    const searchInput = {
        value: '',
        focus() { focused = true; },
    };
    const table = createTable();
    table.tableRoot = {
        querySelector: selector => selector === '[data-table-search]' ? searchInput : null,
        querySelectorAll: () => [],
    };
    globalThis.document = { querySelectorAll: () => [table.tableRoot] };
    const event = {
        key: 'e',
        target: {},
        preventDefault() { this.defaultPrevented = true; },
    };

    try {
        table.handleRowNavigationKeydown(event);

        assert.equal(focused, true);
        assert.equal(table.search, 'e');
        assert.equal(event.defaultPrevented, true);
    } finally {
        globalThis.document = previousDocument;
    }
});

test('a row action shortcut on the focused row takes its key before the table search', () => {
    const previousDocument = globalThis.document;
    let focused = false;
    const searchInput = {
        value: '',
        focus() { focused = true; },
    };
    const table = createTable();
    table.search = '';
    table.tableRoot = {
        querySelector: selector => selector === '[data-table-search]' ? searchInput : null,
        querySelectorAll: () => [],
    };
    globalThis.document = { querySelector: () => null, querySelectorAll: () => [table.tableRoot] };
    const editButton = { dataset: { shortcutKey: 'E' }, disabled: false };
    const row = {
        closest: selector => selector === 'tr[data-row-id]' ? row : null,
        querySelectorAll: selector => selector === '[x-shortcut]' ? [editButton] : [],
    };
    const keydown = key => ({
        key,
        shiftKey: false,
        ctrlKey: false,
        metaKey: false,
        altKey: false,
        repeat: false,
        target: row,
        preventDefault() { this.defaultPrevented = true; },
    });

    try {
        const shortcutKey = keydown('e');
        table.handleRowNavigationKeydown(shortcutKey);
        assert.equal(table.search, '', 'the row action\'s key was typed into the table search');
        assert.equal(focused, false, 'the table search took focus from the row');
        assert.equal(shortcutKey.defaultPrevented, undefined, 'the table swallowed the row action\'s key');

        const otherKey = keydown('x');
        table.handleRowNavigationKeydown(otherKey);
        assert.equal(table.search, 'x', 'a key without a row shortcut no longer searches');
    } finally {
        globalThis.document = previousDocument;
    }
});

test('an inert row action leaves its key to the table search', () => {
    const previousDocument = globalThis.document;
    const previousGetComputedStyle = globalThis.getComputedStyle;
    const searchInput = { value: '', focus() {} };
    const table = createTable();
    table.tableRoot = {
        querySelector: selector => selector === '[data-table-search]' ? searchInput : null,
        querySelectorAll: () => [],
    };
    globalThis.document = { querySelector: () => null, querySelectorAll: () => [table.tableRoot] };
    globalThis.getComputedStyle = () => ({ position: 'static' });

    try {
        // The directive ignores these buttons, so the table must not hold the key for them.
        for (const [name, button] of [
            ['aria-disabled', { dataset: { shortcutKey: 'E' }, disabled: false, offsetParent: {}, getAttribute: name => name === 'aria-disabled' ? 'true' : null }],
            ['not rendered visible', { dataset: { shortcutKey: 'E' }, disabled: false, offsetParent: null, getAttribute: () => null }],
        ]) {
            table.search = '';
            const row = {
                closest: selector => selector === 'tr[data-row-id]' ? row : null,
                querySelectorAll: selector => selector === '[x-shortcut]' ? [button] : [],
            };
            const event = {
                key: 'e', shiftKey: false, ctrlKey: false, metaKey: false, altKey: false, repeat: false,
                target: row,
                preventDefault() { this.defaultPrevented = true; },
            };
            table.handleRowNavigationKeydown(event);
            assert.equal(table.search, 'e', `${name}: the key went nowhere (search ${JSON.stringify(table.search)})`);
        }
    } finally {
        globalThis.document = previousDocument;
        globalThis.getComputedStyle = previousGetComputedStyle;
    }
});

test('shifted typing searches with the resulting uppercase character', () => {
    const previousDocument = globalThis.document;
    const searchInput = {
        value: '',
        focus() {},
    };
    const table = createTable();
    table.search = '';
    table.tableRoot = {
        querySelector: selector => selector === '[data-table-search]' ? searchInput : null,
        querySelectorAll: () => [],
    };
    globalThis.document = {
        querySelector: () => null,
        querySelectorAll: () => [table.tableRoot],
    };
    const event = {
        key: 'A',
        shiftKey: true,
        target: {},
        preventDefault() { this.defaultPrevented = true; },
    };

    try {
        table.handleRowNavigationKeydown(event);

        assert.equal(table.search, 'A');
        assert.equal(event.defaultPrevented, true);
    } finally {
        globalThis.document = previousDocument;
    }
});

test('backspace removes the previous table search character', () => {
    const previousDocument = globalThis.document;
    const searchInput = {
        value: 'Ab',
        focus() {},
    };
    const table = createTable();
    table.search = 'Ab';
    table.tableRoot = {
        querySelector: selector => selector === '[data-table-search]' ? searchInput : null,
        querySelectorAll: () => [],
    };
    globalThis.document = {
        querySelector: () => null,
        querySelectorAll: () => [table.tableRoot],
    };
    const event = {
        key: 'Backspace',
        target: {},
        preventDefault() { this.defaultPrevented = true; },
    };

    try {
        table.handleRowNavigationKeydown(event);

        assert.equal(table.search, 'A');
        assert.equal(event.defaultPrevented, true);
    } finally {
        globalThis.document = previousDocument;
    }
});

test('table keyboard search is disabled while a modal overlay is open', () => {
    const previousDocument = globalThis.document;
    const searchInput = {
        value: '',
        selectionStart: 0,
        selectionEnd: 0,
        focus() { throw new Error('the hidden table search must not receive focus'); },
        setRangeText() { throw new Error('the hidden table search must not be edited'); },
        dispatchEvent() { throw new Error('the hidden table search must not refresh'); },
    };
    const table = createTable();
    table.tableRoot = {
        querySelector: selector => selector === '[data-table-search]' ? searchInput : null,
        querySelectorAll: () => [],
    };
    globalThis.document = {
        querySelector: selector => selector.includes('#global-modal') ? {} : null,
        querySelectorAll: () => [table.tableRoot],
    };
    const event = {
        key: 'A',
        target: {},
        preventDefault() { this.defaultPrevented = true; },
    };

    try {
        table.handleRowNavigationKeydown(event);

        assert.equal(searchInput.value, '');
        assert.equal(event.defaultPrevented, undefined);
    } finally {
        globalThis.document = previousDocument;
    }
});

test('down from search returns to rows and escape clears keyboard highlighting', () => {
    const table = createTable();
    let focused = 0;
    let blurred = 0;
    const row = {
        dataset: { rowId: '42' },
        focus() { focused++; },
        blur() { blurred++; },
        scrollIntoView() {},
    };
    const searchInput = {};
    table.tableRoot = {
        querySelector: selector => selector === '[data-table-search]' ? searchInput : null,
        querySelectorAll: selector => selector === 'tbody tr[data-row-id]' ? [row] : [],
    };
    const event = (key, target = {}) => ({
        key,
        target,
        preventDefault() { this.defaultPrevented = true; },
    });

    const down = event('ArrowDown', searchInput);
    table.handleRowNavigationKeydown(down);
    assert.equal(table.activeRowId, '42');
    assert.equal(table.rowKeyboardNavigationActive, true);
    assert.equal(focused, 1);
    assert.equal(down.defaultPrevented, true);

    table.handleRowNavigationKeydown(event('Escape', row));
    assert.equal(table.activeRowId, '');
    assert.equal(table.rowKeyboardNavigationActive, false);
    assert.equal(blurred, 1);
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
            ctx: {
                response: { status: 204 },
                sourceElement: { closest: selector => selector === '.ir-table-bulk-actions' ? bulkActions : null },
            },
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
            ctx: {
                response: { status: 500 },
                sourceElement: { closest: () => ({}) },
            },
        },
    });

    assert.deepEqual(table.selectedRows, ['1', '2']);
});
