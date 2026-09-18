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
