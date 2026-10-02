import test from 'node:test';
import assert from 'node:assert/strict';

import { createFilePond, createFileTypeValidation, fileUploadLockOptions, labelFileInput, parseFileSize } from '../../static/js/components/file_upload.js';
import fileUpload from '../../static/js/components/file_upload.js';

// The field's label named an id no element had; FilePond builds the file
// input itself, so the label is pointed at it once it exists.
test('the field label is pointed at the file input FilePond built', () => {
    const attributes = new Map([['aria-labelledby', 'filepond--drop-label-x']]);
    const input = {
        id: 'filepond--browser-x',
        getAttribute: name => attributes.get(name) ?? null,
        setAttribute: (name, value) => attributes.set(name, value),
    };
    const label = { htmlFor: '' };
    const root = { dataset: { labelId: 'Logo-label' }, querySelector: selector => (selector === '.filepond--browser' ? input : null) };
    const documentRef = { getElementById: id => (id === 'Logo-label' ? label : null) };

    labelFileInput(root, documentRef);
    labelFileInput(root, documentRef);

    assert.equal(label.htmlFor, 'filepond--browser-x');
    assert.equal(attributes.get('aria-labelledby'), 'Logo-label filepond--drop-label-x');

    // No label (an unlabelled field): nothing to do.
    assert.doesNotThrow(() => labelFileInput({ dataset: {}, querySelector: () => input }, documentRef));
});

test('a locked upload field takes no new files and removes none', () => {
    const locked = fileUploadLockOptions(true, true);
    assert.equal(locked.disabled, true);
    for (const option of ['allowBrowse', 'allowDrop', 'allowPaste', 'allowRemove', 'allowRevert', 'allowReplace']) {
        assert.equal(locked[option], false, option);
    }
    const editable = fileUploadLockOptions(false, true);
    assert.equal(editable.disabled, false);
    for (const option of ['allowBrowse', 'allowDrop', 'allowPaste', 'allowRemove', 'allowRevert', 'allowReplace']) {
        assert.equal(editable[option], true, option);
    }
    assert.equal(fileUploadLockOptions(false, false).allowDrop, false);
});

test('a later render that locks or unlocks the field updates the pond', () => {
    const applied = [];
    const component = fileUpload();
    component.pond = { setOptions: options => applied.push(options) };
    component.$root = { dataset: { locked: 'true', draggable: 'true' } };

    component.syncLock();
    component.syncLock();
    assert.equal(applied.length, 1);
    assert.equal(applied[0].disabled, true);
    assert.equal(applied[0].allowRemove, false);

    component.$root.dataset.locked = 'false';
    component.syncLock();
    assert.equal(applied.length, 2);
    assert.equal(applied[1].disabled, false);
    assert.equal(applied[1].allowDrop, true);
});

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

test('server reconciliation removes stale stored files without touching temporary uploads', async () => {
    const filePondOrigin = { input: 1, local: 3 };
    const removed = [];
    const added = [];
    const pond = {
        getFiles() {
            return [
                { id: 'stale-item', origin: filePondOrigin.local, source: 'stale-id' },
                { id: 'kept-item', origin: filePondOrigin.local, source: 'kept-id' },
                { id: 'temporary-item', origin: filePondOrigin.input, source: 'temporary-id' },
            ];
        },
        removeFile(id, options) {
            removed.push({ id, options });
        },
        addFile(source, options) {
            added.push({ source, options });
            return Promise.resolve();
        },
    };
    const component = fileUpload();
    component.$root = {
        dataset: {
            endpoint: '/upload',
            initialFiles: JSON.stringify({
                'kept-id': { Name: 'kept.png', Size: 10 },
                'new-id': { Name: 'new.png', Size: 20 },
            }),
        },
    };
    component.pond = pond;

    await component.syncFromServer();

    assert.deepEqual(removed, [{ id: 'stale-item', options: { remove: false } }]);
    assert.equal(added.length, 1);
    assert.equal(added[0].source, 'new-id');
    assert.equal(added[0].options.type, 'local');
    assert.equal(added[0].options.metadata.url, '/upload?id=new-id');
});
