import { formatCount } from '../utils/i18n.js';
import { announcePopoverOpen, createPopoverPointerDistanceCloser } from '../utils/popovers.js';

export default () => ({
    popoverOpen: false,
    isModalFilterOpen: false,
    popoverId: '',
    pointerDistanceCloser: null,
    returnFocus: null,

    init() {
        this.popoverId = `filter-popover:${Math.random().toString(36).slice(2)}`;
        this.pointerDistanceCloser = createPopoverPointerDistanceCloser({
            getAnchor: () => this.$refs.popoverButton,
            getPopover: () => this.$refs.popover,
            isOpen: () => this.popoverOpen,
            close: () => this.closePopover(),
            shouldIgnore: () => this.isModalFilterOpen,
        });
    },

    get noActiveFilters() {
        return this.popoverActiveFilterCount() === 0;
    },

    popoverActiveFilterCount() {
        return this.modalFilterKeys.filter(key => !!this.filters[key]).length;
    },

    popoverActiveFilterCountLabel() {
        return formatCount(this.popoverActiveFilterCount());
    },

    resetFilters() {
        this.clearFilters(this.modalFilterKeys);
    },

    togglePopover(type = 'filter-popover') {
        this.popoverOpen ? this.closePopover() : this.openPopover(type);
    },

    openPopover(type = 'filter-popover') {
        announcePopoverOpen({ id: this.popoverId, type, origin: this.$el });
        this.returnFocus = globalThis.document?.activeElement;
        this.popoverOpen = true;
        this.$nextTick(() => this.pointerDistanceCloser?.start());
    },

    // Focus inside the popup, or nowhere, goes back to what had it before the
    // popup opened. x-trap's own return (off: .noreturn) also came as a list or
    // a calendar opened in the popup, and took the focus from it.
    closePopover() {
        const { activeElement, body } = globalThis.document ?? {};
        const target = this.returnFocus;
        this.returnFocus = null;
        this.popoverOpen = false;
        this.isModalFilterOpen = false;
        this.pointerDistanceCloser?.stop();
        if (target && (activeElement === body || this.$refs.popover?.contains(activeElement))) {
            this.$nextTick(() => target.focus());
        }
    },

    closeFromGlobalEvent(event) {
        if (!this.popoverOpen) return;

        const detail = event.detail || {};
        if (detail.reason === 'popover-opened' && detail.origin && this.$el.contains(detail.origin)) {
            this.isModalFilterOpen = true;
            return;
        }
        // The list or calendar open in it closes for this Escape, and the
        // popup for the next.
        if (detail.reason === 'escape' && this.isModalFilterOpen) {
            this.isModalFilterOpen = false;
            return;
        }

        this.closePopover();
        event.preventDefault();
    },

    handleClickAway(event) {
        // A filter's calendar and its label's tooltip open in the document body.
        if (!this.isModalFilterOpen && !event.target.closest('.flatpickr-calendar, .ir-tooltip')) {
            this.closePopover();
        }
    },

    destroy() {
        this.pointerDistanceCloser?.stop();
    }
});
