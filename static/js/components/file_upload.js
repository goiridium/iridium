import { onHtmxEvent } from '../utils/htmx_events.js';
import { loadFilePondLocale, t } from '../utils/i18n.js';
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
    const nativeAccept = input.getAttribute('accept');
    let pond;

    const restoreNativeAccept = () => {
        if (!nativeAccept || !pond) return;

        const browserInput = pond.element.querySelector('input[type="file"]');
        if (browserInput) {
            browserInput.setAttribute('accept', nativeAccept);
        }
    };

    // FilePond treats the input's accept attribute as a MIME-only option. Keep
    // extension filters on the native picker without passing them to that validator.
    input.removeAttribute('accept');
    const pondOptions = nativeAccept
        ? {
            ...options,
            allowSyncAcceptAttribute: false,
            oninit: (...args) => {
                restoreNativeAccept();
                options.oninit?.(...args);
            },
        }
        : options;
    pond = filePond.create(input, pondOptions);
    restoreNativeAccept();

    return pond;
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
// FilePond's FileOrigin.LOCAL, FileStatus.LOAD_ERROR and Status.BUSY, which
// code reads before FilePond has loaded.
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

function matchesMimeType(type, acceptedTypes) {
    return acceptedTypes.some(acceptedType => {
        const normalised = acceptedType.toLowerCase();
        return normalised.endsWith('/*')
            ? type.startsWith(normalised.slice(0, -1))
            : type === normalised;
    });
}

export function createFileTypeValidation(allowedMimeTypes = [], allowedExtensions = [], blockedExtensions = []) {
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
        return mimeTypes.length > 0 ? { acceptedFileTypes: mimeTypes } : {};
    }

    return {
        acceptedFileTypes: [extensionValidationType],
        fileValidateTypeDetectType: (file, type = '') => {
            const fileName = file.name.toLowerCase();
            const extensionAllowed = extensions.length === 0 || extensions.some(extension => fileName.endsWith(extension));
            const extensionBlocked = blocked.some(extension => fileName.endsWith(extension));
            const mimeTypeAllowed = mimeTypes.length === 0 || matchesMimeType(type.toLowerCase(), mimeTypes);

            return Promise.resolve(extensionAllowed && !extensionBlocked && mimeTypeAllowed
                ? extensionValidationType
                : 'application/x-iridium-invalid-file');
        },
        fileValidateTypeLabelExpectedTypesMap: {
            [extensionValidationType]: extensions.join(', '),
        },
    };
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
    const names = (input.getAttribute('aria-labelledby') || '').split(/\s+/).filter(Boolean);
    if (!names.includes(labelID)) input.setAttribute('aria-labelledby', [labelID, ...names].join(' '));
}

function currentFileIds(root) {
    try {
        const value = JSON.parse(root?.dataset?.currentFiles || '[]');
        return Array.isArray(value) ? value.filter(Boolean).map(String) : [];
    } catch (_) {
        return [];
    }
}

