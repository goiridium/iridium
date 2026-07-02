import { announcePopoverOpen, closeAllPopovers, isDifferentPopover } from '../utils/popovers.js';

export default () => ({
    contextMenuId: Math.random().toString(36).slice(2),
    contextMenuOpen: false,
    contextMenuX: 0,
    contextMenuY: 0,
    closeDistance: 96,
    pointerMoveHandler: null,

    openRowContextMenu(event) {
        const padding = 8;
        this.contextMenuX = Math.max(padding, event.clientX + 2);
        this.contextMenuY = Math.max(padding, event.clientY + 2);
        announcePopoverOpen({ id: this.contextMenuId, type: 'context-menu', origin: this.$el });
        this.contextMenuOpen = true;
        this.watchPointerForContextMenuClose();

        this.$nextTick(() => {
            const menu = this.$refs.contextMenu;
            this.processContextMenuContent();
            const width = menu?.offsetWidth || 224;
            const height = menu?.offsetHeight || 160;

            this.contextMenuX = Math.min(this.contextMenuX, window.innerWidth - width - padding);
            this.contextMenuY = Math.min(this.contextMenuY, window.innerHeight - height - padding);
            this.contextMenuX = Math.max(padding, this.contextMenuX);
            this.contextMenuY = Math.max(padding, this.contextMenuY);
        });
    },

    closeRowContextMenu() {
        this.contextMenuOpen = false;
        this.stopWatchingPointerForContextMenuClose();
    },

    actionUsesHtmx(action) {
        return Boolean(action?.closest?.('[hx-get], [hx-post], [hx-put], [hx-patch], [hx-delete]'));
    },

    handleActionClick(event) {
        const action = event.target?.closest?.('a, button, [hx-get], [hx-post], [hx-put], [hx-patch], [hx-delete]');
        if (this.actionUsesHtmx(action)) {
            this.stopWatchingPointerForContextMenuClose();
            return;
        }

        setTimeout(() => {
            closeAllPopovers('menu-action');
        }, 0);
    },

    handleActionRequestFinished(event) {
        const action = event.detail?.elt;
        if (!action || !this.$refs.contextMenu?.contains(action)) return;
        this.closeRowContextMenu();
    },

    handleConfirmationCancelled(event) {
        const action = event.detail?.elt;
        if (!action || !this.$refs.contextMenu?.contains(action)) return;
        this.closeRowContextMenu();
    },

    processContextMenuContent() {
        if (window.htmx && this.$refs.contextMenu) {
            window.htmx.process(this.$refs.contextMenu);
        }
    },

    closeWhenAnotherPopoverOpens(event) {
        if (!this.contextMenuOpen) return;
        if (isDifferentPopover(event, this.contextMenuId)) {
            this.closeRowContextMenu();
        }
    },

    watchPointerForContextMenuClose() {
        this.stopWatchingPointerForContextMenuClose();
        this.pointerMoveHandler = (event) => this.closeWhenPointerLeavesContext(event);
        window.addEventListener('pointermove', this.pointerMoveHandler, { passive: true });
    },

    stopWatchingPointerForContextMenuClose() {
        if (!this.pointerMoveHandler) return;
        window.removeEventListener('pointermove', this.pointerMoveHandler);
        this.pointerMoveHandler = null;
    },

    closeWhenPointerLeavesContext(event) {
        if (!this.contextMenuOpen) return;

        const menu = this.$refs.contextMenu;
        if (menu?.contains(event.target)) return;

        const targetRow = event.target.closest?.('tr[data-row-id]');
        if (targetRow && targetRow !== this.$el) {
            this.closeRowContextMenu();
            return;
        }

        if (!menu || this.isPointerNearMenu(event, menu)) return;
        this.closeRowContextMenu();
    },

    isPointerNearMenu(event, menu) {
        const rect = menu.getBoundingClientRect();
        return event.clientX >= rect.left - this.closeDistance
            && event.clientX <= rect.right + this.closeDistance
            && event.clientY >= rect.top - this.closeDistance
            && event.clientY <= rect.bottom + this.closeDistance;
    },

    destroy() {
        this.stopWatchingPointerForContextMenuClose();
    },
});
