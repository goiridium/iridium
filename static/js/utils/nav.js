// stores/nav.js
export function registerNavStore(Alpine) {
    Alpine.store('nav', {
        path: location.pathname,
        // Instance IDs identify the actual recursive render branch. URLs alone
        // are ambiguous because panel-page routes need not preserve ancestry.
        activeFlyoutPath: '',
        activeFlyoutIds: [],
        sidebarSide: 'left',
        sidebarState: 'full',
        _closeTimer: null,

        init() {
            window.addEventListener('popstate', () => { this.path = location.pathname; });
            document.body.addEventListener('htmx:afterRequest', () => { this.path = location.pathname; });
        },

        setPath(url) {
            this.path = url;
        },

        setLayout(side, state) {
            this.sidebarSide = side || 'left';
            this.sidebarState = state || 'full';
        },

        usesFlyouts() {
            return this.sidebarSide === 'top' || this.sidebarState === 'mini';
        },

        openFlyoutFor(flyoutPath, flyoutId = '', ancestorIds = []) {
            clearTimeout(this._closeTimer);
            this._closeTimer = null;
            this.activeFlyoutPath = flyoutPath || '';
            this.activeFlyoutIds = flyoutId ? [...ancestorIds, flyoutId] : [];
        },

        scheduleFlyoutClose() {
            this._closeTimer = setTimeout(() => {
                this._closeTimer = null;
                // Moving between cascading flyouts can briefly fire mouseleave
                // before the destination flyout sees mouseenter. If the pointer
                // is still inside the sidebar cascade, keep the current menu open.
                if (document.querySelector('[data-sidebar-item]:hover, [data-flyout]:hover')) {
                    return;
                }
                this.activeFlyoutPath = '';
                this.activeFlyoutIds = [];
            }, 200);
        },

        clearFlyoutClose() {
            clearTimeout(this._closeTimer);
            this._closeTimer = null;
        },

        closeFlyout() {
            this.clearFlyoutClose();
            this.activeFlyoutPath = '';
            this.activeFlyoutIds = [];
        },

        isFlyoutOpen(flyoutPath, flyoutId = '') {
            if (!flyoutPath) return false;
            if (flyoutId) return this.activeFlyoutIds.includes(flyoutId);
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
