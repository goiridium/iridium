import test from 'node:test';
import assert from 'node:assert/strict';

import { createFilePond } from '../../static/js/components/file_upload.js';

test('native extension filters are not passed into FilePond MIME validation', () => {
    const attributes = new Map([['accept', '.csv,.cp2']]);
    const input = {
        getAttribute: name => attributes.get(name) ?? null,
        removeAttribute: name => attributes.delete(name),
        setAttribute: (name, value) => attributes.set(name, value),
    };
    let acceptDuringCreate;
    const filePond = {
        create(element) {
            acceptDuringCreate = element.getAttribute('accept');
            return { element };
        },
    };

    const pond = createFilePond(input, {}, filePond);

    assert.equal(acceptDuringCreate, null);
    assert.equal(pond.element.getAttribute('accept'), '.csv,.cp2');
});
