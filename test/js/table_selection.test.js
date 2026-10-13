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

test('end reloads an infinite table at its last page when that page is not loaded', () => {
    const table = createTable();
    let reloads = 0;
    table.isInfinite = true;
    table.feId = 'records';
    table.perPage = 10;
    table.page = 1;
    table.loadedThroughPage = 2;
    table.$refs = { tableScrollWrapper: { scrollTo() { throw new Error('the last page is not loaded yet'); } } };
    table.$nextTick = fn => fn();
    table.triggerTableUpdate = () => { reloads++; };
    globalThis.document = {
        getElementById: id => id === 'table-content-records' ? { dataset: { totalRecords: '95' } } : null,
    };

    try {
        table.scrollInfiniteTableToBottom();
        assert.equal(table.page, 10);
        assert.equal(reloads, 1);
        assert.equal(table.scrollInfiniteToBottomAfterRefresh, true);
    } finally {
        delete globalThis.document;
    }
});

test('end scrolls an infinite table that already holds its last page', () => {
    const table = createTable();
    const scrolls = [];
    table.isInfinite = true;
    table.feId = 'records';
    table.perPage = 10;
    table.loadedThroughPage = 3;
    table.$refs = {
        tableScrollWrapper: { scrollHeight: 900, scrollLeft: 0, scrollTo(options) { scrolls.push(options); } },
    };
    table.triggerTableUpdate = () => { throw new Error('the last page is already loaded'); };
    globalThis.document = { getElementById: () => ({ dataset: { totalRecords: '25' } }) };

    try {
        table.scrollInfiniteTableToBottom();
        assert.deepEqual(scrolls, [{ top: 900, left: 0, behavior: 'smooth' }]);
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

test('select all adds every record matching the filters and keeps them when the filters change', async () => {
    const previousFetch = globalThis.fetch;
    const requests = [];
    globalThis.fetch = async url => {
        requests.push(url);
        return { ok: true, json: async () => ({ ids: ['3', '7', '9'] }) };
    };
    const table = createTable();
    table.basePath = '/cities/';
    table.filters = { Region: 'West' };
    table.page = 2;
    table.totalRecords = 3;
    table.selectedRows = ['1'];

    try {
        assert.equal(table.canSelectAllMatchingRows(), true);
        await table.selectAllMatchingRows();

        assert.equal(requests.length, 1);
        const url = new URL(requests[0], 'http://localhost');
        assert.equal(url.pathname, '/cities/table/selection');
        assert.equal(url.searchParams.get('filter[Region]'), 'West');
        assert.equal(url.searchParams.has('page'), false);
        assert.deepEqual(table.selectedRows, ['1', '3', '7', '9']);
        assert.equal(table.canSelectAllMatchingRows(), false);

        // Other filters match other records; the selection stays as it was.
        table.filters = { Region: 'East' };
        assert.deepEqual(table.selectedRows, ['1', '3', '7', '9']);
        assert.equal(table.canSelectAllMatchingRows(), true);
    } finally {
        globalThis.fetch = previousFetch;
    }
});

test('select all is offered again once part of its selection is cleared', async () => {
    const previousFetch = globalThis.fetch;
    globalThis.fetch = async () => ({ ok: true, json: async () => ({ ids: ['3', '7'] }) });
    const table = createTable();
    table.totalRecords = 2;

    try {
        await table.selectAllMatchingRows();
        assert.equal(table.canSelectAllMatchingRows(), false);
        table.deselectRow('7');
        assert.equal(table.canSelectAllMatchingRows(), true);
    } finally {
        globalThis.fetch = previousFetch;
    }
});

test('select all is disabled past the selection limit and hidden when everything is on screen', () => {
    const table = createTable();
    table.selectionLimit = 1000;
    table.totalRecords = 1001;
    assert.equal(table.selectAllMatchingRowsDisabled(), true);
    assert.notEqual(table.selectAllMatchingRowsTitle(), '');

    table.totalRecords = 2;
    table.rowIds = ['1', '2'];
    table.selectedRows = ['1', '2'];
    assert.equal(table.selectAllMatchingRowsDisabled(), false);
    assert.equal(table.selectAllMatchingRowsTitle(), '');
    assert.equal(table.canSelectAllMatchingRows(), false);
});

test('a refused select all keeps the selection and reports the error', async () => {
    const previousFetch = globalThis.fetch;
    const previousWindow = globalThis.window;
    const notices = [];
    globalThis.fetch = async () => ({ ok: false, text: async () => 'Too many rows are selected.' });
    globalThis.window = { dispatchEvent: event => notices.push(event.detail) };
    const table = createTable();
    table.totalRecords = 5;
    table.selectedRows = ['1'];

    try {
        await table.selectAllMatchingRows();
        assert.deepEqual(table.selectedRows, ['1']);
        assert.equal(table.selectingAllMatchingRows, false);
        assert.equal(notices.length, 1);
        assert.equal(notices[0].type, 'error');
        assert.equal(notices[0].description, 'Too many rows are selected.');
    } finally {
        globalThis.fetch = previousFetch;
        globalThis.window = previousWindow;
    }
});
