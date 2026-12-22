import { onHtmxEvent } from '../utils/htmx_events.js';
import { loadFilePondLocale, t } from '../utils/i18n.js';
import { isLiveRequestPending, liveRequestSource } from '../utils/live_request.js';
import { isShown } from '../utils/shown.js';
import { beginFormStateUpload } from './form_state.js';

// FilePond is loaded the first time a page has an upload field, not with
// every page.
let filePondLoading = null;
export function loadFilePond(load = defaultFilePondImport) {
    filePondLoading ??= load().catch(error => {
        // A failed fetch is tried again by the next upload field.
        filePondLoading = null;
        throw error;
    });
    return filePondLoading;
}

async function defaultFilePondImport() {
    const [FilePond, validateSize, validateType] = await Promise.all([
        import('filepond'),
        import('filepond-plugin-file-validate-size'),
        import('filepond-plugin-file-validate-type'),
    ]);
    FilePond.registerPlugin(validateSize.default, validateType.default);
    return FilePond;
}

export function createFilePond(input, options, filePond) {
    // FilePond takes the input's accept for a list of MIME types, and filters
    // the picker by the type the extension check stands for, which matches no
    // file: filterFileInput does it instead.
    input.removeAttribute('accept');
    return filePond.create(input, {
        ...fileSizeLabels(),
        // FilePond holds a finished upload back for up to 1.5 s, for its
        // progress to be seen, and the form can't be saved meanwhile.
        allowMinimumUploadDuration: false,
        ...options,
        allowSyncAcceptAttribute: false,
    });
}

// FilePond's locales name no size units, so it wrote English ones in every
// language ("100 bytes" in a Japanese sentence, "KB" for French "Ko"). The
// catalogue has them, with the number as %s or {0}: FilePond puts the number
// first itself.
function fileSizeLabels() {
    const unit = key => {
        const template = t(key);
        if (template === key || !/%s|\{0\}/.test(template)) return '';
        return template.replace(/%s|\{0\}/, '').trim();
    };
    const labels = {
        labelFileSizeBytes: unit('ui.size.bytes'),
        labelFileSizeKilobytes: unit('ui.size.kilobytes'),
        labelFileSizeMegabytes: unit('ui.size.megabytes'),
        labelFileSizeGigabytes: unit('ui.size.gigabytes'),
    };
    return Object.fromEntries(Object.entries(labels).filter(([, label]) => label));
}

export function parseFileSize(value) {
    if (typeof value === 'number') return value;
    if (typeof value !== 'string') return null;

    const match = value.trim().match(/^(\d+(?:\.\d+)?)\s*(B|KB|MB|GB)$/i);
    if (!match) return null;

    const units = { B: 1, KB: 1024, MB: 1024 ** 2, GB: 1024 ** 3 };
    return Math.round(Number.parseFloat(match[1]) * units[match[2].toUpperCase()]);
}

const extensionValidationType = 'application/x-iridium-allowed-extension';
// FilePond's FileOrigin.INPUT and LOCAL, FileStatus.LOAD_ERROR and
// Status.BUSY, which code reads before FilePond has loaded.
const inputFileOrigin = 1;
const localFileOrigin = 3;
const loadErrorStatus = 8;
const pondBusyStatus = 3;
const expectedUploadTimeoutMs = 3000;

// FilePond marks its file input invalid while it lists a file it refused,
// but clears the mark only when it checks validity itself (checkValidity),
// so after the user removed a refused file the form still could not be sent.
function clearStaleRefusal(root, pond) {
    const input = root?.querySelector?.('.filepond--browser');
    if (!input?.setCustomValidity || !pond?.getFiles) return;
    if (pond.getFiles().some(file => file.status === loadErrorStatus)) return;
    input.setCustomValidity('');
}

function normaliseExtension(extension) {
    const normalised = extension.trim().toLowerCase();
    return normalised.startsWith('.') ? normalised : `.${normalised}`;
}

function localFileOptions(endpoint, uid, fileData = {}) {
    return {
        type: 'local',
        file: {
            name: fileData.Name || uid,
            size: fileData.Size || 0,
            type: 'image/png',
        },
        metadata: {
            url: `${endpoint}?id=${encodeURIComponent(uid)}`,
        },
    };
}

// An upload no save has stored yet. FilePond calls it a limbo file, shows it
// as uploaded, and undoes the upload when the user takes it back.
function pendingFileOptions(uid, fileData) {
    const { file } = localFileOptions('', uid, fileData);
    return { type: 'limbo', file };
}

function matchesMimeType(type, acceptedTypes) {
    return acceptedTypes.some(acceptedType => {
        const normalised = acceptedType.toLowerCase();
        return normalised.endsWith('/*')
            ? type.startsWith(normalised.slice(0, -1))
            : type === normalised;
    });
}

// What a refused file is told: the types the field takes. FilePond's label
// ("Expects {allButLastType} or {lastType}") is for two or more.
function expectedTypes(types, label) {
    const last = types[types.length - 1];
    if (types.length < 2) return label.replace(/\{allButLastType\}.*\{lastType\}/, () => last);
    return label
        .replace('{allButLastType}', () => types.slice(0, -1).join(', '))
        .replace('{lastType}', () => last);
}

