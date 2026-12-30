import test from 'node:test';
import assert from 'node:assert/strict';

import { select } from '../../static/js/components/select.js';

test('applyServerConfig reconciles a server-cleared selection and suppresses live search', () => {
    const component = select();
    component.keys = ['draft'];
    component.values = ['Draft'];
    component.optionKeys = ['draft', 'published'];
    component.optionValues = ['Draft', 'Published'];

    const result = component.applyServerConfig(JSON.stringify({
        id: 'status',
        keys: [],
        values: [],
        optionKeys: ['draft', 'published'],
        optionValues: ['Draft', 'Published'],
        disabledKeys: [],
        multiple: false,
        readOnly: false,
        name: 'status',
        nullableSingle: true,
    }), { suppressLiveSearch: true });

    assert.equal(result, true);
    assert.deepEqual(component.keys, []);
    assert.deepEqual(component.values, []);
    assert.deepEqual(component.optionKeys, ['draft', 'published']);
    assert.deepEqual(component.optionValues, ['Draft', 'Published']);
    assert.equal(component._suppressNextLiveSearch, true);
});

test('applyServerConfig removes duplicate keys without misaligning their labels', () => {
    const component = select();

    component.applyServerConfig(JSON.stringify({
        id: 'tags',
        keys: ['one', 'one', 'two', ''],
        values: ['One', 'Duplicate One', 'Two', 'Empty'],
        multiple: true,
    }));

    assert.deepEqual(component.keys, ['one', 'two']);
    assert.deepEqual(component.values, ['One', 'Two']);
});

test('a live request lock prevents selection mutations and reopening the popover', () => {
    const component = select();
    component.keys = ['one'];
    component.values = ['One'];
    component.liveInteractionLocked = () => true;
    component._pointerDistanceCloser = { start() {}, stop() {} };

    component.selectOption('two', 'Two');
    component.removeOption('one');
    component.removeAllOptions();
    component.openDropdown();

    assert.deepEqual(component.keys, ['one']);
    assert.deepEqual(component.values, ['One']);
    assert.equal(component.open, false);
});

test('applyServerConfig leaves an unchanged selection without suppressing live search', () => {
    const component = select();
    component.keys = ['draft'];
    component.values = ['Draft'];

    const result = component.applyServerConfig(JSON.stringify({
        id: 'status',
        keys: ['draft'],
        values: ['Draft'],
    }), { suppressLiveSearch: true });

    assert.equal(result, true);
    assert.deepEqual(component.keys, ['draft']);
    assert.equal(component._suppressNextLiveSearch, false);
});

test('applyServerConfig does not suppress live search when initialising', () => {
    const component = select();

    component.applyServerConfig(JSON.stringify({ keys: ['draft'], values: ['Draft'] }));

    assert.deepEqual(component.keys, ['draft']);
    assert.equal(component._suppressNextLiveSearch, false);
});

// A live update locked the select while its list was open: the list stayed
// open, and nothing in it could be chosen.
test('applyServerConfig closes the list of a select the server locks', () => {
    for (const lock of ['disabled', 'readOnly']) {
        const component = select();
        component.notifySelectClosed = () => {};
        component.open = true;

        component.applyServerConfig(JSON.stringify({ keys: ['draft'], values: ['Draft'], [lock]: true }));

        assert.equal(component.open, false, lock);
    }
});

test('a non-nullable single select cannot deselect its current option', () => {
    const component = select();
    component.keys = ['draft'];
    component.values = ['Draft'];
    component.nullableSingle = false;

    component.selectOption('draft', 'Draft');

    assert.deepEqual(component.keys, ['draft']);
    assert.deepEqual(component.values, ['Draft']);
});

test('a nullable single select can clear its current option', () => {
    const component = select();
    component.keys = ['draft'];
    component.values = ['Draft'];
    component.nullableSingle = true;

    component.selectOption('draft', 'Draft');

    assert.deepEqual(component.keys, []);
    assert.deepEqual(component.values, []);
});

test('a multiple select refuses choices beyond its configured maximum', () => {
    const component = select();
    component.multiple = true;
    component.maxCount = 3;

    component.selectOption('go', 'Go');
    component.selectOption('rust', 'Rust');
    component.selectOption('typescript', 'TypeScript');
    component.selectOption('python', 'Python');

    assert.deepEqual(component.keys, ['go', 'rust', 'typescript']);
    assert.deepEqual(component.values, ['Go', 'Rust', 'TypeScript']);
});

