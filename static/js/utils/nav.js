// stores/nav.js
export function registerNavStore(Alpine) {
    Alpine.store('nav', {
        path: location.pathname,
        // activeFlyoutPath is the URL of the deepest currently-hovered flyout
        // group. Because sub-page URLs are hierarchical (/a, /a/b, /a/b/c), a
        // flyout is "open" when its URL is an ancestor-or-self of this path,
        // which keeps the whole cascade open at once.
        activeFlyoutPath: '',
        _closeTimer: null,

        init() {
            window.addEventListener('popstate', () => { this.path = location.pathname; });
            document.body.addEventListener('htmx:afterRequest', () => { this.path = location.pathname; });
        },

        setPath(url) {
            this.path = url;
        },

        openFlyoutFor(flyoutPath) {
            clearTimeout(this._closeTimer);
            this.activeFlyoutPath = flyoutPath || '';
        },

        scheduleFlyoutClose() {
            this._closeTimer = setTimeout(() => {
                // Moving between cascading flyouts can briefly fire mouseleave
                // before the destination flyout sees mouseenter. If the pointer
                // is still inside the sidebar cascade, keep the current menu open.
                if (document.querySelector('[data-sidebar-item]:hover, [data-flyout]:hover')) {
                    return;
                }
                this.activeFlyoutPath = '';
            }, 200);
        },

        clearFlyoutClose() {
            clearTimeout(this._closeTimer);
        },

        closeFlyout() {
            this.activeFlyoutPath = '';
        },

        isFlyoutOpen(flyoutPath) {
            if (!flyoutPath) return false;
            const active = this.normalize(this.activeFlyoutPath);
            const self = this.normalize(flyoutPath);
            return active === self || active.startsWith(self + '/');
        },

        normalize(s) {
            return (s || '').replace(/\/+$/, '');
        },

        isCurrentPath(url) {
            return this.normalize(this.path || location.pathname) === this.normalize(url);
        }
    });
}
