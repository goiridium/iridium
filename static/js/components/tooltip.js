import { motionIsDisabled } from '../utils/motion.js';

const TOOLTIP_LEAVE_DURATION = 150;
// How long an info tooltip stays up after the pointer leaves it or its
// trigger, so the pointer can cross the gap between them.
const TOOLTIP_HOVER_GRACE = 100;

export default () => ({
    open: false,
    rendered: false,
    openRequestId: 0,
    delay: 0,
    // An info icon's tooltip, opened outside its trigger, stays open while the
    // pointer is over it.
    info: false,
    timer: null,
    hideTimer: null,
    graceTimer: null,
    // Declared so each tooltip keeps its own: Alpine stores a property a
    // component never declared on the outermost component, shared by all.
    _enterHandler: null,
    _leaveHandler: null,
    _focusInHandler: null,
    _focusOutHandler: null,
    _escapeHandler: null,

    init() {
        const configuredDelay = Number.parseInt(this.$el.dataset.tooltipDelay ?? '0', 10);
        this.delay = Number.isFinite(configuredDelay) && configuredDelay > 0 ? configuredDelay : 0;
        this.info = this.$el.dataset.tooltipInfo === 'true';

        this._enterHandler = () => this.show();
        this._leaveHandler = () => this.leave();
        this._focusInHandler = () => this.show();
        this._focusOutHandler = () => this.hide();

        // A shown tooltip can be dismissed without moving the pointer or
        // focus (WCAG 1.4.13). The key is marked used so nothing else acts
        // on it, such as the sidebar's own Escape shortcut.
        this._escapeHandler = event => {
            if (event.key !== 'Escape' || !this.open) return;
            event.preventDefault();
            this.hide();
        };

        this.$el.addEventListener('mouseenter', this._enterHandler);
        this.$el.addEventListener('mouseleave', this._leaveHandler);
        this.$el.addEventListener('focusin', this._focusInHandler);
        this.$el.addEventListener('focusout', this._focusOutHandler);
    },

    show() {
        this.clearTimer();
        this.clearHideTimer();
        this.clearGraceTimer();
        if (this.$el.dataset.tooltipMiniOnly === 'true') {
            const sidebar = this.$el.closest('[data-sidebar]');
            if (!sidebar || sidebar.dataset.sidebarState !== 'mini') return;
        }
        if (this.delay === 0) {
            this.openTooltip();
            return;
        }

        this.timer = window.setTimeout(() => {
            this.openTooltip();
            this.timer = null;
        }, this.delay);
    },

    // The pointer left the trigger or the tooltip. A shown info tooltip
    // waits a moment, in case the pointer is on its way onto it.
    leave() {
        if (!this.info || !this.open) {
            this.hide();
            return;
        }
        this.clearGraceTimer();
        this.graceTimer = setTimeout(() => {
            this.graceTimer = null;
            this.hide();
        }, TOOLTIP_HOVER_GRACE);
    },

    // The pointer is over an info tooltip, which sits outside its trigger.
    keepOpen() {
        this.clearGraceTimer();
        if (!this.rendered) return;
        this.clearTimer();
        this.clearHideTimer();
        if (!this.open) this.openTooltip();
    },

    hide() {
        this.clearTimer();
        this.clearGraceTimer();
        this.openRequestId++;
        this.open = false;
        if (this._escapeHandler) globalThis.window?.removeEventListener?.('keydown', this._escapeHandler, true);
        if (!this.rendered) return;

        this.clearHideTimer();
        this.hideTimer = setTimeout(() => {
            if (!this.open) this.rendered = false;
            this.hideTimer = null;
        }, motionIsDisabled() ? 0 : TOOLTIP_LEAVE_DURATION);
    },

    openTooltip() {
        const requestId = ++this.openRequestId;
        this.rendered = true;
        if (this._escapeHandler) globalThis.window?.addEventListener?.('keydown', this._escapeHandler, true);
        if (typeof this.$nextTick === 'function') {
            this.$nextTick(() => {
                if (requestId === this.openRequestId && this.rendered) this.open = true;
            });
        } else {
            this.open = true;
        }
    },

    clearTimer() {
        if (this.timer === null) return;
        window.clearTimeout(this.timer);
        this.timer = null;
    },

    clearHideTimer() {
        if (this.hideTimer === null) return;
        clearTimeout(this.hideTimer);
        this.hideTimer = null;
    },

    clearGraceTimer() {
        if (this.graceTimer === null) return;
        clearTimeout(this.graceTimer);
        this.graceTimer = null;
    },

    destroy() {
        this.clearTimer();
        this.clearHideTimer();
        this.clearGraceTimer();
        if (this._escapeHandler) globalThis.window?.removeEventListener?.('keydown', this._escapeHandler, true);
        if (this._enterHandler) {
            this.$el.removeEventListener('mouseenter', this._enterHandler);
            this._enterHandler = null;
        }
        if (this._leaveHandler) {
            this.$el.removeEventListener('mouseleave', this._leaveHandler);
            this._leaveHandler = null;
        }
        if (this._focusInHandler) {
            this.$el.removeEventListener('focusin', this._focusInHandler);
            this._focusInHandler = null;
        }
        if (this._focusOutHandler) {
            this.$el.removeEventListener('focusout', this._focusOutHandler);
            this._focusOutHandler = null;
        }
    },
});
