// Lightweight Alpine component for individual nav links.
// Reads its URL from data-nav-url and provides CSP-safe reactive bindings
// for aria-current and click handling.
export default () => ({
    url: '',

    init() {
        this.url = this.$el.dataset.navUrl || '';
    },

    // Computed: is this link the current page? Bound to :aria-current, so it
    // updates reactively when the nav store's path changes. A resource with
    // one entry in the sidebar is current on its other pages too, such as its
    // create and record pages. isActiveBranch is nav_item's, around the link.
    get currentPage() {
        if (Alpine.store('nav').isCurrentPath(this.url)) return 'page';
        return this.isActiveBranch?.() ? 'true' : null;
    },

    handlePointerEnter() {
        // Moving onto another rail item dismisses the previous cascade. Links
        // inside a flyout keep their parent panels open while being explored.
        if (!this.$el.closest('[data-flyout]')) Alpine.store('nav').closeFlyout();
    },

    handleClick() {
        Alpine.store('nav').setPath(this.url);
        if (Alpine.store('pageDim').isMobile()) {
            window.dispatchEvent(new CustomEvent('iridium:nav-link-click'));
        }
    },
});
