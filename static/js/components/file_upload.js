import * as FilePond from 'filepond';
import FilePondPluginGetFile from 'filepond-plugin-get-file';
import FilePondPluginFileValidateSize from 'filepond-plugin-file-validate-size';
import FilePondPluginFileValidateType from 'filepond-plugin-file-validate-type';
FilePond.registerPlugin(
    FilePondPluginGetFile,
    FilePondPluginFileValidateSize,
    FilePondPluginFileValidateType,
);

export function createFilePond(input, options, filePond = FilePond) {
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

function normaliseExtension(extension) {
    const normalised = extension.trim().toLowerCase();
    return normalised.startsWith('.') ? normalised : `.${normalised}`;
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

export default () => ({
    pond: null,

    init() {
        const root = this.$root;
        const input = this.$refs.input;
        const parentForm = root.closest('form');

        if (!input) {
            console.error('FilePond: input element not found');
            return;
        }

        // Read configuration from data attributes with null safety
        const config = {
            name: root.dataset.name || '',
            allowMultiple: root.dataset.allowMultiple === 'true',
            maxFiles: parseInt(root.dataset.maxFiles) || 0,
            minFiles: parseInt(root.dataset.minFiles) || 0,
            maxFileSize: root.dataset.maxFileSize || null,
            maxFilenameLength: parseInt(root.dataset.maxFilenameLength) || 0,
            acceptedTypes: this.parseJSON(root.dataset.acceptedTypes, []),
            allowedExtensions: this.parseJSON(root.dataset.allowedExtensions, []),
            blockedExtensions: this.parseJSON(root.dataset.blockedExtensions, []),
            initialFiles: this.parseJSON(root.dataset.initialFiles, []),
            endpoint: root.dataset.endpoint || null,
            draggable: root.dataset.draggable === 'true',
            capture: root.dataset.capture === 'true'
        };
        // Build FilePond options
        const options = {
            allowMultiple: config.allowMultiple,
            allowDownloadByUrl: true,
            labelFileProcessingError: function(serverError) {
                return serverError.body;
            }
        };

        if (config.maxFiles > 0) {
            options.maxFiles = config.maxFiles;
        }

        if (config.minFiles > 0) {
            options.required = true;
            options.minFiles = config.minFiles;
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
                options: {
                    type: 'local',
                    file: {
                        name: fileData.Name,
                        size: fileData.Size,
                        type: 'image/png',
                    },
                    metadata: {
                        url:`${config.endpoint}?id=${uid}`,
                    },
                },

            }));
        }

        options.server = {
            // Upload
            process: (fieldName, file, metadata, load, error, progress, abort, transfer, options) => {
                const formData = new FormData();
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

                request.upload.onprogress = (e) => {
                    progress(e.lengthComputable, e.loaded, e.total);
                };

                request.onload = () => {
                    // Update CSRF token from response (server rotates after each POST)
                    const newToken = request.getResponseHeader('X-CSRF-Token');
                    if (newToken) {
                        try { window.Alpine.store('security').csrf = newToken; } catch(_) {}
                    }
                    if (request.status >= 200 && request.status < 300) {
                        load(request.responseText);
                    } else {
                        console.error(request.responseText)
                        error(request.responseText || "Upload failed");
                    }
                };

                request.onerror = () => {
                    error("Network error occurred");
                };

                request.send(formData);

                return {
                    abort: () => {
                        request.abort();

                        abort();
                    },
                };
            },


            remove: (uniqueFileId, load, error) => {
                // Exact same logic as revert
                const formData = new FormData();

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
                    },
                    body: formData,
                })
                    .then(res => {
                        const t = res.headers.get('X-CSRF-Token');
                        if (t) try { window.Alpine.store('security').csrf = t; } catch(_) {}
                        if (res.ok) load();
                        else error('Server error');
                    })
                    .catch(error);
            },

            // 2. REVERT/DELETE (DELETE)
            // Uses manual fetch -> Add headers to the fetch options
            revert: (uniqueFileId, load, error) => {
                const formData = new FormData();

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
                    },
                    body: formData,
                })
                    .then(res => {
                        const t = res.headers.get('X-CSRF-Token');
                        if (t) try { window.Alpine.store('security').csrf = t; } catch(_) {}
                        if (res.ok) load();
                        else error('Server error');
                    })
                    .catch(error);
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
                        'Wrap': 'false'
                    },
                    signal: signal
                })
                    .then(res => {
                        if (!res.ok) throw new Error(res.statusText);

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
                    .then(([blob, filename]) => {
                        progress(true, blob.size, blob.size);

                        const file = new File([blob], filename, { type: blob.type });

                        load(file);
                    })
                    .catch(err => {
                        if (err.name !== 'AbortError') {
                            error(err.message);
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

        // Labels
        options.labelIdle = config.draggable
            ? 'Drag & Drop your files or <span class="filepond--label-action">Browse</span>'
            : 'Click to <span class="filepond--label-action">Browse</span>';

        // options.labelFileProcessing = 'Uploading';
        // options.labelFileProcessingComplete = 'Upload complete';
        // options.labelFileProcessingAborted = 'Upload cancelled';
        // options.labelFileProcessingError = 'Error during upload';
        // options.labelTapToCancel = 'tap to cancel';
        // options.labelTapToRetry = 'tap to retry';
        // options.labelTapToUndo = 'tap to undo';


        // options.storeAsFile=true;

        options.credits = [];

        // FilePond owns the input value, so notify HTMX only after the server ID
        // has been accepted and written back to the field.
        options.onprocessfiles = () => this.notifyLiveChangeAfterPaint();
        options.onremovefile = (error) => {
            if (!error) this.notifyLiveChangeAfterPaint();
        };

        if (config.maxFileSize) {
            options.labelMaxFileSizeExceeded = 'File is too large';
            options.labelMaxFileSize = 'Maximum file size is ' + config.maxFileSize;
        }

        if (config.maxFiles > 0) {
            options.labelMaxFilesExceeded = 'Maximum number of files exceeded';
            options.labelMaxFiles = 'Maximum of ' + config.maxFiles + ' files allowed';
        }

        //FilePond.registerPlugin(FilePondPluginGetFile);
        // Create FilePond instance
        this.pond = createFilePond(input, options);
    },

    notifyLiveChangeAfterPaint() {
        const notifyWhenReady = () => {
            if (!this.pond) return;
            if (this.pond.status === FilePond.Status.BUSY) {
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
            console.error('FilePond: Failed to parse JSON', str, e);
            return fallback;
        }
    },

    destroy() {
        if (this.pond) {
            this.pond.destroy();
        }
    }

})
