// Lightweight Alpine component for individual nav links.
// Reads its URL from data-nav-url and provides CSP-safe reactive bindings
// for aria-current and click handling.
export default () => ({
    url: '',
    isCurrentPage: false,
    hasActiveChild: false,

    init() {
        this.url = this.$el.dataset.navUrl || '';
    },

    // Computed: is this link the current page?
    get currentPage() {
        return Alpine.store('nav').isCurrentPath(this.url) ? 'page' : null;
    },

    // Computed: does any child link match the current path?
    get activeChildAttr() {
        const nav = Alpine.store('nav');
        const cur = nav.normalize(nav.path || location.pathname);
        return this.subUrls.map(u => nav.normalize(u)).includes(cur) ? 'true' : null;
    },

    handleClick() {
        console.log("HELL!")
        Alpine.store('nav').setPath(this.url);
        if (Alpine.store('pageDim').isMobile()) {
            window.dispatchEvent(new CustomEvent('iridium:nav-link-click'));
        }
        this.isCurrentPage = this.currentPage() !== null
        this.hasActiveChild = this.activeChildAttr()
    }
})
