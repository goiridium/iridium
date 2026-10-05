import test from 'node:test';
import assert from 'node:assert/strict';

import createTable from '../../static/js/components/table.js';

function listenerTarget() {
    const listeners = new Map();
    return {
        listeners,
        addEventListener(name, handler) {
            if (!listeners.has(name)) listeners.set(name, new Set());
            listeners.get(name).add(handler);
        },
        removeEventListener(name, handler) {
            listeners.get(name)?.delete(handler);
        },
        fire(event) {
            listeners.get(event.type)?.forEach(handler => handler(event));
        },
    };
}

// Mounts tables the way Alpine does, each on its own root element, sharing one
// window. Returns a helper that dispatches a bubbling event from inside one
// table: its root sees it first, then the window.
function mountTables(feIds) {
    const previousWindow = globalThis.window;
    const win = listenerTarget();
    Object.assign(win, {
        location: { pathname: '/dashboard', search: '' },
        history: { replaceState() {} },
        clearInterval() {},
        clearTimeout() {},
    });
    globalThis.window = win;

    const tables = feIds.map(feid => {
        const table = createTable();
        const root = listenerTarget();
        root.dataset = {
            tableConfig: JSON.stringify({
                feid,
                basePath: `/${feid}`,
                initialState: { page: 1, perPage: 10, filters: {}, sorts: {} },
            }),
        };
        table.$el = root;
        table.$watch = () => {};
        table.$nextTick = callback => callback();
        table.reconcileTable = () => {};
        table.updateAndRefresh = () => { table.refreshes = (table.refreshes || 0) + 1; };
        table.init();
        table.root = root;
        return table;
    });

    const dispatchFrom = (table, type, detail) => {
        const event = { type, detail };
        table.root.fire(event);
        win.fire(event);
    };
    const restore = () => { globalThis.window = previousWindow; };
    return { tables, dispatchFrom, restore };
}

test('changing the page size of one table leaves the other tables on the page alone', () => {
    const { tables: [orders, invoices], dispatchFrom, restore } = mountTables(['orders', 'invoices']);
    try {
        dispatchFrom(orders, 'table-pagination:change', { perPage: 50 });

        assert.equal(orders.perPage, 50);
        assert.equal(orders.refreshes, 1);
        assert.equal(invoices.perPage, 10);
        assert.equal(invoices.refreshes, undefined);
    } finally {
        restore();
    }
});
