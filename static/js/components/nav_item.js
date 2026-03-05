// components/nav_item.js
export function registerNavItem(Alpine) {
    Alpine.data('global_nav_item', (parentUrl, subUrls) => ({
        parentUrl,
        subUrls: subUrls || [],

        hasActiveChild() {
            const cur = Alpine.store('nav').normalize(Alpine.store('nav').path || location.pathname);
            return this.subUrls.map(u => Alpine.store('nav').normalize(u)).includes(cur);
        },

        onLinkClick(url) {
            Alpine.store('nav').setPath(url);
            if (Alpine.store('pageDim').isMobile()) {
                // signal sidebar to close - sidebar component listens
                window.dispatchEvent(new CustomEvent('iridium:nav-link-click'));
            }
        }
    }));
}