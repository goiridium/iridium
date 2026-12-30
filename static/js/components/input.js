export const INPUT_VALUE_SYNC_EVENT = 'iridium:input-value-sync';

// What a page or a spreadsheet writes a minus with, beside the hyphen: dashes
// and the minus sign itself.
const MINUS = '\\u2010-\\u2015\\u2212\\uFE58\\uFE63\\uFF0D';
const LEADING_MINUS = new RegExp(`^([\\s\\p{Sc}(]*)[${MINUS}]`, 'u');
const EXPONENT_MINUS = new RegExp(`(\\de)[${MINUS}]`, 'iu');
const IN_BRACKETS = new RegExp(`^\\(([^()\\-${MINUS}]*\\d[^()\\-${MINUS}]*)\\)$`, 'u');

// typedNumber writes the minus of a number as a number box takes it, a hyphen:
// for a minus sign or a dash, and for the brackets an accountant puts round a
// negative number. The rest of the text stays as it is.
export function typedNumber(text) {
    return text
        .replace(IN_BRACKETS, '-$1')
        .replace(LEADING_MINUS, '$1-')
        .replace(EXPONENT_MINUS, '$1-');
}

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

    // A number box drops what it can't hold from pasted text: a minus sign or
    // the brackets of "(5)" too, which left 5. Text without either is left to
    // the browser.
    pasteNumber(event) {
        const input = this.getInput(event);
        const pasted = (event.clipboardData?.getData('text/plain') ?? '').trim();
        const number = typedNumber(pasted);
        if (!input || input.disabled || input.readOnly || number === pasted) return;

        // Written as if typed, it takes the place of what is selected, tells
        // the input's listeners, and can be undone.
        if (document.execCommand('insertText', false, number)) event.preventDefault();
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
