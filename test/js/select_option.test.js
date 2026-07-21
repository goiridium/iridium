import test from 'node:test';
import assert from 'node:assert/strict';

import createSelectOption from '../../static/js/components/select_option.js';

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
