export const date_picker = (config, defaultDate) => ({
    fp: null,
    isMultiple: false,

    init() {
        const mode = config.mode || 'single';
        this.isMultiple = mode === 'multiple' || mode === 'range';

        this.fp = flatpickr(this.$refs.input, {
            ...config,
            defaultDate: defaultDate,
            onChange: (selectedDates, _dateStr, instance) => {
                this.updateHiddenInputs(selectedDates, instance);
            },
            onReady: (selectedDates, _dateStr, instance) => {
                this.updateHiddenInputs(selectedDates, instance);
            },
        });
    },

    updateHiddenInputs(selectedDates, instance) {
        const container = this.$refs.container;
        container.querySelectorAll('input[type=hidden]').forEach(el => el.remove());

        if (!selectedDates || selectedDates.length === 0) {
            this.addHiddenInput('');
            return;
        }

        selectedDates.forEach(date => {
            // Flatpickr gives us a Date object based on local time
            const localHours = date.getHours();
            const localMinutes = date.getMinutes();
            const localSeconds = date.getSeconds();

            let processedDate = new Date(date.getTime());

            if (config.noCalendar) {
                // TIME ONLY: Set Date to 0001-01-01 and set UTC time to local selection
                processedDate.setUTCFullYear(1, 0, 1);
                processedDate.setUTCHours(localHours, localMinutes, localSeconds, 0);
            } else if (!config.enableTime) {
                // DATE ONLY: Force UTC Midnight
                processedDate.setUTCHours(0, 0, 0, 0);
            } else {
                // DATE + TIME: Preserve the date, but map local time numbers to UTC
                processedDate.setUTCHours(localHours, localMinutes, localSeconds, 0);
            }

            this.addHiddenInput(processedDate.toISOString());
        });
    },

    addHiddenInput(value) {
        const input = document.createElement('input');
        input.type = 'hidden';
        input.name = this.$refs.input.dataset.name;
        input.value = value;
        this.$refs.container.appendChild(input);
    },

    destroy() {
        if (this.fp) this.fp.destroy();
    }
})
window.Alpine.data('global_date_picker', date_picker);

function initPendingDatePickers() {
    document.querySelectorAll('[data-form-date-picker-pending]').forEach(wrapper => {
        // Remove x-ignore attribute
        wrapper.removeAttribute('x-ignore');
        wrapper.removeAttribute('data-form-date-picker-pending');

        // Initialize Alpine on this element
        queueMicrotask(() => window.Alpine.initTree(wrapper));
    });
}
initPendingDatePickers();
// Fires after new content is swapped in
document.body.addEventListener('htmx:afterSwap', (e) => {
    initPendingDatePickers();
});

// Fires when navigating back/forward
document.body.addEventListener('htmx:historyRestore', (e) => {
    initPendingDatePickers();
});
