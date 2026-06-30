import test from 'node:test';
import assert from 'node:assert/strict';

import { select } from '../../static/js/components/select.js';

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

test('table select filter hydrates its displayed value from restored state', () => {
    const component = select();
    component.optionKeys = ['draft', 'published'];
    component.optionValues = ['Draft', 'Published'];

    component.hydrateTableFilterSelection('published');

    assert.deepEqual(component.keys, ['published']);
    assert.deepEqual(component.values, ['Published']);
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
