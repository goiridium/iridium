export default () => ({
    parentUrl: '',
    subUrls: [],
    flyoutName: '',

    init() {
        // Read all config from data attributes on the x-data element (CSP-safe)
        this.parentUrl = this.$el.dataset.menuUrl || '';
        this.subUrls = JSON.parse(this.$el.dataset.subUrls || '[]');
        this.flyoutName = this.$el.dataset.flyoutName || '';
    },

    // Computed: is the parent link the current page?
    get currentPage() {
        return Alpine.store('nav').isCurrentPath(this.parentUrl) ? 'page' : null;
    },

    // Computed: does any child link match the current path?
    get activeChildAttr() {
        const nav = Alpine.store('nav');
        const cur = nav.normalize(nav.path || location.pathname);
        console.log("nav", nav)
        console.log("cur", cur)
        return this.subUrls.map(u => nav.normalize(u)).includes(cur) ? 'true' : null;
    },

    // Computed: flyout visibility classes (replaces inline object literal)
    get flyoutClass() {
        return Alpine.store('nav').isFlyoutOpen(this.flyoutName)
            ? 'opacity-100 visible pointer-events-auto'
            : '';
    },

    // Event handlers (CSP-safe: no arguments from template)
    openFlyout() {
        Alpine.store('nav').openFlyoutFor(this.flyoutName);
    },

    scheduleFlyoutClose() {
        Alpine.store('nav').scheduleFlyoutClose();
    },

    clearFlyoutClose() {
        Alpine.store('nav').clearFlyoutClose();
    },

    closeFlyout() {
        Alpine.store('nav').closeFlyout();
    },

    handleClick() {
        // Only update the nav path for direct links, not collapsible group headers.
        // Group headers have sub-URLs and expand/collapse without navigating.
        if (this.subUrls.length === 0) {
            Alpine.store('nav').setPath(this.parentUrl);
        }
        if (Alpine.store('pageDim').isMobile()) {
            window.dispatchEvent(new CustomEvent('iridium:nav-link-click'));
        }
    }
})
