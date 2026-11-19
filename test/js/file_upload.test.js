import test from 'node:test';
import assert from 'node:assert/strict';

import { createFilePond, createFileTypeValidation, loadFilePond, fileUploadLockOptions, labelFileInput, parallelUploadOptions, parseFileSize, syncServerFileInputs } from '../../static/js/components/file_upload.js';
import { snapshotFormState } from '../../static/js/components/form_state.js';
import fileUpload from '../../static/js/components/file_upload.js';

function uploadInputs(ids) {
    const inputs = [];
    const data = {
        querySelectorAll: () => inputs,
        appendChild: input => {
            inputs.push(input);
            input.remove = () => inputs.splice(inputs.indexOf(input), 1);
        },
    };
    const root = { dataset: { currentFiles: JSON.stringify(ids) }, querySelector: () => data };
    const previous = global.document;
    global.document = { createElement: () => ({ tagName: 'INPUT', dataset: {} }) };
    return { root, inputs, data, restore: () => { global.document = previous; } };
}

test('fallback file inputs follow selection and submit an explicit clear after removal', () => {
    const { root, inputs, restore } = uploadInputs(['selected']);
    let files = [{ origin: 3, source: 'selected' }];
    const pond = { getFiles: () => files };
    try {
        syncServerFileInputs(root, 'Documents', pond);
        assert.deepEqual([...snapshotFormState({ elements: inputs })], [['Documents', ['selected']]]);
        files = [];
        // The old server metadata remains until the removal's live request finishes.
        syncServerFileInputs(root, 'Documents', pond);
        syncServerFileInputs(root, 'Documents', pond);
        assert.equal(inputs.length, 1);
        assert.deepEqual([...snapshotFormState({ elements: inputs })], [['Documents', []]]);
    } finally {
        restore();
    }
});

// The empty input left after a removal was never sent (an empty repeated
// control is left out of a request), so a removed stored file was kept.
test('only a user removal makes an emptied upload field send a clear', () => {
    const { root, inputs, restore } = uploadInputs(['stored-id']);
    let files = [];
    const component = fileUpload();
    component.$root = root;
    component.pond = { getFiles: () => files };
    component._serverRemovedFileIds = new Set(['server-item']);
    component._syncServerFileInputs = () => syncServerFileInputs(root, 'Logo', component.pond, { cleared: component._clearedIds });
    let liveEdits = 0;
    component.notifyLiveChangeAfterPaint = () => liveEdits++;
    const clear = () => inputs.filter(input => input.value === '').map(input => input.dataset.iridiumClear);
    try {
        // A stored file the pond never showed (it left storage) stays as it is.
        component._syncServerFileInputs();
        assert.deepEqual(clear(), [undefined]);

        // So does one the server's re-render removed.
        component.handleRemoveFile(null, { id: 'server-item' });
        assert.deepEqual(clear(), [undefined]);
        assert.equal(liveEdits, 0);

        // The user removed the last file: the field clears the stored one.
        component.handleRemoveFile(null, { id: 'stored-item', origin: 3, source: 'stored-id' });
        assert.deepEqual(clear(), ['true']);
        assert.equal(inputs.length, 1);
        assert.equal(liveEdits, 1);

        // Nothing is sent once the server holds no files.
        root.dataset.currentFiles = '[]';
        component._syncServerFileInputs();
        assert.deepEqual(clear(), [undefined]);

        // A file in the pond is sent instead of a clear.
        root.dataset.currentFiles = '["stored-id"]';
        files = [{ id: 'new-item', origin: 1, serverId: 'new-id' }];
        component._syncServerFileInputs();
        assert.deepEqual(clear(), []);
    } finally {
        restore();
    }
});

