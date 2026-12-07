import test from 'node:test';
import assert from 'node:assert/strict';

import createTable from '../../static/js/components/table.js';

// Stands in for the browser while a column is dragged: document and window
// listeners are kept in a map so a test can fire them.
function withDragEnvironment(run, { root = {}, computedStyle } = {}) {
    const listeners = new Map();
    const previous = {
        document: globalThis.document,
        window: globalThis.window,
        getComputedStyle: globalThis.getComputedStyle,
    };
    globalThis.document = {
        body: { style: { cursor: '', userSelect: '' } },
        getElementById: () => root,
        addEventListener(name, callback) {
            listeners.set(name, callback);
        },
        removeEventListener(name) {
            listeners.delete(name);
        },
    };
    globalThis.window = {
        addEventListener(name, callback) {
            listeners.set(`window:${name}`, callback);
        },
        removeEventListener(name) {
            listeners.delete(`window:${name}`);
        },
    };
    if (computedStyle) globalThis.getComputedStyle = computedStyle;
    else delete globalThis.getComputedStyle;

    try {
        run(listeners);
    } finally {
        globalThis.document = previous.document;
        globalThis.window = previous.window;
        if (previous.getComputedStyle) globalThis.getComputedStyle = previous.getComputedStyle;
        else delete globalThis.getComputedStyle;
    }
}

function pointerDown(table, handle, clientX) {
    table.startColumnResize({
        button: 0,
        clientX,
        pointerId: 7,
        currentTarget: handle,
        preventDefault() {},
        stopPropagation() {},
    });
}

test('column resize follows pointer movement from the current rendered width', () => {
    withDragEnvironment(listeners => {
        const appliedWidths = [];
        let persisted = false;
        let released = 0;
        const table = createTable();
        table.releaseHeldColumnWidths = () => { released++; };
        table.applyColumnWidth = (key, width) => appliedWidths.push([key, width]);
        table.updateBrowserURL = () => { persisted = true; };

        const header = {
            getBoundingClientRect: () => ({ width: 160, right: 460 }),
        };
        const handle = {
            dataset: { colKey: 'name' },
            closest: selector => selector === 'th' ? header : null,
        };

        pointerDown(table, handle, 300);
        // Pressing the divider changes nothing until the pointer moves.
        assert.equal(released, 0);
        assert.deepEqual(appliedWidths, []);

        listeners.get('pointermove')({ clientX: 350, pointerId: 7 });
        assert.deepEqual(appliedWidths, [['name', 210]]);
        assert.equal(table.columnWidths.name, 210);
        assert.equal(released, 1);

        listeners.get('pointermove')({ clientX: 100, pointerId: 7 });
        assert.deepEqual(appliedWidths.at(-1), ['name', 48]);

        // Coming back from the narrowest width follows the pointer again: at
        // 130px of travel left the column is still narrower than the minimum.
        listeners.get('pointermove')({ clientX: 170, pointerId: 7 });
        assert.deepEqual(appliedWidths.at(-1), ['name', 48]);
        listeners.get('pointermove')({ clientX: 280, pointerId: 7 });
        assert.deepEqual(appliedWidths.at(-1), ['name', 140]);
        assert.equal(released, 1);

        listeners.get('pointerup')({ pointerId: 7 });
        assert.equal(persisted, true);
        assert.equal(listeners.has('pointermove'), false);
        assert.equal(listeners.has('window:blur'), false);
        assert.equal(globalThis.document.body.style.cursor, '');
        assert.equal(globalThis.document.body.style.userSelect, '');
    });
});

// A header whose columns to the left take up `leftShare` of every change in
// its width, as columns nobody resized do in a table with room to spare.
function sharedHeader({ left, width, leftShare }) {
    const header = {
        width,
        getBoundingClientRect() {
            const currentLeft = left - leftShare * (header.width - width);
            return { width: header.width, right: currentLeft + header.width };
        },
    };
    return header;
}

