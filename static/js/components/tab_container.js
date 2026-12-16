import { earliestOfBurst } from '../utils/earliest.js';

// Alpine component for tab containers. Reads default tab from data attribute.
// CSP-safe: no inline expressions, all logic in JS.
export default () => ({
    currentTab: '',
    opensForError: earliestOfBurst(),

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

    // revealPanel opens the tab holding a field whose validation error just
    // became visible. Several errors can surface at once; the earliest tab
    // wins, as a wizard's earliest step does.
    revealPanel(panel, tabId) {
        const index = Array.from(panel.parentElement?.children || []).indexOf(panel);
        if (this.opensForError(index)) this.currentTab = tabId;
    },
})