// Dropping a file on a single-file field makes FilePond remove the stored
// one first. When the new upload was refused, its empty input was sent and
// the next save cleared the stored file.
test('a refused replacement never clears the stored file', async () => {
    const { root, inputs, data, restore } = uploadInputs(['stored-id']);
    const refused = { id: 'new-item', origin: 1, serverId: null };
    let files = [refused];
    const component = fileUpload();
    component.$root = root;
    component.pond = { getFiles: () => files };
    component._serverRemovedFileIds = new Set();
    component._syncServerFileInputs = () => syncServerFileInputs(root, 'Logo', component.pond, { cleared: component._clearedIds });
    component.notifyLiveChangeAfterPaint = () => {};
    let groupMarked = false;
    data.setAttribute = name => { groupMarked ||= name === 'data-iridium-multiple-values'; };
    const clear = () => inputs.filter(input => input.value === '').map(input => input.dataset.iridiumClear);
    try {
        // FilePond removed the stored file for the new one, which was refused.
        component.handleRemoveFile(null, { id: 'stored-item', origin: 3, source: 'stored-id' });
        assert.equal(groupMarked, true);
        assert.notDeepEqual(clear(), ['true']);

        // The user removes the refused upload: the stored file is not cleared.
        files = [];
        component.handleRemoveFile(null, refused);
        assert.deepEqual(clear(), [undefined]);
        // The pond shows the stored file again once it has synced.
        await new Promise(resolve => setTimeout(resolve, 0));
    } finally {
        restore();
    }
});

// A new upload replaces a single-file field's stored file in the pond only,
// and the server keeps the stored file until a save. With the new file (or a
// refused one) removed, the pond showed the field empty until then.
test('removing a replacement shows the stored file of a single-file field again', async () => {
    for (const [name, dataset, shown] of [
        ['a single-file field', {}, ['stored-id']],
        ['a multiple field', { allowMultiple: 'true' }, []],
    ]) {
        const { root, restore } = uploadInputs(['stored-id']);
        Object.assign(root.dataset, dataset, {
            initialFiles: JSON.stringify({ 'stored-id': { name: 'logo.png', size: 3, type: 'image/png' } }),
            endpoint: '/logo/upload',
        });
        const added = [];
        let files = [];
        const component = fileUpload();
        component.$root = root;
        component.pond = {
            getFiles: () => files,
            addFile: async source => { added.push(source); },
            removeFile: async () => {},
        };
        component._serverRemovedFileIds = new Set();
        component._syncServerFileInputs = () => {};
        component.notifyLiveChangeAfterPaint = () => {};
        try {
            // FilePond removed the stored file for the new one, then the user
            // removed the new one.
            files = [{ id: 'new-item', origin: 1, serverId: 'new-id' }];
            component.handleRemoveFile(null, { id: 'stored-item', origin: 3, source: 'stored-id' });
            files = [];
            component.handleRemoveFile(null, { id: 'new-item', origin: 1, serverId: 'new-id' });
            await new Promise(resolve => setTimeout(resolve, 0));
            assert.deepEqual(added, shown, name);
        } finally {
            restore();
        }
    }

    // A stored file the user removed stays removed.
    const { root, restore } = uploadInputs(['stored-id']);
    root.dataset.initialFiles = JSON.stringify({ 'stored-id': { name: 'logo.png', size: 3, type: 'image/png' } });
    const added = [];
    let files = [];
    const component = fileUpload();
    component.$root = root;
    component.pond = { getFiles: () => files, addFile: async source => { added.push(source); }, removeFile: async () => {} };
    component._serverRemovedFileIds = new Set();
    component._syncServerFileInputs = () => {};
    component.notifyLiveChangeAfterPaint = () => {};
    try {
        component.handleRemoveFile(null, { id: 'stored-item', origin: 3, source: 'stored-id' });
        files = [{ id: 'new-item', origin: 1, serverId: 'new-id' }];
        files = [];
        component.handleRemoveFile(null, { id: 'new-item', origin: 1, serverId: 'new-id' });
        await new Promise(resolve => setTimeout(resolve, 0));
        assert.deepEqual(added, []);
    } finally {
        restore();
    }
});

