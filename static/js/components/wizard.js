// Alpine component for the multi-step wizard layout.  Holds the
// active step index and exposes back / next / go helpers the templ
// view binds to its buttons.
//
// CSP-safe: no inline expressions are required outside of these
// declared helpers.  The `skipable` flag controls whether direct
// jumping (via `go(n)`) is allowed — when false the marker click
// handler is gated on `furthest` so users can still revisit steps
// they've previously reached but can't leap ahead of the current
// position.
export default (opts = {}) => ({
    stepCount: opts.stepCount || 0,
    skipable: !!opts.skipable,
    active: 0,
    // furthest tracks the highest step the user has reached so far.
    // When skipable is false, only steps <= furthest are clickable —
    // keeps the wizard's "guided" intent intact while still letting
    // users go back to a previous step to fix something.
    furthest: 0,
    // revealing is the step opened by revealStep in the current burst of
    // validation events (null outside one).
    revealing: null,
    // The key (step name) of the active step, so it stays active when a live
    // update shows or hides a step before it.
    activeKey: null,
    _stepObserver: null,

    init() {
        this.activeKey = this.stepKey(this.active);
        this.$watch?.('active', () => { this.activeKey = this.stepKey(this.active); });
        // A live update can show or hide a step. The morph keeps this
        // component's state, so the count comes from the rendered wizard.
        const root = this.$root;
        if (root && typeof MutationObserver === 'function') {
            this._stepObserver = new MutationObserver(() => this.syncSteps());
            this._stepObserver.observe(root, { attributes: true, attributeFilter: ['data-step-count'] });
        }
    },

    destroy() {
        this._stepObserver?.disconnect();
        this._stepObserver = null;
    },

    stepSections() {
        return Array.from(this.$root?.querySelectorAll?.('.ir-wizard-step-content[data-step-index]') || []);
    },

    stepKey(index) {
        return this.stepSections()[index]?.dataset?.stepKey ?? null;
    },

    // syncSteps takes the rendered step count and keeps the same step
    // active (or the nearest one that still exists).
    syncSteps() {
        const count = Number(this.$root?.dataset?.stepCount);
        if (!Number.isInteger(count) || count < 1) return;
        this.stepCount = count;
        const keys = this.stepSections().map(section => section.dataset.stepKey);
        const kept = this.activeKey === null ? -1 : keys.indexOf(this.activeKey);
        this.active = kept >= 0 ? kept : Math.min(this.active, count - 1);
        this.furthest = Math.min(Math.max(this.furthest, this.active), count - 1);
        this.activeKey = this.stepKey(this.active);
    },

    next() {
        if (this.active < this.stepCount - 1) {
            this.active += 1;
            if (this.active > this.furthest) {
                this.furthest = this.active;
            }
        }
    },

    back() {
        if (this.active > 0) {
            this.active -= 1;
        }
    },

    // Enter in a field submits the form through its default button, which is
    // the wizard's Submit even while it is hidden on an earlier step. Before
    // the last step, Enter in a field moves on to the next step instead. A
    // text area keeps its new line, a button its click, and a component that
    // handled the key itself (a picker opening) keeps it.
    handleEnter(event) {
        if (!event || event.defaultPrevented || this.active >= this.stepCount - 1) {
            return;
        }
        const target = event.target;
        if (String(target?.tagName || '').toLowerCase() !== 'input') {
            return;
        }
        const type = String(target.type || '').toLowerCase();
        if (['button', 'submit', 'reset', 'image', 'file'].includes(type)) {
            return;
        }
        event.preventDefault();
        this.next();
    },

    go(target) {
        if (target < 0 || target >= this.stepCount) {
            return;
        }
        if (!this.skipable && target > this.furthest) {
            // Block forward jumps in guided mode — user has to walk
            // there with Next first.
            return;
        }
        this.active = target;
        if (this.active > this.furthest) {
            this.furthest = this.active;
        }
    },

    // revealStep opens the step holding a field whose validation error just
    // became visible - a server message after submit, or the browser's own
    // `invalid` check - so an error on an earlier step is not left hidden
    // behind the active one (Submit only shows on the last step). Bound on
    // each step section, whose data-step-index names the step. Several errors
    // can surface at once; the earliest step wins.
    revealStep(event) {
        const index = Number(event?.currentTarget?.dataset?.stepIndex);
        if (!Number.isInteger(index) || index < 0 || index >= this.stepCount) {
            return;
        }
        if (this.revealing !== null && this.revealing <= index) {
            return;
        }
        if (this.revealing === null) {
            queueMicrotask(() => { this.revealing = null; });
        }
        this.revealing = index;
        this.active = index;
        if (index > this.furthest) {
            this.furthest = index;
        }
    },

    // stepState returns one of "current" | "complete" | "upcoming"
    // for use in :data-state on each step marker — the templ + CSS
    // pick up the data-state to style markers differently.
    stepState(idx) {
        if (idx === this.active) return 'current';
        if (idx < this.active) return 'complete';
        return 'upcoming';
    },
});
