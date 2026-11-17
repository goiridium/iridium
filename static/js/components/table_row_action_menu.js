import { autoUpdate, computePosition, flip, offset, shift } from '@floating-ui/dom';
import { announcePopoverOpen, closeAllPopovers, createPopoverPointerDistanceCloser, isDifferentPopover } from '../utils/popovers.js';
import { motionIsDisabled } from '../utils/motion.js';
import { createSubmenus } from '../utils/submenus.js';

const ROW_MENU_LEAVE_DURATION = 100;

export default () => ({
    menuId: Math.random().toString(36).slice(2),
    menuOpen: false,
    menuRendered: false,
    menuMode: '',
    menuX: 0,
    menuY: 0,
    menuAnchor: null,
    menuPlacement: 'bottom',
    menuOffset: 0,
    pointerDistanceCloser: null,
    stopPositioning: null,
    openRequestId: 0,
    renderTimer: null,
    submenus: null,

    toggleAnchoredRowMenu(event) {
        const anchor = event.currentTarget;
        if (this.menuOpen && this.menuMode === 'anchored' && this.menuAnchor === anchor) {
            this.closeRowActionMenu();
            return;
        }

        this.menuAnchor = anchor;
        this.menuPlacement = this.normalizedPlacement(anchor.dataset.menuPosition);
        this.menuOffset = Number.parseInt(anchor.dataset.menuOffset, 10) || 0;
        this.openRowActionMenu('anchored');
    },

    openRowContextMenu(event) {
        const padding = 8;
        this.menuAnchor = null;
        this.menuX = Math.max(padding, event.clientX + 2);
        this.menuY = Math.max(padding, event.clientY + 2);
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
            this.watchPointerForMenuClose();
        });
    },

    isCurrentOpenRequest(requestId, mode) {
        return requestId === this.openRequestId && this.menuOpen && this.menuMode === mode;
    },

    closeRowActionMenu() {
        this.openRequestId++;
        this.menuOpen = false;
        this.menuMode = '';
        this.menuAnchor = null;
        this.stopWatchingPointerForMenuClose();
        this.stopPositioning?.();
        this.stopPositioning = null;
        this.submenus?.closeAll();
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
                shift({ padding: 8 }),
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

    clampContextPosition() {
        const padding = 8;
        const menu = this.$refs.rowActionMenu;
        const width = menu?.offsetWidth || 224;
        const height = menu?.offsetHeight || 160;
        this.menuX = Math.max(padding, Math.min(this.menuX, window.innerWidth - width - padding));
        this.menuY = Math.max(padding, Math.min(this.menuY, window.innerHeight - height - padding));
    },

    actionUsesHtmx(action) {
        return Boolean(action?.closest?.('[hx-get], [hx-post], [hx-put], [hx-patch], [hx-delete]'));
    },

    handleActionClick(event) {
        const action = event.target?.closest?.('a, button, [hx-get], [hx-post], [hx-put], [hx-patch], [hx-delete]');
        // A submenu's trigger and back row only open and close the submenu.
        if (action?.matches?.('[data-submenu-trigger], [data-submenu-back]')) return;
        if (this.actionUsesHtmx(action)) {
            this.stopWatchingPointerForMenuClose();
            return;
        }

        setTimeout(() => {
            closeAllPopovers('menu-action');
        }, 0);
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
        this.submenus?.destroy();
        this.submenus = createSubmenus(this.$refs.rowActionMenu, {
            onItemClick: event => this.handleActionClick(event),
        });
    },

    // Close only when a swap replaces this row or the menu, such as a table
    // refresh or a page change. Swaps elsewhere, like the notification bell's
    // count, leave an open menu alone. A swap whose targets can't be read
    // still closes it.
    closeWhenSwapReplacesMenu(event) {
        const detail = event?.detail ?? {};
        const targets = (detail.tasks ?? []).map(task => task?.target).filter(Boolean);
        if (targets.length === 0 && detail.ctx?.target) targets.push(detail.ctx.target);
        const menu = this.$refs?.rowActionMenu;
        const replacesMenu = target => typeof target.contains !== 'function' ||
            target.contains(this.$el) || Boolean(menu && target.contains(menu));
        if (targets.length === 0 || targets.some(replacesMenu)) this.closeRowActionMenu();
    },

    closeWhenAnotherPopoverOpens(event) {
        if (!this.menuOpen) return;
        if (isDifferentPopover(event, this.menuId)) {
            this.closeRowActionMenu();
        }
    },

    watchPointerForMenuClose() {
        if (!this.pointerDistanceCloser) {
            this.pointerDistanceCloser = createPopoverPointerDistanceCloser({
                getAnchor: () => this.menuMode === 'anchored' ? this.menuAnchor : this.$el,
                getPopover: () => this.$refs.rowActionMenu,
                isOpen: () => this.menuOpen,
                close: () => this.closeRowActionMenu(),
                closeImmediately: event => {
                    if (this.menuMode !== 'context') return false;
                    const targetRow = event.target?.closest?.('tr[data-row-id]');
                    return Boolean(targetRow && targetRow !== this.$el);
                },
            });
        }
        this.pointerDistanceCloser.start();
    },

    stopWatchingPointerForMenuClose() {
        this.pointerDistanceCloser?.stop();
    },

    destroy() {
        this.submenus?.destroy();
        this.stopWatchingPointerForMenuClose();
        this.stopPositioning?.();
        this.clearRenderTimer();
    },
});