test('select changes reuse the hidden input change event', () => {
    const previousHtmx = globalThis.htmx;
    const input = {};
    let triggered;
    globalThis.htmx = {
        trigger(element, eventName) {
            triggered = { element, eventName };
        },
    };

    try {
        const component = select();
        component.$refs = { hiddenInput: input };

        component.triggerLiveSearch();

        assert.deepEqual(triggered, { element: input, eventName: 'change' });
    } finally {
        globalThis.htmx = previousHtmx;
    }
});

test('a readonly select cannot change or open', () => {
    const component = select();
    component.readOnly = true;
    component.keys = ['draft'];
    component.values = ['Draft'];

    component.selectOption('published', 'Published');
    component.removeOption('draft');
    component.removeAllOptions();
    component.toggleOpen();

    assert.deepEqual(component.keys, ['draft']);
    assert.deepEqual(component.values, ['Draft']);
    assert.equal(component.open, false);
});

test('a disabled select cannot change or open', () => {
    const component = select();
    component.fieldDisabled = true;
    component.keys = ['draft'];
    component.values = ['Draft'];

    component.selectOption('published', 'Published');
    component.removeOption('draft');
    component.removeAllOptions();
    component.toggleOpen();

    assert.deepEqual(component.keys, ['draft']);
    assert.deepEqual(component.values, ['Draft']);
    assert.equal(component.open, false);
});

test('select keeps its popover mounted while it leaves', () => {
    const previousSetTimeout = globalThis.setTimeout;
    const previousClearTimeout = globalThis.clearTimeout;
    let finishLeave;
    globalThis.setTimeout = callback => {
        finishLeave = callback;
        return 1;
    };
    globalThis.clearTimeout = () => {};

    try {
        const component = select();
        component.open = true;
        component.rendered = true;
        component.notifySelectClosed = () => {};
        component._pointerDistanceCloser = { stop() {} };

        component.closeDropdown();

        assert.equal(component.open, false);
        assert.equal(component.rendered, true);
        finishLeave();
        assert.equal(component.rendered, false);
    } finally {
        globalThis.setTimeout = previousSetTimeout;
        globalThis.clearTimeout = previousClearTimeout;
    }
});

test('select mounts its popover hidden so the enter transition can play', () => {
    const previousWindow = globalThis.window;
    globalThis.window = { dispatchEvent() {} };
    const component = select();
    const callbacks = [];
    component.$nextTick = callback => {
        callbacks.push(callback);
        return Promise.resolve();
    };
    component._pointerDistanceCloser = { start() {} };

    try {
        component.openDropdown();

        assert.equal(component.rendered, true);
        assert.equal(component.open, false);

        callbacks.shift()();
        assert.equal(component.open, true);
    } finally {
        globalThis.window = previousWindow;
    }
});

test('select does not reopen after a close invalidates its pending mount', () => {
    const previousWindow = globalThis.window;
    globalThis.window = { dispatchEvent() {} };
    const component = select();
    const callbacks = [];
    component.$nextTick = callback => callbacks.push(callback);
    component._pointerDistanceCloser = { start() {}, stop() {} };
    component.notifySelectClosed = () => {};

    try {
        component.openDropdown();
        component.closeDropdown();
        callbacks.forEach(callback => callback());

        assert.equal(component.open, false);
    } finally {
        globalThis.window = previousWindow;
    }
});

test('a disabled option remains visible but cannot be selected', () => {
    const component = select();
    component.disabledKeys = ['archived'];
    component.optionKeys = ['active', 'archived'];
    component.optionValues = ['Active', 'Archived'];

    component.selectOption('archived', 'Archived');

    assert.equal(component.optionHidden('archived', 'Archived'), false);
    assert.equal(component.optionDisabled('archived'), true);
    assert.deepEqual(component.keys, []);
    assert.deepEqual(component.values, []);
});

test('keyboard navigation skips disabled options', () => {
    const previousDocument = globalThis.document;
    const option = (disabled = false) => ({
        offsetParent: {},
        getAttribute(name) {
            if (name === 'aria-disabled') return disabled ? 'true' : 'false';
            return null;
        },
    });
    const enabledOption = option();
    const disabledOption = option(true);
    globalThis.document = {
        getElementById() {
            return {
                querySelectorAll() {
                    return [disabledOption, enabledOption];
                },
            };
        },
    };

    try {
        const component = select();
        component.id = 'status';

        assert.deepEqual(component.visibleOptionElements(), [enabledOption]);
    } finally {
        globalThis.document = previousDocument;
    }
});

