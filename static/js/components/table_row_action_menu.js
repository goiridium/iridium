import { autoUpdate, computePosition, flip, offset, shift } from '@floating-ui/dom';
import { announcePopoverOpen, closeAllPopovers, createPopoverPointerDistanceCloser, isDifferentPopover, swapReplacesAny } from '../utils/popovers.js';
import { motionIsDisabled } from '../utils/motion.js';
import { focusMenuItem, handleMenuKeydown, menuTrigger, openingKey } from '../utils/menu_keys.js';
import { shortcutItem } from '../utils/shortcut.js';

const ROW_MENU_LEAVE_DURATION = 100;

// A Mac's Ctrl+click is a right click, but Safari still sends the click that
// ends it to a page with a menu of its own. That click would close the menu and
// open the row, so nothing here gets it. Other browsers send none: the wait
// for it ends when the mouse is next pressed.
function dropClickOfContextMenu(event) {
    if (event.button !== 0 || !event.ctrlKey) return;
    const stop = () => {
        window.removeEventListener('click', drop, { capture: true });
        window.removeEventListener('pointerdown', stop, { capture: true });
    };
    const drop = click => {
        // A click made by a key or a script has no count.
        if (!click.detail) return;
        stop();
        click.preventDefault();
        click.stopImmediatePropagation();
    };
    window.addEventListener('click', drop, { capture: true });
    window.addEventListener('pointerdown', stop, { capture: true });
}

