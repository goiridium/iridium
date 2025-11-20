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
            if (config.initialFiles && config.initialFiles.length > 0) {
                options.files = config.initialFiles.map(file => ({
                    source: file.id,
                    options: {
                        type: 'local',
                        file: {
                            name: file.name,
                            size: file.size,
                            type: file.type
                        }
                    }
                }));
            }

            // Server configuration - adjust these URLs to match your backend
            // options.server = {
            //     process: {
            //         url: '/admin/appointments/create/form/action',
            //         method: 'POST',
            //         // This hook lets us add the parent form data
            //         ondata: (formData) => {
            //             // Use the reference captured in init()
            //             if (parentForm) {
            //                 // Get fresh data from the form at the moment of upload
            //                 const currentFormData = new FormData(parentForm);
            //
            //                 // Append parent data to FilePond's formData
            //                 for (const [key, value] of currentFormData.entries()) {
            //                     // Avoid duplicating the file input itself or internal FilePond fields
            //                     if (key !== config.name && key !== 'filepond') {
            //                         formData.append(key, value);
            //                     }
            //                 }
            //             } else {
            //                 console.warn('FilePond: Could not find parent form to attach data.');
            //             }
            //
            //             return formData;
            //         }
            //     },
            //     // revert: '/admin/appointments/create/form/action',
            //     // restore: '/admin/appointments/create/form/action',
            //     // load: '/admin/appointments/create/form/action',
            //     // fetch: '/admin/appointments/create/form/action'
            // };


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


            options.storeAsFile=true;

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