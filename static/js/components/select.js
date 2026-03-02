export const select = (config) => ({
    keys: config.keys || [],
    values: config.values || [],
    multiple: config.multiple || false,
    name: config.name,
    searchingRemote: config.searchingRemote || false,
    nullableSingle: config.nullableSingle || true,
    search: '',
    init() {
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
            this.open = false;
        }
    },
    optionSelected(key) {
        return this.keys.includes(key);
    },
    optionHidden(key, value) {
        return !(value.toLowerCase().includes(this.search.toLowerCase()) || this.search == '') ;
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
})