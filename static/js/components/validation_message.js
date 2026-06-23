export const validationMessage = () => ({
    init() {
        this.$nextTick(() => {
            this.$dispatch('iridium:validation-error-visible');
        });
    },
});

export const validationPopover = () => ({
    open: false,

    show() {
        this.open = true;
    },

    hide() {
        this.open = false;
    },
});

export function registerNativeValidationReveal() {
    if (window.__iridiumNativeValidationRevealRegistered) return;
    window.__iridiumNativeValidationRevealRegistered = true;

    document.addEventListener('invalid', (event) => {
        if (!(event.target instanceof Element)) return;
        event.target.dispatchEvent(new CustomEvent('iridium:validation-error-visible', {
            bubbles: true,
            composed: true,
            detail: { nativeValidation: true },
        }));
    }, true);
}
