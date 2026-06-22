export default () => ({
    popoverOpen: false,
    isModalFilterOpen: false,

    get noActiveFilters() {
        return this.popoverActiveFilterCount() === 0;
    },

    popoverActiveFilterCount() {
        return this.modalFilterKeys.filter(key => !!this.filters[key]).length;
    },

    resetFilters() {
        this.clearFilters(this.modalFilterKeys);
    },

    handleClickAway(event) {
        if (!this.isModalFilterOpen && !event.target.closest('.flatpickr-calendar')) {
            this.popoverOpen = false;
        }
    }
});
