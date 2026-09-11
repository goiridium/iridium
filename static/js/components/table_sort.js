// Lightweight Alpine sub-component for sortable table column headers.
// Nested inside global_table, accesses parent's sorts/toggleSort via scope chain.
// Reads its column name from data-sort-col (CSP-safe).
export default () => ({
    col: '',

    init() {
        this.col = this.$el.dataset.sortCol || '';
    },

    // Parent table methods are unavailable when this nested component is serialized alone.
    toJSON() {
        return { col: this.col };
    },

    get isAsc() {
        return this.getSortDirection(this.col) === 'asc';
    },

    get isDesc() {
        return this.getSortDirection(this.col) === 'desc';
    },

    get isNone() {
        return this.getSortDirection(this.col) === null;
    },

    toggle() {
        this.toggleSort(this.col);
    }
})
