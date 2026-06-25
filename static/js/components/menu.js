import { announcePopoverOpen, closeAllPopovers, isDifferentPopover } from '../utils/popovers.js';

export default () => ({
    dropdownOpen: false,
    menuId: '',

    init() {
        this.menuId = Math.random().toString(36).slice(2);
    },

    toggleMenu() {
        if (this.dropdownOpen) {
            this.closeMenu();
        } else {
            announcePopoverOpen({ id: this.menuId, type: 'menu', origin: this.$el });
            this.dropdownOpen = true;
            this.$nextTick(() => this.processMenuContent());
        }
    },

    closeMenu() {
        this.dropdownOpen = false;
    },

    closeAfterAction() {
        setTimeout(() => {
            closeAllPopovers('menu-action');
        }, 0);
    },

    processMenuContent() {
        if (window.htmx && this.$refs.menuPopover) {
            window.htmx.process(this.$refs.menuPopover);
        }
    },

    closeWhenAnotherPopoverOpens(event) {
        if (!this.dropdownOpen) return;
        if (isDifferentPopover(event, this.menuId)) {
            this.closeMenu();
        }
    },
});