// A new file can wait in FilePond's queue for a second before it is sent;
// the save waited only once the upload had started, so a quick save went
// without the file.
test('a listed file counts as an upload until it is answered, refused or removed', () => {
    const form = {};
    let files = [];
    const component = fileUpload();
    component._uploadReleases = new Set();
    component.$root = { dataset: { currentFiles: '[]' } };
    component.pond = { getFiles: () => files };
    component.notifyLiveChangeAfterPaint = () => {};
    const pending = () => form.__iridiumPendingUploads?.size ?? 0;
    const listed = id => {
        const file = { id, origin: 1, serverId: null };
        files = [...files, file];
        component.trackListedUpload(file, form);
        component.trackListedUpload(file, form);
        return file;
    };

    // A stored file FilePond loads is not an upload.
    component.trackListedUpload({ id: 'stored-item', origin: 3 }, form);
    assert.equal(pending(), 0);

    // Answered, or refused by the server or by FilePond itself.
    const answered = listed('answered');
    assert.equal(pending(), 1);
    component.settleListedUpload(answered);
    assert.equal(pending(), 0);

    // Removed before it was sent.
    const removed = listed('removed');
    files = [];
    component.handleRemoveFile(null, removed);
    assert.equal(pending(), 0);

    // Dropped from the list without a callback of its own.
    listed('dropped');
    files = [];
    component.settleUnlistedUploads();
    assert.equal(pending(), 0);
});

// FilePond lists a picked file 250 ms after the input changes; a save in
// that time went without it.
test('a picked file holds a save until FilePond lists it, or a few seconds at most', t => {
    t.mock.timers.enable({ apis: ['setTimeout'] });
    const previousWindow = globalThis.window;
    globalThis.window = globalThis;
    try {
        const form = {};
        const component = fileUpload();
        component._uploadReleases = new Set();
        const pending = () => form.__iridiumPendingUploads?.size ?? 0;

        component.expectUpload(form);
        assert.equal(pending(), 1);
        // FilePond lists it: the listed file holds the save from then on.
        component.trackListedUpload({ id: 'item', origin: 1 }, form);
        component.settleExpectedUpload();
        assert.equal(pending(), 1);
        component.settleListedUpload({ id: 'item' });
        assert.equal(pending(), 0);

        // FilePond lists nothing (a file it ignores): never a wait without end.
        component.expectUpload(form);
        t.mock.timers.tick(2999);
        assert.equal(pending(), 1);
        t.mock.timers.tick(1);
        assert.equal(pending(), 0);

        // A locked field takes no file.
        component._locked = true;
        component.expectUpload(form);
        assert.equal(pending(), 0);
    } finally {
        globalThis.window = previousWindow;
    }
});

// The clear was only added while the pond was empty: after removing the
// stored file, a refused upload left listed made the save keep it.
test('a refused upload left listed does not undo the user removal', () => {
    const { root, inputs, restore } = uploadInputs(['stored-id']);
    let files = [];
    const component = fileUpload();
    component.$root = root;
    component.pond = { getFiles: () => files };
    component._serverRemovedFileIds = new Set();
    component._syncServerFileInputs = () => syncServerFileInputs(root, 'Logo', component.pond, { cleared: component._clearedIds });
    component.notifyLiveChangeAfterPaint = () => {};
    const clear = () => inputs.filter(input => input.value === '').map(input => input.dataset.iridiumClear);
    try {
        component.handleRemoveFile(null, { id: 'stored-item', origin: 3, source: 'stored-id' });
        assert.deepEqual(clear(), ['true']);

        // The user then drops a file the server refuses, and leaves it listed.
        files = [{ id: 'refused-item', origin: 1, status: 6, serverId: null }];
        component._syncServerFileInputs();
        assert.deepEqual(clear(), ['true']);

        // An upload the server accepts is sent in place of the clear.
        files = [{ id: 'new-item', origin: 1, status: 5, serverId: 'new-id' }];
        component._syncServerFileInputs();
        assert.deepEqual(clear(), []);
    } finally {
        restore();
    }
});