test('table select filter hydrates its displayed value from restored state', () => {
    const component = select();
    component.optionKeys = ['draft', 'published'];
    component.optionValues = ['Draft', 'Published'];

    component.hydrateTableFilterSelection('published');

    assert.deepEqual(component.keys, ['published']);
    assert.deepEqual(component.values, ['Published']);
});

test('multiple table select filter hydrates every selected value', () => {
    const component = select();
    component.multiple = true;
    component.optionKeys = ['draft', 'published'];
    component.optionValues = ['Draft', 'Published'];

    component.hydrateTableFilterSelection(['draft', 'published']);

    assert.deepEqual(component.keys, ['draft', 'published']);
    assert.deepEqual(component.values, ['Draft', 'Published']);
});

test('table select hydration ignores an identical value update', () => {
    const component = select();
    component.multiple = true;
    component.keys = ['draft', 'published'];
    component.values = ['Draft', 'Published'];
    const originalKeys = component.keys;

    component.hydrateTableFilterSelection(['draft', 'published']);

    assert.equal(component.keys, originalKeys);
});

test('table select filter follows filter state changed by a broadcast', () => {
    const component = select();
    let filterWatcher;
    component.tableFilter = true;
    component.name = 'Status';
    component.optionKeys = ['draft', 'published'];
    component.optionValues = ['Draft', 'Published'];
    component.$watch = (property, callback) => {
        if (property === 'filters') filterWatcher = callback;
    };

    component.watchTableFilterSelection();
    filterWatcher({ Status: 'published' });

    assert.deepEqual(component.keys, ['published']);
    assert.deepEqual(component.values, ['Published']);
});

test('clearing a table filter does not clear a form select with the same name', () => {
    const previousWindow = globalThis.window;
    const clearHandlers = [];
    globalThis.window = {
        addEventListener(name, handler) {
            if (name === 'table-filter:clear') clearHandlers.push(handler);
        },
    };

    try {
        const formSelect = select();
        formSelect.name = 'Status';
        formSelect.keys = ['published'];
        formSelect.values = ['Published'];
        formSelect.listenForExternalClear();

        const tableSelect = select();
        tableSelect.$el = elementInTable('events');
        tableSelect.tableFilter = true;
        tableSelect.name = 'Status';
        tableSelect.keys = ['published'];
        tableSelect.values = ['Published'];
        tableSelect.listenForExternalClear();

        clearHandlers.forEach(handler => handler({ detail: { name: 'Status', feId: 'events' } }));

        assert.deepEqual(formSelect.keys, ['published']);
        assert.deepEqual(formSelect.values, ['Published']);
        assert.deepEqual(tableSelect.keys, []);
        assert.deepEqual(tableSelect.values, []);
    } finally {
        globalThis.window = previousWindow;
    }
});

function elementInTable(feId) {
    const root = { id: feId };
    return { closest: selector => (selector === '[data-table-root]' ? root : null) };
}

test('clearing a filter in one table leaves a same-named filter in another table alone', () => {
    const previousWindow = globalThis.window;
    const clearHandlers = [];
    globalThis.window = {
        addEventListener(name, handler) {
            if (name === 'table-filter:clear') clearHandlers.push(handler);
        },
    };

    try {
        const filters = ['orders', 'invoices'].map(feId => {
            const component = select();
            component.$el = elementInTable(feId);
            component.tableFilter = true;
            component.name = 'Status';
            component.keys = ['published'];
            component.values = ['Published'];
            component.listenForExternalClear();
            return component;
        });

        clearHandlers.forEach(handler => handler({ detail: { name: 'Status', feId: 'orders' } }));

        assert.deepEqual(filters[0].keys, []);
        assert.deepEqual(filters[1].keys, ['published']);
        assert.deepEqual(filters[1].values, ['Published']);
    } finally {
        globalThis.window = previousWindow;
    }
});

