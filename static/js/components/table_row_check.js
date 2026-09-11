// Lightweight Alpine sub-component for per-row selection checkboxes.
// Nested inside global_table, accesses parent's isRowSelected/toggleRowSelection via scope chain.
// Reads its row ID from data-row-id (CSP-safe).
export default () => ({
    rowId: '',

    init() {
        this.rowId = this.$el.dataset.rowId || '';
    },

    // Selection is owned by the parent table; only the row identity is local state.
    toJSON() {
        return { rowId: this.rowId };
    },

    get rowSelected() {
        return this.isRowSelected(this.rowId);
    },

    toggleRow() {
        this.toggleRowSelection(this.rowId);
    },
})