// The uploader outlives renders. Once the user had removed a file, a later
// quiet removal of a file that left storage was sent as a clear.
test('a removal the server has applied no longer clears the field', async () => {
    const { root, inputs, restore } = uploadInputs(['a-id']);
    root.dataset.initialFiles = '{"a-id":{"Name":"a.png"}}';
    let files = [];
    const component = fileUpload();
    component.$root = root;
    component.pond = {
        getFiles: () => files,
        removeFile: async id => {
            const file = files.find(item => item.id === id);
            files = files.filter(item => item.id !== id);
            component.handleRemoveFile(null, file);
        },
        addFile: async source => {
            files = [...files, { id: `${source}-item`, origin: 3, source }];
        },
    };
    component._syncServerFileInputs = () => syncServerFileInputs(root, 'Logo', component.pond, { cleared: component._clearedIds });
    component.notifyLiveChangeAfterPaint = () => {};
    const clear = () => inputs.filter(input => input.value === '').map(input => input.dataset.iridiumClear);
    try {
        // The user removes a, the last file: the empty field clears it.
        component.handleRemoveFile(null, { id: 'a-item', origin: 3, source: 'a-id' });
        assert.deepEqual(clear(), ['true']);

        // The server applies the clear, later holds b, and b leaves storage.
        root.dataset.currentFiles = '[]';
        root.dataset.initialFiles = '{}';
        await component.syncFromServer();
        root.dataset.currentFiles = '["b-id"]';
        root.dataset.initialFiles = '{"b-id":{"Name":"b.png"}}';
        await component.syncFromServer();
        assert.deepEqual(files.map(file => file.source), ['b-id']);
        root.dataset.initialFiles = '{}';
        await component.syncFromServer();

        assert.deepEqual(files, []);
        assert.deepEqual(clear(), [undefined]);
    } finally {
        restore();
    }
});

// FilePond marks its file input invalid while it lists a refused file and,
// without checkValidity, never clears it: once the user removed the refused
// replacement of a stored file, the form could not be sent.
test('removing the last refused file lets the form be sent again', () => {
    let validity = 'Field contains invalid files';
    const browser = { setCustomValidity: message => { validity = message; } };
    const refused = { id: 'refused-item', origin: 1, status: 8, serverId: null };
    const valid = { id: 'valid-item', origin: 1, status: 5, serverId: 'valid-id' };
    let files = [refused, valid];
    const component = fileUpload();
    component.$root = { dataset: { currentFiles: '[]' }, querySelector: selector => (selector === '.filepond--browser' ? browser : null) };
    component.pond = { getFiles: () => files };
    component.notifyLiveChangeAfterPaint = () => {};

    // Another refused file is still listed: the mark stays.
    files = [refused];
    component.handleRemoveFile(null, valid);
    assert.equal(validity, 'Field contains invalid files');

    files = [];
    component.handleRemoveFile(null, refused);
    assert.equal(validity, '');
});

test('fallback inputs do not duplicate native IDs or restore an unselected server file', () => {
    const { root, inputs, data, restore } = uploadInputs(['first', 'second', 'removed']);
    const pond = { getFiles: () => [{ origin: 3, source: 'first' }, { serverId: 'second' }] };
    try {
        syncServerFileInputs(root, 'Documents', pond);
        const native = { tagName: 'INPUT', type: 'hidden', name: 'Documents', value: 'first', dataset: {} };
        data.appendChild(native);
        syncServerFileInputs(root, 'Documents', pond);
        assert.deepEqual([...snapshotFormState({ elements: inputs })], [['Documents', ['second', 'first']]]);
        assert.equal(inputs.filter(input => input.value === 'first').length, 1);
        assert.equal(inputs.some(input => input.value === 'removed'), false);
    } finally {
        restore();
    }
});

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

