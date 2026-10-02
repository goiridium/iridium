export const INPUT_VALUE_SYNC_EVENT = 'iridium:input-value-sync';

// global_input backs clearable input wrappers. It also owns password reveal
// state when a clearable password input needs both controls.
export default () => ({
    show: false,
    hasValue: false,
    // Declared so each input keeps its own: Alpine stores a property a
    // component never declared on the outermost component, shared by all.
    _rootEl: null,
    _update: null,

    init() {
        this._rootEl = this.$el;
        const input = this._rootEl.querySelector('input');
        if (!input || !this._rootEl.querySelector('[data-input-clear]')) return;

        this.syncValue();
        // Keep wrapper listeners for programmatic changes and custom sync
        // events. Direct input handlers in the template cover a morph that
        // reuses this Alpine state on a new wrapper element.
        this._update = event => this.syncValue(event);
        this._rootEl.addEventListener('input', this._update);
        this._rootEl.addEventListener('change', this._update);
        this._rootEl.addEventListener(INPUT_VALUE_SYNC_EVENT, this._update);

        // x-model and value bindings write the input value after this
        // component initializes.
        this.$nextTick(() => this.syncValue());

        // Follow those writes, which update the DOM without dispatching an
        // input event, such as restored or cleared table filters.
        const boundAttr = Array.from(input.attributes)
            .find(attr => attr.name === 'x-model' || attr.name.startsWith('x-model.') ||
                attr.name === ':value' || attr.name === 'x-bind:value');
        if (boundAttr?.value) {
            this.$watch(boundAttr.value, () => {
                this.$nextTick(() => this.syncValue());
            });
        }
    },

    getInput(event) {
        if (event?.target?.tagName === 'INPUT') return event.target;
        return this.$root?.querySelector('input') || this._rootEl?.querySelector('input');
    },

    syncValue(event) {
        const input = this.getInput(event);
        if (input) this.hasValue = input.value.length > 0;
    },

    clear() {
        const input = this.getInput();
        if (!input) return;
        if (input.disabled || input.readOnly) return;

        input.value = '';
        this.hasValue = false;
        input.dispatchEvent(new Event('input', { bubbles: true }));
        input.dispatchEvent(new Event('change', { bubbles: true }));
        input.focus();
    },

    destroy() {
        if (!this._rootEl || !this._update) return;
        this._rootEl.removeEventListener('input', this._update);
        this._rootEl.removeEventListener('change', this._update);
        this._rootEl.removeEventListener(INPUT_VALUE_SYNC_EVENT, this._update);
    },
});
