window.fileUpload = fileUpload;
function fileUpload(root) {
    // Read options from root dataset or fallback to props-like defaults if added later
    const ds = root.dataset || {};
    return {
        drag: false,
        errors: [],
        files: [],
        removedIds: [], // IDs of existing files to delete. These are remote files.
        showingList: false,
        // options
        multiple: (ds.multiple ?? (root.getAttribute('data-multiple') !== null)) ? true : false,
        accept: ds.accept ?? root.getAttribute('data-accept') ?? '',
        capture: (ds.capture ?? (root.getAttribute('data-capture') !== null)) ? true : false,
        maxSizeKB: parseInt(ds.maxSizeKb ?? ds.maxsizekb ?? '0', 10) || 0,
        maxFiles: parseInt(ds.maxFiles ?? ds.maxfiles ?? '0', 10) || 0,

        init() {
            // 1. Load existing files from data attribute
            if (ds.initial) {
                try {
                    const initial = JSON.parse(ds.initial);
                    // We mark them as 'existing' so we know not to try and read them as File objects later
                    this.files = initial.map(f => ({ ...f, isExisting: true }));

                    // If we have files, show the list immediately
                    if (this.files.length > 0) {
                        this.showingList = true;
                    }
                } catch (e) {
                    console.error("Failed to parse initial files", e);
                }
            }
        },

        hintText() {
            const parts = [];
            if (this.accept) parts.push(this.accept);
            if (this.maxSizeKB > 0) parts.push('Max ' + this.maxSizeKB + ' KB');
            if (this.multiple && this.maxFiles > 0) parts.push('Up to ' + this.maxFiles + ' files');
            return parts.length ? parts.join(' • ') : 'Any file type';
        },
        setFileToInput(inputEl, file) {
            if (file.isExisting) return; // Existing files don't need to be re-uploaded.

            const dt = new DataTransfer();
            dt.items.add(file);
            inputEl.files = dt.files;
        },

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

        handleDrop(e) {
            this.drag = false;
            this.addFiles(e.dataTransfer.files);
        },

        addFiles(list) {
            this.errors = [];
            const incoming = Array.from(list || []);
            if (!incoming.length) return;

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
            for (const f of incoming) {
                if (!validateType(f)) {
                    this.errors.push(`${f.name} is not an accepted type.`);
                    continue;
                }
                if (this.maxSizeKB > 0 && f.size > this.maxSizeKB * 1024) {
                    this.errors.push(`${f.name} exceeds ${this.maxSizeKB} KB.`);
                    continue;
                }
                if (this.maxFiles > 0 && next.length >= this.maxFiles) {
                    this.errors.push(`You can only upload up to ${this.maxFiles} file(s).`);
                    break;
                }
                const dup = next.some(x => x.name === f.name && x.size === f.size && x.lastModified === f.lastModified);
                if (!dup){
                    f.isExisting = false;
                    next.push(f);
                }
            }
            this.files = next;
        },

        remove(idx) {
            const file = this.files[idx];

            // An `exisitng` files (meaning its remote) needs to be added the remove queue
            if (file.isExisting && file.id) {
                this.removedIds.push(file.id);
            }

            // If its a new file that hasn't been updated, we can just remove it locally.
            this.files.splice(idx, 1);
            if (this.files.length === 0) {
                this.showingList = false;
            }
        },

        clear() {
            this.files = [];
            this.errors = [];
            this.showingList = false;
            this.$refs.input.value = '';
        },

        formatSize(bytes) {
            if (bytes < 1024) return bytes + ' B';
            if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';
            if (bytes < 1024 * 1024 * 1024) return (bytes / (1024 * 1024)).toFixed(1) + ' MB';
            return (bytes / (1024 * 1024 * 1024)).toFixed(1) + ' GB';
        }
    }
}