export default() => ({
    open: false,

    init() {
        window.addEventListener('open-modal', this.handleOpen.bind(this));
        window.addEventListener('close-modal', this.handleClose.bind(this));
        window.addEventListener('keydown', (e) => {
            if (e.key === 'Escape') this.open = false;
        });


        document.addEventListener('click', (e) => {
            const modalBtn = e.target.closest('[data-modal-url]');
            if (modalBtn) {
                e.preventDefault();
                window.dispatchEvent(new CustomEvent('open-modal', {
                    detail: { url: modalBtn.getAttribute('data-modal-url') }
                }));
                return;
            }

            const dialogBtn = e.target.closest('[data-opens-dialog]');
            if (dialogBtn) {
                e.preventDefault();
                const dialog = document.getElementById(dialogBtn.getAttribute('data-opens-dialog'));
                if (dialog) dialog.showModal();
            }
        });
    },

    handleOpen(event) {
        const url = event?.detail?.url;

        if (url) {
            htmx.ajax('GET', url, {
                target: '#modal-content',
                swap: 'innerHTML'
            });
        }

        this.open = true;
    },

    handleClose() {
        this.open = false;
    },

    close() {
        this.open = false;
    }
});