import { announcePopoverOpen } from '../utils/popovers.js';

export default () => ({
    popoverOpen: false,
    isModalFilterOpen: false,
    popoverId: '',

    init() {
        this.popoverId = `filter-popover:${Math.random().toString(36).slice(2)}`;
    },

    get noActiveFilters() {
        return this.popoverActiveFilterCount() === 0;
    },

    popoverActiveFilterCount() {
        return this.modalFilterKeys.filter(key => !!this.filters[key]).length;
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
    },

    closePopover() {
        this.popoverOpen = false;
        this.isModalFilterOpen = false;
    },

    closeFromGlobalEvent(event) {
        if (!this.popoverOpen) return;

        const detail = event.detail || {};
        if (detail.reason === 'popover-opened' && detail.origin && this.$el.contains(detail.origin)) {
            this.isModalFilterOpen = true;
            return;
        }

        this.closePopover();
    },

    handleClickAway(event) {
        if (!this.isModalFilterOpen && !event.target.closest('.flatpickr-calendar')) {
            this.closePopover();
        }
    }
});
