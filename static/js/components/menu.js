export default () => ({
    dropdownOpen: false,
    menuId: '',

    init() {
        this.menuId = Math.random().toString(36).slice(2);
    },

    toggleMenu() {
        this.dropdownOpen = !this.dropdownOpen;

        if (this.dropdownOpen) {
            this.$dispatch('iridium:menu-opened', { id: this.menuId });
            this.$nextTick(() => this.processMenuContent());
        }
    },

    closeMenu() {
        this.dropdownOpen = false;
    },

    closeAfterAction() {
        setTimeout(() => {
            window.dispatchEvent(new CustomEvent('iridium:menu-opened'));
        }, 0);
    },

    processMenuContent() {
        if (window.htmx && this.$refs.menuPopover) {
            window.htmx.process(this.$refs.menuPopover);
        }
    },

    closeWhenAnotherMenuOpens(event) {
        if (!event.detail || event.detail.id !== this.menuId) {
            this.closeMenu();
        }
    },
});
