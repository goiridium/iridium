// Lightweight Alpine component for individual nav links.
// Reads its URL from data-nav-url and provides CSP-safe reactive bindings
// for aria-current and click handling.
export default () => ({
    url: '',

    init() {
        this.url = this.$el.dataset.navUrl || '';
    },

    // Computed: is this link the current page? Bound to :aria-current, so it
    // updates reactively when the nav store's path changes.
    get currentPage() {
        return Alpine.store('nav').isCurrentPath(this.url) ? 'page' : null;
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
