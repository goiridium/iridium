import test from 'node:test';
import assert from 'node:assert/strict';

import createTable from '../../static/js/components/table.js';
import createRowCheck from '../../static/js/components/table_row_check.js';
import { registerI18n } from '../../static/js/utils/i18n.js';

test('row checkboxes follow the current records after a bulk delete refresh reuses their nodes', () => {
    const table = createTable();
    const rows = ['1', '2'].map(rowId => ({
        dataset: { rowId },
        closest() { return this; },
    }));
    const checkboxes = rows.map(row => Object.assign(createRowCheck(), {
        $el: row,
        isRowSelected: id => table.isRowSelected(id),
        toggleRowSelection: id => table.toggleRowSelection(id),
    }));
    checkboxes.forEach(checkbox => checkbox.init?.());
    table.tableRoot = { querySelectorAll: () => rows };

    table.toggleSelectAllVisibleRows();
    assert.ok(checkboxes.every(checkbox => checkbox.rowSelected));
    table.clearAllSelections();

    rows.forEach((row, index) => { row.dataset.rowId = String(index + 3); });
    table.toggleSelectAllVisibleRows();

    assert.deepEqual(table.selectedRows, ['3', '4']);
    assert.ok(checkboxes.every(checkbox => checkbox.rowSelected));
    checkboxes[0].toggleRow();
    assert.deepEqual(table.selectedRows, ['4']);
    assert.equal(checkboxes[0].rowSelected, false);
    assert.equal(checkboxes[1].rowSelected, true);
});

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

test('a drag over the rows starts with the main button, which on a Mac is not Ctrl+click', t => {
    const own = Object.getOwnPropertyDescriptor(globalThis, 'navigator');
    const { document } = globalThis;
    t.after(() => {
        Object.defineProperty(globalThis, 'navigator', own);
        globalThis.document = document;
    });
    globalThis.document = { body: { style: {} }, addEventListener() {}, removeEventListener() {} };
    const press = (platform, event) => {
        Object.defineProperty(globalThis, 'navigator', { value: { platform }, configurable: true });
        const table = createTable();
        table.dragSelectRows = true;
        table.handleSelectableRowMouseDown({
            button: 0, target: { closest: () => null }, currentTarget: { dataset: { rowId: '42' } },
            preventDefault() {}, stopPropagation() {}, ...event,
        });
        return [table.isDragging, table.selectedRows.join()];
    };

    for (const platform of ['MacIntel', 'Win32']) {
        assert.deepEqual(press(platform, {}), [true, '42'], platform);
        assert.deepEqual(press(platform, { button: 2 }), [false, ''], platform);
    }
    assert.deepEqual(press('MacIntel', { ctrlKey: true }), [false, '']);
    assert.deepEqual(press('MacIntel', { ctrlKey: true, shiftKey: true }), [false, '']);
    assert.deepEqual(press('Win32', { ctrlKey: true }), [true, '42']);
});

