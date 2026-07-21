// Lightweight Alpine sub-component for individual select options.
// Nested inside global_select, accesses parent's methods via scope chain.
// Reads key/value from data-option-key and data-option-value.
export default (initialKey = '', initialValue = '') => ({
    key: String(initialKey ?? ''),
    value: String(initialValue ?? ''),

    init() {
        if (!this.key) this.key = this.$el.dataset.optionKey || '';
        if (!this.value) this.value = this.$el.dataset.optionValue || '';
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
