export default () => ({
    slideOverOpen: false,

    openPanel() {
        if (this.slideOverOpen) return;
        this.slideOverOpen = true;
        this.$nextTick(() => {
            document.body.dispatchEvent(new CustomEvent('persisted-notifications-opened'));
        });
    },

    closePanel() {
        this.slideOverOpen = false;
    },

    handleEscape(event) {
        if (!this.slideOverOpen) return;
        event.preventDefault();
        event.stopImmediatePropagation();
        this.closePanel();
    },
});
