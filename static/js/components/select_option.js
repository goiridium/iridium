// Lightweight Alpine sub-component for individual select options.
// Nested inside global_select, accesses parent's methods via scope chain.
// Those methods then run in the option's scope, where a name defined here
// hides the select's own, so the select keeps its state under other names.
// A server-rendered option reads its key and value from data-option-key and
// data-option-value; a client-rendered one receives them as arguments.
export default (initialKey = '', initialValue = '') => ({
    key: String(initialKey ?? ''),
    value: String(initialValue ?? ''),

    init() {
        if (!this.key) this.key = this.$el.dataset.optionKey || '';
        if (!this.value) this.value = this.$el.dataset.optionValue || '';
        // The select finds an option's key and label in these attributes (to
        // focus the chosen option, or the one typed), so every option carries
        // them, however it was rendered.
        this.$el.dataset.optionKey = this.key;
        this.$el.dataset.optionValue = this.value;
    },

    get selected() {
        return this.optionSelected(this.key);
    },

    get disabled() {
        return this.optionDisabled(this.key);
    },

    get visible() {
        return !this.optionHidden(this.key, this.value);
    },

    select(event = null) {
        if (this.disabled) return;
        this.selectOption(this.key, this.value, {
            restoreFocus: event?.type === 'keydown',
        });
    }
})
