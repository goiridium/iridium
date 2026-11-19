import { announcePopoverOpen, closeAllPopovers, createPopoverPointerDistanceCloser, isDifferentPopover, swapReplacesAny } from '../utils/popovers.js';
import { motionIsDisabled } from '../utils/motion.js';

const MENU_LEAVE_DURATION = 100;

export default () => ({
    dropdownOpen: false,
    menuRendered: false,
    openRequestId: 0,
    menuId: '',
    pointerDistanceCloser: null,
    renderTimer: null,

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
            const requestId = ++this.openRequestId;
            announcePopoverOpen({ id: this.menuId, type: 'menu', origin: this.$el });
            this.clearMenuRemovalTimer();
            this.menuRendered = true;
            this.$nextTick(() => {
                if (requestId === this.openRequestId && this.menuRendered) this.dropdownOpen = true;
            });
            this.$nextTick(() => {
                this.processMenuContent();
                this.pointerDistanceCloser?.start();
            });
        }
    },

    closeMenu() {
        this.openRequestId++;
        this.dropdownOpen = false;
        this.pointerDistanceCloser?.stop();
        this.scheduleMenuRemoval();
    },

    scheduleMenuRemoval() {
        if (!this.menuRendered) return;
        this.clearMenuRemovalTimer();
        this.renderTimer = setTimeout(() => {
            if (!this.dropdownOpen) this.menuRendered = false;
            this.renderTimer = null;
        }, motionIsDisabled() ? 0 : MENU_LEAVE_DURATION);
    },

    clearMenuRemovalTimer() {
        if (this.renderTimer === null) return;
        clearTimeout(this.renderTimer);
        this.renderTimer = null;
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
        const action = event.detail?.ctx?.sourceElement;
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

    // Close only when a swap replaces this menu, such as a table refresh
    // around a row's menu or a page change. Swaps elsewhere, like a live
    // dashboard widget's poll, leave an open menu alone.
    closeWhenSwapReplacesMenu(event) {
        if (!this.dropdownOpen) return;
        if (swapReplacesAny(event, [this.$el, this.$refs?.menuPopover])) this.closeMenu();
    },

    closeWhenAnotherPopoverOpens(event) {
        if (!this.dropdownOpen) return;
        if (isDifferentPopover(event, this.menuId)) {
            this.closeMenu();
        }
    },

    destroy() {
        this.pointerDistanceCloser?.stop();
        this.clearMenuRemovalTimer();
    },
});
