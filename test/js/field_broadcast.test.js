import test from 'node:test';
import assert from 'node:assert/strict';

import { dispatchGlobalFieldBroadcast, registerFieldBroadcasts } from '../../static/js/components/field_broadcast.js';

test('multiple select broadcasts every selected value', () => {
    const previousWindow = globalThis.window;
    let broadcast;
    globalThis.window = {
        dispatchEvent(event) {
            broadcast = event;
        },
    };

    try {
        const inputs = [
            { name: 'Status', value: 'draft' },
            { name: 'Status', value: 'published' },
        ];
        const select = {
            dataset: { selectConfig: JSON.stringify({ multiple: true }) },
            querySelectorAll: () => inputs,
        };
        const changedInput = {
            ...inputs[0],
            closest: selector => selector === '[data-select-config]' ? select : null,
        };

        dispatchGlobalFieldBroadcast(changedInput);

        assert.equal(broadcast.type, 'iridium:field-broadcast');
        assert.deepEqual(broadcast.detail, {
            name: 'Status',
            values: ['draft', 'published'],
            multiple: true,
            global: true,
        });
    } finally {
        globalThis.window = previousWindow;
    }
});

test('a comma in a scalar field remains one broadcast value', () => {
    const previousWindow = globalThis.window;
    let broadcast;
    globalThis.window = { dispatchEvent: event => { broadcast = event; } };

    try {
        dispatchGlobalFieldBroadcast({
            name: 'Search',
            value: 'Toronto, Ontario',
            closest: () => null,
        });

        assert.deepEqual(broadcast.detail.values, ['Toronto, Ontario']);
        assert.equal(broadcast.detail.multiple, false);
    } finally {
        globalThis.window = previousWindow;
    }
});

// A radio group and a checkbox list put their attributes on the fieldset, so
// the fieldset is what broadcasts. It has no value of its own, and every
// choice went out as no value at all, clearing the filter it should have set.
test('a radio group broadcasts its checked option, and a checkbox list every checked box', () => {
    const previousWindow = globalThis.window;
    const sent = [];
    globalThis.window = { dispatchEvent: event => sent.push(event.detail) };

    try {
        const group = (type, checked) => ({
            type: 'fieldset',
            name: 'Stage',
            closest: () => null,
            querySelectorAll: () => ['todo', 'review', 'done'].map(value => ({
                type, name: 'Stage', value, checked: checked.includes(value),
            })),
        });

        dispatchGlobalFieldBroadcast(group('radio', ['review']));
        dispatchGlobalFieldBroadcast(group('checkbox', ['todo', 'done']));
        dispatchGlobalFieldBroadcast(group('checkbox', []));

        assert.deepEqual(sent, [
            { name: 'Stage', values: ['review'], multiple: false, global: true },
            { name: 'Stage', values: ['todo', 'done'], multiple: true, global: true },
            { name: 'Stage', values: [], multiple: true, global: true },
        ]);
    } finally {
        globalThis.window = previousWindow;
    }
});

// A date range broadcast three times: its first day alone, then the box's
// text ("2026-12-03 to 2026-12-09"), then the picker's own two dates, and a
// table with a date filter asked for its rows each time.
test('a date picker input is broadcast by the picker alone, not by its change events', () => {
    const previousWindow = globalThis.window;
    const previousDocument = globalThis.document;
    const sent = [];
    let onChange;
    globalThis.window = { dispatchEvent: event => sent.push(event.detail) };
    globalThis.document = { addEventListener: (type, listener) => { if (type === 'change') onChange = listener; } };

    try {
        registerFieldBroadcasts();
        const picker = {
            name: '', value: '2026-12-03 to 2026-12-09', dataset: { name: 'Window' }, _flatpickr: {}, closest: () => null,
        };
        const city = { name: 'City', value: 'Paris', dataset: {}, closest: () => null };

        onChange({ target: { closest: () => picker } });
        onChange({ target: { closest: () => city } });

        assert.deepEqual(sent.map(detail => detail.name), ['City']);
    } finally {
        globalThis.window = previousWindow;
        globalThis.document = previousDocument;
    }
});
