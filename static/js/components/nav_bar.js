// components/nav_bar.js
export function registerNavBar(Alpine) {
    Alpine.data('global_nav_bar', () => ({
        init() {
            window.addEventListener('iridium:nav-link-click', () => {
                if (Alpine.store('pageDim').isMobile()) {
                    this.sidebarState = 'hidden';
                }
            });
        }
    }));
}