test('a dragged divider stays under the pointer while columns to its left take up the change', () => {
    const root = { querySelector: selector => selector === '.ir-table-scroll-wrapper' ? { scrollLeft: 0 } : null };
    withDragEnvironment(listeners => {
        const header = sharedHeader({ left: 400, width: 200, leftShare: 0.4 });
        const handle = {
            dataset: { colKey: 'email' },
            closest: selector => selector === 'th' ? header : null,
        };
        const table = createTable();
        table.releaseHeldColumnWidths = () => {};
        table.applyColumnWidth = (key, width) => { header.width = width; };
        table.updateBrowserURL = () => {};

        pointerDown(table, handle, 596);
        listeners.get('pointermove')({ clientX: 686, pointerId: 7 });

        // The pointer travelled 90px. Adding 90px would move the divider only
        // 54px, because the left-hand columns give up the other 36px.
        assert.equal(header.getBoundingClientRect().right, 690);
        assert.equal(table.columnWidths.email, 350);

        listeners.get('pointermove')({ clientX: 566, pointerId: 7 });
        assert.equal(header.getBoundingClientRect().right, 570);
        assert.equal(table.columnWidths.email, 150);
        listeners.get('pointerup')({ pointerId: 7 });
    }, { root, computedStyle: () => ({ direction: 'ltr' }) });
});

test('a divider that cannot follow the pointer leaves the width to the pointer\'s travel', () => {
    // A table scrolled to its right edge slides as a column narrows, so the
    // divider stays where it is however narrow the column gets.
    const stuck = { getBoundingClientRect: () => ({ width: 200, right: 600 }) };
    const handle = {
        dataset: { colKey: 'email' },
        closest: selector => selector === 'th' ? stuck : null,
    };
    const drag = (scrollLeft) => {
        const widths = [];
        const root = { querySelector: selector => selector === '.ir-table-scroll-wrapper' ? { scrollLeft } : null };
        withDragEnvironment(listeners => {
            const table = createTable();
            table.releaseHeldColumnWidths = () => {};
            table.applyColumnWidth = () => {};
            table.updateBrowserURL = () => {};
            pointerDown(table, handle, 596);
            [586, 576, 566].forEach(clientX => {
                listeners.get('pointermove')({ clientX, pointerId: 7 });
                widths.push(table.columnWidths.email);
            });
            listeners.get('pointerup')({ pointerId: 7 });
        }, { root, computedStyle: () => ({ direction: 'ltr' }) });
        return widths;
    };

    assert.deepEqual(drag(120), [190, 180, 170]);
    // Even where the divider is expected to follow, the correction stays
    // within three times the pointer's travel.
    assert.deepEqual(drag(0), [170, 140, 110]);
});

test('applying a column width sizes its <col> and crops its cells inside their padding', () => {
    const previousGetComputedStyle = globalThis.getComputedStyle;
    let measured = 0;
    globalThis.getComputedStyle = () => {
        measured++;
        return { paddingLeft: '8px', paddingRight: '8px', borderLeftWidth: '0px', borderRightWidth: '1px' };
    };

    try {
        const column = { dataset: { colKey: 'name' }, style: { width: '' } };
        const other = { dataset: { colKey: 'status' }, style: { width: '' } };
        const newCell = tagName => ({
            tagName,
            dataset: { colKey: 'name' },
            style: {
                properties: {},
                setProperty(name, value) {
                    this.properties[name] = value;
                },
            },
        });
        const header = newCell('TH');
        const cells = [newCell('TD'), newCell('TD')];
        const table = { style: { width: '', minWidth: '' } };
        const root = {
            querySelector: selector => selector === 'table.ir-table' ? table : null,
            querySelectorAll(selector) {
                if (selector === 'colgroup col[data-col-key]') return [column, other];
                if (selector === ':is(th, td)[data-col-key]') return [header, ...cells];
                return [];
            },
        };

        const component = createTable();
        component.applyColumnWidth('name', 210, root);
        component.applyColumnWidth('name', 180, root);

        assert.equal(column.style.width, '180px');
        // The browser lays the rest out: no other column and never the table.
        assert.equal(other.style.width, '');
        assert.deepEqual(table.style, { width: '', minWidth: '' });
        [header, ...cells].forEach(cell => {
            assert.equal(cell.style.properties['--ir-column-width'], '180px');
            assert.equal(cell.style.properties['--ir-column-content-width'], '163px');
            assert.equal(cell.dataset.columnResized, 'true');
        });
        assert.equal(header.dataset.columnCropped, undefined);
        assert.equal(cells[0].dataset.columnCropped, 'true');
        // Padding is measured once for the header and once for the body cells.
        assert.equal(measured, 2);
    } finally {
        if (previousGetComputedStyle) globalThis.getComputedStyle = previousGetComputedStyle;
        else delete globalThis.getComputedStyle;
    }
});

