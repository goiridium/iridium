import test from 'node:test';
import assert from 'node:assert/strict';

import { createFilePond, parseFileSize } from '../../static/js/components/file_upload.js';

test('formatted upload limits are converted to bytes for FilePond', () => {
    assert.equal(parseFileSize('5.00MB'), 5 * 1024 * 1024);
    assert.equal(parseFileSize('512KB'), 512 * 1024);
    assert.equal(parseFileSize('invalid'), null);
});

test('native extension filters are not passed into FilePond MIME validation', () => {
    const attributes = new Map([['accept', '.csv,.cp2']]);
    const input = {
        getAttribute: name => attributes.get(name) ?? null,
        removeAttribute: name => attributes.delete(name),
        setAttribute: (name, value) => attributes.set(name, value),
    };
    const browserInput = {
        attributes: new Map(),
        setAttribute(name, value) {
            this.attributes.set(name, value);
        },
        getAttribute(name) {
            return this.attributes.get(name) ?? null;
        },
    };
    let acceptDuringCreate;
    const filePond = {
        create(element) {
            acceptDuringCreate = element.getAttribute('accept');
            return {
                element: {
                    querySelector: selector => selector === 'input[type="file"]' ? browserInput : null,
                },
            };
        },
    };

    createFilePond(input, {}, filePond);

    assert.equal(acceptDuringCreate, null);
    assert.equal(browserInput.getAttribute('accept'), '.csv,.cp2');
});
