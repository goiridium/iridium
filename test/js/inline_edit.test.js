import test from 'node:test';
import assert from 'node:assert/strict';

import { restoreInlineEdit } from '../../static/js/utils/inline_edit.js';
import { select } from '../../static/js/components/select.js';

test('a failed edit puts a select back to what the server rendered, without saving that', () => {
    const component = select();
    component.keys = ['done'];
    component.values = ['Done'];
    const root = {
        dataset: { selectConfig: JSON.stringify({ id: 'stage-1', name: 'Stage', keys: ['todo'], values: ['To do'] }) },
        _x_dataStack: [component],
    };
    const input = {
        closest: selector => ({ '[data-inline-edit]': input, '[x-data="global_select"]': root })[selector] ?? null,
    };

    restoreInlineEdit({ target: input });

    assert.deepEqual(component.keys, ['todo']);
    assert.deepEqual(component.values, ['To do']);
    assert.equal(component._suppressNextLiveSearch, true);
});

test('a failed edit puts a native select back to the option the server selected', () => {
    const control = {
        options: [
            { defaultSelected: false, selected: true },
            { defaultSelected: true, selected: false },
        ],
        closest: () => control,
    };

    restoreInlineEdit({ target: control });

    assert.deepEqual(control.options.map(option => option.selected), [false, true]);
});

test('another request that fails inside the table changes nothing', () => {
    assert.doesNotThrow(() => restoreInlineEdit({ target: { closest: () => null } }));
    assert.doesNotThrow(() => restoreInlineEdit({ target: globalThis }));
});
