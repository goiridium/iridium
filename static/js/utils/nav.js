// stores/nav.js
export function registerNavStore(Alpine) {
    Alpine.store('nav', {
        path: location.pathname,
        openFlyout: null,
        _closeTimer: null,

        init() {
            window.addEventListener('popstate', () => { this.path = location.pathname; });
            document.body.addEventListener('htmx:afterRequest', () => { this.path = location.pathname; });
        },

        setPath(url) {
            this.path = url;
        },

        openFlyoutFor(label) {
            clearTimeout(this._closeTimer);
            this.openFlyout = label;
        },

        scheduleFlyoutClose() {
            this._closeTimer = setTimeout(() => { this.openFlyout = null; }, 200);
        },

        clearFlyoutClose() {
            clearTimeout(this._closeTimer);
        },

        closeFlyout() {
            this.openFlyout = null;
        },

        isFlyoutOpen(label) {
            return this.openFlyout === label;
        },

        normalize(s) {
            return (s || '').replace(/\/+$/, '');
        },

        isCurrentPath(url) {
            return this.normalize(this.path || location.pathname) === this.normalize(url);
        }
    });
}