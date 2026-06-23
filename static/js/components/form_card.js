export default () => ({
    expanded: false,

    init() {
        this.expanded = this.$el.dataset.expanded === 'true';
    },

    toggle() {
        this.expanded = !this.expanded;
    },

    openFromValidationError() {
        this.expanded = true;
    },
});
