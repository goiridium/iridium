import { motionIsDisabled } from '../utils/motion.js';
import { POPOVER_CLOSE_ALL_EVENT } from '../utils/popovers.js';

const TOOLTIP_LEAVE_DURATION = 150;
// How long an info tooltip stays up after the pointer leaves it or its
// trigger, so the pointer can cross the gap between them.
const TOOLTIP_HOVER_GRACE = 100;
// Room kept between a tooltip and the edge of the screen: its 8px gap from
// the trigger and a margin.
const TOOLTIP_EDGE_ROOM = 16;

// focusedByKeyboard reports whether focus came from the keyboard. Focus from a
// click or a tap doesn't show a tooltip: the pointer already did, or, for a
// tap, shouldn't.
function focusedByKeyboard(element) {
    try {
        return element?.matches?.(':focus-visible') ?? true;
    } catch {
        return true;
    }
}

export default () => ({
    open: false,
    rendered: false,
    openRequestId: 0,
    delay: 0,
    // An info icon's tooltip is the point of the icon: a tap opens it, and it
    // stays open while the pointer is over it. Other tooltips describe their
    // trigger, such as a button, which a tap uses instead.
    info: false,
    pointerType: '',
    openAtPointerDown: false,
    timer: null,
    hideTimer: null,
    graceTimer: null,
    // Declared so each tooltip keeps its own: Alpine stores a property a
    // component never declared on the outermost component, shared by all.
    _enterHandler: null,
    _leaveHandler: null,
    _focusInHandler: null,
    _focusOutHandler: null,
    _pointerDownHandler: null,
    _clickHandler: null,
    _outsideTapHandler: null,
    _escapeHandler: null,

    init() {
        const configuredDelay = Number.parseInt(this.$el.dataset.tooltipDelay ?? '0', 10);
        this.delay = Number.isFinite(configuredDelay) && configuredDelay > 0 ? configuredDelay : 0;
        this.info = this.$el.dataset.tooltipInfo === 'true';

        // Touch has no hover. A tap is followed by compatibility mouse events
        // that would leave the tooltip up until the next tap elsewhere.
        this._enterHandler = event => {
            if (event?.pointerType !== 'touch') this.show();
        };
        this._leaveHandler = event => {
            if (event?.pointerType !== 'touch') this.leave();
        };
        this._focusInHandler = event => {
            if (focusedByKeyboard(event?.target)) this.show();
        };
        this._focusOutHandler = () => this.hide();

        // A shown tooltip can be dismissed without moving the pointer or
        // focus (WCAG 1.4.13). The key is marked used so nothing else acts
        // on it, such as the sidebar's own Escape shortcut or a modal.
        this._escapeHandler = event => {
            if (event.detail?.reason !== 'escape' || !this.open) return;
            event.preventDefault();
            this.hide();
        };

        this.$el.addEventListener('pointerenter', this._enterHandler);
        this.$el.addEventListener('pointerleave', this._leaveHandler);
        this.$el.addEventListener('focusin', this._focusInHandler);
        this.$el.addEventListener('focusout', this._focusOutHandler);

        if (!this.info) return;
        this._pointerDownHandler = event => {
            this.pointerType = event.pointerType || '';
            this.openAtPointerDown = this.open;
        };
        this._clickHandler = event => this.tap(event);
        // A tap anywhere else closes a tooltip a tap opened.
        this._outsideTapHandler = event => {
            if (this.$el.contains(event.target) || event.target?.closest?.('.ir-tooltip')) return;
            this.hide();
        };
        this.$el.addEventListener('pointerdown', this._pointerDownHandler);
        this.$el.addEventListener('click', this._clickHandler);
    },

    show() {
        this.clearTimer();
        this.clearHideTimer();
        this.clearGraceTimer();
        // In the top bar's "More" menu an icon shows its name beside it.
        if (this.$el.querySelector?.(':scope > [data-shows-name]')) return;
        if (this.$el.dataset.tooltipMiniOnly === 'true') {
            const sidebar = this.$el.closest('[data-sidebar]');
            if (!sidebar || sidebar.dataset.sidebarState !== 'mini') return;
            // The modern sidebar opens over the content to show its labels,
            // so its rail needs no tooltip naming the link.
            if (sidebar.closest?.('[data-sidebar-style="modern"]')) return;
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

    // A click or tap on an info icon. It must not reach the field's label,
    // which would focus the field instead (and, on a phone, open the
    // keyboard). A tap opens or closes the tooltip; a mouse opened it on hover.
    tap(event) {
        event?.preventDefault?.();
        if (this.pointerType !== 'touch') return;
        if (this.openAtPointerDown) {
            this.hide();
            return;
        }
        this.clearTimer();
        this.clearHideTimer();
        this.clearGraceTimer();
        this.openTooltip();
        globalThis.document?.addEventListener?.('pointerdown', this._outsideTapHandler, true);
    },

    // A tooltip taller than the room above and below its trigger scrolls,
    // instead of running off the screen where it can't be read.
    tooltipStyle() {
        const trigger = this.$refs?.tooltipTrigger;
        const viewportHeight = globalThis.window?.innerHeight;
        if (!trigger?.getBoundingClientRect || !viewportHeight) return {};
        const rect = trigger.getBoundingClientRect();
        const room = Math.max(rect.top, viewportHeight - rect.bottom) - TOOLTIP_EDGE_ROOM;
        return { maxHeight: `${Math.max(room, 0)}px` };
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
        if (this._escapeHandler) globalThis.window?.removeEventListener?.(POPOVER_CLOSE_ALL_EVENT, this._escapeHandler);
        if (this._outsideTapHandler) globalThis.document?.removeEventListener?.('pointerdown', this._outsideTapHandler, true);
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
        if (this._escapeHandler) globalThis.window?.addEventListener?.(POPOVER_CLOSE_ALL_EVENT, this._escapeHandler);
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
        if (this._escapeHandler) globalThis.window?.removeEventListener?.(POPOVER_CLOSE_ALL_EVENT, this._escapeHandler);
        if (this._outsideTapHandler) {
            globalThis.document?.removeEventListener?.('pointerdown', this._outsideTapHandler, true);
            this._outsideTapHandler = null;
        }
        const listeners = [
            ['pointerenter', '_enterHandler'],
            ['pointerleave', '_leaveHandler'],
            ['focusin', '_focusInHandler'],
            ['focusout', '_focusOutHandler'],
            ['pointerdown', '_pointerDownHandler'],
            ['click', '_clickHandler'],
        ];
        for (const [type, name] of listeners) {
            if (!this[name]) continue;
            this.$el.removeEventListener(type, this[name]);
            this[name] = null;
        }
    },
});
