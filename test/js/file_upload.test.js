import test from 'node:test';
import assert from 'node:assert/strict';

import { createFilePond, createFileTypeValidation, parseFileSize } from '../../static/js/components/file_upload.js';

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
    let optionsDuringCreate;
    const filePond = {
        create(element, options) {
            acceptDuringCreate = element.getAttribute('accept');
            optionsDuringCreate = options;
            return {
                element: {
                    querySelector: selector => selector === 'input[type="file"]' ? browserInput : null,
                },
            };
        },
    };

    createFilePond(input, {}, filePond);

    assert.equal(acceptDuringCreate, null);
    assert.equal(optionsDuringCreate.allowSyncAcceptAttribute, false);
    browserInput.setAttribute('accept', 'application/x-iridium-allowed-extension');
    optionsDuringCreate.oninit();
    assert.equal(browserInput.getAttribute('accept'), '.csv,.cp2');
});

test('extension-only validation rejects unsupported files in FilePond', async () => {
    const validation = createFileTypeValidation([], ['csv']);

    assert.deepEqual(validation.acceptedFileTypes, ['application/x-iridium-allowed-extension']);
    assert.equal(await validation.fileValidateTypeDetectType({ name: 'schedule.csv' }, ''), 'application/x-iridium-allowed-extension');
    assert.equal(await validation.fileValidateTypeDetectType({ name: 'schedule.exe' }, ''), 'application/x-iridium-invalid-file');
});

test('extension validation is case-insensitive', async () => {
    const validation = createFileTypeValidation([], ['.csv']);

    assert.equal(await validation.fileValidateTypeDetectType({ name: 'SCHEDULE.CSV' }, ''), 'application/x-iridium-allowed-extension');
});

test('extension validation preserves configured MIME type restrictions', async () => {
    const validation = createFileTypeValidation(['text/csv'], ['.csv']);

    assert.equal(await validation.fileValidateTypeDetectType({ name: 'schedule.csv' }, 'text/csv'), 'application/x-iridium-allowed-extension');
    assert.equal(await validation.fileValidateTypeDetectType({ name: 'schedule.csv' }, 'application/octet-stream'), 'application/x-iridium-invalid-file');
});

test('blocked extensions remain enforced when allowed extensions are configured', async () => {
    const validation = createFileTypeValidation([], ['.csv', '.exe'], ['.exe']);

    assert.equal(await validation.fileValidateTypeDetectType({ name: 'schedule.csv' }, ''), 'application/x-iridium-allowed-extension');
    assert.equal(await validation.fileValidateTypeDetectType({ name: 'schedule.exe' }, ''), 'application/x-iridium-invalid-file');
});
