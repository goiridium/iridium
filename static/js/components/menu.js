import { announcePopoverOpen, closeAllPopovers, createPopoverPointerDistanceCloser, isDifferentPopover, swapReplacesAny } from '../utils/popovers.js';
import { motionIsDisabled } from '../utils/motion.js';
import { focusMenuItem, handleMenuKeydown, menuTrigger, openingKey } from '../utils/menu_keys.js';
import { shortcutItem } from '../utils/shortcut.js';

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

    // The id of the trigger, which names a menu without a title.
    get menuTriggerId() {
        return `menu-trigger-${this.menuId}`;
    },

    // A click from the keyboard (Enter or Space on the trigger) opens the
    // menu at its first item.
    toggleMenu(event) {
        if (this.dropdownOpen) {
            this.closeMenu();
        } else {
            this.openMenu(event?.detail === 0 ? 'first' : '');
        }
    },

    // openMenu opens the menu, focusing its first or last item when asked, or
    // opening the submenu of a trigger in it.
    openMenu(focusItem = '') {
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
            if (focusItem) {
                focusMenuItem(() => this.$refs.menuPopover, focusItem,
                    () => requestId === this.openRequestId && this.dropdownOpen);
            }
        });
    },

    // The arrow keys on the trigger open the menu at its first or last item.
    onTriggerKeydown(event) {
        const item = openingKey(event);
        if (!item) return;
        event.preventDefault();
        if (this.dropdownOpen) {
            focusMenuItem(() => this.$refs.menuPopover, item, () => this.dropdownOpen);
        } else {
            this.openMenu(item);
        }
    },

    onMenuKeydown(event) {
        handleMenuKeydown(event, this.$refs.menuPopover, menuTrigger(this.$refs.button), () => this.closeMenu(false));
    },

    // A menu that closes with focus inside it gives focus back to its
    // trigger, unless the focus is about to go elsewhere.
    closeMenu(returnFocus = true) {
        const hadFocus = Boolean(this.$refs?.menuPopover?.contains?.(globalThis.document?.activeElement));
        this.openRequestId++;
        this.dropdownOpen = false;
        this.pointerDistanceCloser?.stop();
        this.scheduleMenuRemoval();
        if (hadFocus && returnFocus) menuTrigger(this.$refs?.button)?.focus();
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

    // Runs the item whose shortcut was pressed, which the trigger answers for
    // with the menu open or shut. A shut menu opens to show an item's submenu.
    // For any other item it is rendered unseen, and stays until the item is
    // done, as an open one does.
    runItemShortcut(event) {
        this.clearMenuRemovalTimer();
        this.menuRendered = true;
        this.$nextTick(() => {
            this.processMenuContent();
            const item = shortcutItem(this.$refs.menuPopover, event);
            if (item?.closest('[data-submenu-trigger]') && !this.dropdownOpen) {
                this.openMenu(item);
                return;
            }
            item?.click();
            if (!this.dropdownOpen && !this.actionUsesHtmx(item)) this.scheduleMenuRemoval();
        });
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
            event.preventDefault();
        }
    },

    destroy() {
        this.pointerDistanceCloser?.stop();
        this.clearMenuRemovalTimer();
    },
});