// A disabled FilePond (a view page) has no file input but kept its drop
// label's for, which named a missing id.
test('the drop label of a disabled upload names no missing input', () => {
    const removed = [];
    const dropLabel = { removeAttribute: name => removed.push(name) };
    const root = {
        dataset: { labelId: 'Logo-label' },
        querySelector: selector => (selector === '.filepond--drop-label label[for]' ? dropLabel : null),
    };
    const documentRef = { getElementById: () => ({ htmlFor: '' }) };

    labelFileInput(root, documentRef);

    assert.deepEqual(removed, ['for']);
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

test('a field that is not deletable takes new files but removes and replaces no stored ones', () => {
    const options = fileUploadLockOptions(false, true, false);
    assert.equal(options.disabled, false);
    for (const option of ['allowBrowse', 'allowDrop', 'allowPaste', 'allowRevert']) {
        assert.equal(options[option], true, option);
    }
    assert.equal(options.allowRemove, false);
    assert.equal(options.allowReplace, false);
});

test('a later render that changes whether the field is deletable updates the pond', () => {
    const applied = [];
    const component = fileUpload();
    component.pond = { setOptions: options => applied.push(options) };
    component.$root = { dataset: { locked: 'false', draggable: 'true', deletable: 'false' } };

    component.syncLock();
    assert.equal(applied.length, 1);
    assert.equal(applied[0].allowRemove, false);

    component.$root.dataset.deletable = 'true';
    component.syncLock();
    assert.equal(applied.length, 2);
    assert.equal(applied[1].allowRemove, true);
});

test('a field\'s parallel upload count reaches FilePond, and none keeps its default', () => {
    assert.deepEqual(parallelUploadOptions('6'), { maxParallelUploads: 6 });
    for (const value of [undefined, '', '0', '-1', 'many']) {
        assert.deepEqual(parallelUploadOptions(value), {}, `value ${value}`);
    }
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
            currentFiles: JSON.stringify(['kept-id', 'new-id']),
            initialFiles: JSON.stringify({
                'kept-id': { Name: 'kept.png', Size: 10 },
                'new-id': { Name: 'new.png', Size: 20 },
            }),
        },
    };
    component.pond = pond;

    await component.syncFromServer();

    assert.deepEqual(removed, [{ id: 'stale-item', options: { remove: false, revert: false } }]);
    assert.equal(added.length, 1);
    assert.equal(added[0].source, 'new-id');
    assert.equal(added[0].options.type, 'local');
    assert.equal(added[0].options.metadata.url, '/upload?id=new-id');
});

// Object.hasOwn is ES2022: the build target (es2020, Safari 14) neither has
// nor polyfills it, so the reconciliation threw there.
test('server reconciliation needs no ES2022 built-in', async () => {
    const hasOwn = Object.hasOwn;
    delete Object.hasOwn;
    const removed = [];
    let files = [{ id: 'gone-item', origin: 3, source: 'gone-id' }];
    const component = fileUpload();
    component.$root = { dataset: { currentFiles: '["gone-id"]', initialFiles: '{}' } };
    component.pond = {
        getFiles: () => files,
        removeFile: async id => {
            removed.push(id);
            files = files.filter(file => file.id !== id);
        },
        addFile: () => Promise.resolve(),
    };
    try {
        await component.syncFromServer();
    } finally {
        Object.hasOwn = hasOwn;
    }
    assert.deepEqual(removed, ['gone-item']);
});

// The record still lists a stored file deleted from storage, but the server
// sends no metadata for it; the item stayed in the pond.
test('server reconciliation drops a stored file that has left storage', async () => {
    const removed = [];
    const added = [];
    let files = [
        { id: 'gone-item', origin: 3, source: 'gone-id' },
        { id: 'kept-item', origin: 3, source: 'kept-id' },
        { id: 'temporary-item', origin: 1, source: 'new.csv', serverId: 'temporary-id' },
    ];
    const component = fileUpload();
    component.$root = {
        dataset: {
            currentFiles: JSON.stringify(['gone-id', 'kept-id', 'temporary-id']),
            initialFiles: JSON.stringify({ 'kept-id': { Name: 'kept.png' } }),
        },
    };
    component.pond = {
        getFiles: () => files,
        removeFile: async (id, options) => {
            removed.push({ id, options });
            const file = files.find(item => item.id === id);
            files = files.filter(item => item.id !== id);
            component.handleRemoveFile(null, file);
        },
        addFile: source => { added.push(source); return Promise.resolve(); },
    };
    let liveEdits = 0;
    component.notifyLiveChangeAfterPaint = () => liveEdits++;

    await component.syncFromServer();

    assert.deepEqual(removed, [{ id: 'gone-item', options: { remove: false, revert: false } }]);
    assert.deepEqual(files.map(file => file.id), ['kept-item', 'temporary-item']);
    assert.deepEqual(added, []);
    assert.equal(liveEdits, 0);
});

