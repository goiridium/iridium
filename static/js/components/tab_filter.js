// Lightweight Alpine sub-component for tab filter buttons.
// Nested inside global_table, accesses parent's filters/setFilter via scope chain.
// Reads filter name, key, and default from data attributes (CSP-safe).
export default () => ({
    filterName: '',
    filterKey: '',
    defaultKey: '',
    multiple: false,

    init() {
        this.filterName = this.$el.dataset.filterName || '';
        this.filterKey = this.$el.dataset.filterKey || '';
        this.defaultKey = this.$el.dataset.defaultKey || '';
        this.multiple = this.$el.dataset.multiple === 'true';

        // Auto-initialize the default filter if no filter is set yet for this name
        if (this.filterKey === this.defaultKey && !this.filters[this.filterName]) {
            this.setFilter(this.filterName, this.multiple ? [this.defaultKey] : this.defaultKey);
        }

        this.$el.addEventListener('click', () => this.activate());
    },

    get isSelected() {
        const current = this.filters[this.filterName];
        if (this.multiple) {
            return Array.isArray(current) ? current.includes(this.filterKey) : current === this.filterKey;
        }
        return current === this.filterKey;
    },

    activate() {
        if (this.multiple) {
            const current = this.filters[this.filterName];
            const selected = Array.isArray(current) ? [...current] : (current ? [current] : []);
            const next = this.isSelected
                ? selected.filter(key => key !== this.filterKey)
                : [...selected, this.filterKey];
            this.setFilter(this.filterName, next);
            return;
        }
        if (this.isSelected) {
            this.clearFilter(this.filterName);
            return;
        }
        this.setFilter(this.filterName, this.filterKey);
    },
});
