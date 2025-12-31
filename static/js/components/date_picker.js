export const date_picker = (config, defaultDate) => ({
    fp: null,
    isMultiple: false,

    init() {
        this.setup();
        window.addEventListener('iridium:init-plugins', () => {
            if (!this.instance) this.setup();
        });
    },

    setup() {
        this.isMultiple = config.mode === 'multiple' || config.mode === 'range';

        // 1. Manually insert the hidden input immediately
        // This ensures the form has data even if Flatpickr fails to init
        this.handleInitialValue(defaultDate);

        // 2. Initialize Flatpickr on the next tick
        window.Alpine.nextTick(() => {
            const inputEl = this.$refs.input;
            if (!inputEl) return;

            // Transform defaultDate for Flatpickr
            const flatpickrDefault = this.transformDefaultDate(defaultDate);

            this.fp = flatpickr(inputEl, {
                ...config,
                defaultDate: flatpickrDefault, // Use transformed date
                // If the input is disabled, don't let the user open the picker,
                // but the hidden input already exists from step 1.
                clickOpens: !inputEl.disabled,
                onChange: (selectedDates) => this.updateHiddenInputs(selectedDates),
                onReady: (selectedDates) => this.updateHiddenInputs(selectedDates),
            });
        });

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

        // Only remove hidden inputs that we created (matching our data-name)
        container.querySelectorAll(`input[type=hidden][name="${this.$refs.input.dataset.name}"]`).forEach(el => el.remove());

        if (!selectedDates || selectedDates.length === 0) {
            this.addHiddenInput('');
            return;
        }

        selectedDates.forEach(date => {
            const y = date.getFullYear();
            const m = date.getMonth() + 1;
            const d = date.getDate();
            const hh = date.getHours();
            const mm = date.getMinutes();
            const ss = date.getSeconds();

            let finalStr;

            // Manual construction to prevent JS "Year 1" LMT bugs
            if (config.noCalendar) {
                finalStr = `0001-01-01T${this.pad(hh)}:${this.pad(mm)}:${this.pad(ss)}.000`;
            } else if (!config.enableTime) {
                finalStr = `${this.padYear(y)}-${this.pad(m)}-${this.pad(d)}T00:00:00.000`;
            } else {
                finalStr = `${this.padYear(y)}-${this.pad(m)}-${this.pad(d)}T${this.pad(hh)}:${this.pad(mm)}:${this.pad(ss)}.000`;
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
