export default () => ({
    popoverOpen: false,
    isModalFilterOpen: false,

    get noActiveFilters() {
        return this.activeFilterCount() === 0;
    },

    resetFilters() {
        this.clearAllFilters();
        this.popoverOpen = false;
    },

    handleClickAway(event) {
        if (!this.isModalFilterOpen && !event.target.closest('.flatpickr-calendar')) {
            this.popoverOpen = false;
        }
    }
});