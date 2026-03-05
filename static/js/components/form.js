// The form data will keep track of the fields the user has touched.
// We can't rely on just afterStateUpdated chains to know what validation errors to display.
// If a user fails another field, then goes elsewhere to update another field, that validation error
// will disappear on the original field. This implicitly indicates there is no longer an error with that field, which is untrue.
export default (touchedFields = []) => ({
    touched: new Set(),

    markTouched(name) {
        if (!name) return;
        this.touched.add(name);
    },

    isTouched(name) {
        return this.touched.has(name);
    },

    init() {
        touchedFields.forEach(name => this.markTouched(name));

        this.$el.addEventListener('focusout', (e) => {
            const name = e.target.dataset?.name || e.target.name;
            this.markTouched(name);
        }, true);

        this.$el.addEventListener('change', (e) => {
            const name = e.target.dataset?.name || e.target.name;
            this.markTouched(name);
        }, true);

        // Listen for custom touched events (for components like date picker)
        this.$el.addEventListener('touched', (e) => {
            this.markTouched(e.detail?.name);
        }, true);
    },
    getTouchedFields() {
        return Array.from(this.touched).join(',');
    }
})