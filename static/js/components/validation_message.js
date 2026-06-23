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
