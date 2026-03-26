// Alpine component for tab containers. Reads default tab from data attribute.
// CSP-safe: no inline expressions, all logic in JS.
export default () => ({
    currentTab: '',

    init() {
        const raw = this.$el.dataset.defaultTab;
        if (raw) {
            try { this.currentTab = JSON.parse(raw); } catch { this.currentTab = raw; }
        }
    },

    // Called from tab button @click (reads tab id from data-tab-id on the button)
    switchTab(event) {
        const tabId = event.currentTarget.dataset.tabId;
        if (tabId) {
            try { this.currentTab = JSON.parse(tabId); } catch { this.currentTab = tabId; }
        }
    },
})