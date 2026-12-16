// Lightweight Alpine sub-component for individual tab buttons.
// Nested inside global_tab_container, accesses parent's currentTab via scope chain.
// Reads its tab ID from data-tab-id (CSP-safe).
export default () => ({
    tabId: '',

    init() {
        const raw = this.$el.dataset.tabId;
        if (raw) {
            try { this.tabId = JSON.parse(raw); } catch { this.tabId = raw; }
        }
        this.$el.addEventListener('click', () => this.activate());
        if (this.$el.getAttribute('role') === 'tabpanel') {
            const panel = this.$el;
            panel.addEventListener('iridium:validation-error-visible', () => this.revealPanel(panel, this.tabId));
        }
    },

    get isSelected() {
        return this.currentTab === this.tabId;
    },

    activate() {
        this.currentTab = this.tabId;
    },
});
