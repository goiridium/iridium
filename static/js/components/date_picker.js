export const date_picker = (config, defaultDate) => ({
    fp: null, // flatpickr instance
    isMultiple: false,

    // The init method is automatically called by Alpine via x-init="init()"
    init() {
        const mode = config.mode || 'single';
        this.isMultiple = mode === 'multiple' || mode === 'range';

        // Initialize flatpickr
        this.fp = flatpickr(this.$refs.input, {
            ...config,
            defaultDate: defaultDate,
            enableTime: true,
            onChange: (selectedDates, _dateStr, instance) => {
                this.updateHiddenInputs(selectedDates, instance);
            },
            onReady: (selectedDates, _dateStr, instance) => {
                this.updateHiddenInputs(selectedDates, instance);
            },
        });
    },

    // This method remains the same
    updateHiddenInputs(selectedDates, instance) {
        const container = this.$refs.container;
        container.querySelectorAll('input[type=hidden]').forEach(el => el.remove());

        if (!selectedDates || selectedDates.length === 0) {
            const input = document.createElement('input');
            input.type = 'hidden';
            input.name = this.$refs.input.dataset.name;
            input.value = '';
            container.appendChild(input);
            return;
        }

        if (this.isMultiple) {
            selectedDates.forEach(date => {
                const input = document.createElement('input');
                input.type = 'hidden';
                input.name = this.$refs.input.dataset.name;
                input.value = instance.formatDate(date, instance.config.dateFormat);
                container.appendChild(input);
            });
        } else {
            const input = document.createElement('input');
            input.type = 'hidden';
            input.name = this.$refs.input.dataset.name;
            input.value = instance.formatDate(selectedDates[0], instance.config.dateFormat);
            container.appendChild(input);
        }
    }
})

window.Alpine.data('global_date_picker', date_picker);

// 2. Find all elements waiting for this component and initialize them
document.querySelectorAll('[data-form-date-picker-pending]').forEach(wrapper => {
    // Remove x-ignore attribute
    wrapper.removeAttribute('x-ignore');
    wrapper.removeAttribute('data-form-date-picker-pending');

    // Use nextTick to ensure DOM updates are processed
    queueMicrotask(() => {
        // Initialize Alpine on this element
        window.Alpine.initTree(wrapper);
    });
});