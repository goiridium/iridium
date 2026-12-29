import { reloadForNewBuild } from '../utils/build.js';

// Lightweight Alpine sub-component for individual toast items inside x-for.
// Nested inside global_notifications, accesses parent's burnToast/initToast via scope chain.
// CSP-safe: all bindings use computed getters instead of inline expressions.
export default () => ({
    toastHovered: false,
    swipePointerId: null,
    swipeStartX: 0,
    swipeStartY: 0,
    swipeDeltaX: 0,
    swipeAxis: '',

    init() {
        // toast is available via the x-for scope chain
        if (this.toast) {
            this.initToast(this.toast);
        }
    },

    // An error interrupts a screen reader. The rest wait for it to finish what
    // it is reading, as the list of toasts asks it to.
    get announcedAs() {
        return ['danger', 'error'].includes(this.toast?.type) ? 'alert' : null;
    },

    get paddingAttr() {
        return this.toast?.padHtml ? 'padded' : 'no-padding';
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

    reloadPage() { reloadForNewBuild(); },

    startSwipe(event) {
        if (!this.toast?.dismissable || event.pointerType === 'mouse') return;

        this.swipePointerId = event.pointerId;
        this.swipeStartX = event.clientX;
        this.swipeStartY = event.clientY;
        this.swipeDeltaX = 0;
        this.swipeAxis = '';
        try {
            event.currentTarget?.setPointerCapture?.(event.pointerId);
        } catch {
            // The pointer ended before capture (or was never a live one); the
            // gesture still completes from the events the toast receives.
        }
    },

    trackSwipe(event) {
        if (event.pointerId !== this.swipePointerId) return;

        const deltaX = event.clientX - this.swipeStartX;
        const deltaY = event.clientY - this.swipeStartY;
        if (!this.swipeAxis && Math.max(Math.abs(deltaX), Math.abs(deltaY)) >= 8) {
            this.swipeAxis = Math.abs(deltaX) > Math.abs(deltaY) ? 'horizontal' : 'vertical';
        }
        if (this.swipeAxis !== 'horizontal') return;

        event.preventDefault();
        this.swipeDeltaX = deltaX;
        const content = this.$el.firstElementChild;
        if (!content) return;

        const width = Math.max(content.offsetWidth || 1, 1);
        content.style.transform = `translateX(${deltaX}px)`;
        content.style.opacity = String(Math.max(0.25, 1 - Math.abs(deltaX) / width));
    },

    finishSwipe(event) {
        if (event.pointerId !== this.swipePointerId) return;

        const content = this.$el.firstElementChild;
        const width = Math.max(content?.offsetWidth || 0, 1);
        const shouldDismiss = this.swipeAxis === 'horizontal'
            && Math.abs(this.swipeDeltaX) >= Math.min(96, width * 0.28);
        const direction = this.swipeDeltaX < 0 ? 'left' : 'right';

        this.resetSwipe();
        if (shouldDismiss && this.toast) {
            this.burnToast(this.toast.id, { direction });
            return;
        }
        this.restoreSwipePosition(content);
    },

    cancelSwipe(event) {
        if (event.pointerId !== this.swipePointerId) return;
        const content = this.$el.firstElementChild;
        this.resetSwipe();
        this.restoreSwipePosition(content);
    },

    resetSwipe() {
        this.swipePointerId = null;
        this.swipeDeltaX = 0;
        this.swipeAxis = '';
    },

    restoreSwipePosition(content) {
        if (!content) return;

        content.style.transition = 'transform 160ms ease-out, opacity 160ms ease-out';
        content.style.transform = '';
        content.style.opacity = '';
        setTimeout(() => {
            content.style.transition = '';
        }, 160);
    },

    shiftDismiss(event) {
        if (this.toast?.dismissable) {
            this.burnToast(this.toast.id);
        }
    },
})
