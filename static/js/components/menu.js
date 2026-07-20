import { announcePopoverOpen, closeAllPopovers, createPopoverPointerDistanceCloser, isDifferentPopover } from '../utils/popovers.js';

export default () => ({
    dropdownOpen: false,
    menuId: '',
    pointerDistanceCloser: null,

    init() {
        this.menuId = Math.random().toString(36).slice(2);
        this.pointerDistanceCloser = createPopoverPointerDistanceCloser({
            getAnchor: () => this.$refs.button,
            getPopover: () => this.$refs.menuPopover,
            isOpen: () => this.dropdownOpen,
            close: () => this.closeMenu(),
        });
    },

    toggleMenu() {
        if (this.dropdownOpen) {
            this.closeMenu();
        } else {
            announcePopoverOpen({ id: this.menuId, type: 'menu', origin: this.$el });
            this.dropdownOpen = true;
            this.$nextTick(() => {
                this.processMenuContent();
                this.pointerDistanceCloser?.start();
            });
        }
    },

    closeMenu() {
        this.dropdownOpen = false;
        this.pointerDistanceCloser?.stop();
    },

    actionUsesHtmx(action) {
        return Boolean(action?.closest?.('[hx-get], [hx-post], [hx-put], [hx-patch], [hx-delete]'));
    },

    handleActionClick(event) {
        const action = event.target?.closest?.('a, button, [hx-get], [hx-post], [hx-put], [hx-patch], [hx-delete]');
        if (this.actionUsesHtmx(action)) {
            this.pointerDistanceCloser?.stop();
            return;
        }

        setTimeout(() => {
            closeAllPopovers('menu-action');
        }, 0);
    },

    handleActionRequestFinished(event) {
        const action = event.detail?.elt;
        if (!action || !this.$refs.menuPopover?.contains(action)) return;
        this.closeMenu();
    },

    handleConfirmationCancelled(event) {
        const action = event.detail?.elt;
        if (!action || !this.$refs.menuPopover?.contains(action)) return;
        this.closeMenu();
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

    destroy() {
        this.pointerDistanceCloser?.stop();
    },
});
