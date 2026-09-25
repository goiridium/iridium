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

    init() {
        // No-op for now; placeholder for any persistence we'd want to
        // add later (e.g. restoring progress from URL hash).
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
