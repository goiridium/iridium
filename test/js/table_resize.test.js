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
