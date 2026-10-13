import test from 'node:test';
import assert from 'node:assert/strict';

import { color } from '../../static/js/components/color.js';

// The label kept the colour from before a morph that changed the input
// under it: a live update setting the colour left the old hex beside the new
// swatch. The label reads the input's value at start and after each morph.
test('the colour label follows the input after a morph', () => {
    const component = color();
    component.$refs = { input: { value: '#ff8800' } };

    component.init();
    assert.equal(component.val, '#ff8800');

    component.$refs.input.value = '#0077be';
    component.syncFromDOM();
    assert.equal(component.val, '#0077be');
});

// A colour input ignores readonly: a read-only colour's picker opened and
// took a colour that the server discarded. Its click does nothing.
test('a read-only colour cancels the click that opens its picker', () => {
    const component = color();
    const click = readonly => ({
        target: { hasAttribute: name => readonly && name === 'readonly' },
        prevented: false,
        preventDefault() { this.prevented = true; },
    });
    const locked = click(true);
    component.blockIfReadOnly(locked);
    assert.equal(locked.prevented, true);
    const editable = click(false);
    component.blockIfReadOnly(editable);
    assert.equal(editable.prevented, false);
});
