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
});