export default () => ({
    menuId: Math.random().toString(36).slice(2),
    menuOpen: false,
    menuRendered: false,
    menuMode: '',
    menuX: 0,
    menuY: 0,
    pointerX: 0,
    pointerY: 0,
    menuAnchor: null,
    contextRow: null,
    menuPlacement: 'bottom',
    menuOffset: 0,
    pointerDistanceCloser: null,
    stopPositioning: null,
    openRequestId: 0,
    renderTimer: null,

    // The id of the row's trigger, which names a menu without a title.
    get menuTriggerId() {
        return `menu-trigger-${this.menuId}`;
    },

    // A click from the keyboard (Enter or Space on the trigger) opens the
    // menu at its first item.
    toggleAnchoredRowMenu(event) {
        const anchor = event.currentTarget;
        if (this.anchoredMenuOpen() && this.menuAnchor === anchor) {
            this.closeRowActionMenu();
            return;
        }
        this.openAnchoredRowMenu(anchor, event.detail === 0 ? 'first' : '');
    },

    openAnchoredRowMenu(anchor, focusItem = '') {
        this.menuAnchor = anchor;
        this.menuPlacement = this.normalizedPlacement(anchor.dataset.menuPosition);
        this.menuOffset = Number.parseInt(anchor.dataset.menuOffset, 10) || 0;
        const requestId = this.openRowActionMenu('anchored');
        if (focusItem) {
            this.$nextTick(() => focusMenuItem(() => this.$refs.rowActionMenu, focusItem,
                () => this.isCurrentOpenRequest(requestId, 'anchored')));
        }
    },

    // Whether the menu is open from its trigger, which says so.
    anchoredMenuOpen() {
        return this.menuOpen && this.menuMode === 'anchored';
    },

    // The arrow keys on the trigger open the menu at its first or last item.
    onRowMenuTriggerKeydown(event) {
        const item = openingKey(event);
        if (!item) return;
        event.preventDefault();
        const anchor = event.currentTarget;
        if (this.anchoredMenuOpen() && this.menuAnchor === anchor) {
            focusMenuItem(() => this.$refs.rowActionMenu, item, () => this.anchoredMenuOpen());
        } else {
            this.openAnchoredRowMenu(anchor, item);
        }
    },

    onRowMenuKeydown(event) {
        handleMenuKeydown(event, this.$refs.rowActionMenu, menuTrigger(this.menuAnchor),
            () => this.closeRowActionMenu(false));
    },

    openRowContextMenu(event) {
        dropClickOfContextMenu(event);
        this.menuAnchor = null;
        this.contextRow = event.currentTarget;
        // Not clamped yet: Alpine remembers $refs from their first use, so they
        // are left alone until the menu is in the page.
        this.menuX = this.pointerX = event.clientX + 2;
        this.menuY = this.pointerY = event.clientY + 2;
        this.openRowActionMenu('context');
    },

    openRowActionMenu(mode) {
        const requestId = ++this.openRequestId;
        this.clearRenderTimer();
        this.stopWatchingPointerForMenuClose();
        this.stopPositioning?.();
        this.stopPositioning = null;
        announcePopoverOpen({ id: this.menuId, type: mode === 'context' ? 'context-menu' : 'menu', origin: this.$el });
        this.menuMode = mode;
        this.menuRendered = true;

        this.$nextTick(() => {
            if (requestId === this.openRequestId && this.menuRendered) this.menuOpen = true;
        });

        this.$nextTick(async () => {
            if (!this.isCurrentOpenRequest(requestId, mode)) return;
            this.processMenuContent();
            if (mode === 'anchored') await this.updateAnchoredPosition();
            else this.clampContextPosition();

            // Position changes are reactive. Wait for the teleported menu to
            // publish its new rectangle before pointer-distance checks begin.
            await this.$nextTick();
            if (!this.isCurrentOpenRequest(requestId, mode)) return;
            if (mode === 'anchored') this.startAnchoredPositioning();
            else this.startContextPositioning();
            this.watchPointerForMenuClose();
        });
        return requestId;
    },

    isCurrentOpenRequest(requestId, mode) {
        return requestId === this.openRequestId && this.menuOpen && this.menuMode === mode;
    },

    // A menu that closes with focus inside it gives focus back to its
    // trigger, unless the focus is about to go elsewhere.
    closeRowActionMenu(returnFocus = true) {
        const hadFocus = Boolean(this.$refs?.rowActionMenu?.contains?.(globalThis.document?.activeElement));
        const trigger = menuTrigger(this.menuAnchor);
        this.openRequestId++;
        this.menuOpen = false;
        this.menuMode = '';
        this.menuAnchor = null;
        if (hadFocus && returnFocus) trigger?.focus();
        this.stopWatchingPointerForMenuClose();
        this.stopPositioning?.();
        this.stopPositioning = null;
        this.scheduleRenderRemoval();
    },

    scheduleRenderRemoval() {
        if (!this.menuRendered) return;
        this.clearRenderTimer();
        this.renderTimer = setTimeout(() => {
            if (!this.menuOpen) this.menuRendered = false;
            this.renderTimer = null;
        }, motionIsDisabled() ? 0 : ROW_MENU_LEAVE_DURATION);
    },

    clearRenderTimer() {
        if (this.renderTimer === null) return;
        clearTimeout(this.renderTimer);
        this.renderTimer = null;
    },

    normalizedPlacement(placement) {
        if (placement === 'start') return 'left-start';
        if (placement === 'end') return 'left-end';
        const valid = new Set([
            'top', 'top-start', 'top-end',
            'right', 'right-start', 'right-end',
            'bottom', 'bottom-start', 'bottom-end',
            'left', 'left-start', 'left-end',
        ]);
        return valid.has(placement) ? placement : 'bottom';
    },

    startAnchoredPositioning() {
        const anchor = this.menuAnchor;
        const menu = this.$refs.rowActionMenu;
        if (!anchor || !menu) return;

        this.stopPositioning?.();
        this.stopPositioning = autoUpdate(anchor, menu, () => this.updateAnchoredPosition());
    },

    // The menu has no size until its entrance shows it, and the window can be
    // resized while it is open: keep it inside the window each time.
    startContextPositioning() {
        const menu = this.$refs?.rowActionMenu;
        if (!menu) return;

        this.stopPositioning?.();
        const pointer = { getBoundingClientRect: () => new DOMRect(this.pointerX, this.pointerY, 0, 0) };
        this.stopPositioning = autoUpdate(pointer, menu, () => this.clampContextPosition());
    },

    async updateAnchoredPosition() {
        const anchor = this.menuAnchor;
        const menu = this.$refs.rowActionMenu;
        if (!anchor || !menu || this.menuMode !== 'anchored') return;

        const result = await computePosition(anchor, menu, {
            placement: this.menuPlacement,
            strategy: 'fixed',
            middleware: [
                offset(this.menuOffset),
                flip({ padding: 8 }),
                // A menu taller than the room on either side of its trigger
                // moves up or down to fit whole, over the trigger if it must,
                // as one opened at the pointer does.
                shift({ padding: 8, crossAxis: true }),
            ],
        });
        if (!this.menuOpen || this.menuMode !== 'anchored') return;
        this.menuX = result.x;
        this.menuY = result.y;
    },

    // An object binding sets left and top through the CSSOM. The CSP build of
    // Alpine can't evaluate a template literal written in the view.
    menuPositionStyle() {
        return { left: `${this.menuX}px`, top: `${this.menuY}px` };
    },

    // Puts the menu at the pointer, or as near as it fits whole. A menu taller
    // than the window starts at its top and scrolls.
    clampContextPosition() {
        const padding = 8;
        const menu = this.$refs.rowActionMenu;
        const width = menu?.offsetWidth || 0;
        const height = menu?.offsetHeight || 0;
        this.menuX = Math.max(padding, Math.min(this.pointerX, window.innerWidth - width - padding));
        this.menuY = Math.max(padding, Math.min(this.pointerY, window.innerHeight - height - padding));
    },

    actionUsesHtmx(action) {
        return Boolean(action?.closest?.('[hx-get], [hx-post], [hx-put], [hx-patch], [hx-delete]'));
    },

    handleActionClick(event) {
        const action = event.target?.closest?.('a, button, [hx-get], [hx-post], [hx-put], [hx-patch], [hx-delete]');
        if (this.actionUsesHtmx(action)) {
            this.stopWatchingPointerForMenuClose();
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
        const trigger = this.$el;
        this.clearRenderTimer();
        this.menuRendered = true;
        this.$nextTick(() => {
            this.processMenuContent();
            const item = shortcutItem(this.$refs.rowActionMenu, event);
            if (item?.closest('[data-submenu-trigger]') && !this.menuOpen) {
                this.openAnchoredRowMenu(trigger, item);
                return;
            }
            item?.click();
            if (!this.menuOpen && !this.actionUsesHtmx(item)) this.scheduleRenderRemoval();
        });
    },

    handleActionRequestFinished(event) {
        const action = event.detail?.ctx?.sourceElement;
        if (!action || !this.$refs.rowActionMenu?.contains(action)) return;
        this.closeRowActionMenu();
    },

    handleConfirmationCancelled(event) {
        const action = event.detail?.elt;
        if (!action || !this.$refs.rowActionMenu?.contains(action)) return;
        this.closeRowActionMenu();
    },

    processMenuContent() {
        if (window.htmx && this.$refs.rowActionMenu) {
            window.htmx.process(this.$refs.rowActionMenu);
        }
    },

    // Close only when a swap replaces this row or the menu, such as a table
    // refresh or a page change. Swaps elsewhere, like the notification bell's
    // count, leave an open menu alone. A swap whose targets can't be read
    // still closes it.
    closeWhenSwapReplacesMenu(event) {
        if (swapReplacesAny(event, [this.$el, this.$refs?.rowActionMenu])) this.closeRowActionMenu();
    },

    closeWhenAnotherPopoverOpens(event) {
        if (!this.menuOpen) return;
        if (isDifferentPopover(event, this.menuId)) {
            this.closeRowActionMenu();
            event.preventDefault();
        }
    },

    watchPointerForMenuClose() {
        if (!this.pointerDistanceCloser) {
            this.pointerDistanceCloser = createPopoverPointerDistanceCloser({
                getAnchor: () => this.menuAnchor ?? this.contextRow,
                getPopover: () => this.$refs.rowActionMenu,
                isOpen: () => this.menuOpen,
                close: () => this.closeRowActionMenu(),
            });
        }
        this.pointerDistanceCloser.start();
    },

    stopWatchingPointerForMenuClose() {
        this.pointerDistanceCloser?.stop();
    },

    destroy() {
        this.stopWatchingPointerForMenuClose();
        this.stopPositioning?.();
        this.clearRenderTimer();
    },
});