test('clearing acknowledged temporary uploads clears submission values without a storage request or live edit', async () => {
    const { root, inputs, restore } = uploadInputs(['first-id', 'second-id']);
    root.dataset.initialFiles = '{}';
    let files = [
        { id: 'first-item', origin: 1, source: 'first.csv', serverId: 'first-id' },
        { id: 'second-item', origin: 1, source: 'second.csv', serverId: 'second-id' },
    ];
    const removed = [], callbacks = [];
    const component = fileUpload();
    component.$root = root;
    component.pond = {
        getFiles: () => files,
        removeFile: async (id, options) => {
            removed.push({ id, options });
            const file = files.find(file => file.id === id);
            files = files.filter(file => file.id !== id);
            callbacks.push(() => component.handleRemoveFile(null, file));
        },
        addFile: () => assert.fail('temporary uploads do not need stored-file metadata'),
    };
    component._syncServerFileInputs = () => syncServerFileInputs(root, 'Documents', component.pond);
    let liveEdits = 0;
    component.notifyLiveChangeAfterPaint = () => liveEdits++;
    try {
        // A live response acknowledges these IDs while their metadata remains empty.
        await component.syncFromServer();
        assert.deepEqual(removed, []);
        assert.deepEqual([...snapshotFormState({ elements: inputs })], [['Documents', ['first-id', 'second-id']]]);

        root.dataset.currentFiles = '[]';
        await component.syncFromServer();
        for (const callback of callbacks) callback();
        assert.deepEqual(removed, [
            { id: 'first-item', options: { remove: false, revert: false } },
            { id: 'second-item', options: { remove: false, revert: false } },
        ]);
        assert.deepEqual(files, []);
        assert.deepEqual([...snapshotFormState({ elements: inputs })], [['Documents', []]]);
        assert.equal(liveEdits, 0);

        // A later user removal still sends the normal live edit.
        component.handleRemoveFile(null, { id: 'next-item' });
        assert.equal(liveEdits, 1);
    } finally {
        restore();
    }
});

test('a server clear retains new and processing uploads that have not been acknowledged', async () => {
    const imported = { id: 'imported', origin: 1, source: 'imported.csv', serverId: 'imported-id' };
    const newUpload = { id: 'new', origin: 1, source: 'new.csv', serverId: 'new-id' };
    const processing = { id: 'processing', origin: 1, source: 'processing.csv', serverId: null };
    let files = [imported, newUpload, processing];
    const removed = [];
    const component = fileUpload();
    component.$root = { dataset: { currentFiles: '[]', initialFiles: '{}' } };
    component._serverFileIds = new Set(['imported-id']);
    component.pond = {
        getFiles: () => files,
        removeFile: async id => {
            removed.push(id);
            files = files.filter(file => file.id !== id);
        },
        addFile: () => assert.fail('no stored files were returned'),
    };
    await component.syncFromServer();
    assert.deepEqual(removed, ['imported']);
    assert.deepEqual(files, [newUpload, processing]);
});

// syncFromServer catches addFile's failures, so the calls are recorded rather
// than failed from inside it.
test('stored-file metadata cannot restore an ID cleared from canonical form state', async () => {
    const added = [];
    const component = fileUpload();
    component.$root = { dataset: { currentFiles: '[]', initialFiles: '{"old-id":{"Name":"old.csv"}}' } };
    component.pond = {
        getFiles: () => [],
        addFile: source => {
            added.push(source);
            return Promise.resolve();
        },
    };
    await component.syncFromServer();
    assert.deepEqual(added, []);
});

// FilePond was in the bundle every page loads. It is fetched once, by the
// first upload field, and a failed fetch is tried again by the next one.
test('FilePond is loaded once, and again after a failed load', async () => {
    let loads = 0;
    const failing = () => { loads++; return Promise.reject(new Error('offline')); };
    const pond = { create() {} };
    const working = () => { loads++; return Promise.resolve(pond); };

    await assert.rejects(loadFilePond(failing), /offline/);
    assert.equal(await loadFilePond(working), pond);
    assert.equal(await loadFilePond(working), pond);
    assert.equal(loads, 2);
});
