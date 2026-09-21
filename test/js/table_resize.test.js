import test from 'node:test';
import assert from 'node:assert/strict';

import createTable from '../../static/js/components/table.js';

test('column resize follows pointer movement from the current rendered width', () => {
    const listeners = new Map();
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    globalThis.document = {
        body: { style: { cursor: '', userSelect: '' } },
        getElementById() {
            return {};
        },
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

    try {
        const appliedWidths = [];
        let persisted = false;
        const table = createTable();
        table.freezeColumnWidths = () => ({ widths: new Map([['name', 160]]) });
        table.applyColumnWidth = (key, width) => appliedWidths.push([key, width]);
        table.updateBrowserURL = () => { persisted = true; };

        const header = {
            getBoundingClientRect: () => ({ width: 160 }),
        };
        const handle = {
            dataset: { colKey: 'name' },
            closest: selector => selector === 'th' ? header : null,
        };

        table.startColumnResize({
            button: 0,
            clientX: 300,
            pointerId: 7,
            currentTarget: handle,
            preventDefault() {},
            stopPropagation() {},
        });

        listeners.get('pointermove')({ clientX: 350, pointerId: 7 });
        assert.deepEqual(appliedWidths, [['name', 210]]);
        assert.equal(table.columnWidths.name, 210);

        listeners.get('pointermove')({ clientX: 100, pointerId: 7 });
        assert.deepEqual(appliedWidths.at(-1), ['name', 48]);

        listeners.get('pointerup')({ pointerId: 7 });
        assert.equal(persisted, true);
        assert.equal(listeners.has('pointermove'), false);
        assert.equal(listeners.has('window:blur'), false);
        assert.equal(globalThis.document.body.style.cursor, '');
        assert.equal(globalThis.document.body.style.userSelect, '');
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
    }
});

test('applying a column width changes the colgroup and table by the same delta', () => {
    const column = { dataset: { colKey: 'name' }, style: { width: '160px' } };
    const cellStyle = {
        properties: {},
        setProperty(name, value) {
            this.properties[name] = value;
        },
    };
    const cell = { dataset: { colKey: 'name' }, style: cellStyle };
    const table = {
        style: { width: '500px' },
        getBoundingClientRect: () => ({ width: parseFloat(table.style.width) }),
    };
    const root = {
        querySelector(selector) {
            return selector === 'table.ir-table' ? table : null;
        },
        querySelectorAll(selector) {
            if (selector === 'colgroup col[data-col-key]') return [column];
            if (selector === ':is(th, td)[data-col-key]') return [cell];
            return [];
        },
    };

    const component = createTable();
    component.applyColumnWidth('name', 210, root);

    assert.equal(column.style.width, '210px');
    assert.equal(table.style.width, '550px');
    assert.equal(cell.style.width, undefined);
    assert.equal(cellStyle.properties['--ir-column-width'], '210px');
    assert.equal(cell.dataset.columnResized, 'true');
    assert.equal(cell.dataset.columnCropped, 'true');
});

test('freezing table layout preserves keyed columns when a spacer column is present', () => {
    const headers = [
        { dataset: { colKey: 'name' }, getBoundingClientRect: () => ({ width: 160 }) },
        { dataset: { colKey: 'status' }, getBoundingClientRect: () => ({ width: 220 }) },
    ];
    const columns = [
        { dataset: { colKey: 'name' }, style: { width: '' } },
        { dataset: { colKey: 'status' }, style: { width: '' } },
    ];
    const table = {
        style: { width: '100%' },
        getBoundingClientRect: () => ({ width: 600 }),
        querySelectorAll(selector) {
            if (selector === 'thead tr > th[data-col-key]') return headers;
            if (selector === 'colgroup > col[data-col-key]') return columns;
            return [];
        },
    };
    const root = {
        querySelector: selector => selector === 'table.ir-table' ? table : null,
    };

    const frozen = createTable().freezeColumnWidths(root);

    assert.deepEqual([...frozen.widths.entries()], [['name', 160], ['status', 220]]);
    assert.equal(columns[0].style.width, '160px');
    assert.equal(columns[1].style.width, '220px');
    assert.equal(table.style.width, '600px');
});

test('the spacer absorbs column growth before the table overflows', () => {
    const column = { dataset: { colKey: 'name' }, style: { width: '160px' } };
    const spacer = { style: { width: '200px' } };
    const cell = {
        dataset: { colKey: 'name' },
        style: { setProperty() {} },
    };
    const table = {
        parentElement: { clientWidth: 600 },
        style: { width: '600px' },
        getBoundingClientRect: () => ({ width: parseFloat(table.style.width) }),
    };
    const root = {
        querySelector(selector) {
            if (selector === 'table.ir-table') return table;
            if (selector === 'colgroup col.ir-table-spacer-column') return spacer;
            return null;
        },
        querySelectorAll(selector) {
            if (selector === 'colgroup col[data-col-key]') return [column];
            if (selector === ':is(th, td)[data-col-key]') return [cell];
            return [];
        },
    };

    const component = createTable();
    component.applyColumnWidth('name', 210, root);

    assert.equal(column.style.width, '210px');
    assert.equal(spacer.style.width, '150px');
    assert.equal(table.style.width, '600px');

    component.applyColumnWidth('name', 110, root);
    assert.equal(spacer.style.width, '250px');
    assert.equal(table.style.width, '600px');
});

test('column width resets clear rendered sizing and preserve unrelated widths', () => {
    const previousDocument = globalThis.document;
    const columns = [
        { style: { width: '160px' } },
        { style: { width: '220px' } },
    ];
    const cell = {
        dataset: { colKey: 'name', columnResized: 'true', columnCropped: 'true' },
        style: {
            removeProperty(name) {
                assert.equal(name, '--ir-column-width');
            },
        },
    };
    const tableElement = { style: { width: '600px' } };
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
        assert.equal(tableElement.style.width, '');
        assert.equal(columns[0].style.width, '');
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
