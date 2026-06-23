export const date_picker = () => ({
    fp: null,
    isMultiple: false,
    isMultipleOrRange: false,
    isRange: false,
    inputElement: null,
    _config: {},
    _defaultDate: null,

    init() {
        // Read config from data attributes (CSP-safe, no function args)
        const rawConfig = this.$el.dataset.pickerConfig;
        const rawDefault = this.$el.dataset.pickerDefault;
        if (rawConfig) {
            try { this._config = JSON.parse(rawConfig); } catch { this._config = {}; }
        }
        if (rawDefault) {
            try { this._defaultDate = JSON.parse(rawDefault); } catch { this._defaultDate = rawDefault; }
        }

        this.setup();
        this.listenForExternalClear()
    },

    setup() {
        const config = this._config;
        const defaultDate = this._defaultDate;

        this.isMultiple = config.mode === 'multiple';
        this.isRange = config.mode === 'range';
        this.isMultipleOrRange = this.isMultiple || this.isRange;

        this.handleInitialValue(defaultDate);

        const inputEl = this.$refs.input;
        if (!inputEl) return;
        this.inputElement = inputEl;

        if (this.fp) this.fp.destroy();

        this.fp = window.flatpickr(inputEl, {
            ...config,
            defaultDate: this.transformDefaultDate(defaultDate),
            closeOnSelect: !this.isMultipleOrRange,
            clickOpens: !inputEl.disabled,
            onChange: (selectedDates) => {
                this.updateHiddenInputs(selectedDates);
                if (!this.isRange || selectedDates.length === 2) {
                    this.dispatchChange(selectedDates);
                }
            },
            onReady: (selectedDates) => {
                this.updateHiddenInputs(selectedDates);
            },
            onClose: (selectedDates) => {
                this.updateHiddenInputs(selectedDates);
                if (this.isMultiple || (this.isRange && selectedDates.length === 2)) {
                    this.dispatchChange(selectedDates);
                }
                this.triggerTouched();
            }
        });

        // Watch for external clears via Alpine (e.g. clearAllFilters sets filters = {})
        this.$watch(() => this.$el.closest('[x-data]')?.__x?.$data?.filters?.[inputEl.dataset.name], (val) => {
            if ((val === undefined || val === '' || val === null) && this.fp?.selectedDates?.length > 0) {
                this.fp.clear();
                this.updateHiddenInputs([]);
            }
        });
    },


    listenForExternalClear() {
        window.addEventListener('table-filter:clear', (e) => {
            if (e.detail.name === this.$refs.input?.dataset.name && this.fp) {
                this.fp.clear();
                this.updateHiddenInputs([]);
            }
        });
    },

    dispatchChange(selectedDates) {
        const inputEl = this.$refs.input;
        const value = selectedDates.length > 0 ? inputEl.value : '';
        const detail = {
            name: inputEl.dataset.name,
            value,
            dates: selectedDates,
        };

        if (inputEl.dataset.tableFilterBroadcast === 'true') {
            inputEl.dispatchEvent(new CustomEvent('iridium:field-broadcast', {
                bubbles: true,
                composed: true,
                detail: {
                    ...detail,
                    tableScoped: true,
                }
            }));
        }

        if (inputEl.dataset.broadcast === 'true') {
            window.dispatchEvent(new CustomEvent('iridium:field-broadcast', {
                detail: {
                    ...detail,
                    global: true,
                }
            }));
        }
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
        return this.isMultipleOrRange ? transformed : transformed[0];
    },

    triggerHtmx() {
        // Dispatch a change event with a special detail flag
        // that our listener above will allow to pass through.
        this.$nextTick(() => {
            const event = new CustomEvent('change', {
                bubbles: true,
                cancelable: true,
                detail: { finalized: true }
            });
            this.inputElement.dispatchEvent(event);
        });
    },

    // triggerTouched adds this input to the form's list of touched inputs
    triggerTouched() {
        const event = new CustomEvent('touched', {
            bubbles: true,
            cancelable: true,
            detail: {name: this.inputElement.dataset.name },
        });
        this.inputElement.dispatchEvent(event);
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

            if (this._config.noCalendar) {
                // Time Picker only: Force Year 1
                finalStr = `0001-01-01T${hh}:${mm}:${ss}.000`;
            } else if (!this._config.enableTime) {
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