// A drag let go over another row gives no row a click, and the next one was
// taken for it.
test('a drag drops its own click, and not a later one', t => {
    t.mock.timers.enable({ apis: ['setTimeout'] });
    const { document } = globalThis;
    t.after(() => { globalThis.document = document; });
    globalThis.document = Object.assign(new EventTarget(), { body: { style: {} } });
    const on = rowId => ({
        button: 0, target: { closest: () => null }, currentTarget: { dataset: { rowId }, hasAttribute: () => false },
        preventDefault() {}, stopPropagation() {}, stopImmediatePropagation() {},
    });

    for (const sameRow of [true, false]) {
        const table = createTable();
        table.dragSelectRows = true;
        table.handleSelectableRowMouseDown(on('1'));
        if (!sameRow) table.handleDragEnterEvent(on('2'));
        globalThis.document.dispatchEvent(new Event('mouseup'));
        if (sameRow) table.selectTableRow(on('1'));
        const dragged = sameRow ? ['1'] : ['1', '2'];
        assert.deepEqual(table.selectedRows, dragged);

        t.mock.timers.tick(0);
        table.selectTableRow(on('3'));
        assert.deepEqual(table.selectedRows, [...dragged, '3']);
    }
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

test('page up and page down move between paginated table pages', () => {
    globalThis.document = { querySelectorAll: () => [{}] };
    const table = createTable();
    table.page = 3;
    table.tableRoot = {
        querySelector: selector => ({
            disabled: false,
            dataset: { page: selector === '.paginator-btn-prev' ? '2' : '4' },
        }),
    };
    const event = key => ({ key, target: {}, preventDefault() { this.prevented = true; } });

    try {
        const down = event('PageDown');
        table.handlePaginationKeydown(down);
        assert.equal(table.page, 4);
        assert.equal(down.prevented, true);

        table.handlePaginationKeydown(event('PageUp'));
        assert.equal(table.page, 2);
    } finally {
        delete globalThis.document;
    }
});

test('home and end move to the first and last paginated pages', () => {
    globalThis.document = { querySelectorAll: () => [{}] };
    const table = createTable();
    const nav = { dataset: { currentPage: '3', lastPage: '9' } };
    table.page = 3;
    table.tableRoot = { querySelector: selector => selector === '[data-last-page]' ? nav : null };
    const event = key => ({ key, target: {}, preventDefault() { this.prevented = true; } });

    try {
        table.handlePaginationKeydown(event('End'));
        assert.equal(table.page, 9);

        nav.dataset.currentPage = '9';
        table.handlePaginationKeydown(event('Home'));
        assert.equal(table.page, 1);

        // Already on the first page: the key is left to the browser.
        nav.dataset.currentPage = '1';
        const home = event('Home');
        table.handlePaginationKeydown(home);
        assert.equal(home.prevented, undefined);
    } finally {
        delete globalThis.document;
    }
});

test('page keys leave a paginated table alone while a modal is open', () => {
    globalThis.document = {
        querySelectorAll: () => [{}],
        querySelector: () => ({}),
    };
    const table = createTable();
    table.page = 2;
    table.tableRoot = { querySelector: () => ({ disabled: false, dataset: { page: '3' } }) };

    try {
        table.handlePaginationKeydown({
            key: 'PageDown',
            target: {},
            preventDefault() { throw new Error('a modal keeps its page keys'); },
        });
        assert.equal(table.page, 2);
    } finally {
        delete globalThis.document;
    }
});

test('page up and page down scroll an infinite table by its visible rows', () => {
    globalThis.document = { querySelectorAll: () => [{}] };
    const table = createTable();
    const scrolls = [];
    table.isInfinite = true;
    table.$refs = {
        tableScrollWrapper: {
            clientHeight: 400,
            querySelector: () => ({ getBoundingClientRect: () => ({ height: 40 }) }),
            scrollBy(options) { scrolls.push(options); },
        },
    };
    table.tableRoot = {
        querySelectorAll: () => [{ dataset: { rowId: '1' }, getBoundingClientRect: () => ({ height: 30 }) }],
    };
    const event = (key, repeat = false) => ({ key, repeat, target: {}, preventDefault() { this.prevented = true; } });

    try {
        const down = event('PageDown');
        table.handlePaginationKeydown(down);
        table.handlePaginationKeydown(event('PageUp', true));
        table.handlePaginationKeydown(event('ArrowRight'));

        assert.equal(down.prevented, true);
        assert.deepEqual(scrolls, [
            { top: 330, left: 0, behavior: 'smooth' },
            { top: -330, left: 0, behavior: 'auto' },
        ]);
    } finally {
        delete globalThis.document;
    }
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

// A press scrolled a partly covered row into view, so the pointer was let go
// over another row and the click was lost.
test('the arrow keys scroll to the active row, and a press leaves the page where it is', () => {
    const previousDocument = globalThis.document;
    const table = createTable();
    const scrolled = [];
    const rows = ['1', '2'].map(rowId => ({
        dataset: { rowId },
        focus() {},
        scrollIntoView() { scrolled.push(rowId); },
    }));
    table.tableRoot = {
        querySelectorAll: selector => selector === 'tbody tr[data-row-id]' ? rows : [],
    };
    globalThis.document = { querySelectorAll: () => [table.tableRoot] };

    try {
        table.activateTableRowFromEvent({ currentTarget: rows[0], target: { closest: () => null } });
        assert.equal(table.activeRowId, '1');
        assert.deepEqual(scrolled, []);

        table.handleRowNavigationKeydown({ key: 'ArrowDown', target: {}, preventDefault() {} });
        assert.equal(table.activeRowId, '2');
        assert.deepEqual(scrolled, ['2']);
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

// The row marks a double-click operation with data-row-double-click, but its
// request sits on a hidden button, so the row's own hx-trigger never names
// row-double-click. Enter looked there and did nothing.
test('enter runs the active row\'s double-click operation', () => {
    const previousDocument = globalThis.document;
    const table = createTable();
    const dispatched = [];
    const target = { dispatchEvent(event) { dispatched.push(event.type); } };
    for (const clickToSelect of [false, true]) {
        dispatched.length = 0;
        const row = {
            dataset: { rowId: '7' },
            hasAttribute: name => name === 'data-row-double-click'
                || (clickToSelect && name === 'data-row-click-to-select'),
            getAttribute: () => null,
            querySelector: selector => selector === '[data-row-double-click-target]' ? target : null,
            click() { dispatched.push('click'); },
        };
        table.tableRoot = {
            querySelectorAll: selector => selector === 'tbody tr[data-row-id]' ? [row] : [],
        };
        table.activeRowId = '7';
        globalThis.document = { querySelectorAll: () => [table.tableRoot] };
        const event = {
            key: 'Enter',
            target: {},
            preventDefault() { this.defaultPrevented = true; },
        };

        try {
            table.handleRowNavigationKeydown(event);
            assert.deepEqual(dispatched, ['row-double-click'], `clickToSelect=${clickToSelect}`);
            assert.equal(event.defaultPrevented, true);
        } finally {
            globalThis.document = previousDocument;
        }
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

// A table whose page holds the given x-shortcut elements, with focus on
// activeElement, and a way to press a key the way the window listener does.
function shortcutTable(shortcutElements, activeElement) {
    const searchInput = { value: '', focused: false, focus() { this.focused = true; } };
    const table = createTable();
    table.search = '';
    table.tableRoot = {
        querySelector: selector => selector === '[data-table-search]' ? searchInput : null,
        querySelectorAll: () => [],
    };
    const documentRef = {
        activeElement,
        querySelector: () => null,
        querySelectorAll: selector => {
            if (selector === '[x-shortcut]') return shortcutElements;
            if (selector === '[data-table-root]') return [table.tableRoot];
            return [];
        },
    };
    const press = key => {
        const event = {
            key, shiftKey: false, ctrlKey: false, metaKey: false, altKey: false, repeat: false,
            target: documentRef.activeElement,
            preventDefault() { this.defaultPrevented = true; },
        };
        table.handleRowNavigationKeydown(event);
        return event;
    };
    return { table, searchInput, documentRef, press };
}

function shortcutButton(key, props = {}) {
    return { dataset: { shortcutKey: key }, disabled: false, offsetParent: {}, getAttribute: () => null, closest: () => null, ...props };
}

function tableRowWith(button) {
    const row = {
        closest: selector => selector === 'tr[data-row-id]' ? row : null,
        contains: node => node === row || node === button,
    };
    button.closest = selector => selector === 'tr[data-row-id]' ? row : null;
    return row;
}

test('a row action shortcut on the focused row takes its key before the table search', () => {
    const previousDocument = globalThis.document;
    const editButton = shortcutButton('E');
    const row = tableRowWith(editButton);
    const { table, searchInput, documentRef, press } = shortcutTable([editButton], row);
    globalThis.document = documentRef;

    try {
        const shortcutKey = press('e');
        assert.equal(table.search, '', 'the row action\'s key was typed into the table search');
        assert.equal(searchInput.focused, false, 'the table search took focus from the row');
        assert.equal(shortcutKey.defaultPrevented, undefined, 'the table swallowed the row action\'s key');

        press('x');
        assert.equal(table.search, 'x', 'a key without a row shortcut no longer searches');
    } finally {
        globalThis.document = previousDocument;
    }
});

test('an inert row action leaves its key to the table search', () => {
    const previousDocument = globalThis.document;
    const previousGetComputedStyle = globalThis.getComputedStyle;
    globalThis.getComputedStyle = () => ({ position: 'static' });

    try {
        // The directive ignores these buttons, so the table must not hold the key for them.
        for (const [name, props] of [
            ['aria-disabled', { getAttribute: name => name === 'aria-disabled' ? 'true' : null }],
            ['not rendered visible', { offsetParent: null }],
        ]) {
            const button = shortcutButton('E', props);
            const row = tableRowWith(button);
            const { table, documentRef, press } = shortcutTable([button], row);
            globalThis.document = documentRef;
            press('e');
            assert.equal(table.search, 'e', `${name}: the key went nowhere (search ${JSON.stringify(table.search)})`);
        }
    } finally {
        globalThis.document = previousDocument;
        globalThis.getComputedStyle = previousGetComputedStyle;
    }
});

// The table types a key pressed outside its inputs into its search. With a
// plain-letter shortcut on the page (a header action's N), the letter both ran
// the action and went into the search, reloading the table filtered by it.
test('a page shortcut takes its key before the table search', () => {
    const previousDocument = globalThis.document;
    const pageBody = { closest: () => null };
    const newButton = shortcutButton('N');
    const editButton = shortcutButton('E');
    tableRowWith(editButton);
    const { table, searchInput, documentRef, press } = shortcutTable([newButton, editButton], pageBody);
    globalThis.document = documentRef;

    try {
        const shortcutKey = press('n');
        assert.equal(table.search, '', 'the page shortcut\'s key was typed into the table search');
        assert.equal(searchInput.focused, false, 'the table search took focus');
        assert.equal(shortcutKey.defaultPrevented, undefined, 'the table swallowed the page shortcut\'s key');

        // A row's shortcut does not fire with no row focused, so its key searches.
        press('e');
        assert.equal(table.search, 'e', 'the key of a row shortcut that cannot fire went nowhere');
    } finally {
        globalThis.document = previousDocument;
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

// Most browsers leave the focus on a checkbox that was clicked, and the
// table's keys did nothing there.
test("the table's keys work on a row's checkbox, which keeps Space and Enter", t => {
    const { document } = globalThis;
    t.after(() => { globalThis.document = document; });
    const focused = [];
    const rows = ['1', '2', '3', '4'].map(rowId => ({
        dataset: { rowId }, hasAttribute: () => true, scrollIntoView() {}, focus() { focused.push(rowId); },
    }));
    const table = createTable();
    table.tableRoot = {
        querySelector: selector => (selector === '[data-table-search]' ? { focus() {} } : null),
        querySelectorAll: () => rows,
    };
    globalThis.document = { querySelector: () => null, querySelectorAll: () => [table.tableRoot] };
    const press = key => {
        const box = {
            matches: selector => selector.includes('[data-table-select-row]'),
            closest: selector => (selector === '[data-table-root]' ? table.tableRoot : selector.startsWith('tr') ? rows[2] : box),
        };
        const event = { key, target: box, preventDefault() { this.defaultPrevented = true; } };
        table.handleRowNavigationKeydown(event);
        table.handlePaginationKeydown(event);
        return event.defaultPrevented === true;
    };

    table.activeRowId = '1';
    assert.equal(press('ArrowDown'), true);
    assert.equal(press('ArrowUp'), true);
    assert.deepEqual(focused, ['4', '2'], "from the checkbox's row, not from the active one");
    assert.equal(press(' '), false);
    assert.equal(press('Enter'), false);
    assert.deepEqual(table.selectedRows, [], 'the browser ticks the box');
    assert.equal(press('o'), true);
    assert.equal(table.search, 'o');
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
    table.tableRoot = {
        querySelector: () => selectAll,
        querySelectorAll: () => [{ dataset: { rowId: '11' } }],
    };

    table.syncRows();

    assert.equal(selectAll.checked, false);
    assert.equal(selectAll.indeterminate, false);
});

// To htmx, an answer that asks to sign in is a success, though nothing ran.
test('failed bulk actions keep selected rows selected', () => {
    const table = createTable();
    table.tableRoot = {};
    table.clearAllSelectionsFromTable = () => { table.selectedRows = []; };
    const bulkActions = { closest: () => table.tableRoot };

    for (const response of [
        { status: 500 },
        { status: 200, headers: new Headers({ 'X-Iridium-Sign-In': 'true' }) },
    ]) {
        table.selectedRows = ['1', '2'];
        table.handleBulkActionRequestFinished({
            detail: { ctx: { response, sourceElement: { closest: () => bulkActions } } },
        });
        assert.deepEqual(table.selectedRows, ['1', '2'], `status ${response.status}`);
    }
});

// translatePage registers a page in lang with messages, until the test ends.
function translatePage(t, lang, messages) {
    const register = (language, catalogue) => registerI18n({
        documentElement: { lang: language },
        getElementById: () => ({ getAttribute: name => (name === 'data-messages' ? JSON.stringify(catalogue) : null) }),
    });
    t.after(() => register('en', {}));
    register(lang, messages);
}

test('the bulk bar writes its count for the language of the page', t => {
    const table = createTable();
    table.selectedRows = Array.from({ length: 1234 }, (_, index) => String(index));

    translatePage(t, 'en', { 'ui.table.selected_count': '{0} selected' });
    assert.equal(table.selectedRowCountLabel(), '1,234 selected');
    translatePage(t, 'de', { 'ui.table.selected_count': '{0} ausgewählt' });
    assert.equal(table.selectedRowCountLabel(), '1.234 ausgewählt');
    assert.equal(table.selectedRowCount, 1234);
});

test('a bulk confirmation counts the selected rows', t => {
    const table = createTable();
    translatePage(t, 'de', {
        'ui.confirm.selected_rows': 'Dies gilt für {0} ausgewählte Zeilen.',
        'ui.confirm.selected_rows_one': 'Dies gilt für 1 ausgewählte Zeile.',
    });
    table.selectedRows = Array.from({ length: 1234 }, (_, index) => String(index));
    assert.equal(table.selectedRowsConfirmation(), 'Dies gilt für 1.234 ausgewählte Zeilen.');
    table.selectedRows = ['7'];
    assert.equal(table.selectedRowsConfirmation(), 'Dies gilt für 1 ausgewählte Zeile.');
});

// matchingTable is a table that shows total rows, those in shown, for its
// search and filters, with the requests "Select all" makes and the toasts the
// reader sees.
function matchingTable(t, { total, shown = [], limit = 1000, filters = {} }) {
    const requests = [];
    const toasts = [];
    const previous = { htmx: globalThis.htmx, window: globalThis.window };
    t.after(() => Object.assign(globalThis, previous));
    globalThis.htmx = {
        ajax: (verb, path, options) => new Promise(resolve => requests.push({ verb, path, options, resolve })),
    };
    globalThis.window = {
        location: { search: '', pathname: '/cities' },
        history: { replaceState() {} },
        dispatchEvent: event => toasts.push(event.detail),
    };
    const table = createTable();
    table.feId = 'cities';
    table.basePath = '/cities/';
    table.filters = filters;
    table.selectionLimit = limit;
    table.tableRoot = {
        querySelector: () => null,
        querySelectorAll: selector => (selector === '[data-total-records]'
            ? [{ dataset: { totalRecords: String(total) } }]
            : shown.map(rowId => ({ dataset: { rowId } }))),
    };
    table.syncRows();
    table._shownState = table.tableStateSnapshot();

    // The server's answer to a request, which htmx hands to the page, and
    // then finishes.
    const answer = async (request, body, { status = 200, type = 'application/json' } = {}) => {
        const event = {
            prevented: false,
            preventDefault() { this.prevented = true; },
            detail: {
                ctx: {
                    sourceElement: request.options.source,
                    sourceEvent: request.options.event,
                    response: { status, headers: new Headers({ 'Content-Type': type }) },
                    text: type === 'application/json' ? JSON.stringify(body) : body,
                },
            },
        };
        table.takeMatchingRows(event);
        request.resolve();
        await new Promise(resolve => setImmediate(resolve));
        return event;
    };
    return { table, requests, toasts, answer };
}

test('select all adds every row that matches, whichever page it is on', async t => {
    translatePage(t, 'en', { 'ui.table.select_all_matching': 'Select all {0}', 'ui.table.selected_count': '{0} selected' });
    const { table, requests, answer } = matchingTable(t, { total: 3, shown: ['3', '7'], filters: { Region: 'West' } });
    assert.equal(table.selectionStatus(), '', 'nothing is said about no rows');
    table.selectRow('1');
    assert.equal(table.selectAllMatchingLabel(), 'Select all 3');
    assert.equal(table.canSelectAllMatchingRows(), true);

    table.selectAllMatchingRows();
    assert.equal(requests.length, 1);
    assert.equal(requests[0].path, '/cities/table/selection');
    assert.equal(requests[0].options.values['filter[Region]'], 'West');
    assert.equal(table.canSelectAllMatchingRows(), false, 'it is on its way');
    table.selectAllMatchingRows();
    assert.equal(requests.length, 1);
    assert.deepEqual(table.selectedRows, ['1']);

    const event = await answer(requests[0], { ids: ['3', '7', '9'] });
    assert.equal(event.prevented, true, 'htmx has nothing to swap');
    assert.deepEqual(table.selectedRows, ['1', '3', '7', '9']);
    assert.equal(table.selectionStatus(), '4 selected');
    assert.equal(table.canSelectAllMatchingRows(), false, 'every row that matches is selected');

    // Other filters match other rows. Those selected stay.
    table.filters = { Region: 'East' };
    assert.equal(table.canSelectAllMatchingRows(), false, 'the table still shows the rows of the filters before');
    table._shownState = table.tableStateSnapshot();
    assert.equal(table.canSelectAllMatchingRows(), true);
    assert.deepEqual(table.selectedRows, ['1', '3', '7', '9']);
});

test('select all is offered again when a row that matches is deselected', async t => {
    const { table, requests, answer } = matchingTable(t, { total: 3, shown: ['3', '7'] });
    table.selectAllMatchingRows();
    await answer(requests[0], { ids: ['3', '7', '9'] });
    assert.equal(table.canSelectAllMatchingRows(), false);
    table.deselectRow('9');
    assert.equal(table.canSelectAllMatchingRows(), true);
});

test('select all has nothing to add when every row is on screen and selected', t => {
    const { table } = matchingTable(t, { total: 2, shown: ['1', '2'] });
    table.selectRow('1');
    assert.equal(table.canSelectAllMatchingRows(), true);
    table.selectRow('2');
    assert.equal(table.canSelectAllMatchingRows(), false);
});

test('select all counts the rows it found, until the table shows another count', async t => {
    translatePage(t, 'en', { 'ui.table.select_all_matching': 'Select all {0}' });
    let total = 3;
    const { table, requests, answer } = matchingTable(t, { total, shown: ['1', '2'] });
    table.tableRoot.querySelectorAll = selector => (selector === '[data-total-records]'
        ? [{ dataset: { totalRecords: String(total) } }]
        : ['1', '2'].map(rowId => ({ dataset: { rowId } })));

    // Two rows were added since the table was rendered.
    table.selectAllMatchingRows();
    await answer(requests[0], { ids: ['1', '2', '3', '4', '5'] });
    assert.equal(table.selectAllMatchingLabel(), 'Select all 5');
    assert.equal(table.canSelectAllMatchingRows(), false);

    // Another page of the table shows them.
    total = 5;
    table.syncRows();
    assert.equal(table.selectAllMatchingLabel(), 'Select all 5');
    assert.equal(table.canSelectAllMatchingRows(), false);

    // A live update adds one more.
    total = 6;
    table.syncRows();
    assert.equal(table.selectAllMatchingLabel(), 'Select all 6');
    assert.equal(table.canSelectAllMatchingRows(), true);
});

test('select all takes no more rows than a bulk action does', t => {
    const { table, requests } = matchingTable(t, { total: 1001, shown: ['1'] });
    assert.equal(table.canSelectAllMatchingRows(), false);
    assert.equal(table.selectionLimitID(), 'selection-limit-cities', 'the button says why');
    table.selectAllMatchingRows();
    assert.equal(requests.length, 0);

    const exact = matchingTable(t, { total: 1000, shown: ['1'] });
    assert.equal(exact.table.canSelectAllMatchingRows(), true);
    assert.equal(exact.table.selectionLimitID(), false);
});

test('a selection select all would take past the limit stays as it is', async t => {
    translatePage(t, 'en', { 'ui.table.select_all_limit': 'Too many rows to select at once. Limit: {0}' });
    const { table, requests, toasts, answer } = matchingTable(t, { total: 3, shown: ['3'], limit: 5 });
    table.selectedRows = ['a', 'b', 'c'];
    table.selectAllMatchingRows();
    await answer(requests[0], { ids: ['1', '2', '3'] });
    assert.deepEqual(table.selectedRows, ['a', 'b', 'c']);
    assert.deepEqual(toasts.map(toast => toast.message), ['Too many rows to select at once. Limit: 5']);
});

test('rows deselected or deleted while select all waits stay out of it', async t => {
    const { table, requests, answer } = matchingTable(t, { total: 4, shown: ['1', '2'] });
    table.isLive = true;
    table.selectedRows = ['1', '2'];
    table.selectAllMatchingRows();
    table.deselectRow('2');
    table.handleLiveSelectionInvalidation({ detail: { ids: ['4'] } });
    await answer(requests[0], { ids: ['1', '2', '3', '4'] });
    assert.deepEqual(table.selectedRows, ['1', '3']);
});

test('a selection cleared while select all waits stays cleared', async t => {
    const { table, requests, answer } = matchingTable(t, { total: 3, shown: ['1'] });
    table.selectRow('1');
    table.selectAllMatchingRows();
    table.clearAllSelectionsFromTable();
    const event = await answer(requests[0], { ids: ['1', '2', '3'] });
    assert.equal(event.prevented, true);
    assert.deepEqual(table.selectedRows, []);

    // The answer to an earlier request isn't taken for the next one's.
    table.selectRow('1');
    table.selectAllMatchingRows();
    await answer(requests[0], { ids: ['7'] });
    assert.deepEqual(table.selectedRows, ['1']);
    await answer(requests[1], { ids: ['1', '2', '3'] });
    assert.deepEqual(table.selectedRows, ['1', '2', '3']);
});

test('a select all that failed leaves the selection, and can be asked for again', async t => {
    const { table, requests, answer } = matchingTable(t, { total: 3, shown: ['1'] });
    table.selectRow('1');
    table.selectAllMatchingRows();
    const event = await answer(requests[0], 'Something went wrong', { status: 500, type: 'text/plain' });
    assert.equal(event.prevented, false, 'htmx tells the reader');
    assert.deepEqual(table.selectedRows, ['1']);
    assert.equal(table.canSelectAllMatchingRows(), true);

    // The page an expired session is sent to isn't an answer either.
    table.selectAllMatchingRows();
    assert.equal((await answer(requests[1], '', { type: 'text/html' })).prevented, false);
    assert.deepEqual(table.selectedRows, ['1']);
});
