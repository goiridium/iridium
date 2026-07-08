import test from 'node:test';
import assert from 'node:assert/strict';

import {
    createFieldValuePayload,
    readFieldValuePayload,
} from '../../static/js/utils/field_values.js';

test('field payload keeps scalar punctuation as data', () => {
    const payload = createFieldValuePayload('Location', 'Toronto, Ontario', false);

    assert.deepEqual(payload, {
        name: 'Location',
        values: ['Toronto, Ontario'],
        multiple: false,
    });
    assert.equal(readFieldValuePayload(payload), 'Toronto, Ontario');
});

test('field payload preserves multiple values without delimiters', () => {
    const payload = createFieldValuePayload('Region', ['north,east', 'west'], true);

    assert.deepEqual(payload.values, ['north,east', 'west']);
    assert.deepEqual(readFieldValuePayload(payload), ['north,east', 'west']);
});
