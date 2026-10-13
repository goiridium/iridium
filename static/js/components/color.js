// The colour field's label shows its input's value. A morph keeps this
// component's state while the input's value changes under it (a live update
// that sets the colour, form state restoring a value), so, as global_range
// does, the label reads the input's value when the component starts and after
// each morph.
//
// A colour input always holds a colour, so an empty field renders its input
// without a name: it posts nothing, which the server reads as no colour.
// Picking a colour gives the input its name back (data-name), and clear takes
// it away again.
export const color = () => ({
    inputElement: null,
    val: '',

    init() {
        this.inputElement = this.$refs.input || null;
        this.syncFromDOM();
    },

    input() {
        return this.inputElement || this.$refs.input || null;
    },

    syncFromDOM() {
        const input = this.input();
        if (!input) return;
        const value = input.hasAttribute('name') ? input.value : '';
        if (this.val !== value) this.val = value;
    },

    pick() {
        const input = this.input();
        if (!input) return;
        if (!input.hasAttribute('name') && input.dataset.name) input.setAttribute('name', input.dataset.name);
        this.val = input.value;
    },

    // Clearing posts the field as empty: a live field updates, as it does
    // when a colour is picked.
    clear() {
        const input = this.input();
        if (!input || !input.hasAttribute('name')) return;
        input.removeAttribute('name');
        this.val = '';
        input.dispatchEvent(new Event('change', { bubbles: true }));
    },

    emptyAttr() {
        return this.val === '' ? '' : null;
    },

    // A colour input ignores readonly, so a read-only colour opened its
    // picker and took a colour the server then discarded. A click, which is
    // also how Enter and Space open the picker, does nothing on a read-only
    // one.
    blockIfReadOnly(event) {
        if (event?.target?.hasAttribute?.('readonly')) event.preventDefault();
    },
});
