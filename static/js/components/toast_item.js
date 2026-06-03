// Lightweight Alpine sub-component for individual toast items inside x-for.
// Nested inside global_notifications, accesses parent's burnToast/initToast via scope chain.
// CSP-safe: all bindings use computed getters instead of inline expressions.
export default () => ({
    toastHovered: false,

    init() {
        // toast is available via the x-for scope chain
        if (this.toast) {
            this.initToast(this.toast);
        }
    },

    get toastVisible() {
        return this.toast ? !this.toast.isRemoving : false;
    },

    get paddingAttr() {
        return this.toast?.padHtml ? 'padded' : 'no-padding';
    },

    get hasDescription() {
        return this.toast?.description ? 'true' : 'false';
    },

    get descriptionClass() {
        return this.toast?.type !== 'default' ? 'pl-5' : '';
    },

    get closeButtonClass() {
        const positioned = (!this.toast?.description && this.toast?.padHtml)
            ? 'ir-toast-close-centered'
            : 'ir-toast-close-top';
        const opacity = this.toastHovered ? 'opacity-100' : 'opacity-0';
        return `${positioned} ${opacity}`;
    },

    setToastHovered() { this.toastHovered = true; },
    clearToastHovered() { this.toastHovered = false; },

    dismiss() {
        if (this.toast) this.burnToast(this.toast.id);
    },

    shiftDismiss(event) {
        if (this.toast?.dismissable) {
            this.burnToast(this.toast.id);
        }
    },
})