import test from 'node:test';
import assert from 'node:assert/strict';

import { range } from '../../static/js/components/range.js';

test('range state follows the DOM value after a morph', () => {
    const component = range();
    component.val = '70';
    component.$refs = { input: { value: '75' } };

    component.init();

    assert.equal(component.val, '75');

    component.$refs.input.value = '65';
    component.syncFromDOM();

    assert.equal(component.val, '65');
});

// Browsers ignore readonly on a range input.
test('a read-only range goes back to its value and tells no one it moved', () => {
    const component = range();
    let readOnly = true;
    let stopped = 0;
    component.$refs = { input: { value: '40', hasAttribute: name => name === 'readonly' && readOnly } };
    component.init();
    const move = value => {
        component.$refs.input.value = value;
        component.holdIfReadOnly({ stopPropagation: () => { stopped++; } });
        return component.$refs.input.value;
    };

    assert.equal(move('70'), '40');
    assert.equal(stopped, 1);

    readOnly = false;
    assert.equal(move('70'), '70');
    assert.equal(stopped, 1);
});
