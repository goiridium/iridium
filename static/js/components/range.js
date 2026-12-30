export const range = () => ({
    inputElement: null,
    val: '',

    init() {
        this.inputElement = this.$refs.input || null;
        this.syncFromDOM();
    },

    // HTMX morphs preserve Alpine state, while the range input's value can be
    // updated by the form-state coordinator. Read the live DOM value so the
    // adjacent display cannot lag behind the control after a response.
    syncFromDOM() {
        const input = this.inputElement || this.$refs.input;
        if (!input || this.val === input.value) return;
        this.val = input.value;
    },

    // A range input ignores readonly, so a read-only one moved with the mouse
    // and the arrow keys, and the server refused the save as a change to a
    // locked field. It goes back to its value before the move is sent.
    holdIfReadOnly(event) {
        const input = this.inputElement || this.$refs.input;
        if (!input?.hasAttribute('readonly')) return;
        event.stopPropagation();
        input.value = this.val;
    },
});
