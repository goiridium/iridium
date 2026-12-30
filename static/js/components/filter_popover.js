import { formatCount } from '../utils/i18n.js';
import { announcePopoverOpen, createPopoverPointerDistanceCloser } from '../utils/popovers.js';

export default () => ({
    popoverOpen: false,
    isModalFilterOpen: false,
    popoverId: '',
    pointerDistanceCloser: null,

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
        this.popoverOpen = true;
        this.$nextTick(() => this.pointerDistanceCloser?.start());
    },

    closePopover() {
        this.popoverOpen = false;
        this.isModalFilterOpen = false;
        this.pointerDistanceCloser?.stop();
    },

    closeFromGlobalEvent(event) {
        if (!this.popoverOpen) return;

        const detail = event.detail || {};
        if (detail.reason === 'popover-opened' && detail.origin && this.$el.contains(detail.origin)) {
            this.isModalFilterOpen = true;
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