export function createFileTypeValidation(allowedMimeTypes = [], allowedExtensions = [], blockedExtensions = [], label = '') {
    const extensions = allowedExtensions
        .filter(Boolean)
        .map(normaliseExtension);
    const blocked = blockedExtensions
        .filter(Boolean)
        .map(normaliseExtension);
    const mimeTypes = allowedMimeTypes
        .filter(Boolean)
        .map(type => type.toLowerCase());

    if (extensions.length === 0 && blocked.length === 0) {
        return mimeTypes.length > 0
            ? { acceptedFileTypes: mimeTypes, fileValidateTypeLabelExpectedTypes: expectedTypes(mimeTypes, label) }
            : {};
    }

    const expected = extensions.length > 0 ? extensions.filter(extension => !blocked.includes(extension)) : mimeTypes;
    return {
        acceptedFileTypes: [extensionValidationType],
        fileValidateTypeLabelExpectedTypes: expected.length > 0
            ? expectedTypes(expected, label)
            : t('ui.file.blocked_extensions', blocked.join(', ')),
        fileValidateTypeDetectType: (file, type = '') => {
            const fileName = file.name.toLowerCase();
            const extensionAllowed = extensions.length === 0 || extensions.some(extension => fileName.endsWith(extension));
            const extensionBlocked = blocked.some(extension => fileName.endsWith(extension));
            const mimeTypeAllowed = mimeTypes.length === 0 || matchesMimeType(type.toLowerCase(), mimeTypes);

            return Promise.resolve(extensionAllowed && !extensionBlocked && mimeTypeAllowed
                ? extensionValidationType
                : 'application/x-iridium-invalid-file');
        },
    };
}

// What the field takes can change with a live update: the server answers for
// each render, in these data attributes.
const limitNames = ['allowMultiple', 'draggable', 'maxFiles', 'maxFileSize', 'acceptedTypes', 'allowedExtensions', 'blockedExtensions'];

function renderedLimits(root) {
    return JSON.stringify(limitNames.map(name => root?.dataset?.[name]));
}

// The limits as FilePond's options, each one set: a limit that went has to be
// taken back.
export function limitOptions(root, label = () => '') {
    const { allowMultiple, draggable, maxFiles, maxFileSize, acceptedTypes, allowedExtensions, blockedExtensions } = root.dataset;
    return {
        allowMultiple: allowMultiple === 'true',
        labelIdle: draggable === 'true' ? label('labelIdle') : t('ui.file.click_browse'),
        maxFiles: parseInt(maxFiles, 10) || null,
        maxFileSize: parseFileSize(maxFileSize),
        // 5 MB is 5 * 1024 * 1024 bytes, as in the server's message.
        fileSizeBase: 1024,
        acceptedFileTypes: [],
        fileValidateTypeDetectType: null,
        ...createFileTypeValidation(
            jsonList(acceptedTypes),
            jsonList(allowedExtensions),
            jsonList(blockedExtensions),
            label('fileValidateTypeLabelExpectedTypes'),
        ),
    };
}

// The file picker offers what the field takes. FilePond builds its file input
// again when the field is unlocked.
export function filterFileInput(root) {
    const input = root?.querySelector?.('.filepond--browser');
    if (!input) return;
    const { acceptedTypes, allowedExtensions } = root.dataset;
    const accept = [...jsonList(acceptedTypes), ...jsonList(allowedExtensions).map(normaliseExtension)].join(',');
    if (accept) input.setAttribute('accept', accept);
    else input.removeAttribute('accept');
}

// Helper: read the current CSRF token from the Alpine security store,
// falling back to the <meta> tag if the store isn't available yet.
function csrfToken() {
    try {
        return window.Alpine?.store('security')?.csrf
            || document.querySelector('meta[name="csrf-token"]')?.getAttribute('content')
            || '';
    } catch (_) {
        return document.querySelector('meta[name="csrf-token"]')?.getAttribute('content') || '';
    }
}

// A request the server redirected, as it does a guest's to the login page, is
// answered by the page it was sent to, not by the upload route. The browser
// follows the redirect without saying so: XMLHttpRequest's responseURL is
// where it ended up.
export function redirectedElsewhere(responseURL, endpoint, base = globalThis.location?.href) {
    if (!responseURL) return false;
    try {
        return new URL(responseURL).pathname !== new URL(endpoint, base).pathname;
    } catch (_) {
        return false;
    }
}

function formStateToken(form) {
    const input = form?.querySelector?.('input[name="_iridium_state"]');
    if (input?.value) return input.value;

    const localCarrier = form?.querySelector?.('[data-iridium-state-carrier]');
    const formID = form?.id;
    const externalCarrier = !localCarrier && formID && globalThis.document?.querySelectorAll
        ? Array.from(globalThis.document.querySelectorAll('[data-iridium-state-carrier]'))
            .find(carrier => carrier.dataset?.iridiumStateFeid === formID)
        : null;
    const token = (localCarrier || externalCarrier)?.dataset?.iridiumStateToken || '';
    if (input && token) input.value = token;
    return token;
}

