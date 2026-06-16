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

    closeWhenAnotherMenuOpens(event) {
        if (!event.detail || event.detail.id !== this.menuId) {
            this.closeMenu();
        }
    },
});
