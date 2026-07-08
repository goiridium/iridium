import test from 'node:test';
import assert from 'node:assert/strict';

import { dispatchGlobalFieldBroadcast } from '../../static/js/components/field_broadcast.js';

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
