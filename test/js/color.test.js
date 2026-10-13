import test from 'node:test';
import assert from 'node:assert/strict';

import { color } from '../../static/js/components/color.js';

// colourInput stands in for the field's <input type="color">: its name,
// which only a field holding a colour has, and the events it sends.
function colourInput(value, named = true) {
    const attributes = new Map([['data-name', 'Tint']]);
    if (named) attributes.set('name', 'Tint');
    return {
        value,
        dataset: { name: 'Tint' },
        events: [],
        hasAttribute: name => attributes.has(name),
        setAttribute: (name, v) => attributes.set(name, v),
        removeAttribute: name => attributes.delete(name),
        getAttribute: name => attributes.get(name) ?? null,
        dispatchEvent(event) { this.events.push(event.type); return true; },
    };
}

// The label kept the colour from before a morph that changed the input
// under it: a live update setting the colour left the old hex beside the new
// swatch. The label reads the input's value at start and after each morph.
test('the colour label follows the input after a morph', () => {
    const component = color();
    component.$refs = { input: colourInput('#ff8800') };

    component.init();
    assert.equal(component.val, '#ff8800');

    component.$refs.input.value = '#0077be';
    component.syncFromDOM();
    assert.equal(component.val, '#0077be');
});

// A colour input always holds a colour, so an empty field showed and saved
// black. Its input has no name, so it posts nothing: picking a colour names
// it, and clearing unnames it and tells a live field.
test('an empty colour posts nothing until one is picked, and clears again', () => {
    const component = color();
    const input = colourInput('#000000', false);
    component.$refs = { input };

    component.init();
    assert.equal(component.val, '', 'an input without a name holds no colour');
    assert.equal(component.emptyAttr(), '');

    input.value = '#0077be';
    component.pick();
    assert.equal(input.getAttribute('name'), 'Tint');
    assert.equal(component.val, '#0077be');
    assert.equal(component.emptyAttr(), null);

    component.clear();
    assert.equal(input.hasAttribute('name'), false);
    assert.equal(component.val, '');
    assert.deepEqual(input.events, ['change'], 'a live field updates when cleared');

    component.clear();
    assert.deepEqual(input.events, ['change'], 'clearing an empty field sends nothing');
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
