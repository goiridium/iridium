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
            e.preventDefault();
            e.stopPropagation();
            this.close();
        }, true /* capture */);

        document.body.addEventListener('iridium:modal-close', () => {
            if (!this.open) return;
            this.close();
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
        }
    },

    handleClose() {
        this.open = false;
        // Reset size so the next open doesn't inherit the previous one.
        this.sizeClass = '';
    },

    close() {
        this.handleClose();
    },

    handleClickOutside(event) {
        // Flatpickr appends its calendar to the document body, outside the modal.
        // Selecting a date is still part of the modal interaction.
        if (event.target.closest?.('.flatpickr-calendar')) return;
        this.close();
    },
});
