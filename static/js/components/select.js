export const select = () => ({
    id: '',
    keys: [],
    values: [],
    optionKeys: [],
    optionValues: [],
    multiple: false,
    name: '',
    searchingRemote: false,
    nullableSingle: true,
    search: '',
    open: false,
    _remoteTimer: null,

    init() {
        const raw = this.$el.dataset.selectConfig;
        if (raw) {
            try {
                const config = JSON.parse(raw);
                this.id = config.id || '';
                this.keys = config.keys || [];
                this.values = config.values || [];
                this.optionKeys = config.optionKeys || [];
                this.optionValues = config.optionValues || [];
                this.multiple = config.multiple || false;
                this.name = config.name || '';
                this.searchingRemote = config.searchingRemote || false;
                this.nullableSingle = config.nullableSingle !== undefined ? config.nullableSingle : true;
            } catch { /* ignore parse errors */ }
        }

        if (this.keys && this.keys[0] === "") {
            this.keys = [];
        }
        if (this.values && this.values[0] === "") {
            this.values = [];
        }


        this.$watch('keys', (value) => {
            this.$nextTick(() => {
                this.triggerLiveSearch();
            });
        });
        this.listenForExternalClear()
    },
    selectOption(key, value) {
        if (this.optionSelected(key)) {
            this.removeOption(key)
            return
        }

        if (this.multiple) {
            if (!this.keys.includes(key)) {
                this.keys.push(key);
                this.values.push(value);
            }
        } else {
            this.keys = [key];
            this.values = [value];
            this.closeDropdown();
        }
    },
    optionSelected(key) {
        return this.keys.includes(key);
    },
    optionHidden(key, value) {
        return !value ||
            !(value.toLowerCase().includes(this.search.toLowerCase()) || this.search == '') ;
    },
    get allHidden() {
        if (this.searchingRemote) return false;
        return this.optionKeys.every((k, i) => this.optionHidden(k, this.optionValues[i]));
    },
    removeOption(key) {
        const index = this.keys.indexOf(key);
        if (index > -1) {
            this.keys.splice(index, 1);
            this.values.splice(index, 1);
        }
    },
    removeAllOptions() {
        this.keys = [];
        this.values = [];
    },
    triggerLiveSearch() {
        if (this.$refs.hiddenInput) {
            htmx.trigger(this.$refs.hiddenInput, 'change');
        }
    },
    listenForExternalClear() {
        window.addEventListener('table-filter:clear', (e) => {
            if (e.detail.name === this.name) {
                this.removeAllOptions();
            }
        });
    },
    bindPagination() {
        this.$watch('keys', (value) => {
            this.$dispatch('table-pagination:change', { perPage: value[0] });
        });
    },
    scheduleRemoteSearch(event) {
        clearTimeout(this._remoteTimer);
        this._remoteTimer = setTimeout(() => {
            document.dispatchEvent(
                new CustomEvent('iridium-search-' + this.id)
            );
        }, 300);
    },

    toggleOpen() {
        this.open = !this.open;
        if (this.open) {
            this.$dispatch('iridium:select-opened', { id: this.id });
            window.dispatchEvent(new CustomEvent('modalfilter', { detail: { id: this.id } }));
        } else {
            this.notifySelectClosed();
        }
    },
    closeDropdown() {
        if (!this.open) return;
        this.open = false;
        this.notifySelectClosed();
    },

    notifySelectClosed() {
        window.dispatchEvent(new CustomEvent('modalfilter-close', { detail: { id: this.id } }));
    },

    destroy() {
        if (this.open) this.notifySelectClosed();
    },

    closeWhenAnotherSelectOpens(event) {
        if (!event.detail || event.detail.id !== this.id) {
            this.closeDropdown();
        }
    },

    selectOptionFromEvent(event) {
        const el = event.currentTarget;
        const key = el.dataset.optionKey;
        const value = el.dataset.optionValue;
        if (key !== undefined) this.selectOption(key, value);
    },

    isOptionHidden(el) {
        const key = el.dataset.optionKey;
        const value = el.dataset.optionValue;
        return this.optionHidden(key, value);
    },

    isOptionSelected(el) {
        const key = el.dataset.optionKey;
        return this.optionSelected(key);
    },
})
