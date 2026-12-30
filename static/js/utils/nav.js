import { onHtmxEvent } from './htmx_events.js';

export const SIDEBAR_SCROLL_PADDING = 16;
export const NAV_REFRESH_EVENT = 'iridium-nav-refresh';
export const NAV_ROUTE_HEADER = 'Iridium-Nav-Route';

// The route values in a signed sidebar token ("<base64url JSON>.<signature>").
// Only the server checks the signature; this reads the values to compare.
export function routeValuesOf(token) {
    try {
        const payload = String(token || '').split('.')[0].replace(/-/g, '+').replace(/_/g, '/');
        const values = JSON.parse(atob(payload.padEnd(Math.ceil(payload.length / 4) * 4, '='))).v;
        return values && typeof values === 'object' ? values : {};
    } catch {
        return {};
    }
}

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
        sidebarReveals: false,
        _closeTimer: null,

        init() {
            window.addEventListener('popstate', () => {
                this.path = location.pathname;
                this.scrollActiveIntoView();
            });
            // Events whose element has left the page arrive on document.
            onHtmxEvent('htmx:after:swap', (event) => {
                this.syncPathAfterSwap();
                this.syncRouteValues(event);
            });
            document.addEventListener('click', (event) => {
                if (event.target?.closest?.('[data-sidebar], [data-flyout]')) return;
                this.closeFlyout();
            });
        },

        setPath(url) {
            this.path = url;
            this.scrollActiveIntoView();
        },

        // Most HTMX requests update a component in place. Only resync the nav
        // when the request changed the URL, so unrelated updates leave its
        // current scroll position alone. htmx pushes/replaces the history URL
        // at the start of the swap, so read location.pathname after the swap
        // (htmx:after:request fires before the URL is pushed in v4).
        syncPathAfterSwap() {
            const nextPath = location.pathname;
            if (this.path === nextPath) return;

            this.path = nextPath;
            this.scrollActiveIntoView();
        },

        // A sidebar with links built from route values ({team}) carries a
        // signed copy of the page's values, which its refresh sends back, and
        // the names its links use. Navigating swaps only the content, so a
        // page response brings its own copy: the refresh takes it, and the
        // sidebar is rebuilt when a value its links use changed.
        syncRouteValues(event) {
            const token = event?.detail?.ctx?.response?.headers?.get?.(NAV_ROUTE_HEADER);
            if (!token) return;
            const refresh = document.querySelector('[data-nav-refresh][data-nav-route]');
            if (!refresh) return;
            const current = refresh.getAttribute('data-nav-route');
            if (current === token) return;

            const names = (refresh.getAttribute('data-nav-route-params') || '').split(/\s+/).filter(Boolean);
            const before = routeValuesOf(current);
            const after = routeValuesOf(token);
            refresh.setAttribute('data-nav-route', token);
            refresh.setAttribute('hx-headers', JSON.stringify({ [NAV_ROUTE_HEADER]: token }));
            if (names.some(name => (before[name] ?? '') !== (after[name] ?? ''))) {
                this.refreshSidebar();
            }
        },

        // Asks the server to re-render the sidebar fragment and morphs it in
        // place. Server code can do the same by broadcasting an
        // "iridium-nav-refresh" SSE message or returning an
        // "HX-Trigger: iridium-nav-refresh" header from any response.
        refreshSidebar() {
            document.body.dispatchEvent(new CustomEvent(NAV_REFRESH_EVENT, {
                bubbles: true,
                composed: true,
            }));
        },

        // Keeps the highlighted link visible inside the sidebar's scrollable
        // section. Runs after the current frame so Alpine has already flushed
        // the reactive expansion and aria-current updates from the path change.
        scrollActiveIntoView() {
            requestAnimationFrame(() => {
                const sidebar = document.querySelector('[data-sidebar]');
                if (!sidebar) return;
                const section = sidebar.querySelector('[data-sidebar-section]');
                if (!section) return;
                const active = section.querySelector('[aria-current="page"]') || section.querySelector('[aria-current]');
                if (!active) return;
                const target = active.closest('[data-sidebar-link]') || active;

                const sectionRect = section.getBoundingClientRect();
                const targetRect = target.getBoundingClientRect();
                if (targetRect.top < sectionRect.top + SIDEBAR_SCROLL_PADDING) {
                    section.scrollTop += targetRect.top - sectionRect.top - SIDEBAR_SCROLL_PADDING;
                } else if (targetRect.bottom > sectionRect.bottom - SIDEBAR_SCROLL_PADDING) {
                    section.scrollTop += targetRect.bottom - sectionRect.bottom + SIDEBAR_SCROLL_PADDING;
                }
            });
        },

        // reveals marks the modern sidebar's collapsed rail, which opens when
        // the pointer rests on it.
        setLayout(side, state, reveals = false) {
            this.sidebarSide = side || 'left';
            this.sidebarState = state || 'full';
            this.sidebarReveals = reveals === true;
        },

        // A rail that opens on hover has no flyouts: one would open on the way
        // in and close again as the sidebar opened over it.
        usesFlyouts() {
            return this.sidebarSide === 'top' || (this.sidebarState === 'mini' && !this.sidebarReveals);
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
                // before the destination flyout sees mouseenter. Keep the menu
                // open only while the pointer is genuinely inside the open
                // cascade, and re-arm the check so a missed mouseleave can
                // never leave a flyout stranded.
                if (this.isFlyoutStillHovered()) {
                    this.scheduleFlyoutClose();
                    return;
                }
                this.activeFlyoutPath = '';
                this.activeFlyoutIds = [];
            }, 200);
        },

        // Only the currently open cascade (its flyouts and the rail item that
        // spawned it) may hold the menu open. Hovering anything else means the
        // old cascade is stale and should close.
        isFlyoutStillHovered() {
            if (!this.activeFlyoutPath && this.activeFlyoutIds.length === 0) return false;

            const activeIds = new Set(this.activeFlyoutIds);

            const hoveredFlyout = document.querySelector('[data-flyout]:hover');
            if (hoveredFlyout) {
                const instance = hoveredFlyout.closest('[data-flyout]')?.dataset?.flyoutInstance;
                return activeIds.has(instance);
            }

            const hoveredItem = document.querySelector('[data-sidebar-item]:hover');
            if (hoveredItem) {
                const menuUrl = hoveredItem.closest('[data-menu-url]')?.dataset?.menuUrl;
                return Boolean(menuUrl && this.normalize(menuUrl) === this.normalize(this.activeFlyoutPath));
            }

            return false;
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

        // The browser escapes the letters of its address (/%C3%BCbersicht), and
        // a link can have them as they are (/übersicht).
        normalize(s) {
            let path = s || '';
            try {
                path = decodeURI(path);
            } catch {
                // Not escaped as a URL is: compared as it's written.
            }
            return path.replace(/\/+$/, '');
        },

        isCurrentPath(url) {
            return this.normalize(this.path || location.pathname) === this.normalize(url);
        }
    });
}
