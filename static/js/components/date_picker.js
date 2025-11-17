window.dateTimePicker = dateTimePicker;
function dateTimePicker(config, defaultDate) {
    return {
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
    }
}