import { earliestOfBurst } from '../utils/earliest.js';

// Alpine component for the multi-step wizard layout.  Holds the
// active step index and exposes back / next / go helpers the templ
// view binds to its buttons.
//
// CSP-safe: no inline expressions are required outside of these
// declared helpers.  The `skipable` flag controls whether direct
// jumping (via `go(n)`) is allowed — when false a marker opens only a
// step the user has already reached, so they can revisit steps but
// can't leap ahead.  A disabled step can't be visited at all.
export default (opts = {}) => ({
    stepCount: opts.stepCount || 0,
    skipable: !!opts.skipable,
    active: 0,
    // furthest tracks the highest step the user has reached so far.
    // When skipable is false, only steps <= furthest are clickable —
    // keeps the wizard's "guided" intent intact while still letting
    // users go back to a previous step to fix something.
    furthest: 0,
    opensForError: earliestOfBurst(),
    // The key (step name) of the active step, so it stays active when a live
    // update shows or hides a step before it.
    activeKey: null,
    _stepObserver: null,
    _removeFreshListener: null,

    init() {
        this.start();
        this.$watch?.('active', () => { this.activeKey = this.stepKey(this.active); });
        // A live update can show or hide a step. The morph keeps this
        // component's state, so the count comes from the rendered wizard.
        const root = this.$root;
        if (root && typeof MutationObserver === 'function') {
            this._stepObserver = new MutationObserver(() => this.syncSteps());
            this._stepObserver.observe(root, { attributes: true, attributeFilter: ['data-step-count'] });
        }
        // A create form that stays on its page after a save comes back as a
        // fresh form for the next record. The morph keeps this component's
        // state, so the wizard would stay on the step that saved: its last.
        const form = root?.closest?.('form');
        if (form) {
            const start = () => this.start();
            form.addEventListener('iridium:form-fresh', start);
            this._removeFreshListener = () => form.removeEventListener('iridium:form-fresh', start);
        }
    },

    destroy() {
        this._stepObserver?.disconnect();
        this._stepObserver = null;
        this._removeFreshListener?.();
        this._removeFreshListener = null;
    },

    // start opens the first step, or the first one that can be visited when
    // it is disabled, with none reached beyond it: the wizard as it loads.
    start() {
        const first = this.stepDisabled(0) ? this.openAfter(0) : 0;
        this.active = Math.max(first, 0);
        this.furthest = this.active;
        this.activeKey = this.stepKey(this.active);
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
        if (this.stepDisabled(this.active)) {
            const open = this.openBefore(this.active);
            this.active = open >= 0 ? open : Math.max(this.openAfter(this.active), this.active);
        }
        this.furthest = Math.min(Math.max(this.furthest, this.active), count - 1);
        this.activeKey = this.stepKey(this.active);
    },

    // stepDisabled reports whether the step at index is disabled
    // (data-step-disabled): its fields can't be changed, so it can't be
    // visited.
    stepDisabled(index) {
        return this.stepSections()[index]?.dataset?.stepDisabled !== undefined;
    },

    // openAfter and openBefore return the nearest step after or before index
    // that can be visited, or -1.
    openAfter(index) {
        for (let i = index + 1; i < this.stepCount; i++) {
            if (!this.stepDisabled(i)) return i;
        }
        return -1;
    },

    openBefore(index) {
        for (let i = index - 1; i >= 0; i--) {
            if (!this.stepDisabled(i)) return i;
        }
        return -1;
    },

    // hasNext, hasBack and onLastStep decide which footer buttons show:
    // Submit shows on the last step that can be visited.
    hasNext() {
        return this.openAfter(this.active) >= 0;
    },

    hasBack() {
        return this.openBefore(this.active) >= 0;
    },

    onLastStep() {
        return !this.hasNext();
    },

    next() {
        const target = this.openAfter(this.active);
        if (target < 0) {
            return;
        }
        this.active = target;
        if (this.active > this.furthest) {
            this.furthest = this.active;
        }
    },

    back() {
        const target = this.openBefore(this.active);
        if (target >= 0) {
            this.active = target;
        }
    },

    // Enter in a field submits the form through its default button, which is
    // the wizard's Submit even while it is hidden on an earlier step. Before
    // the last step, Enter in a field moves on to the next step instead. A
    // text area keeps its new line, a button its click, and a component that
    // handled the key itself (a picker opening) keeps it.
    handleEnter(event) {
        if (!event || event.defaultPrevented || this.onLastStep()) {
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
        if (this.markerLocked(target)) {
            return;
        }
        this.active = target;
        if (this.active > this.furthest) {
            this.furthest = this.active;
        }
    },

    // markerLocked reports whether a step's marker can't open its step: a
    // disabled step, or in guided mode a step the user hasn't reached yet
    // (they walk there with Next first). It is "true" for aria-disabled.
    markerLocked(target) {
        if (!Number.isInteger(target) || target < 0 || target >= this.stepCount || this.stepDisabled(target)) {
            return 'true';
        }
        return !this.skipable && target > this.furthest ? 'true' : null;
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
        if (!this.opensForError(index)) {
            return;
        }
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
