import test from 'node:test';
import assert from 'node:assert/strict';

import { select } from '../../static/js/components/select.js';
import createSelectOption from '../../static/js/components/select_option.js';

// The scope Alpine gives an option's handlers: a name is looked up on the
// option before its select, and a method runs with that scope as this.
function optionScope(option, component) {
    const objects = [option, component];
    return new Proxy({}, {
        get: (_, name, scope) => Reflect.get(objects.find(object => name in object) ?? {}, name, scope),
        set: (_, name, value) => {
            (objects.find(object => Object.hasOwn(object, name)) ?? component)[name] = value;
            return true;
        },
    });
}

test('client-rendered select options accept their Alpine loop values', () => {
    const option = createSelectOption('scheduled', 'Scheduled');
    option.$el = { dataset: {} };

    option.init();

    assert.equal(option.key, 'scheduled');
    assert.equal(option.value, 'Scheduled');
});

test('server-rendered select options still hydrate from data attributes', () => {
    const option = createSelectOption();
    option.$el = { dataset: { optionKey: 'live', optionValue: 'Live' } };

    option.init();

    assert.equal(option.key, 'live');
    assert.equal(option.value, 'Live');
});

test('disabled select options do not invoke the parent selection handler', () => {
    const option = createSelectOption('archived', 'Archived');
    let selected = false;
    option.optionDisabled = key => key === 'archived';
    option.selectOption = () => {
        selected = true;
    };

    assert.equal(option.disabled, true);
    option.select();

    assert.equal(selected, false);
});

// Pasted text often carries spaces around it: " Beta " hid every option, and a
// search of only spaces hid all but the options with a space in them.
test('a select search is matched without the spaces around it', () => {
    const component = select();
    component.search = ' Beta ';
    assert.equal(component.optionHidden('b', 'Beta'), false);
    assert.equal(component.optionHidden('a', 'Alpha'), true);
    component.search = '   ';
    assert.equal(component.optionHidden('a', 'Alpha'), false, 'a search of only spaces hides nothing');
});

// A live answer can lock a select while its list is still on screen. The
// option's own disabled says only whether that option can be chosen, so it
// must not hide the field's.
test('an option of a disabled or read-only select is not chosen', () => {
    for (const lock of ['disabled', 'readOnly']) {
        for (const [key, label] of [['large', 'Large'], ['small', 'Small']]) {
            const component = select();
            component.applyServerConfig({
                keys: ['small'],
                values: ['Small'],
                optionKeys: ['small', 'large'],
                optionValues: ['Small', 'Large'],
                [lock]: true,
            });
            const option = createSelectOption(key, label);

            option.select.call(optionScope(option, component));

            assert.deepEqual(component.keys, ['small'], `${lock}: ${label}`);
        }
    }
});