function fileId(file) {
    return file.serverId || (file.origin === localFileOrigin && typeof file.source === 'string' ? file.source : null);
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
    const standIns = current.filter(input => input.dataset.iridiumStoredFile === 'true');
    const nativeIds = new Set(current.filter(input => !standIns.includes(input) && input.value).map(input => input.value));
    const kept = new Set(nativeIds);
    for (const input of standIns) {
        if (!selected.has(input.value) || nativeIds.has(input.value)) input.remove();
        else kept.add(input.value);
    }

    const appendInput = value => {
        const input = document.createElement('input');
        input.type = 'hidden';
        input.name = name;
        input.dataset.iridiumStoredFile = 'true';
        input.dataset.iridiumMultiple = 'true';
        input.value = value;
        data.appendChild(input);
        return input;
    };
    for (const id of ids) {
        if (!selected.has(id) || kept.has(id)) continue;
        appendInput(id);
        kept.add(id);
    }
    // Keep an explicit empty array in form snapshots after the last removal.
    // Omitted controls mean unchanged, so no input would retain the old ID.
    // A listed file without an id (refused, or still uploading) holds none.
    if (selected.size === 0) {
        const input = appendInput('');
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
        allowPaste: !locked,
        allowRemove: !locked && deletable,
        allowRevert: !locked,
        allowReplace: !locked && deletable,
    };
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
    _serverFileIds: null,
    _serverRemovedFileIds: null,
    // Files the user removed, emptying the field, while the server held
    // them: until the server renders without them, the empty field clears.
    _clearedIds: null,
    _completedUploads: null,
    _uploadReleases: null,
    // New files FilePond lists, by item id, until their upload settles.
    _listedUploads: null,
    // Releases the upload a pick or drop stands for until FilePond lists it.
    _expectedUpload: null,
    _removeExpectListeners: null,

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
        if (!file || file.origin === localFileOrigin || this._destroyed) return;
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
        this._serverFileIds = new Set(currentFileIds(root));
        this._serverRemovedFileIds = new Set();

        if (!input) {
            return;
        }

        // Read configuration from data attributes with null safety
        const config = {
            name: root.dataset.name || '',
            allowMultiple: root.dataset.allowMultiple === 'true',
            maxFiles: parseInt(root.dataset.maxFiles) || 0,
            maxFileSize: root.dataset.maxFileSize || null,
            maxFilenameLength: parseInt(root.dataset.maxFilenameLength) || 0,
            acceptedTypes: this.parseJSON(root.dataset.acceptedTypes, []),
            allowedExtensions: this.parseJSON(root.dataset.allowedExtensions, []),
            blockedExtensions: this.parseJSON(root.dataset.blockedExtensions, []),
            initialFiles: this.parseJSON(root.dataset.initialFiles, {}),
            endpoint: root.dataset.endpoint || null,
            draggable: root.dataset.draggable === 'true',
            capture: root.dataset.capture === 'true'
        };

        this._clearedIds = new Set();
        this._syncServerFileInputs = () => syncServerFileInputs(root, config.name, this.pond, { cleared: this._clearedIds });
        this._locked = root.dataset.locked === 'true';
        this._deletable = root.dataset.deletable !== 'false';
        this._afterSettle = () => {
            window.requestAnimationFrame(this._syncServerFileInputs);
            this.syncLock();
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

        const [locale, FilePond] = await Promise.all([loadFilePondLocale(), loadFilePond()]);
        if (this._destroyed) return;
        const defaults = FilePond.getOptions?.() || {};
        const label = name => locale[name] || defaults[name] || '';

        // Build FilePond options
        const options = {
            ...locale,
            allowMultiple: config.allowMultiple,
            labelFileProcessingError: function(serverError) {
                return serverError.body || label('labelFileProcessingError');
            },
            ...fileUploadLockOptions(this._locked, config.draggable, this._deletable),
            ...parallelUploadOptions(root.dataset.maxParallelUploads),
        };

        if (!config.draggable) {
            options.labelIdle = t('ui.file.click_browse');
        }

        if (config.maxFiles > 0) {
            options.maxFiles = config.maxFiles;
        }

        if (config.maxFileSize) {
            options.maxFileSize = parseFileSize(config.maxFileSize);
        }

        if (config.maxFilenameLength > 0) {
            options.maxFilenameLength = config.maxFilenameLength;
        }

        Object.assign(options, createFileTypeValidation(
            config.acceptedTypes,
            config.allowedExtensions,
            config.blockedExtensions,
        ));

        // Load existing files
        if (config.initialFiles) {
            options.files = Object.entries(config.initialFiles).map(([uid, fileData]) => ({
                source: uid,
                options: localFileOptions(config.endpoint, uid, fileData),
            }));
        }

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
                    if (request.status >= 200 && request.status < 300) {
                        serverID = request.responseText;
                        this._completedUploads.set(serverID, releaseUpload);
                        load(request.responseText);
                    } else {
                        error(request.responseText || label('labelFileProcessingError'));
                        releaseUpload();
                    }
                };

                request.onerror = () => {
                    error(t('ui.file.network_error'));
                    releaseUpload();
                };

                request.send(formData);

                return {
                    abort: () => {
                        request.abort();

                        abort();
                        this._completedUploads.delete(serverID);
                        releaseUpload();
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
							if (res.ok) load();
							else error(t('ui.file.server_error'));
						})
						.catch(() => error(t('ui.file.network_error')))
                        .finally(releaseUpload);
            },

            // 2. REVERT/DELETE (DELETE)
            // Uses manual fetch -> Add headers to the fetch options
            revert: (uniqueFileId, load, error) => {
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
							if (res.ok) load();
							else error(t('ui.file.server_error'));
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
                        if (!res.ok) {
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
        // Refused before it was listed (too many files), or failed.
        options.onwarning = () => this.settleExpectedUpload();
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
        options.oninit = () => labelFileInput(root);
        options.onremovefile = (error, file) => this.handleRemoveFile(error, file);

        // Create FilePond instance
        this.pond = createFilePond(input, options, FilePond);
        this._syncServerFileInputs();
    },

    async syncFromServer() {
        if (!this.pond || this._destroyed) return;

        const initialFiles = this.parseJSON(this.$root.dataset.initialFiles, {});
        const serverFiles = initialFiles && !Array.isArray(initialFiles) ? initialFiles : {};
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

        // A cleared server value consumes acknowledged uploads. New uploads
        // still awaiting their live response remain in the pond.
        const removed = files.filter(file => {
            const id = String(fileId(file));
            // A stored file the server sends no metadata for is gone from
            // storage, even while the record still holds its id.
            if (file.origin === localFileOrigin && !Object.prototype.hasOwnProperty.call(serverFiles, id)) return true;
            return !serverIds.has(id) && (file.origin === localFileOrigin || previousIds.has(id));
        });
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

        const currentIds = new Set(this.pond.getFiles().map(fileId).filter(Boolean).map(String));

        for (const [uid, fileData] of Object.entries(serverFiles)) {
            if (!serverIds.has(uid) || currentIds.has(uid)) continue;
            try {
                await this.pond.addFile(uid, localFileOptions(this.$root.dataset.endpoint || '', uid, fileData));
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
        this.settleListedUpload(file);
        clearStaleRefusal(this.$root, this.pond);
        if (error || fromServer) return;
        // FilePond also removes the stored file when a new one replaces it,
        // and the new one may still be refused: only a removal that leaves
        // the pond empty, of a file the server holds, clears the field.
        const id = file ? fileId(file) : null;
        const emptied = !this.pond?.getFiles?.().length;
        const stored = currentFileIds(this.$root);
        if (id && emptied && stored.includes(String(id))) {
            (this._clearedIds ||= new Set()).add(String(id));
        } else if (emptied && this.$root?.dataset?.allowMultiple !== 'true' &&
            stored.some(storedID => !this._clearedIds?.has(storedID))) {
            // A new upload replaced a single-file field's stored file in the
            // pond only, and the server keeps the stored file until a save:
            // with the new one (or a refused one) removed, show it again.
            this.syncFromServer();
        }
        // Without a live field nothing else updates the inputs before a save.
        this._syncServerFileInputs?.();
        this.notifyLiveChangeAfterPaint();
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
            globalThis.requestAnimationFrame(() => globalThis.requestAnimationFrame(() => labelFileInput(root)));
        }
    },

    notifyLiveChangeAfterPaint() {
        const notifyWhenReady = () => {
            if (!this.pond) return;
            if (this.pond.status === pondBusyStatus) {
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

    parseJSON(str, fallback) {
        if (!str || str === 'null' || str === 'undefined') {
            return fallback;
        }
        try {
            return JSON.parse(str);
        } catch (e) {
            return fallback;
        }
    },

    destroy() {
        this._destroyed = true;
        for (const release of this._uploadReleases || []) release();
        this._uploadReleases?.clear();
        this._listedUploads?.clear();
        this.settleExpectedUpload();
        this._removeExpectListeners?.();
        this._removeExpectListeners = null;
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
