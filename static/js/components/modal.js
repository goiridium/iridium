import { closeAllPopovers } from '../utils/popovers.js';

// Global modal Alpine component.
// Opens for requests targeting #modal-content while retaining the
// `open-modal` / `close-modal` events for client-driven modals.
export default () => ({
    open: false,
    sizeClass: '',

    init() {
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
            if (event.target?.id !== 'modal-content') return;

            const modalForm = event.target.querySelector('[data-form-modal]');
            if (modalForm) {
                const size = modalForm.dataset.modalSize || '';
                this.sizeClass = size ? `ir-modal-size-${size}` : '';
                this.open = true;
            } else if (!this.open) {
                return;
            }

            this.scrollToTop();
            this.focusFirstFormControl();
        });
    },

    handleOpen(event) {
        const url = event?.detail?.url;
        const size = event?.detail?.size || '';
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
        this.sizeClass = '';

        // Modal content is transient. Unmount it so Alpine destroys component
        // listeners and a closed form cannot keep receiving SSE events.
        document.getElementById('modal-content')?.replaceChildren();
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