test('select removes its external clear listener when destroyed', () => {
    const previousWindow = globalThis.window;
    let clearHandler;
    let removedHandler;
    globalThis.window = {
        addEventListener(name, handler) {
            assert.equal(name, 'table-filter:clear');
            clearHandler = handler;
        },
        removeEventListener(name, handler) {
            assert.equal(name, 'table-filter:clear');
            removedHandler = handler;
        },
        clearTimeout() {},
    };

    try {
        const component = select();
        component.tableFilter = true;
        component.name = 'status';
        component.keys = ['active'];
        component.values = ['Active'];
        component.listenForExternalClear();
        component.destroy();

        assert.equal(removedHandler, clearHandler);
        assert.equal(component._externalClearHandler, null);
    } finally {
        globalThis.window = previousWindow;
    }
});

// Just enough of the DOM for the hidden-input projection: ordered children
// with after() and remove(), plus attribute bookkeeping.
function fakeInput(parent, attrs = {}) {
    const el = {
        attrs: { ...attrs },
        hidden: false,
        name: attrs.name || '',
        id: attrs.id || '',
        value: attrs.value || '',
        parentNode: parent,
        get nextSibling() {
            const list = this.parentNode.children;
            return list[list.indexOf(this) + 1] || null;
        },
        hasAttribute(name) { return name in this.attrs; },
        setAttribute(name, value) { this.attrs[name] = String(value); },
        after(node) {
            const list = this.parentNode.children;
            const current = list.indexOf(node);
            if (current !== -1) list.splice(current, 1);
            node.parentNode = this.parentNode;
            list.splice(list.indexOf(this) + 1, 0, node);
        },
        remove() {
            const list = this.parentNode.children;
            list.splice(list.indexOf(this), 1);
        },
    };
    return el;
}

function projectionFixture(serverExtras = []) {
    const parent = { children: [] };
    const primary = fakeInput(parent, { id: 'HeadEnds', name: 'HeadEnds' });
    parent.children.push(primary);
    serverExtras.forEach(key => {
        parent.children.push(fakeInput(parent, {
            id: `HeadEnds-${key}`,
            name: 'HeadEnds',
            value: key,
            'data-iridium-multiple': '',
            'data-select-extra-input': '',
        }));
    });
    return { parent, primary };
}

function withFakeDocument(fn) {
    const previous = globalThis.document;
    globalThis.document = { createElement: () => fakeInput({ children: [] }) };
    try { return fn(); } finally { globalThis.document = previous; }
}

const extraValues = parent => parent.children
    .filter(el => el.hasAttribute('data-select-extra-input'))
    .map(el => [el.id, el.value, el.attrs.value]);

test('repeated hidden inputs follow keys when a value is added', () => withFakeDocument(() => {
    const { parent, primary } = projectionFixture(['1']);
    const component = select();
    component.$refs = { hiddenInput: primary };
    component.multiple = true;
    component.keys = ['0', '1', '2'];

    component.syncHiddenInputs();

    assert.deepEqual(extraValues(parent), [
        ['HeadEnds-1', '1', '1'],
        ['HeadEnds-2', '2', '2'],
    ]);
}));

test('repeated hidden inputs recover a value blanked outside Alpine', () => withFakeDocument(() => {
    const { parent, primary } = projectionFixture(['1']);
    parent.children[1].value = '';
    const component = select();
    component.$refs = { hiddenInput: primary };
    component.multiple = true;
    component.keys = ['0', '1'];

    component.syncHiddenInputs();

    assert.deepEqual(extraValues(parent), [['HeadEnds-1', '1', '1']]);
}));

test('repeated hidden inputs are removed with their keys', () => withFakeDocument(() => {
    const { parent, primary } = projectionFixture(['1', '2']);
    const component = select();
    component.$refs = { hiddenInput: primary };
    component.multiple = true;
    component.keys = ['0', '2'];

    component.syncHiddenInputs();

    assert.deepEqual(extraValues(parent), [['HeadEnds-2', '2', '2']]);
}));

test('applyServerConfig reprojects repeated inputs from the server keys', () => withFakeDocument(() => {
    const { parent, primary } = projectionFixture();
    const component = select();
    component.$refs = { hiddenInput: primary };

    component.applyServerConfig(JSON.stringify({
        id: 'HeadEnds',
        keys: ['0', '1', '2'],
        values: ['Edmonton', 'Calgary', 'Red Deer'],
        multiple: true,
        name: 'HeadEnds',
    }), { suppressLiveSearch: true });

    assert.deepEqual(extraValues(parent).map(([id]) => id), ['HeadEnds-1', 'HeadEnds-2']);
}));
