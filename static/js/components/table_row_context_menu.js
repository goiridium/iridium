export default () => ({
    contextMenuOpen: false,
    contextMenuX: 0,
    contextMenuY: 0,

    openRowContextMenu(event) {
        const padding = 8;
        this.contextMenuX = Math.max(padding, event.clientX + 2);
        this.contextMenuY = Math.max(padding, event.clientY + 2);
        this.contextMenuOpen = true;

        this.$nextTick(() => {
            const menu = this.$refs.contextMenu;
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
    },
});
