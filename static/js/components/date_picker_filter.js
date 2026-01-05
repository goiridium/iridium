export const date_picker_filter = (config, filterName) => ({
    fp: null, // flatpickr instance
    isMultiple: false,

    // The init method is automatically called by Alpine via x-init="init()"
    init() {
        const mode = config.mode || 'single';
        this.isMultiple = mode === 'multiple' || mode === 'range';

        // Initialize flatpickr
        this.fp = flatpickr(this.$refs.input, {
            ...config,
            onChange: (selectedDates, dateStr) => {
                this.setFilter(filterName, dateStr);
            },
            onOpen: () => {
                this.$dispatch('modalfilter');
            },
            onClose: () => {
                this.$dispatch('modalfilter-close');
            },
        });
    },

    destroy() {
        if (this.fp) {
            this.fp.destroy();
        }
    }
})


// window.Alpine.data('global_date_picker_filter', date_picker_filter);
//
// function initPendingDateFilterPickers() {
//     document.querySelectorAll('[data-filter-date-picker-pending]').forEach(wrapper => {
//         // Remove x-ignore attribute
//         wrapper.removeAttribute('x-ignore');
//         wrapper.removeAttribute('data-filter-date-picker-pending');
//
//         // Use nextTick to ensure DOM updates are processed
//         queueMicrotask(() => {
//             // Initialize Alpine on this element
//             window.Alpine.initTree(wrapper);
//         });
//     });
// }
//
//
// initPendingDateFilterPickers();
// // Fires after new content is swapped in
// document.body.addEventListener('htmx:afterSwap', (e) => {
//     initPendingDateFilterPickers();
// });
//
// // Fires when navigating back/forward
// document.body.addEventListener('htmx:historyRestore', (e) => {
//     initPendingDateFilterPickers();
// });
