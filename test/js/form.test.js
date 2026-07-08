import test from 'node:test';
import assert from 'node:assert/strict';

import { appendFormConfirmation } from '../../static/js/components/form.js';

test('confirmed form submissions carry a one-shot confirmation marker', () => {
    const form = { dataset: { iridiumConfirmation: 'confirmed' } };
    const formData = new FormData();

    appendFormConfirmation(form, formData);

    assert.equal(formData.get('_iridium_confirmation'), 'confirmed');
    assert.equal(form.dataset.iridiumConfirmation, undefined);
});
