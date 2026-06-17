// Lightweight Alpine sub-component for tab filter buttons.
// Nested inside global_table, accesses parent's filters/setFilter via scope chain.
// Reads filter name, key, and default from data attributes (CSP-safe).
export default () => ({
    filterName: '',
    filterKey: '',
    defaultKey: '',

    init() {
        this.filterName = this.$el.dataset.filterName || '';
        this.filterKey = this.$el.dataset.filterKey || '';
        this.defaultKey = this.$el.dataset.defaultKey || '';

        // Auto-initialize the default filter if no filter is set yet for this name
        if (this.filterKey === this.defaultKey && !this.filters[this.filterName]) {
            this.setFilter(this.filterName, this.defaultKey);
        }

        this.$el.addEventListener('click', () => this.activate());
    },

    get isSelected() {
        const current = this.filters[this.filterName];
        return current === this.filterKey;
    },

    activate() {
        if (this.isSelected) {
            this.clearFilter(this.filterName);
            return;
        }
        this.setFilter(this.filterName, this.filterKey);
    },
});
