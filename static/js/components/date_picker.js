export const date_picker = (config, defaultDate) => ({
    fp: null,
    isMultiple: false,
    isRange: false,

    init() {
        this.setup();
    },

    setup() {
        this.isMultiple = config.mode === 'multiple' || config.mode === 'range';
        this.isRange = config.mode === 'range';

        this.handleInitialValue(defaultDate);

        const inputEl = this.$refs.input;
        if (!inputEl) return;

        if (this.fp) this.fp.destroy();

        this.fp = window.flatpickr(inputEl, {
            ...config,
            defaultDate: this.transformDefaultDate(defaultDate),
            clickOpens: !inputEl.disabled,
            onChange: (selectedDates) => {
                if (this.isRange && selectedDates.length === 1) {
                    return;
                }
                this.updateHiddenInputs(selectedDates);
            },
            onReady: (selectedDates) => this.updateHiddenInputs(selectedDates),
            onClose: (selectedDates) => {
                this.updateHiddenInputs(selectedDates);
            }
        });

        // Prevent change event propogation on certain conditions,
        // like when in range mode and only one date is selected.
        inputEl.addEventListener('change', (e) => {
            if (this.isRange && this.fp.selectedDates.length === 1) {
                e.stopPropagation();
                e.preventDefault();
            }
        }, { capture: true });
    },

    transformDefaultDate(defaultDate) {
        if (!defaultDate) return null;

        // Handle array or comma-separated string
        const dates = Array.isArray(defaultDate)
            ? defaultDate
            : [defaultDate];

        const transformed = dates.map(d => {
            if (typeof d !== 'string') return d;

            // Check if this is a time-only value (year 0001)
            if (d.startsWith('0001-01-01T')) {
                // Extract time portion
                const timeMatch = d.match(/T(\d{2}):(\d{2}):(\d{2})/);
                if (timeMatch) {
                    // Create a date with today's date but the specified time
                    const now = new Date();
                    return new Date(now.getFullYear(), now.getMonth(), now.getDate(),
                        parseInt(timeMatch[1]), parseInt(timeMatch[2]), parseInt(timeMatch[3]));
                }
            }

            return d;
        });

        // Return single date or array based on input
        return this.isMultiple ? transformed : transformed[0];
    },

    handleInitialValue(defaultDate) {
        if (!defaultDate) return;

        // If it's a multiple/range, it might be an array or a comma-separated string
        const dates = Array.isArray(defaultDate)
            ? defaultDate
            : defaultDate.split(',').filter(d => d.trim() !== '');

        // Parse dates more carefully, especially for time-only values
        const parsedDates = dates.map(d => {
            // Check if this is a time-only value (year 0001)
            if (d.startsWith('0001-01-01T')) {
                // Extract time portion
                const timeMatch = d.match(/T(\d{2}):(\d{2}):(\d{2})/);
                if (timeMatch) {
                    // Create a date with today's date but the specified time
                    const now = new Date();
                    const date = new Date(now.getFullYear(), now.getMonth(), now.getDate(),
                        parseInt(timeMatch[1]), parseInt(timeMatch[2]), parseInt(timeMatch[3]));
                    return isNaN(date.getTime()) ? null : date;
                }
            }

            // For regular dates, parse normally
            const date = new Date(d);
            return isNaN(date.getTime()) ? null : date;
        }).filter(d => d !== null);

        this.updateHiddenInputs(parsedDates);
    },

    updateHiddenInputs(selectedDates) {
        const container = this.$el;
        if (!container || !this.$refs.input) return;

        // Skip updating if this is a range and only one date was selected.
        if (this.isRange && selectedDates.length === 1) {
            return;
        }

        // Only remove hidden inputs that we created (matching our data-name)
        container.querySelectorAll(`input[type=hidden][name="${this.$refs.input.dataset.name}"]`).forEach(el => el.remove());

        if (!selectedDates || selectedDates.length === 0) {
            this.addHiddenInput('');
            return;
        }

        selectedDates.forEach(date => {
            // Extract components
            const y = this.padYear(date.getFullYear());
            const m = this.pad(date.getMonth() + 1);
            const d = this.pad(date.getDate());
            const hh = this.pad(date.getHours());
            const mm = this.pad(date.getMinutes());
            const ss = this.pad(date.getSeconds());

            let finalStr;

            if (config.noCalendar) {
                // Time Picker only: Force Year 1
                finalStr = `0001-01-01T${hh}:${mm}:${ss}.000`;
            } else if (!config.enableTime) {
                // Date Picker only: Force Midnight
                finalStr = `${y}-${m}-${d}T00:00:00.000`;
            } else {
                // Full DateTime
                finalStr = `${y}-${m}-${d}T${hh}:${mm}:${ss}.000`;
            }
            this.addHiddenInput(finalStr);
        });
    },

    pad: (n) => n.toString().padStart(2, '0'),
    padYear: (n) => n.toString().padStart(4, '0'),

    addHiddenInput(value) {
        const input = document.createElement('input');
        input.type = 'hidden';
        input.name = this.$refs.input.dataset.name;
        input.value = value;
        this.$el.appendChild(input);
    },

    destroy() {
        if (this.fp) this.fp.destroy();
    }
});