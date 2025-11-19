window.fileUpload = fileUpload;
function fileUpload(root) {
    // Read options from root dataset or fallback to props-like defaults if added later
    const ds = root.dataset || {};
    return {
        drag: false,
        errors: [],
        files: [], // Contains { ...FileProps, isExisting: bool, markedForDeletion: bool }
        removedIds: [],
        showingList: false,

        // Configuration
        multiple: (ds.multiple ?? (root.getAttribute('data-multiple') !== null)) ? true : false,
        accept: ds.accept ?? root.getAttribute('data-accept') ?? '',
        capture: (ds.capture ?? (root.getAttribute('data-capture') !== null)) ? true : false,
        maxSizeKB: parseInt(ds.maxSizeKb ?? ds.maxsizekb ?? '0', 10) || 0,
        maxFiles: parseInt(ds.maxFiles ?? ds.maxfiles ?? '0', 10) || 0,

        init() {
            // Load existing files from server
            if (ds.initial) {
                try {
                    const initial = JSON.parse(ds.initial);
                    // Initialize state for existing files
                    this.files = initial.map(f => ({
                        ...f,
                        isExisting: true,
                        markedForDeletion: false
                    }));
                    if (this.files.length > 0) this.showingList = true;
                } catch (e) {
                    console.error("Failed to parse initial files", e);
                }
            }
        },

        // Helper to count only files that aren't crossed out
        activeFileCount() {
            return this.files.filter(f => !f.markedForDeletion).length;
        },

        hintText() {
            const parts = [];
            if (this.accept) parts.push(this.accept);
            if (this.maxSizeKB > 0) parts.push('Max ' + this.maxSizeKB + ' KB');
            if (this.multiple && this.maxFiles > 0) parts.push('Up to ' + this.maxFiles + ' files');
            return parts.length ? parts.join(' • ') : 'Any file type';
        },

        // Logic for removing files
        remove(idx) {
            const file = this.files[idx];

            if (file.isExisting) {
                // TOGGLE LOGIC:
                // If it's already marked, we are "Undoing" the remove
                if (file.markedForDeletion) {
                    file.markedForDeletion = false;
                    this.removedIds = this.removedIds.filter(id => id !== file.id);
                } else {
                    // If it's NOT marked, we mark it for deletion
                    file.markedForDeletion = true;
                    if (!this.removedIds.includes(file.id)) {
                        this.removedIds.push(file.id);
                    }
                }
                // We do NOT splice existing files from the array,
                // we keep them there to show the strikethrough state.
            } else {
                // Local files are simply removed forever
                this.files.splice(idx, 1);
                if (this.files.length === 0) {
                    this.showingList = false;
                }
            }
        },

        removeError(idx) {
            this.errors.splice(idx, 1);
        },

        // Fix for the Proxy Problem
        setFileToInput(inputEl, file) {
            if (file.isExisting) return;
            const dt = new DataTransfer();
            const rawFile = Alpine.raw(file);
            dt.items.add(rawFile);
            inputEl.files = dt.files;
        },

        addFiles(list) {
            this.errors = [];
            const incoming = Array.from(list || []);
            if (!incoming.length) return;

            // Validate accept
            const acceptList = this.accept
                ? this.accept.split(',').map(s => s.trim().toLowerCase()).filter(Boolean)
                : [];

            const validateType = (file) => {
                if (!acceptList.length) return true;
                const name = file.name.toLowerCase();
                const type = (file.type || '').toLowerCase();
                return acceptList.some(rule => {
                    if (rule.startsWith('.')) return name.endsWith(rule);
                    if (rule.endsWith('/*')) return type.startsWith(rule.slice(0, -1));
                    return type === rule;
                });
            };

            let next = this.multiple ? [...this.files] : [];

            // Check global max files limit (counting existing non-deleted files)
            const currentActiveCount = next.filter(f => !f.markedForDeletion).length;

            for (const f of incoming) {
                // Re-check count inside loop
                const projectedCount = next.filter(x => !x.markedForDeletion).length;

                if (this.maxFiles > 0 && projectedCount >= this.maxFiles) {
                    this.errors.push(`You can only upload up to ${this.maxFiles} file(s).`);
                    break;
                }

                if (!validateType(f)) {
                    this.errors.push(`${f.name} is not an accepted type.`);
                    continue;
                }
                if (this.maxSizeKB > 0 && f.size > this.maxSizeKB * 1024) {
                    this.errors.push(`${f.name} exceeds ${this.maxSizeKB} KB.`);
                    continue;
                }

                const dup = next.some(x => x.name === f.name && x.size === f.size && x.lastModified === f.lastModified);
                if (!dup) {
                    // Mark as local
                    f.isExisting = false;
                    next.push(f);
                }
            }
            this.files = next;
        },

        clear() {
            // When clearing all, we:
            // 1. Mark all existing files as deleted
            // 2. Remove all local files

            // First, identify existing files
            const existing = this.files.filter(f => f.isExisting);

            existing.forEach(f => {
                f.markedForDeletion = true;
                if (!this.removedIds.includes(f.id)) {
                    this.removedIds.push(f.id);
                }
            });

            // Set files to ONLY the existing ones (which are now all crossed out)
            this.files = existing;
            this.errors = [];
            this.$refs.input.value = '';

            // Optional: Hide list if everything is crossed out?
            // Usually better to keep showing them so user can undo if they want.
            if (this.files.length === 0) this.showingList = false;
        },

        // ... iconFor and formatSize (same as before) ...
        iconFor(filename) {
            const name = (filename || '').toLowerCase().trim();
            const dot = name.lastIndexOf('.');
            const ext = dot >= 0 ? name.slice(dot + 1) : '';

            if (!ext) return 'file';
            if (['mp3','wav','flac','aac','ogg','m4a'].includes(ext)) return 'music';
            if (['mp4','mov','mkv','avi','webm'].includes(ext)) return 'video';
            if (['jpg','jpeg','png','gif','bmp','webp','svg','tiff'].includes(ext)) return 'image';
            if (['zip','rar','7z','tar','gz','bz2'].includes(ext)) return 'archive';
            if (['go','ts','tsx','js','jsx','py','rb','php','rs','java','cs','cpp','c','sh','yml','yaml','json','toml','xml','html','css','scss','md'].includes(ext)) return 'code';
            if (ext === 'pdf') return 'pdf';
            if (['doc','docx'].includes(ext)) return 'doc';
            if (['xls','xlsx','csv'].includes(ext)) return 'sheet';
            if (['ppt','pptx'].includes(ext)) return 'slides';
            if (['txt','log'].includes(ext)) return 'text';
            if (['ttf','otf','woff','woff2'].includes(ext)) return 'font';
            return 'file';
        },

        formatSize(bytes) {
            if (bytes < 1024) return bytes + ' B';
            if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';
            if (bytes < 1024 * 1024 * 1024) return (bytes / (1024 * 1024)).toFixed(1) + ' MB';
            return (bytes / (1024 * 1024 * 1024)).toFixed(1) + ' GB';
        }
    }
}