// The field's label can't name FilePond's file input by id until FilePond has
// built it: point the label at it and add the label to its name. A disabled
// FilePond has no file input but keeps its drop label's for, which would
// name a missing id, so that for is dropped.
export function labelFileInput(root, documentRef = globalThis.document) {
    const labelID = root?.dataset?.labelId;
    const label = labelID ? documentRef?.getElementById?.(labelID) : null;
    const input = root?.querySelector?.('.filepond--browser');
    if (!input) {
        root?.querySelector?.('.filepond--drop-label label[for]')?.removeAttribute?.('for');
        return;
    }
    if (!label || !input.id) return;
    label.htmlFor = input.id;
    // FilePond's own names stay. The label's id changes with the position of
    // the field's repeater row: an earlier one goes.
    const own = (input.getAttribute('aria-labelledby') || '').split(/\s+/).filter(id => id.startsWith('filepond--'));
    const names = [labelID, ...own].join(' ');
    if (input.getAttribute('aria-labelledby') !== names) input.setAttribute('aria-labelledby', names);
}

function jsonList(json) {
    try {
        const value = JSON.parse(json || '[]');
        return Array.isArray(value) ? value.filter(Boolean).map(String) : [];
    } catch (_) {
        return [];
    }
}

function currentFileIds(root) {
    return jsonList(root?.dataset?.currentFiles);
}

function fileId(file) {
    return file.serverId || (file.origin === localFileOrigin && typeof file.source === 'string' ? file.source : null);
}

function fileDetails(json) {
    try {
        const details = JSON.parse(json || '{}');
        return details && !Array.isArray(details) ? details : {};
    } catch (_) {
        return {};
    }
}

function holds(details, id) {
    return Object.prototype.hasOwnProperty.call(details, id);
}

// The files the server describes, each with what FilePond needs to list it,
// in the field's order. The details come as objects, whose keys are in no
// useful order.
function describedFiles(root) {
    const { initialFiles, pendingFiles, endpoint = '' } = root?.dataset || {};
    const stored = fileDetails(initialFiles);
    const pending = fileDetails(pendingFiles);
    return currentFileIds(root).flatMap(id => {
        if (holds(stored, id)) return [[id, localFileOptions(endpoint, id, stored[id])]];
        return holds(pending, id) ? [[id, pendingFileOptions(id, pending[id])]] : [];
    });
}

// Where a file goes among the files shown: after the last of those before it
// in the field.
function describedFileIndex(files, ids, id) {
    const before = new Set(ids.slice(0, ids.indexOf(id)));
    return files.reduce((index, file, i) => before.has(String(fileId(file))) ? i + 1 : index, 0);
}

export function syncServerFileInputs(root, name, pond, { cleared = [] } = {}) {
    const ids = currentFileIds(root);
    if (!root || !name || !pond?.getFiles) return;

    const data = root.querySelector('.filepond--data');
    if (!data) return;
    // FilePond's own inputs hold one id each. An empty one belongs to an
    // upload not accepted (yet, or ever) and must not be sent as a clear.
    data.setAttribute?.('data-iridium-multiple-values', '');
    const current = Array.from(data.querySelectorAll('input[type="hidden"]'))
        .filter(input => input.name === name);
    const files = pond.getFiles();
    const selected = new Set(files.map(fileId).filter(Boolean).map(String));
    // Inputs added here only stand in until FilePond writes its own for the
    // stored files; kept after that, every stored id was posted twice.
    const standIns = new Map(current.filter(input => input.dataset.iridiumStoredFile === 'true')
        .map(input => [input.value, input]));
    const native = current.filter(input => input.dataset.iridiumStoredFile !== 'true');
    const nativeIds = new Set(native.map(input => input.value).filter(Boolean));
    for (const input of current) {
        if (native.includes(input)) continue;
        if (!selected.has(input.value) || nativeIds.has(input.value) || standIns.get(input.value) !== input) input.remove();
    }

    const standIn = value => {
        const input = document.createElement('input');
        input.type = 'hidden';
        input.name = name;
        input.dataset.iridiumStoredFile = 'true';
        input.dataset.iridiumMultiple = 'true';
        input.value = value;
        return input;
    };
    // FilePond has one input per file, in the order shown, and a stored
    // file's is empty until the file has loaded. Its stand-in goes there:
    // the files sent are in the order shown, however slowly they load.
    const stored = new Set(ids);
    files.forEach((file, index) => {
        const id = String(fileId(file) || '');
        if (!stored.has(id) || nativeIds.has(id)) return;
        data.insertBefore(standIns.get(id) || standIn(id), native[index + 1] || null);
    });
    // Keep an explicit empty array in form snapshots after the last removal.
    // Omitted controls mean unchanged, so no input would retain the old ID.
    // A listed file without an id (refused, or still uploading) holds none.
    if (selected.size === 0) {
        const input = standIn('');
        data.appendChild(input);
        // Posted only while the server still holds a file the user removed.
        // A file that never loaded, or left storage, stays unchanged.
        const clearedIds = new Set(cleared);
        if (ids.some(id => clearedIds.has(id))) input.dataset.iridiumClear = 'true';
    }
}

