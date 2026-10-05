import test from 'node:test';
import assert from 'node:assert/strict';

import createInput, { INPUT_VALUE_SYNC_EVENT } from '../../static/js/components/input.js';

function makeInput(value = '', attrs = {}, options = {}) {
    const inputListeners = {};
    const rootListeners = {};
    const events = [];
    const clearButton = {};
    const input = {
        value,
        disabled: options.disabled ?? false,
        readOnly: options.readOnly ?? false,
        focus: () => { input.focused = true; },
        attributes: Object.entries(attrs).map(([name, attributeValue]) => ({ name, value: attributeValue })),
        addEventListener: (type, listener) => { inputListeners[type] = listener; },
        removeEventListener: (type, listener) => {
            if (inputListeners[type] === listener) delete inputListeners[type];
        },
        dispatchEvent: event => {
            events.push(event.type);
            inputListeners[event.type]?.(event);
            if (event.bubbles) rootListeners[event.type]?.(event);
            return true;
        },
    };
    const root = {
        querySelector: selector => {
            if (selector === 'input') return input;
            if (selector === '[data-input-clear]') return options.clear === false ? null : clearButton;
            return null;
        },
        addEventListener: (type, listener) => { rootListeners[type] = listener; },
        removeEventListener: (type, listener) => {
            if (rootListeners[type] === listener) delete rootListeners[type];
        },
    };

    const component = createInput();
    const watchers = {};
    component.$el = root;
    component.$nextTick = callback => callback();
    component.$watch = (expression, callback) => { watchers[expression] = callback; };
    component.init();
    return { component, input, events, watchers, rootListeners };
}

test('hasValue reflects the initial input value', () => {
    const { component } = makeInput('prefilled');
    assert.equal(component.hasValue, true);
    const { component: empty } = makeInput('');
    assert.equal(empty.hasValue, false);
});

test('hasValue tracks input and change events through the wrapper', () => {
    const { component, input } = makeInput('');
    input.value = 'abc';
    input.dispatchEvent(new Event('input', { bubbles: true }));
    assert.equal(component.hasValue, true);
    input.value = '';
    input.dispatchEvent(new Event('change', { bubbles: true }));
    assert.equal(component.hasValue, false);
});

test('hasValue follows the x-model binding after programmatic writes', () => {
    const { component, input, watchers } = makeInput('', { 'x-model.debounce.500ms': 'filters.title' });
    assert.ok(watchers['filters.title'], 'expected a $watch on the x-model expression');

    input.value = 'restored';
    watchers['filters.title']();
    assert.equal(component.hasValue, true, 'restored value should surface the clear control');

    input.value = '';
    watchers['filters.title']();
    assert.equal(component.hasValue, false);
});

test('hasValue follows a one-way value binding, as table text filters use', () => {
    const expression = "filters['Region'] || ''";
    const { component, input, watchers } = makeInput('', { ':value': expression });
    assert.ok(watchers[expression], 'expected a $watch on the bound expression');

    input.value = 'restored';
    watchers[expression]();
    assert.equal(component.hasValue, true);

    input.value = '';
    watchers[expression]();
    assert.equal(component.hasValue, false);
});

test('server-controlled value synchronization updates hasValue without firing input handlers', () => {
    const { component, input, events } = makeInput('');
    input.value = 'server value';
    input.dispatchEvent(new CustomEvent(INPUT_VALUE_SYNC_EVENT, { bubbles: true }));

    assert.equal(component.hasValue, true);
    assert.deepEqual(events, [INPUT_VALUE_SYNC_EVENT]);
});

test('clear empties the input and emits input and change events', () => {
    const { component, input, events } = makeInput('abc');
    component.clear();

    assert.equal(input.value, '');
    assert.equal(component.hasValue, false);
    assert.equal(input.focused, true);
    assert.deepEqual(events, ['input', 'change']);
});

test('clear does not mutate disabled or read-only inputs', () => {
    const disabled = makeInput('abc', {}, { disabled: true });
    disabled.component.clear();
    assert.equal(disabled.input.value, 'abc');
    assert.deepEqual(disabled.events, []);

    const readOnly = makeInput('abc', {}, { readOnly: true });
    readOnly.component.clear();
    assert.equal(readOnly.input.value, 'abc');
    assert.deepEqual(readOnly.events, []);
});

test('destroy removes delegated listeners', () => {
    const { component, input, rootListeners } = makeInput('');
    component.destroy();
    input.value = 'after destroy';
    input.dispatchEvent(new Event('input', { bubbles: true }));

    assert.equal(component.hasValue, false);
    assert.deepEqual(rootListeners, {});
});

test('non-clearable wrappers do not install value listeners', () => {
    const { component, input, rootListeners } = makeInput('', {}, { clear: false });
    input.value = 'ignored';
    input.dispatchEvent(new Event('input', { bubbles: true }));

    assert.equal(component.hasValue, false);
    assert.deepEqual(rootListeners, {});
});
