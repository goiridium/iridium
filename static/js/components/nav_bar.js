export default () => ({
    init() {
        window.addEventListener('iridium:nav-link-click', () => {
            if (Alpine.store('pageDim').isMobile()) {
                this.sidebarState = 'hidden';
            }
        });

        // The left and top link sections are x-if templates, so switching
        // orientation (or crossing the mobile breakpoint in top mode) clones
        // fresh links that HTMX has never seen. Without processing they are
        // plain anchors and a click does a full page load instead of a swap.
        this.$watch('showTopContent', () => this.$nextTick(() => this.processNavLinks()));
    },

    processNavLinks() {
        if (this.$el?.isConnected) window.htmx?.process(this.$el);
    },

    handleTopbarWheel(event) {
        const section = event.currentTarget;
        if (section.scrollWidth <= section.clientWidth || Math.abs(event.deltaY) <= Math.abs(event.deltaX)) {
            return;
        }

        section.scrollLeft += event.deltaY;
        event.preventDefault();
    },
})