// A disabled or read-only upload field shows its files but takes no new ones
// and removes none; the server refuses both anyway. A field that isn't
// deletable takes new files but neither removes nor replaces stored ones.
export function fileUploadLockOptions(locked, draggable, deletable = true) {
    return {
        disabled: locked,
        allowBrowse: !locked,
        allowDrop: !locked && draggable,
        allowRemove: !locked && deletable,
        allowRevert: !locked,
        allowReplace: !locked && deletable,
    };
}

// pasteTarget is the upload field a pasted file is for: the one the focus is
// in, or else the only one in view that takes files, and while a modal is
// open only the modal's own count. Text pasted into a box is the box's.
// FilePond's own paste went to every upload field on the page, one in a
// closed tab or behind the modal included, so it is off (see init).
export function pasteTarget(documentRef = globalThis.document) {
    const fields = Array.from(documentRef?.querySelectorAll?.('[x-data="global_file_upload"]') || []);
    const active = documentRef?.activeElement;
    const focused = fields.find(field => field.contains(active));
    if (focused) return focused.dataset.locked === 'true' ? null : focused;
    if (active?.isContentEditable || /^(INPUT|TEXTAREA)$/.test(active?.tagName || '')) return null;
    const modal = Array.from(documentRef.querySelectorAll('[aria-modal="true"]')).filter(isShown).at(-1);
    const open = fields.filter(field => field.dataset.locked !== 'true' && isShown(field) && (!modal || modal.contains(field)));
    return open.length === 1 ? open[0] : null;
}

// pastedFiles lists the files a paste carries.
export function pastedFiles(data) {
    const files = Array.from(data?.files || []);
    if (files.length) return files;
    return Array.from(data?.items || [])
        .filter(item => item.kind === 'file')
        .map(item => item.getAsFile())
        .filter(Boolean);
}

// How many files upload at once, from the field's data-max-parallel-uploads.
// Without a positive count FilePond keeps its default of 2.
export function parallelUploadOptions(value) {
    const count = parseInt(value, 10);
    return count > 0 ? { maxParallelUploads: count } : {};
}