// A table whose keyed headers and columns can be measured and styled.
function layoutRoot({ headers, tableWidth }) {
    const columns = headers.map(([key]) => ({ dataset: { colKey: key }, style: { width: '' } }));
    const spacer = { dataset: {}, style: { width: '' } };
    const table = {
        style: { width: '', minWidth: '' },
        getBoundingClientRect: () => ({ width: tableWidth }),
        querySelectorAll(selector) {
            if (selector === 'thead tr > th[data-col-key]') {
                return headers.map(([key, width]) => ({
                    dataset: { colKey: key },
                    getBoundingClientRect: () => ({ width }),
                }));
            }
            if (selector === 'colgroup > col[data-col-key]') return columns;
            return [];
        },
    };
    const root = { querySelector: selector => selector === 'table.ir-table' ? table : null };
    return { root, table, columns, spacer };
}

test('holding the layout fixes every data column and leaves the table following its wrapper', () => {
    const { root, table, columns, spacer } = layoutRoot({
        headers: [['name', 160], ['status', 220]],
        tableWidth: 600,
    });

    const held = createTable().holdColumnWidths(root);

    assert.deepEqual([...held.widths.entries()], [['name', 160], ['status', 220]]);
    assert.equal(held.tableWidth, 600);
    assert.equal(columns[0].style.width, '160px');
    assert.equal(columns[1].style.width, '220px');
    assert.equal(spacer.style.width, '');
    // A width would stop the table short when its wrapper grows. A minimum
    // keeps a table that is wider than its wrapper as wide as it was.
    assert.equal(table.style.width, '');
    assert.equal(table.style.minWidth, '600px');
});

test('releasing a hold frees the columns nobody resized and keeps the ones the user did', () => {
    const { root, table, columns } = layoutRoot({
        headers: [['name', 160], ['status', 220], ['city', 120]],
        tableWidth: 600,
    });
    const component = createTable();
    component.columnWidths = { status: 220 };
    component.holdColumnWidths(root);
    component.pendingTableLayout = { generation: 3 };

    component.releaseHeldColumnWidths(root);

    assert.deepEqual(columns.map(column => column.style.width), ['', '220px', '']);
    assert.equal(table.style.minWidth, '');
    // A layout captured for a request still in flight is as stale as the hold.
    assert.equal(component.pendingTableLayout, null);
});

test('a change in the table\'s own width releases the hold', () => {
    const component = createTable();
    let released = 0;
    component.releaseHeldColumnWidths = () => { released++; };

    // The first measurement only records the width.
    component.handleTableWidthChange(800);
    assert.equal(released, 0);
    component.handleTableWidthChange(800.4);
    assert.equal(released, 0);

    component.handleTableWidthChange(1000);
    assert.equal(released, 1);
    component.handleTableWidthChange(1000);
    assert.equal(released, 1);
    component.handleTableWidthChange(640);
    assert.equal(released, 2);
});

