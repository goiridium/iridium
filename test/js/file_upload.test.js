import test from 'node:test';
import assert from 'node:assert/strict';

import { createFilePond, createFileTypeValidation, filterFileInput, loadFilePond, fileUploadLockOptions, labelFileInput, limitOptions, parallelUploadOptions, parseFileSize, pastedFiles, pasteTarget, readableSize, redirectedElsewhere, refusedForGood, syncServerFileInputs } from '../../static/js/components/file_upload.js';
import { snapshotFormState } from '../../static/js/components/form_state.js';
import { registerI18n } from '../../static/js/utils/i18n.js';
import fileUpload from '../../static/js/components/file_upload.js';
import { registerLiveRequestCoordinator } from '../../static/js/utils/live_request.js';

function uploadInputs(ids) {
    const inputs = [];
    const data = {
        querySelectorAll: () => [...inputs],
        insertBefore: (input, next) => {
            input.remove?.();
            inputs.splice(next ? inputs.indexOf(next) : inputs.length, 0, input);
            input.remove = () => {
                if (inputs.includes(input)) inputs.splice(inputs.indexOf(input), 1);
            };
        },
        appendChild: input => data.insertBefore(input, null),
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

// The save went without a file that didn't upload, and said nothing of it.
test('a save is held while a file that did not upload is listed', () => {
    let message = '';
    const browser = { get validity() { return { valid: !message }; }, setCustomValidity: text => { message = text; } };
    let files = [];
    const component = fileUpload();
    component.$root = { dataset: { currentFiles: '[]' }, querySelector: selector => (selector === '.filepond--browser' ? browser : null) };
    component.pond = { getFiles: () => files };
    component._label = name => name === 'labelInvalidField' ? 'Field contains invalid files' : '';
    component._refused = new WeakSet();
    const told = (...listed) => {
        files = listed;
        component.markUnsent();
        return message;
    };
    const [uploaded, cancelled, failed, tooBig] = [5, 2, 6, 8].map(status => ({ id: `status-${status}`, origin: 1, status, file: {} }));
    const refusedByServer = { ...failed, id: 'refused', file: {} };
    component._refused.add(refusedByServer.file);

    assert.equal(told(uploaded, cancelled), '');
    assert.equal(told(uploaded, failed), 'ui.file.not_uploaded');
    assert.equal(told(uploaded, { ...failed, status: 9 }), '');
    assert.equal(told(tooBig), 'Field contains invalid files');
    assert.equal(told(uploaded), '');
    assert.equal(told(refusedByServer), 'Field contains invalid files');
    assert.equal(told(failed), 'ui.file.not_uploaded');
    assert.equal(told(), '');
});

test('fallback inputs do not duplicate native IDs or restore an unselected server file', () => {
    const { root, inputs, data, restore } = uploadInputs(['first', 'second', 'removed']);
    const pond = { getFiles: () => [{ origin: 3, source: 'first' }, { serverId: 'second' }] };
    try {
        syncServerFileInputs(root, 'Documents', pond);
        const native = { tagName: 'INPUT', type: 'hidden', name: 'Documents', value: 'first', dataset: {} };
        data.appendChild(native);
        syncServerFileInputs(root, 'Documents', pond);
        assert.deepEqual([...snapshotFormState({ elements: inputs })], [['Documents', ['first', 'second']]]);
        assert.equal(inputs.filter(input => input.value === 'first').length, 1);
        assert.equal(inputs.some(input => input.value === 'removed'), false);
    } finally {
        restore();
    }
});

// FilePond's input for a stored file is empty until the file has loaded. The
// stand-ins went after all of FilePond's inputs, so while the second of three
// files had loaded first, it was sent first: a change nobody made.
test('stored files are sent in the order shown while they load', () => {
    const { root, inputs, data, restore } = uploadInputs(['a', 'b', 'c']);
    const stored = source => ({ origin: 3, source });
    const native = ['', '', ''].map(value => ({ tagName: 'INPUT', type: 'hidden', name: 'Photos', value, dataset: {} }));
    const pond = { getFiles: () => [stored('a'), stored('b'), stored('c')] };
    const sent = () => inputs.map(input => input.value).filter(Boolean);
    try {
        native.forEach(input => data.appendChild(input));
        syncServerFileInputs(root, 'Photos', pond);
        assert.deepEqual(sent(), ['a', 'b', 'c']);
        for (const [index, id] of [[1, 'b'], [2, 'c'], [0, 'a']]) {
            native[index].value = id;
            // FilePond puts its own inputs last whenever a file is added.
            native.forEach(input => data.appendChild(input));
            syncServerFileInputs(root, 'Photos', pond);
            assert.deepEqual(sent(), ['a', 'b', 'c'], `once ${id} has loaded`);
        }
        assert.deepEqual(inputs, native);
    } finally {
        restore();
    }
});

// The details of the stored files come as an object, whose keys the server
// sorts. The box followed them, so it listed a record's photos in the order
// of their random ids, and the next save stored them that way.
test('stored files the server adds take their place in the record', async () => {
    const component = fileUpload();
    let files = [{ id: 'new', origin: 1, serverId: 'upload' }, { id: 'kept', origin: 3, source: 'm' }];
    component.$root = {
        dataset: {
            allowMultiple: 'true',
            currentFiles: JSON.stringify(['z', 'm', 'b', 'a']),
            initialFiles: JSON.stringify({ a: { Name: 'a.png' }, b: { Name: 'b.png' }, m: { Name: 'm.png' }, z: { Name: 'z.png' } }),
        },
    };
    component.pond = {
        getFiles: () => files,
        addFile: async (source, { index }) => {
            files = [...files.slice(0, index), { id: source, origin: 3, source }, ...files.slice(index)];
        },
    };
    await component.syncFromServer();
    assert.deepEqual(files.map(file => file.serverId || file.source), ['z', 'upload', 'm', 'b', 'a']);
});

// filePondList lists files as FilePond does: a removed file keeps its place in
// the list until it has faded out, and a stored one loads after it is listed.
function filePondList(sources) {
    const items = sources.map(source => ({ id: `${source}-item`, origin: 3, source }));
    return {
        getFiles: () => items.filter(item => !item.gone).map(item => ({ ...item })),
        removeFile: id => { items.find(item => item.id === id).gone = true; },
        addFile: (source, { index }) => {
            items.splice(index, 0, { id: `${source}-item-${items.length}`, origin: 3, source });
            return new Promise(resolve => setTimeout(resolve, 1));
        },
    };
}

function albumRoot(...ids) {
    return { dataset: {
        allowMultiple: 'true',
        currentFiles: JSON.stringify(ids),
        initialFiles: JSON.stringify(Object.fromEntries(ids.map(id => [id, { Name: `${id}.png` }]))),
    } };
}

// The removed file still counted as FilePond's first, so the new one went a
// place too far up, and the next save stored the files in that order.
test('a render that swaps a file for another keeps the order of the field', async () => {
    const component = fileUpload();
    component.pond = filePondList(['a', 'b', 'c']);
    component.$root = albumRoot('b', 'new', 'c');
    await component.syncFromServer();
    assert.deepEqual(component.pond.getFiles().map(file => file.source), ['b', 'new', 'c']);
});

// Files were added one after the other, each once the last had loaded. An
// update that came meanwhile added those still to come, and so did the first.
test('a second render while files load lists each file once', async () => {
    const component = fileUpload();
    component.pond = filePondList([]);
    component.$root = albumRoot('a', 'b', 'c');
    await Promise.all([component.syncFromServer(), component.syncFromServer()]);
    assert.deepEqual(component.pond.getFiles().map(file => file.source), ['a', 'b', 'c']);
});

// A field that came to hold several files got them before FilePond was told
// so: each took the place of the last.
test('FilePond is told what a field takes before it gets the files of a render', async () => {
    const steps = [];
    const component = fileUpload();
    component.$root = albumRoot('a', 'b');
    component.pond = {
        getFiles: () => [],
        setOptions: options => steps.push(['takes several', options.allowMultiple]),
        addFile: async source => { steps.push(['lists', source]); },
    };
    component._told = [];
    await component.syncFromServer();
    assert.deepEqual(steps, [['takes several', true], ['lists', 'a'], ['lists', 'b']]);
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

});

// Without a label, a file input was announced as "Drag & drop your files",
// whichever field it was.
test('a file input without a label is named after its field', () => {
    const attributes = new Map([['aria-labelledby', 'filepond--drop-label-x']]);
    const input = {
        id: 'filepond--browser-x',
        getAttribute: name => attributes.get(name) ?? null,
        setAttribute: (name, value) => attributes.set(name, value),
    };
    const root = { dataset: { label: 'Floor plan' }, querySelector: () => input };
    const documentRef = { getElementById: () => null };

    labelFileInput(root, documentRef);
    labelFileInput(root, documentRef);

    assert.equal(attributes.get('aria-label'), 'Floor plan');
    assert.equal(attributes.get('aria-labelledby'), 'filepond--browser-x filepond--drop-label-x');
});

// A live update took the label's for away, and nothing put it back. When the
// field's repeater row moves, its label has another id too.
test('the label names the file input again after a morph, also under another id', () => {
    const attributes = new Map([['aria-labelledby', 'Rows_1_Doc-label filepond--drop-label-x']]);
    const input = {
        id: 'filepond--browser-x',
        getAttribute: name => attributes.get(name) ?? null,
        setAttribute: (name, value) => attributes.set(name, value),
    };
    const labels = { 'Rows_0_Doc-label': { htmlFor: '' }, 'Rows_1_Doc-label': { htmlFor: '' } };

    labelFileInput(
        { dataset: { labelId: 'Rows_0_Doc-label' }, querySelector: () => input },
        { getElementById: id => labels[id] },
    );

    assert.equal(labels['Rows_0_Doc-label'].htmlFor, 'filepond--browser-x');
    assert.equal(attributes.get('aria-labelledby'), 'Rows_0_Doc-label filepond--drop-label-x');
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
    for (const option of ['allowBrowse', 'allowDrop', 'allowRemove', 'allowRevert', 'allowReplace']) {
        assert.equal(locked[option], false, option);
    }
    const editable = fileUploadLockOptions(false, true);
    assert.equal(editable.disabled, false);
    for (const option of ['allowBrowse', 'allowDrop', 'allowRemove', 'allowRevert', 'allowReplace']) {
        assert.equal(editable[option], true, option);
    }
    assert.equal(fileUploadLockOptions(false, false).allowDrop, false);
});

// A page of upload fields for pasteTarget: each field's file input, a text
// box, and an open modal holding the fields marked inModal.
function pastePage(fields, { focus = null, modal = false } = {}) {
    const body = { tagName: 'BODY' };
    const roots = fields.map(({ name, shown = true, locked = false, inModal = false }) => {
        const root = { name, inModal, dataset: { locked: String(locked) }, checkVisibility: () => shown };
        root.input = { tagName: 'INPUT', type: 'file', root };
        root.contains = el => el === root || el?.root === root;
        return root;
    });
    const modals = modal ? [{ checkVisibility: () => true, contains: el => el?.inModal === true }] : [];
    const activeElement = focus === 'text box' ? { tagName: 'INPUT', type: 'text' } : roots.find(root => root.name === focus)?.input ?? body;
    const doc = { body, activeElement, querySelectorAll: selector => (selector === '[aria-modal="true"]' ? modals : roots) };
    return { doc, roots };
}

// FilePond gave a pasted file to every upload field on the page.
test('a pasted file goes to the upload field the focus is in, and only to it', () => {
    const { doc, roots } = pastePage([{ name: 'Logo' }, { name: 'Sheet' }], { focus: 'Sheet' });
    assert.equal(pasteTarget(doc), roots[1]);
});

test('with the focus on the page, a pasted file goes to the only upload field in view that takes files', () => {
    const one = pastePage([{ name: 'Logo' }]);
    assert.equal(pasteTarget(one.doc), one.roots[0]);
    const closedTab = pastePage([{ name: 'Logo' }, { name: 'In a closed tab', shown: false }]);
    assert.equal(pasteTarget(closedTab.doc), closedTab.roots[0]);
    const readOnly = pastePage([{ name: 'Logo' }, { name: 'Read-only', locked: true }]);
    assert.equal(pasteTarget(readOnly.doc), readOnly.roots[0]);
    assert.equal(pasteTarget(pastePage([{ name: 'Logo' }, { name: 'Sheet' }]).doc), null, 'two in view: which one was meant is not known');
});

test('while a modal is open, only its own upload field takes a pasted file', () => {
    const page = pastePage([{ name: 'Behind' }, { name: 'In the modal', inModal: true }], { modal: true });
    assert.equal(pasteTarget(page.doc), page.roots[1]);
    assert.equal(pasteTarget(pastePage([{ name: 'Behind' }], { modal: true }).doc), null);
});

test('a file pasted in a text box or a locked upload field goes to no upload field', () => {
    assert.equal(pasteTarget(pastePage([{ name: 'Logo' }], { focus: 'text box' }).doc), null);
    assert.equal(pasteTarget(pastePage([{ name: 'Logo', locked: true }, { name: 'Sheet' }], { focus: 'Logo' }).doc), null);
});

test('pastedFiles lists the files a paste carries', () => {
    const file = { name: 'screenshot.png' };
    assert.deepEqual(pastedFiles({ files: [file] }), [file]);
    assert.deepEqual(pastedFiles({ files: [], items: [{ kind: 'string' }, { kind: 'file', getAsFile: () => file }] }), [file]);
    assert.deepEqual(pastedFiles(null), []);
});

test('a later render that locks or unlocks the field updates the pond', () => {
    const applied = [];
    const component = fileUpload();
    component.pond = { setOptions: options => applied.push(options) };
    component.$root = { dataset: { locked: 'true', draggable: 'true' } };
    component._told = [];

    component.syncOptions();
    component.syncOptions();
    assert.equal(applied.length, 1);
    assert.equal(applied[0].disabled, true);
    assert.equal(applied[0].allowRemove, false);

    component.$root.dataset.locked = 'false';
    component.syncOptions();
    assert.equal(applied.length, 2);
    assert.equal(applied[1].disabled, false);
    assert.equal(applied[1].allowDrop, true);
});

// A field's name holds its repeater row's position. FilePond names the inputs
// it adds, and would give a file picked after a move the old position.
test('FilePond takes the name a field has after its repeater row moved', () => {
    const applied = [];
    const component = fileUpload();
    component.pond = { name: 'Rows[1].Doc', setOptions: options => applied.push(options) };
    component.$root = { dataset: { name: 'Rows[1].Doc' } };
    component._told = [];
    component.syncOptions();
    applied.length = 0;

    component.syncOptions();
    assert.deepEqual(applied, []);

    component.$root.dataset.name = 'Rows[0].Doc';
    component.syncOptions();
    assert.deepEqual(applied, [{ name: 'Rows[0].Doc' }]);
});

test('a field that is not deletable takes new files but removes and replaces no stored ones', () => {
    const options = fileUploadLockOptions(false, true, false);
    assert.equal(options.disabled, false);
    for (const option of ['allowBrowse', 'allowDrop', 'allowRevert']) {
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
    component._told = [];

    component.syncOptions();
    assert.equal(applied.length, 1);
    assert.equal(applied[0].allowRemove, false);

    component.$root.dataset.deletable = 'true';
    component.syncOptions();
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
    assert.equal(parseFileSize('4000B'), 4000);
    assert.equal(parseFileSize('5.00MB'), 5 * 1024 * 1024);
    assert.equal(parseFileSize('512KB'), 512 * 1024);
    assert.equal(parseFileSize('invalid'), null);
});

test('native extension filters are not passed into FilePond MIME validation', () => {
    const attributes = new Map([['accept', '.csv,.cp2']]);
    const input = {
        getAttribute: name => attributes.get(name) ?? null,
        removeAttribute: name => attributes.delete(name),
    };
    let acceptDuringCreate;
    let options;
    createFilePond(input, {}, {
        create(element, given) {
            acceptDuringCreate = element.getAttribute('accept');
            options = given;
        },
    });

    assert.equal(acceptDuringCreate, null);
    assert.equal(options.allowSyncAcceptAttribute, false);
});

// FilePond's own filter was the type the extension check stands for: a file
// picker that goes by it offers no file at all.
test('a field that only blocks extensions does not filter the file picker', () => {
    const input = { getAttribute: () => null, removeAttribute: () => {} };
    let options;
    createFilePond(input, {}, { create: (_input, given) => { options = given; return { element: {} }; } });
    assert.equal(options.allowSyncAcceptAttribute, false);
});

// FilePond showed every upload as under way for 0.75 to 1.5 s, though the
// server had long answered: a save waited for it, and twenty small files took
// more than twenty seconds.
test('an upload is done when the server has answered', () => {
    let options;
    createFilePond({ getAttribute: () => null, removeAttribute: () => {} }, {}, { create: (_input, given) => { options = given; return { element: {} }; } });
    assert.equal(options.allowMinimumUploadDuration, false);
});

const catalogue = messages => ({ getElementById: () => ({ getAttribute: name => name === 'data-messages' ? JSON.stringify(messages) : null }) });

// FilePond's locales name no size units, so a refused file read "Maximum file
// size is 100 bytes" in the middle of a Japanese sentence, and "KB" in French,
// which writes "Ko". Its own sizes are rounded down, too: a limit of 5000
// bytes read "4 KB" where the server says 4.9 KB.
test('an upload field writes sizes in the units of the panel language', () => {
    const french = {
        'ui.size.bytes': '%s octets', 'ui.size.bytes_one': '1 octet', 'ui.size.kilobytes': '%s Ko',
        'ui.size.megabytes': '%s Mo', 'ui.size.gigabytes': '%s Go', 'ui.size.terabytes': '%s To', 'ui.number.decimal_separator': ',',
    };
    const limit = bytes => limitOptions({ dataset: { maxFileSize: `${bytes}B` } }, () => 'Au plus {filesize}').labelMaxFileSize;
    try {
        registerI18n(catalogue(french));
        for (const [bytes, text] of [
            [0, '0 octets'], [1, '1 octet'], [1023, '1023 octets'], [1024, '1 Ko'], [4000, '3,9 Ko'], [5000, '4,9 Ko'],
            [5 * 1024 ** 2, '5 Mo'], [1.5 * 1024 ** 3, '1,5 Go'], [2 * 1024 ** 5, '2048 To'],
        ]) assert.equal(readableSize(bytes), text);
        assert.equal(limit(5000), 'Au plus 4,9 Ko');

        registerI18n(catalogue({ 'ui.size.bytes': '{0}バイト' }));
        assert.equal(readableSize(100), '100バイト');
        // A unit the catalogue doesn't have leaves FilePond's.
        assert.equal(readableSize(2048), '');
        assert.equal(limit(2048), 'Au plus {filesize}');
    } finally {
        registerI18n(catalogue({}));
    }
});

function uploadRoot(dataset) {
    const attributes = new Map();
    const input = {
        getAttribute: name => attributes.get(name) ?? null,
        setAttribute: (name, value) => attributes.set(name, value),
        removeAttribute: name => attributes.delete(name),
    };
    return { input, root: { dataset, querySelector: selector => selector === '.filepond--browser' ? input : null } };
}

test('the file picker offers what the field takes', () => {
    const { root, input } = uploadRoot({ acceptedTypes: '["image/png"]', allowedExtensions: '["csv",".CP2"]' });
    filterFileInput(root);
    assert.equal(input.getAttribute('accept'), 'image/png,.csv,.cp2');

    root.dataset.acceptedTypes = '[]';
    root.dataset.allowedExtensions = '[]';
    filterFileInput(root);
    assert.equal(input.getAttribute('accept'), null);
});

// FilePond kept the limits the field had when the page loaded: it refused
// files the server had come to take.
test('limits that a later render changed reach the pond', async () => {
    const applied = [];
    const component = fileUpload();
    const { root, input } = uploadRoot({
        draggable: 'true', allowMultiple: 'true', maxFiles: '2', maxFileSize: '100B', allowedExtensions: '["csv"]',
    });
    component.$root = root;
    component.pond = { setOptions: options => applied.push(options) };
    component._label = name => name;
    component._told = [];

    component.syncOptions();
    component.syncOptions();
    assert.equal(applied.length, 1);
    assert.equal(applied[0].maxFiles, 2);
    assert.equal(applied[0].maxFileSize, 100);
    assert.equal(applied[0].allowDrop, true);
    assert.notEqual(await applied[0].fileValidateTypeDetectType({ name: 'a.csv' }), await applied[0].fileValidateTypeDetectType({ name: 'a.txt' }));
    assert.equal(input.getAttribute('accept'), '.csv');

    // Limits that went are taken back.
    root.dataset = { draggable: 'false', allowMultiple: 'true', maxFiles: '0', allowedExtensions: '[]' };
    component.syncOptions();
    assert.equal(applied.length, 2);
    assert.equal(applied[1].maxFiles, null);
    assert.equal(applied[1].maxFileSize, null);
    assert.deepEqual(applied[1].acceptedFileTypes, []);
    assert.equal(applied[1].fileValidateTypeDetectType, null);
    assert.equal(applied[1].allowDrop, false);
    assert.equal(input.getAttribute('accept'), null);
});

const expectedTypesLabel = 'Expects {allButLastType} or {lastType}';
const toldToRefused = (...lists) => createFileTypeValidation(...lists, expectedTypesLabel).fileValidateTypeLabelExpectedTypes;

// FilePond's sentence is for two or more types: it said "Expects  or .csv".
test('a refused file is told the types the field takes', () => {
    assert.equal(toldToRefused([], ['csv'], []), 'Expects .csv');
    assert.equal(toldToRefused([], ['csv', '.TSV', 'txt'], ['tsv']), 'Expects .csv or .txt');
    assert.equal(toldToRefused(['image/png'], [], []), 'Expects image/png');
    assert.equal(toldToRefused(['image/png', 'image/jpeg', 'image/gif'], [], ['.exe']), 'Expects image/png, image/jpeg or image/gif');
});

// A field of documents read "Expects application/pdf, application/msword or
// application/vnd.openxmlformats-officedocument.wordprocessingml.document".
test('a refused file is told the types by the names the field has for them', () => {
    const label = name => name === 'fileValidateTypeLabelExpectedTypes' ? expectedTypesLabel : '';
    const told = dataset => limitOptions({ dataset }, label).fileValidateTypeLabelExpectedTypes;
    const acceptedTypes = '["application/pdf","application/msword"]';
    assert.equal(told({ acceptedTypes, acceptedTypeNames: '[".pdf",".doc"]' }), 'Expects .pdf or .doc');
    assert.equal(told({ acceptedTypes, acceptedTypeNames: '["PDF"]', blockedExtensions: '[".exe"]' }), 'Expects PDF');
    assert.equal(told({ acceptedTypes, acceptedTypeNames: '[".pdf",".doc"]', allowedExtensions: '["pdf"]' }), 'Expects .pdf');
    assert.equal(told({ acceptedTypes }), 'Expects application/pdf or application/msword');
});

// With no accepted types to name, the user read the name of the type the
// extension check stands for.
test('a field that only blocks extensions tells a refused file which', () => {
    const catalogue = messages => ({ getElementById: () => ({ getAttribute: name => name === 'data-messages' ? JSON.stringify(messages) : null }) });
    registerI18n(catalogue({ 'ui.file.blocked_extensions': 'Extensions not allowed: {0}' }));
    try {
        assert.equal(toldToRefused([], [], ['exe', '.sh']), 'Extensions not allowed: .exe, .sh');
    } finally {
        registerI18n(catalogue({}));
    }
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
            allowMultiple: 'true',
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

// A live upload field refuses a live request while its last one is under way.
// A file that finished uploading then (dropped on the box, say) never told the
// server, whose draft went on without it. Its notice now waits its turn.
test('a finished upload tells the server once the field\'s live request has settled', () => {
    const listeners = new Map();
    const documentRef = {
        addEventListener: (name, listener) => listeners.set(name, listener),
        removeEventListener: name => listeners.delete(name),
    };
    const coordinator = registerLiveRequestCoordinator(documentRef);
    const source = {
        dataset: { iridiumLiveField: 'Logo', iridiumLivePolicy: 'lock' },
        isConnected: true,
        closest: selector => (selector === 'form' ? null : selector.includes('data-iridium-live-field') ? source : null),
        matches: selector => selector === '[data-iridium-live-field]',
    };
    const notices = [];
    const component = fileUpload();
    component.$root = Object.assign(source, { dispatchEvent: event => notices.push(event.type) });
    component.pond = { status: 1 };
    const frames = [];
    const previousWindow = globalThis.window;
    globalThis.window = { requestAnimationFrame: callback => frames.push(callback) };
    const paint = (count = 6) => { for (let i = 0; i < count && frames.length; i++) frames.shift()(); };
    try {
        const request = {};
        listeners.get('htmx:before:request')({ detail: { ctx: { sourceElement: source, request } }, preventDefault() {} });
        assert.equal(coordinator.isPending(source), true);

        component.notifyLiveChangeAfterPaint();
        paint();
        assert.deepEqual(notices, [], 'no notice while the field\'s request is under way');

        listeners.get('htmx:finally:request')({ detail: { ctx: { sourceElement: source, request } } });
        paint();
        assert.deepEqual(notices, ['iridium:file-upload-complete']);
    } finally {
        globalThis.window = previousWindow;
        coordinator.destroy();
    }
});

// An upload that a save has stored stayed listed as an upload, which offers
// to be undone. Undoing it took the file out of the box while the record
// kept it, even in a field whose stored files can't be deleted, and the next
// save was refused. Once stored, it is listed as a stored file, in its place.
test('server reconciliation lists an upload the save stored as a stored file', async () => {
    let files = [
        { id: 'kept-item', origin: 3, source: 'kept-id' },
        { id: 'new-item', origin: 1, serverId: 'new-id' },
        { id: 'waiting-item', origin: 1, serverId: null },
    ];
    const removed = [];
    const added = [];
    const component = fileUpload();
    component.$root = {
        dataset: {
            endpoint: '/upload',
            allowMultiple: 'true',
            currentFiles: JSON.stringify(['kept-id', 'new-id']),
            initialFiles: JSON.stringify({ 'kept-id': { Name: 'kept.png', Size: 10 }, 'new-id': { Name: 'new.txt', Size: 3 } }),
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
        addFile: async (source, options) => {
            added.push({ source, options });
            files.splice(options.index, 0, { id: `${source}-stored`, origin: 3, source });
        },
    };
    component.notifyLiveChangeAfterPaint = () => assert.fail('reconciling with the server is not a user edit');

    await component.syncFromServer();

    assert.deepEqual(removed, [{ id: 'new-item', options: { remove: false, revert: false } }]);
    assert.equal(added.length, 1);
    assert.equal(added[0].source, 'new-id');
    assert.equal(added[0].options.type, 'local');
    assert.equal(added[0].options.file.name, 'new.txt');
    assert.equal(added[0].options.index, 1);
    assert.deepEqual(files.map(file => file.id), ['kept-item', 'new-id-stored', 'waiting-item']);

    // Stored now, it is not swapped again.
    await component.syncFromServer();
    assert.equal(added.length, 1);
});

// A field for one file shows a new file in the stored one's place, and the
// server sends the stored one until it has the new one. Adding it back
// dropped the new file, also while it was still uploading.
test('server reconciliation leaves a new file in the place of the stored one', async () => {
    let files = [{ id: 'new', origin: 1, serverId: null }];
    const added = [];
    const component = fileUpload();
    component.$root = {
        dataset: { currentFiles: JSON.stringify(['stored']), initialFiles: JSON.stringify({ stored: { Name: 'stored.png' } }) },
    };
    component.pond = {
        getFiles: () => files,
        addFile: async source => { added.push(source); },
    };
    await component.syncFromServer();
    assert.deepEqual(added, []);

    // Once the new file is gone, the stored one is shown again.
    files = [];
    await component.syncFromServer();
    assert.deepEqual(added, ['stored']);
});

// FilePond forgets a file that is replaced while it uploads, without a word
// to its request. A save then waited for that upload without end.
test('a file that is removed while it uploads stops its request', () => {
    const stopped = [];
    const component = fileUpload();
    component.$root = { dataset: { currentFiles: '[]' } };
    component.pond = { getFiles: () => [{ id: 'second', origin: 1, serverId: null }] };
    component.notifyLiveChangeAfterPaint = () => {};
    component._sentUploads = new Map(['first', 'second'].map(id => [id, () => stopped.push(id)]));

    component.handleRemoveFile(null, { id: 'first', origin: 1, serverId: null });
    component.handleRemoveFile(null, { id: 'first', origin: 1, serverId: null });

    assert.deepEqual(stopped, ['first']);
    assert.deepEqual([...component._sentUploads.keys()], ['second']);
});

// A live request had told the server of the new file, so the server no longer
// listed the stored one: undoing the new file left the field empty, and the
// save would have deleted the stored file.
test('undoing a new file shows the stored one the form no longer lists', async () => {
    for (const saved of [false, true]) {
        const added = [];
        let files = [{ id: 'new-item', origin: 1, serverId: 'new' }];
        const component = fileUpload();
        component.$root = { dataset: { currentFiles: '["stored"]', initialFiles: '{"stored":{"Name":"stored.png"}}' } };
        component.pond = { getFiles: () => files, addFile: async (source, { type, file }) => { added.push([source, type, file.name]); } };
        component.notifyLiveChangeAfterPaint = () => {};

        component.handleRemoveFile(null, { id: 'stored-item', origin: 3, source: 'stored' });
        component.$root.dataset.currentFiles = '["new"]';
        component.$root.dataset.initialFiles = saved ? '{"new":{"Name":"new.png"}}' : '{}';
        await component.syncFromServer();
        files = [];
        component._clearedIds = new Set(['new']);
        component.handleRemoveFile(null, { id: 'new-item', origin: 1, serverId: null });

        // A save that stored the new file deleted the other.
        assert.deepEqual(added, saved ? [] : [['stored', 'local', 'stored.png']]);
    }
});

// A box built anew (its field was hidden, its row duplicated) listed only
// stored files, and the next save dropped the new ones.
test('files the form holds but has not stored are listed as uploaded', async () => {
    const added = [];
    const component = fileUpload();
    component.$root = {
        dataset: {
            allowMultiple: 'true',
            currentFiles: '["new","stored","unknown"]',
            initialFiles: '{"stored":{"Name":"stored.png"}}',
            pendingFiles: '{"new":{"Name":"new.png","Size":7}}',
        },
    };
    component.pond = { getFiles: () => [], addFile: async (source, { type, file }) => { added.push([source, type, file.name]); } };

    await component.syncFromServer();

    assert.deepEqual(added, [['new', 'limbo', 'new.png'], ['stored', 'local', 'stored.png']]);
});

// FilePond reports those as it does a pick, but nothing is sent for them: a
// save would have waited for them without end.
test('a file that is already uploaded is not waited for', () => {
    const component = fileUpload();
    component.beginUpload = () => () => {};
    component.trackListedUpload({ id: 'stored', origin: 3 });
    component.trackListedUpload({ id: 'uploaded', origin: 2 });
    component.trackListedUpload({ id: 'picked', origin: 1 });
    assert.deepEqual([...component._listedUploads.keys()], ['picked']);
});

// FilePond reports the file that goes when a new one takes its place, and the
// new one once it is uploaded. Both told the form, so it sent a live request
// for each.
test('a replaced file is one change to the form', () => {
    let told = 0;
    let files = [{ id: 'new-item', origin: 1, serverId: null }];
    const component = fileUpload();
    component.$root = { dataset: { currentFiles: '["stored"]' } };
    component.pond = { getFiles: () => files };
    component.notifyLiveChangeAfterPaint = () => told++;

    component.handleRemoveFile(null, { id: 'stored-item', origin: 3, source: 'stored' });
    assert.equal(told, 0);

    files = [];
    component.handleRemoveFile(null, { id: 'stored-item', origin: 3, source: 'stored' });
    assert.equal(told, 1);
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

// A create form that stays on its page comes back blank after a save. The pond
// kept the saved file, and the next save was refused for sending it again.
test('a file the save took leaves the pond once the server does not list it', async () => {
    let files = [{ id: 'saved', origin: 1, source: 'saved.csv', serverId: 'saved-id' }];
    const component = fileUpload();
    component.$root = { dataset: { currentFiles: '[]', initialFiles: '{}' } };
    component._serverFileIds = new Set();
    component.pond = {
        getFiles: () => files,
        removeFile: async id => { files = files.filter(file => file.id !== id); },
        addFile: () => assert.fail('no stored files were returned'),
    };
    component.leaveUploadsToServer();
    const later = { id: 'later', origin: 1, source: 'later.csv', serverId: 'later-id' };
    files = [...files, later];

    await component.syncFromServer();

    assert.deepEqual(files, [later]);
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

test('an answer from the page a redirect led to is not the upload route\'s', () => {
    const page = 'https://app.test/admin/cities/create';
    assert.equal(redirectedElsewhere('https://app.test/admin/login?return=%2Fadmin', '/admin/cities/create/form/upload', page), true);
    assert.equal(redirectedElsewhere('https://app.test/admin/cities/create/form/upload', '/admin/cities/create/form/upload', page), false);
    assert.equal(redirectedElsewhere('https://app.test/admin/cities/create/form/upload?id=1', '/admin/cities/create/form/upload', page), false);
    // A request that failed has no response URL.
    assert.equal(redirectedElsewhere('', '/admin/cities/create/form/upload', page), false);
});

test('a file is worth sending again unless the server refused the file itself', () => {
    for (const status of [400, 413, 422]) assert.equal(refusedForGood(status), true, `${status}`);
    // The network, a guest, an outdated page, a busy server, a failure.
    for (const status of [0, 401, 403, 408, 425, 429, 500, 503]) assert.equal(refusedForGood(status), false, `${status}`);
});
