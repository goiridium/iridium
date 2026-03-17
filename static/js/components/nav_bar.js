export default () => ({
    init() {
        window.addEventListener('iridium:nav-link-click', () => {
            if (Alpine.store('pageDim').isMobile()) {
                this.sidebarState = 'hidden';
            }
        });
    }
})