test('a layout captured before a reload goes on the content htmx is about to swap in', () => {
    const columns = [
        { dataset: { colKey: 'name' }, style: { width: '' } },
        { dataset: { colKey: 'status' }, style: { width: '' } },
    ];
    const table = {
        style: { width: '', minWidth: '' },
        querySelectorAll: selector => selector === 'colgroup > col[data-col-key]' ? columns : [],
    };
    const incoming = {
        id: 'table-content-events',
        querySelector: selector => selector === 'table.ir-table' ? table : null,
    };
    // htmx parses the response before it announces the swap and hands the
    // parsed content over as tasks. Its text is not read again.
    const tasks = [
        { type: 'oob', fragment: { querySelectorAll: () => [{ id: 'toast' }] } },
        { type: 'main', fragment: { querySelectorAll: () => [incoming] } },
    ];

    const component = createTable();
    component.feId = 'events';
    component.pendingTableLayout = {
        generation: 4,
        tableWidth: 600,
        columns: [{ key: 'name', width: 160 }, { key: 'status', width: 220 }],
    };

    // A layout captured for another request is not this response's.
    component.applyPendingTableLayoutToSwap(tasks, 5);
    assert.deepEqual(columns.map(column => column.style.width), ['', '']);

    component.applyPendingTableLayoutToSwap(tasks, 4);
    assert.deepEqual(columns.map(column => column.style.width), ['160px', '220px']);
    assert.equal(table.style.width, '');
    assert.equal(table.style.minWidth, '600px');

    // A response with other columns keeps the layout the browser gives it.
    columns.forEach(column => { column.style.width = ''; });
    table.style.minWidth = '';
    columns[1].dataset.colKey = 'city';
    component.applyPendingTableLayoutToSwap(tasks, 4);
    assert.deepEqual(columns.map(column => column.style.width), ['', '']);
    assert.equal(table.style.minWidth, '');
});

test('column width resets clear rendered sizing and preserve unrelated widths', () => {
    const previousDocument = globalThis.document;
    const columns = [
        { style: { width: '160px' } },
        { style: { width: '220px' } },
    ];
    const removed = [];
    const cell = {
        dataset: { colKey: 'name', columnResized: 'true', columnCropped: 'true' },
        style: {
            removeProperty(name) {
                removed.push(name);
            },
        },
    };
    const tableElement = { style: { width: '', minWidth: '600px' } };
    const root = {
        querySelector: selector => selector === 'table.ir-table' ? tableElement : null,
        querySelectorAll(selector) {
            if (selector === 'colgroup > col') return columns;
            if (selector === ':is(th, td)[data-col-key]') return [cell];
            return [];
        },
    };
    globalThis.document = { getElementById: () => root };

    try {
        let persisted = 0;
        let reapplied = 0;
        const component = createTable();
        component.feId = 'events';
        component.columnWidths = { name: 160, status: 220 };
        component.updateBrowserURL = () => { persisted++; };
        component.applyColumnWidths = () => { reapplied++; };
        component.$nextTick = callback => callback();

        component.resetColumnWidth('name');
        assert.deepEqual(component.columnWidths, { status: 220 });
        assert.equal(tableElement.style.minWidth, '');
        assert.equal(columns[0].style.width, '');
        assert.deepEqual(removed, ['--ir-column-width', '--ir-column-content-width']);
        assert.equal(cell.dataset.columnResized, undefined);
        assert.equal(cell.dataset.columnCropped, undefined);

        component.resetAllColumnWidths();
        assert.deepEqual(component.columnWidths, {});
        assert.equal(persisted, 2);
        assert.equal(reapplied, 2);
    } finally {
        globalThis.document = previousDocument;
    }
});

test('column visibility reset restores the server-defined defaults', () => {
    const component = createTable();
    component.defaultHiddenColumns = ['internal', 'notes'];
    component.hiddenColumns = ['status'];
    let refreshed = 0;
    component.updateAndRefresh = () => { refreshed++; };

    assert.equal(component.isColumnVisibilityDefault(), false);
    component.resetColumnVisibility();

    assert.deepEqual(component.hiddenColumns, ['internal', 'notes']);
    assert.equal(component.isColumnVisibilityDefault(), true);
    assert.equal(refreshed, 1);

    component.resetColumnVisibility();
    assert.equal(refreshed, 1);
});

test('column order reset restores the server-defined order', () => {
    const component = createTable();
    component.columnOrder = ['status', 'name'];
    let refreshed = 0;
    component.updateAndRefresh = () => { refreshed++; };

    component.resetColumnOrder();

    assert.deepEqual(component.columnOrder, []);
    assert.equal(refreshed, 1);

    component.resetColumnOrder();
    assert.equal(refreshed, 1);
});