export default () => ({
    pond: null,
    // Declared so each upload keeps its own: Alpine stores a property a
    // component never declared on the outermost component, shared by all.
    _syncServerFileInputs: null,
    _afterSettle: null,
    _removeAfterSettle: null,
    _destroyed: false,
    _locked: false,
    _deletable: true,
    _label: '',
    _limits: '',
    _serverFileIds: null,
    _serverRemovedFileIds: null,
    // Files the user removed, emptying the field, while the server held
    // them: until the server renders without them, the empty field clears.
    _clearedIds: null,
    // The stored file a new one took the place of in a field for one file.
    _replaced: null,
    _completedUploads: null,
    _uploadReleases: null,
    // New files FilePond lists, by item id, until their upload settles.
    _listedUploads: null,
    // What stops an upload that is being sent, by item id.
    _sentUploads: null,
    // Releases the upload a pick or drop stands for until FilePond lists it.
    _expectedUpload: null,
    _removeExpectListeners: null,
    _removePasteListener: null,
    _removeSavedListener: null,

    beginUpload(form) {
        const release = beginFormStateUpload(form);
        this._uploadReleases.add(release);
        return () => {
            this._uploadReleases.delete(release);
            release();
        };
    },

    // FilePond lists a picked file 250 ms after the input changes, and a
    // dropped one once it has read the drop. A save in that time went
    // without the file, so the pick or drop counts as an upload until
    // FilePond lists the file, or lists nothing within a few seconds.
    expectUpload(form) {
        // A locked field takes no new file.
        if (this._destroyed || this._locked) return;
        this.settleExpectedUpload();
        const release = this.beginUpload(form);
        const timer = window.setTimeout(() => this.settleExpectedUpload(), expectedUploadTimeoutMs);
        this._expectedUpload = () => {
            window.clearTimeout(timer);
            this._expectedUpload = null;
            release();
        };
    },

    settleExpectedUpload() {
        this._expectedUpload?.();
    },

    // A new file can wait in FilePond's queue for a second before it is
    // sent, and a save in that time went without it: it counts as an upload
    // from the moment FilePond lists it.
    trackListedUpload(file, form) {
        if (file?.origin !== inputFileOrigin || this._destroyed) return;
        this._listedUploads ||= new Map();
        if (this._listedUploads.has(file.id)) return;
        this._listedUploads.set(file.id, this.beginUpload(form));
    },

    // The upload was sent and answered, refused, aborted or removed.
    settleListedUpload(file) {
        const release = this._listedUploads?.get(file?.id);
        if (!release) return;
        this._listedUploads.delete(file.id);
        release();
    },

    // FilePond only forgets a file that is replaced while it uploads. Its
    // request went on, and a save waited for an answer nobody heard.
    stopSentUpload(file) {
        const stop = this._sentUploads?.get(file?.id);
        this._sentUploads?.delete(file?.id);
        stop?.();
    },

    // A listed file FilePond dropped without another callback.
    settleUnlistedUploads() {
        if (!this._listedUploads?.size || !this.pond?.getFiles) return;
        const listed = new Set(this.pond.getFiles().map(file => file.id));
        for (const id of [...this._listedUploads.keys()]) {
            if (!listed.has(id)) this.settleListedUpload({ id });
        }
    },

    async init() {
        const root = this.$root;
        const input = this.$refs.input;
        const parentForm = root.closest('form');
        this._completedUploads = new Map();
        this._uploadReleases = new Set();
        this._sentUploads = new Map();
        this._serverFileIds = new Set(currentFileIds(root));
        this._serverRemovedFileIds = new Set();

        if (!input) {
            return;
        }

        // Read configuration from data attributes with null safety
        // The field's name and endpoint change when its repeater row moves.
        const config = {
            get name() { return root.dataset.name || ''; },
            get endpoint() { return root.dataset.endpoint || ''; },
        };

        this._clearedIds = new Set();
        this._syncServerFileInputs = () => syncServerFileInputs(root, config.name, this.pond, { cleared: this._clearedIds });
        this._locked = root.dataset.locked === 'true';
        this._deletable = root.dataset.deletable !== 'false';
        this._afterSettle = () => {
            // The server doesn't know FilePond's input: its label has no for.
            labelFileInput(root);
            this.syncName();
            window.requestAnimationFrame(this._syncServerFileInputs);
            this.syncLock();
            this.syncLimits();
        };
        // An outer swap settles on the element it removed, which htmx then
        // reports on document.
        this._removeAfterSettle = onHtmxEvent('htmx:after:settle', this._afterSettle);
        // A pick or a drop is the first sign of a new file (see expectUpload).
        const expectPicked = event => {
            if (event.target?.classList?.contains('filepond--browser') && event.target.files?.length) this.expectUpload(parentForm);
        };
        const expectDropped = event => {
            if (Array.from(event.dataTransfer?.types || []).includes('Files')) this.expectUpload(parentForm);
        };
        root.addEventListener('change', expectPicked, true);
        root.addEventListener('drop', expectDropped, true);
        this._removeExpectListeners = () => {
            root.removeEventListener('change', expectPicked, true);
            root.removeEventListener('drop', expectDropped, true);
        };
        // A pasted file goes to one field (see pasteTarget), and like a
        // dropped one it counts as an upload before FilePond lists it.
        const takePaste = event => {
            if (this._destroyed || this._locked || !this.pond || pasteTarget(root.ownerDocument) !== root) return;
            const files = pastedFiles(event.clipboardData);
            if (!files.length) return;
            this.expectUpload(parentForm);
            this.pond.addFiles(files).catch(() => {});
        };
        root.ownerDocument?.addEventListener('paste', takePaste);
        this._removePasteListener = () => root.ownerDocument?.removeEventListener('paste', takePaste);

        const leaveToServer = () => this.leaveUploadsToServer();
        parentForm?.addEventListener('iridium:form-saved', leaveToServer);
        this._removeSavedListener = () => parentForm?.removeEventListener('iridium:form-saved', leaveToServer);

        const [locale, FilePond] = await Promise.all([loadFilePondLocale(), loadFilePond()]);
        if (this._destroyed) return;
        const defaults = FilePond.getOptions?.() || {};
        const label = name => locale[name] || defaults[name] || '';
        this._label = label;
        this._limits = renderedLimits(root);

        // Build FilePond options
        const options = {
            ...locale,
            labelFileProcessingError: function(serverError) {
                return serverError.body || label('labelFileProcessingError');
            },
            ...limitOptions(root, label),
            ...fileUploadLockOptions(this._locked, root.dataset.draggable === 'true', this._deletable),
            ...parallelUploadOptions(root.dataset.maxParallelUploads),
            allowPaste: false,
        };

        // Load existing files
        options.files = describedFiles(root).map(([source, options]) => ({ source, options }));

        options.server = {
            // Upload
            process: (fieldName, file, metadata, load, error, progress, abort, transfer, options) => {
                const formData = new FormData();
                const releaseUpload = this.beginUpload(parentForm);
                let serverID = '';
                formData.append(config.name, file, file.name);

                if (parentForm) {
                    const currentData = new FormData(parentForm);
                    for (const [key, value] of currentData.entries()) {
                        if (key !== config.name && key !== 'filepond') {
                            formData.append(key, value);
                        }
                    }
                }

                const request = new XMLHttpRequest();
                request.open('POST', config.endpoint);

                request.setRequestHeader("Upload-File-Name", config.name)
                request.setRequestHeader("Wrap", "false")
                request.setRequestHeader("X-CSRF-Token", csrfToken())
                request.setRequestHeader("X-Iridium-State", formStateToken(parentForm))

                request.upload.onprogress = (e) => {
                    progress(e.lengthComputable, e.loaded, e.total);
                };

                request.onload = () => {
                    if (this._destroyed) {
                        releaseUpload();
                        return;
                    }
                    // Keep the CSRF token current with the one the server advertises
                    const newToken = request.getResponseHeader('X-CSRF-Token');
                    if (newToken) {
                        try { window.Alpine.store('security').csrf = newToken; } catch(_) {}
                    }
                    const redirected = redirectedElsewhere(request.responseURL, config.endpoint);
                    if (!redirected && request.status >= 200 && request.status < 300) {
                        serverID = request.responseText;
                        this._completedUploads.set(serverID, releaseUpload);
                        load(request.responseText);
                    } else {
                        error((!redirected && request.responseText) || label('labelFileProcessingError'));
                        releaseUpload();
                    }
                };

                request.onerror = () => {
                    error(t('ui.file.network_error'));
                    releaseUpload();
                };

                request.send(formData);

                const stop = () => {
                    request.abort();
                    this._completedUploads.delete(serverID);
                    releaseUpload();
                };
                const item = this.pond.getFiles().find(listed => listed.file === file);
                if (item) this._sentUploads.set(item.id, stop);

                return {
                    abort: () => {
                        stop();
                        abort();
                    },
                };
            },


            remove: (uniqueFileId, load, error) => {
                // Exact same logic as revert
                const formData = new FormData();
                const releaseUpload = this.beginUpload(parentForm);

                if (parentForm) {
                    const currentData = new FormData(parentForm);
                    for (const [key, value] of currentData.entries()) {
                        if (key !== config.name && key !== 'filepond') {
                            formData.append(key, value);
                        }
                    }
                }

                fetch(`${config.endpoint}?id=${uniqueFileId}&_method=DELETE`, {
                    method: 'POST',
                    headers: {
                        'Upload-File-Name': config.name,
                        'Wrap': 'false',
                        'X-CSRF-Token': csrfToken(),
                        'X-Iridium-State': formStateToken(parentForm),
                    },
                    body: formData,
				})
					.then(res => {
						const responseToken = res.headers.get('X-CSRF-Token');
						if (responseToken) try { window.Alpine.store('security').csrf = responseToken; } catch(_) {}
							if (res.ok && !res.redirected) load();
							else error(t('ui.file.server_error'));
						})
						.catch(() => error(t('ui.file.network_error')))
                        .finally(releaseUpload);
            },

            // 2. REVERT/DELETE (DELETE)
            // Uses manual fetch -> Add headers to the fetch options
            revert: (uniqueFileId, load, error) => {
                // FilePond calls this too for a stored file that a new one
                // replaces, and then removes it, which tells the server.
                const reverted = this.pond.getFiles().find(file => file.serverId === uniqueFileId);
                if (reverted?.origin === localFileOrigin) {
                    load();
                    return;
                }
                const formData = new FormData();
                const releaseUpload = this.beginUpload(parentForm);

                if (parentForm) {
                    const currentData = new FormData(parentForm);
                    for (const [key, value] of currentData.entries()) {
                        if (key !== config.name && key !== 'filepond') {
                            formData.append(key, value);
                        }
                    }
                }

                fetch(`${config.endpoint}?id=${uniqueFileId}&_method=DELETE`, {
                    method: 'POST',
                    headers: {
                        'Upload-File-Name': config.name,
                        'Wrap': 'false',
                        'X-CSRF-Token': csrfToken(),
                        'X-Iridium-State': formStateToken(parentForm),
                    },
                    body: formData,
				})
					.then(res => {
						const responseToken = res.headers.get('X-CSRF-Token');
						if (responseToken) try { window.Alpine.store('security').csrf = responseToken; } catch(_) {}
							if (res.ok) {
								// FilePond forgets the id before it reports the removal.
								this._clearedIds.add(uniqueFileId);
								load();
							} else error(t('ui.file.server_error'));
						})
						.catch(() => error(t('ui.file.network_error')))
                        .finally(releaseUpload);
            },

            // 3. LOAD (GET)
            // Uses manual fetch -> Add headers to the fetch options
            load: (source, load, error, progress, abort, headers) => {
                const controller = new AbortController();
                const signal = controller.signal;

                fetch(`${config.endpoint}?id=${source}`, {
                    method: 'GET',
                    headers: {
                        'Upload-File-Name': config.name,
                        'Wrap': 'false',
                        'X-Iridium-State': formStateToken(parentForm),
                    },
                    signal: signal
                })
                    .then(res => {
                        if (!res.ok || res.redirected) {
                            error(t('ui.file.server_error'));
                            return null;
                        }

                        let headerString = '';
                        res.headers.forEach((value, key) => {
                            headerString += `${key}: ${value}\r\n`;
                        });
                        headers(headerString);

                        const disposition = res.headers.get('Content-Disposition');
                        let filename = source;

                        if (disposition && disposition.indexOf('filename=') !== -1) {
                            const matches = /filename[^;=\n]*=((['"]).*?\2|[^;\n]*)/.exec(disposition);
                            if (matches != null && matches[1]) {
                                filename = matches[1].replace(/['"]/g, '');
                            }
                        }

                        // 3. Return both blob and filename to the next .then()
                        return Promise.all([res.blob(), filename]);
                    })
                    .then(result => {
                        if (!result) return;
                        const [blob, filename] = result;
                        progress(true, blob.size, blob.size);

                        const file = new File([blob], filename, { type: blob.type });

                        load(file);
                    })
                    .catch(err => {
                        if (err.name !== 'AbortError') {
                            error(t('ui.file.network_error'));
                        }
                    });

                return {
                    abort: () => {
                        controller.abort();
                        abort();
                    },
                };
            },
        };

        // options.storeAsFile=true;

        options.credits = [];

        // FilePond owns the input value, so notify HTMX only after the server ID
        // has been accepted and written back to the field.
        options.onprocessfile = (_error, file) => {
            // The upload has its id now: the empty input that stood for the
            // field while it uploaded goes before a waiting save is sent.
            this._syncServerFileInputs?.();
            this.settleListedUpload(file);
            this._sentUploads.delete(file?.id);
            const serverID = file?.serverId;
            const release = this._completedUploads.get(serverID);
            if (!release) return;
            this._completedUploads.delete(serverID);
            release();
        };
        options.onprocessfiles = () => this.notifyLiveChangeAfterPaint();
        // The earliest callback for a dropped or picked file.
        options.oninitfile = file => {
            this.trackListedUpload(file, parentForm);
            this.settleExpectedUpload();
        };
        // FilePond lists none of the files when they are too many, and says
        // nothing.
        options.onwarning = () => {
            this.settleExpectedUpload();
            window.dispatchEvent(new CustomEvent('notify', {
                detail: {
                    type: 'error',
                    message: t('ui.file.too_many'),
                    description: t('ui.file.max_count', root.dataset.allowMultiple === 'true' ? root.dataset.maxFiles : 1),
                }
            }));
        };
        options.onerror = () => this.settleExpectedUpload();
        options.onprocessfileabort = file => this.settleListedUpload(file);
        options.onupdatefiles = () => this.settleUnlistedUploads();
        // A stored file has loaded and FilePond has its input: drop the stand-in.
        options.onaddfile = (error, file) => {
            // FilePond refused the file (type, size): it is never sent.
            if (error) this.settleListedUpload(file);
            window.requestAnimationFrame(this._syncServerFileInputs);
        };
        // FilePond builds its file input during init, not in create.
        options.oninit = () => {
            labelFileInput(root);
            filterFileInput(root);
        };
        options.onremovefile = (error, file) => this.handleRemoveFile(error, file);

        // Create FilePond instance
        this.pond = createFilePond(input, options, FilePond);
        this._syncServerFileInputs();
    },

    // A save takes the uploads the form holds, so from then on the pond keeps
    // only those the server lists. A fresh create form lists none, and the
    // server refuses an earlier draft's upload from it.
    leaveUploadsToServer() {
        for (const file of this.pond?.getFiles?.() || []) {
            const id = fileId(file);
            if (id) this._serverFileIds.add(String(id));
        }
    },

    async syncFromServer() {
        if (!this.pond || this._destroyed) return;

        const serverFiles = fileDetails(this.$root.dataset.initialFiles);
        const serverIds = new Set(currentFileIds(this.$root));
        const previousIds = this._serverFileIds || new Set();
        const files = this.pond.getFiles();
        this._serverFileIds = serverIds;
        this._serverRemovedFileIds ||= new Set();
        // The component outlives renders: a removal the server has applied
        // must not clear what the field holds later.
        for (const id of this._clearedIds || []) {
            if (!serverIds.has(id)) this._clearedIds.delete(id);
        }

        // Once a new file is stored, the one it replaced is gone.
        const isStored = file => holds(serverFiles, String(fileId(file)));
        if (files.some(file => file.origin !== localFileOrigin && isStored(file))) this._replaced = null;

        // A cleared server value consumes acknowledged uploads. New uploads
        // still awaiting their live response remain in the pond.
        const removed = files.filter(file => {
            const id = String(fileId(file));
            // A stored file the server sends no metadata for is gone from
            // storage, even while the record still holds its id.
            if (file.origin === localFileOrigin && !isStored(file)) return true;
            return !serverIds.has(id) && (file.origin === localFileOrigin || previousIds.has(id));
        });
        if (removed.length) this._replaced = null;
        await Promise.all(removed.map(async file => {
            this._serverRemovedFileIds.add(file.id);
            try {
                // The action has already handled storage; this only clears the UI.
                await this.pond.removeFile(file.id, { remove: false, revert: false });
            } catch (_) {
                this._serverRemovedFileIds.delete(file.id);
                // FilePond reports removal failures through its own error state.
            }
        }));

        // An upload a save has stored is one of the field's stored files now.
        // Left as an upload, it offered to be undone: that took the file out
        // of the box while the record kept it, even in a field whose stored
        // files can't be deleted, and the next save was refused.
        const saved = this.pond.getFiles().filter(file => file.origin !== localFileOrigin && isStored(file));
        for (const file of saved) {
            const id = String(fileId(file));
            const index = this.pond.getFiles().findIndex(listed => listed.id === file.id);
            this._serverRemovedFileIds.add(file.id);
            try {
                await this.pond.removeFile(file.id, { remove: false, revert: false });
                await this.pond.addFile(id, { ...localFileOptions(this.$root.dataset.endpoint || '', id, serverFiles[id]), index });
            } catch (_) {
                this._serverRemovedFileIds.delete(file.id);
                // FilePond reports load failures through its own error state.
            }
        }

        const shown = this.pond.getFiles();
        const currentIds = new Set(shown.map(fileId).filter(Boolean).map(String));
        // A new file takes the stored one's place in a field for one file. The
        // server still sends the stored one until it has the new one: adding
        // it back would drop the new one.
        const replaced = this.$root.dataset.allowMultiple !== 'true' && shown.some(file => file.origin !== localFileOrigin);

        for (const [uid, options] of replaced ? [] : describedFiles(this.$root)) {
            if (currentIds.has(uid)) continue;
            try {
                await this.pond.addFile(uid, {
                    ...options,
                    index: describedFileIndex(this.pond.getFiles(), [...serverIds], uid),
                });
            } catch (_) {
                // FilePond reports load failures through its own error state.
            }
        }
        this._syncServerFileInputs?.();
    },

    handleRemoveFile(error, file) {
        // FilePond delivers this callback after its removal promise settles.
        // Server reconciliation must not issue a new live edit or validation.
        const fromServer = this._serverRemovedFileIds?.delete(file?.id);
        this.stopSentUpload(file);
        this.settleListedUpload(file);
        clearStaleRefusal(this.$root, this.pond);
        if (error || fromServer) return;
        // FilePond also removes the stored file when a new one replaces it,
        // and the new one may still be refused: only a removal that leaves
        // the pond empty, of a file the server holds, clears the field.
        const id = file ? fileId(file) : null;
        const emptied = !this.pond?.getFiles?.().length;
        const single = this.$root?.dataset?.allowMultiple !== 'true';
        const stored = currentFileIds(this.$root);
        if (single && !emptied) {
            // Replaced: the new file tells the form once it is uploaded.
            if (file?.origin === localFileOrigin) this._replaced = { id, details: fileDetails(this.$root.dataset.initialFiles)[id] };
            this._syncServerFileInputs?.();
            return;
        }
        if (id && emptied && stored.includes(String(id))) {
            (this._clearedIds ||= new Set()).add(String(id));
        } else if (emptied && single && stored.some(storedID => !this._clearedIds?.has(storedID))) {
            // A new upload replaced a single-file field's stored file in the
            // pond only, and the server keeps the stored file until a save:
            // with the new one (or a refused one) removed, show it again.
            this.syncFromServer();
        } else if (emptied && single) {
            this.showReplaced();
        }
        // Without a live field nothing else updates the inputs before a save.
        this._syncServerFileInputs?.();
        this.notifyLiveChangeAfterPaint();
    },

    // The same once a live request has told the server of the new file: the
    // server no longer lists the stored one, but has it until a save.
    showReplaced() {
        const { id, details } = this._replaced || {};
        this._replaced = null;
        if (details) this.pond.addFile(id, localFileOptions(this.$root.dataset.endpoint || '', id, details)).catch(() => {});
    },

    // syncName gives the inputs FilePond adds from now on the field's name,
    // which changes when its repeater row moves.
    syncName() {
        const name = this.$root?.dataset?.name || '';
        if (this.pond && name && this.pond.name !== name) this.pond.setOptions({ name });
    },

    // syncLock applies the field's lock and deletability when a later render
    // of the form changed them; the pond itself is preserved across renders.
    syncLock() {
        const locked = this.$root?.dataset?.locked === 'true';
        const deletable = this.$root?.dataset?.deletable !== 'false';
        if (!this.pond || (locked === this._locked && deletable === this._deletable)) return;
        this._locked = locked;
        this._deletable = deletable;
        this.pond.setOptions(fileUploadLockOptions(locked, this.$root.dataset.draggable === 'true', deletable));
        // FilePond rebuilds its file input, or drops it, on its next paint.
        const root = this.$root;
        if (typeof globalThis.requestAnimationFrame === 'function') {
            globalThis.requestAnimationFrame(() => globalThis.requestAnimationFrame(() => {
                labelFileInput(root);
                filterFileInput(root);
            }));
        }
    },

    // syncLimits does the same for what the field takes.
    syncLimits() {
        const root = this.$root;
        const limits = renderedLimits(root);
        if (!this.pond || limits === this._limits) return;
        this._limits = limits;
        this.pond.setOptions({
            ...limitOptions(root, this._label),
            allowDrop: !this._locked && root.dataset.draggable === 'true',
        });
        filterFileInput(root);
    },

    notifyLiveChangeAfterPaint() {
        const notifyWhenReady = () => {
            if (!this.pond) return;
            // The field refuses a live request while its last one is under
            // way, and the server would never hear of this file: wait for it.
            if (this.pond.status === pondBusyStatus || isLiveRequestPending(liveRequestSource(this.$root))) {
                window.requestAnimationFrame(notifyWhenReady);
                return;
            }

            // Give FilePond one complete paint after leaving its processing state.
            window.requestAnimationFrame(() => {
                window.requestAnimationFrame(() => {
                    this.$root.dispatchEvent(new CustomEvent('iridium:file-upload-complete', {
                        bubbles: true,
                    }));
                });
            });
        };
        notifyWhenReady();
    },

    destroy() {
        this._destroyed = true;
        for (const release of this._uploadReleases || []) release();
        this._uploadReleases?.clear();
        this._listedUploads?.clear();
        this._sentUploads?.clear();
        this.settleExpectedUpload();
        this._removeExpectListeners?.();
        this._removeExpectListeners = null;
        this._removePasteListener?.();
        this._removePasteListener = null;
        this._removeSavedListener?.();
        this._removeSavedListener = null;
        this._completedUploads?.clear();
        this._serverRemovedFileIds?.clear();
        this._clearedIds?.clear();
        if (this._afterSettle) {
            this._removeAfterSettle?.();
            this._removeAfterSettle = null;
        }
        if (this.pond) {
            this.pond.destroy();
        }
    }

})
