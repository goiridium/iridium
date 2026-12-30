export default () => ({
    init() {
        // A phone's drawer lies over the page. It closes for a link, and for a
        // modal, which would open behind it.
        const closeDrawer = () => {
            if (Alpine.store('pageDim').isMobile()) {
                this.sidebarState = 'hidden';
            }
        };
        window.addEventListener('iridium:nav-link-click', closeDrawer);
        window.addEventListener('iridium:modal-opened', closeDrawer);

        // The left and top link sections are x-if templates, so switching
        // orientation (or crossing the mobile breakpoint in top mode) clones
        // fresh links that HTMX has never seen. Without processing they are
        // plain anchors and a click does a full page load instead of a swap.
        this.$watch('showTopContent', () => this.$nextTick(() => this.processNavLinks()));
    },

    processNavLinks() {
        if (this.$el?.isConnected) window.htmx?.process(this.$el);
    },
})
