import * as FilePond from 'filepond';
window.filePondUpload = function() {
    return {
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
                blockedExtensions: this.parseJSON(root.dataset.blockedExtensions, []),
                initialFiles: this.parseJSON(root.dataset.initialFiles, []),
                endpoint: root.dataset.endpoint || null,
                draggable: root.dataset.draggable === 'true',
                capture: root.dataset.capture === 'true'
            };

            // Build FilePond options
            const options = {
                allowMultiple: config.allowMultiple,
            };

            if (config.maxFiles > 0) {
                options.maxFiles = config.maxFiles;
            }

            if (config.minFiles > 0) {
                options.required = true;
                options.minFiles = config.minFiles;
            }

            if (config.maxFileSize) {
                options.maxFileSize = config.maxFileSize;
            }

            if (config.maxFilenameLength > 0) {
                options.maxFilenameLength = config.maxFilenameLength;
            }

            if (config.acceptedTypes && config.acceptedTypes.length > 0) {
                options.acceptedFileTypes = config.acceptedTypes;
            }

            if (config.blockedExtensions && config.blockedExtensions.length > 0) {
                options.fileValidateTypeDetectType = (source, type) => {
                    const filename = source.name.toLowerCase();
                    const blocked = config.blockedExtensions.map(ext =>
                        ext.startsWith('.') ? ext : '.' + ext
                    );

                    const hasBlockedExt = blocked.some(ext =>
                        filename.endsWith(ext.toLowerCase())
                    );

                    if (hasBlockedExt) {
                        return Promise.reject('File type not allowed');
                    }

                    return Promise.resolve(type);
                };
            }

            // Load existing files
            if (config.initialFiles) {
                options.files = Object.entries(config.initialFiles).map(([uid, fileData]) => ({
                    source: uid,
                    options: {
                        type: 'local',
                        file: {
                            name: fileData.Name,
                            size: fileData.Size
                        }
                    }
                }));
            }

            //Server configuration - adjust these URLs to match your backend
            // Server configuration
            options.server = {
                // 1. UPLOAD (POST)
                // Uses FilePond's internal configuration
                process: {
                    url: config.endpoint,
                    method: 'POST',
                    headers: {
                        'Upload-File-Name': config.name
                    },
                    ondata: (formData) => {
                        if (parentForm) {
                            const currentData = new FormData(parentForm);
                            for (const [key, value] of currentData.entries()) {
                                if (key !== config.name && key !== 'filepond') {
                                    formData.append(key, value);
                                }
                            }
                        }
                        return formData;
                    }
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
                            'Upload-File-Name': config.name
                        },
                        body: formData,
                    })
                        .then(res => {
                            if (res.ok) load();
                            else error('Server error');
                        })
                        .catch(error);
                },

                // 2. REVERT/DELETE (DELETE)
                // Uses manual fetch -> Add headers to the fetch options
                revert: (uniqueFileId, load, error) => {
                    console.log("reverting")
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
                            'Upload-File-Name': config.name
                        },
                        body: formData,
                    })
                        .then(res => {
                            if (res.ok) load();
                            else error('Server error');
                        })
                        .catch(error);
                },

                // 3. LOAD (GET)
                // Uses manual fetch -> Add headers to the fetch options
                load: (source, load, error, progress, abort, headers) => {
                    const url = new URL(`/${config.endpoint}?id=0eeb7840-d1f2-11f0-92bc-7626a8d3b871`, window.location.origin);
                    url.searchParams.append('id', source);

                    if (parentForm) {
                        const currentData = new FormData(parentForm);
                        for (const [key, value] of currentData.entries()) {
                            if (key !== config.name && key !== 'filepond') {
                                url.searchParams.append(key, value);
                            }
                        }
                    }

                    fetch(url, {
                        headers: {
                            'Upload-File-Name': config.name
                        }
                    })
                        .then(res => {
                            if (!res.ok) throw new Error(res.statusText);
                            return res.blob();
                        })
                        .then(blob => load(blob))
                        .catch(error);
                },

                // 4. RESTORE (GET)
                // Uses manual fetch -> Add headers to the fetch options
                restore: (uniqueFileId, load, error) => {
                    const url = new URL(`/${config.endpoint}`, window.location.origin);
                    url.searchParams.append('id', uniqueFileId);

                    if (parentForm) {
                        const currentData = new FormData(parentForm);
                        for (const [key, value] of currentData.entries()) {
                            if (key !== config.name && key !== 'filepond') {
                                url.searchParams.append(key, value);
                            }
                        }
                    }

                    fetch(url, {
                        headers: {
                            'Upload-File-Name': config.name
                        }
                    })
                        .then(res => res.blob())
                        .then(load)
                        .catch(error);
                }
            };

            // Labels
            options.labelIdle = config.draggable
                ? 'Drag & Drop your files or <span class="filepond--label-action">Browse</span>'
                : 'Click to <span class="filepond--label-action">Browse</span>';

            options.labelFileProcessing = 'Uploading';
            options.labelFileProcessingComplete = 'Upload complete';
            options.labelFileProcessingAborted = 'Upload cancelled';
            options.labelFileProcessingError = 'Error during upload';
            options.labelTapToCancel = 'tap to cancel';
            options.labelTapToRetry = 'tap to retry';
            options.labelTapToUndo = 'tap to undo';


            // options.storeAsFile=true;

            options.credits = [];

            if (config.maxFileSize) {
                options.labelMaxFileSizeExceeded = 'File is too large';
                options.labelMaxFileSize = 'Maximum file size is ' + config.maxFileSize;
            }

            if (config.maxFiles > 0) {
                options.labelMaxFilesExceeded = 'Maximum number of files exceeded';
                options.labelMaxFiles = 'Maximum of ' + config.maxFiles + ' files allowed';
            }

            // Create FilePond instance
            this.pond = FilePond.create(input, options);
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
    }
}