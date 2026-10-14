// Lightweight Alpine sub-component for per-row selection checkboxes.
// Nested inside global_table, accesses parent's isRowSelected/toggleRowSelection via scope chain.
// Reads its row ID from data-row-id (CSP-safe).
export default () => ({
    get rowId() {
        // A morph can reuse this component for a different record.
        return this.$el.closest('[data-row-id]')?.dataset.rowId || '';
    },

    get rowSelected() {
        return this.isRowSelected(this.rowId);
    },

    toggleRow() {
        this.toggleRowSelection(this.rowId);
    },
})
