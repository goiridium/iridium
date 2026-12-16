import test from 'node:test';
import assert from 'node:assert/strict';

import { focusFirstInvalidControl } from '../../static/js/components/validation_message.js';

function control(name, { shown = true, tag = 'input', children = [] } = {}) {
    const element = {
        name,
        focused: false,
        checkVisibility: () => shown,
        matches: selector => selector === 'fieldset' && tag === 'fieldset',
        querySelector: selector => (selector === 'input:not([disabled])' ? children[0] ?? null : null),
        focus() { element.focused = true; },
    };
    return element;
}

function formWith(...controls) {
    return {
        querySelectorAll: selector => (selector === '[aria-invalid="true"]' ? controls : []),
    };
}

test('focus goes to the first invalid control that is shown', () => {
    // A field on a closed tab or collapsed card is skipped.
    const hidden = control('Hidden', { shown: false });
    const name = control('Name');
    const population = control('Population');

    assert.equal(focusFirstInvalidControl(formWith(hidden, name, population)), name);
    assert.equal(name.focused, true);
    assert.equal(hidden.focused, false);
    assert.equal(population.focused, false);
});

test('an invalid radio group focuses its first input', () => {
    const first = control('Status[0]');
    const group = control('Status', { tag: 'fieldset', children: [first] });

    assert.equal(focusFirstInvalidControl(formWith(group)), first);
    assert.equal(first.focused, true);
});

test('focus already on an invalid control stays there', () => {
    const name = control('Name');
    const population = control('Population');
    const focusedInPopulation = {
        closest: selector => (selector === '[aria-invalid="true"]' ? population : null),
        checkVisibility: () => true,
    };

    assert.equal(focusFirstInvalidControl(formWith(name, population), { activeElement: focusedInPopulation }), focusedInPopulation);
    assert.equal(name.focused, false);
});

// Enter in an invalid field, with an earlier tab invalid too: that tab opens,
// and Firefox leaves the focus on the field it has just hidden.
test('focus leaves an invalid control whose tab has closed', () => {
    const name = control('Name');
    const closed = { closest: () => closed, checkVisibility: () => false };

    assert.equal(focusFirstInvalidControl(formWith(name), { activeElement: closed }), name);
    assert.equal(name.focused, true);
});

test('nothing is focused without an invalid control', () => {
    assert.equal(focusFirstInvalidControl(formWith()), null);
    assert.equal(focusFirstInvalidControl(null), null);
});
