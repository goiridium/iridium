export default (config) => ({
    popoverOpen: false,
    isModalFilterOpen: false,

    handleClickAway(event) {
        if (!this.isModalFilterOpen && !event.target.closest('.flatpickr-calendar')) {
            this.popoverOpen = false;
        }
    }
});