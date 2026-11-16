import { motionMode } from '../utils/motion.js';

// How long the sort indicator's longest transition (the arrow turning) runs.
// Keep in step with .ir-table-sort-indicator in iridium.css.
const INDICATOR_TRANSITION_MS = 200;

// A sort change reloads the table's data region, which replaces this header a
// few dozen milliseconds later and would cut the indicator's transition short.
// Each change is noted here by table and column, so the replacement indicator
// carries on from where the old one was.
const recentChanges = new Map();

// Lightweight Alpine sub-component for sortable table column headers.
// Nested inside global_table, accesses parent's sorts/toggleSort via scope chain.
// Reads its column name from data-sort-col (CSP-safe).
export default () => ({
    col: '',

    init() {
        this.col = this.$el.dataset.sortCol || '';
        const key = this.changeKey();
        const change = recentChanges.get(key);
        recentChanges.delete(key);
        if (change) this.continueIndicatorTransition(change);
        this.$watch('direction', (to, from) => {
            recentChanges.set(key, { from, to, at: performance.now() });
        });
    },

    changeKey() {
        const table = this.$el.closest('[data-table-root]');
        return (table?.id || '') + '\n' + this.col;
    },

    // Starts the indicator in the state it changed from and lets it transition
    // to the new one with a negative delay, as far along as the old one got.
    continueIndicatorTransition({ from, to, at }) {
        const indicator = this.$el.querySelector('.ir-table-sort-indicator');
        const elapsed = performance.now() - at;
        if (!indicator || from === to || to !== this.direction) return;
        if (elapsed >= INDICATOR_TRANSITION_MS || motionMode() !== 'full') return;
        indicator.dataset.sort = from;
        indicator.style.setProperty('--ir-sort-delay', '-' + Math.round(elapsed) + 'ms');
        // Apply the old state before switching, or nothing would transition.
        void getComputedStyle(indicator.lastElementChild || indicator).opacity;
        indicator.dataset.sort = to;
        setTimeout(() => indicator.style.removeProperty('--ir-sort-delay'), INDICATOR_TRANSITION_MS);
    },

    // "asc", "desc" or "none"; the indicator's data-sort.
    get direction() {
        return this.getSortDirection(this.col) || 'none';
    },

    get isAsc() {
        return this.getSortDirection(this.col) === 'asc';
    },

    get isDesc() {
        return this.getSortDirection(this.col) === 'desc';
    },

    get isNone() {
        return this.getSortDirection(this.col) === null;
    },

    toggle() {
        this.toggleSort(this.col);
    }
})
