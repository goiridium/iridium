import { closeAllPopovers } from '../utils/popovers.js';

// Global modal Alpine component.
// Listens for `open-modal` / `close-modal` on the window, manages the
// shared #modal-content target that HTMX swaps form HTML into.
export default () => ({
    open: false,
    sizeClass: '',

    init() {
        // window.addEventListener('open-modal', this.handleOpen.bind(this));
        // window.addEventListener('close-modal', this.handleClose.bind(this));

        window.addEventListener('keydown', (e) => {
            if (e.key !== 'Escape') return;
            if (!this.open) return;
            if (document.querySelector('[data-iridium-dialog][open]')) return;
            e.preventDefault();
            e.stopPropagation();
            this.close();
        }, true /* capture */);

        document.body.addEventListener('iridium:modal-close', () => {
            if (!this.open) return;
            this.close();
        });

        document.body.addEventListener('htmx:afterSwap', (event) => {
            if (!this.open || event.target?.id !== 'modal-content') return;
            this.scrollToTop();
            this.focusFirstFormControl();
        });

    //     document.addEventListener('click', (e) => {
    //         const modalBtn = e.target.closest('[data-modal-url]');
    //         if (modalBtn) {
    //             e.preventDefault();
    //             window.dispatchEvent(new CustomEvent('open-modal', {
    //                 detail: {
    //                     url: modalBtn.getAttribute('data-modal-url'),
    //                     size: modalBtn.getAttribute('data-modal-size') || '',
    //                 },
    //             }));
    //             return;
    //         }
    //
    //         const dialogBtn = e.target.closest('[data-opens-dialog]');
    //         if (dialogBtn) {
    //             e.preventDefault();
    //             const dialog = document.getElementById(dialogBtn.getAttribute('data-opens-dialog'));
    //             if (dialog) dialog.showModal();
    //         }
    //     });
    },

    handleOpen(event) {
        const url = event?.detail?.url;
        const size = event?.detail?.size || '';
        // Apply the size class BEFORE the htmx swap so the dialog renders
        // at the right width on its first paint - avoids a flash of the
        // default size before resizing.
        this.sizeClass = size ? `ir-modal-size-${size}` : '';

        if (url) {
            htmx.ajax('GET', url, {
                target: '#modal-content',
                swap: 'innerHTML',
            });
            this.open = true;
            this.$nextTick(() => this.scrollToTop());
        }
    },

    handleClose() {
        closeAllPopovers('modal-close');
        this.open = false;
        // Reset size so the next open doesn't inherit the previous one.
        this.sizeClass = '';
    },

    close() {
        this.handleClose();
    },

    focusFirstFormControl() {
        const content = document.getElementById('modal-content');
        if (!content) return;

        const selector = [
            'input:not([type="hidden"]):not([disabled])',
            'select:not([disabled])',
            'textarea:not([disabled])',
            '.ir-select-trigger:not([disabled])',
            '[tabindex]:not([tabindex="-1"])',
        ].join(',');

        window.requestAnimationFrame(() => {
            const firstControl = Array.from(content.querySelectorAll(selector))
                .find(el => el.offsetParent !== null && !el.closest('[aria-hidden="true"]'));
            firstControl?.focus({ preventScroll: true });
        });
    },

    scrollToTop() {
        window.requestAnimationFrame(() => {
            const content = document.getElementById('modal-content');
            const dialog = content?.closest('.ir-modal-dialog');

            dialog?.scrollTo({ top: 0, left: 0 });
            content?.scrollTo?.({ top: 0, left: 0 });
        });
    },

    handleClickOutside(event) {
        // Some field popovers are teleported to the document body.
        if (event.target.closest?.('.flatpickr-calendar, [data-popover], .ir-menu-popover, .ir-table-context-menu, [data-iridium-dialog]')) return;
        this.close();
    },
});
