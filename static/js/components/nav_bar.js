export default () => ({
    init() {
        window.addEventListener('iridium:nav-link-click', () => {
            if (Alpine.store('pageDim').isMobile()) {
                this.sidebarState = 'hidden';
            }
        });
    },

    handleTopbarWheel(event) {
        const section = event.currentTarget;
        if (section.scrollWidth <= section.clientWidth || Math.abs(event.deltaY) <= Math.abs(event.deltaX)) {
            return;
        }

        section.scrollLeft += event.deltaY;
        event.preventDefault();
    },
})
