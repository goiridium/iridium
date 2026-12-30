export default () => ({
    expanded: false,

    init() {
        this.expanded = this.$el.dataset.expanded === 'true';
    },

    toggle() {
        this.expanded = !this.expanded;
    },

    // Shift+click anywhere on the header but its arrow, which toggles by itself.
    toggleFromHeader(event) {
        if (!event.target.closest('[data-form-card-toggle]')) this.toggle();
    },

    openFromValidationError() {
        this.expanded = true;
    },
});
