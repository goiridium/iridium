// The colour field's label shows its input's value. A morph keeps this
// component's state while the input's value changes under it (a live update
// that sets the colour, form state restoring a value), so, as global_range
// does, the label reads the input's value when the component starts and after
// each morph.
export const color = () => ({
    inputElement: null,
    val: '',

    init() {
        this.inputElement = this.$refs.input || null;
        this.syncFromDOM();
    },

    syncFromDOM() {
        const input = this.inputElement || this.$refs.input;
        if (!input || this.val === input.value) return;
        this.val = input.value;
    },
});
