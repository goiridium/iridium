// The form data will keep track of the fields the user has touched.
// We can't rely on just afterStateUpdated chains to know what validation errors to display.
// If a user fails another field, then goes elsewhere to update another field, that validation error
// will disappear on the original field. This implicitly indicates there is no longer an error with that field, which is untrue.
export default () => ({
    touched: [], // Tracks names of fields user has interacted with.
    markTouched(name) {
        console.log("markTouched: ", name, " touched: ", this.touched, "")
        if (!name) return;
        if (!this.touched.includes(name)) {
            this.touched.push(name);
        }
    },
    init() {
        // true = use capture phase (same as .capture)
        this.$el.addEventListener('focusout', (e) => {
            this.markTouched(e.target.name);
        }, true);

        this.$el.addEventListener('change', (e) => {
            this.markTouched(e.target.name);
        }, true);
    }
})