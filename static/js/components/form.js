function disabledFieldValues(el) {
    if (!el.name) return null;

    const tag = el.tagName.toLowerCase();
    const type = (el.type || '').toLowerCase();

    if (['button', 'submit', 'reset', 'image', 'file'].includes(type)) return null;
    if (type === 'radio') return el.checked ? [el.value] : [];
    if (type === 'checkbox') return [el.checked ? (el.value || 'true') : 'false'];
    if (tag === 'select' && el.multiple) {
        return Array.from(el.selectedOptions).map(option => option.value);
    }

    return [el.value ?? ''];
}

function collectDisabledFieldValues(form) {
    const values = new Map();
    const controls = form.querySelectorAll('input[name]:disabled, select[name]:disabled, textarea[name]:disabled');

    controls.forEach(el => {
        const fieldValues = disabledFieldValues(el);
        if (fieldValues === null) return;
        if (!values.has(el.name)) values.set(el.name, []);
        values.get(el.name).push(...fieldValues);
    });

    return values;
}

export function registerDisabledFormSubmission() {
    if (window.__iridiumDisabledFormSubmissionRegistered) return;
    window.__iridiumDisabledFormSubmissionRegistered = true;

    document.body.addEventListener('htmx:configRequest', event => {
        const form = event.detail?.elt?.closest?.('form');
        const formData = event.detail?.formData;
        if (!form || !formData) return;

        appendFormConfirmation(form, formData);

        collectDisabledFieldValues(form).forEach((values, name) => {
            formData.delete(name);
            values.forEach(value => formData.append(name, value));
        });
    });
}

export function appendFormConfirmation(form, formData) {
    if (form.dataset.iridiumConfirmation !== 'confirmed') return;

    formData.set('_iridium_confirmation', 'confirmed');
    delete form.dataset.iridiumConfirmation;
}

// The form data will keep track of the fields the user has touched.
// We can't rely on just afterStateUpdated chains to know what validation errors to display.
// If a user fails another field, then goes elsewhere to update another field, that validation error
// will disappear on the original field. This implicitly indicates there is no longer an error with that field, which is untrue.
export const RECORD_CHANGE_WARNING_EVENT = 'iridium:record-change-warning';
export const RECORD_DELETE_WARNING_EVENT = 'iridium:record-delete-warning';

export default (touchedFields = [], recordChange = {}) => ({
    touched: new Set(),
    recordChangeHandler: null,
    recordDeleteHandler: null,
    lastRecordEventAt: 0,

    markTouched(name) {
        if (!name) return;
        this.touched.add(name);
    },

    isTouched(name) {
        return this.touched.has(name);
    },

    init() {
        touchedFields.forEach(name => this.markTouched(name));

        this.$el.addEventListener('focusout', (e) => {
            const name = e.target.dataset?.name || e.target.name;
            this.markTouched(name);
        }, true);

        this.$el.addEventListener('change', (e) => {
            const name = e.target.dataset?.name || e.target.name;
            this.markTouched(name);
        }, true);

        // Listen for custom touched events (for components like date picker)
        this.$el.addEventListener('touched', (e) => {
            this.markTouched(e.detail?.name);
        }, true);

        if (recordChange.enabled && recordChange.recordId && this.$el.id) {
            this.recordChangeHandler = event => this.handleRecordEvent(event.detail, RECORD_CHANGE_WARNING_EVENT);
            this.recordDeleteHandler = event => this.handleRecordEvent(event.detail, RECORD_DELETE_WARNING_EVENT);
            document.body.addEventListener(`record-changed-${this.$el.id}`, this.recordChangeHandler);
            document.body.addEventListener(`record-deleted-${this.$el.id}`, this.recordDeleteHandler);
        }
    },

    handleRecordEvent(detail = {}, warningEvent) {
        if (this.$el.isConnected === false) {
            this.destroy();
            return;
        }
        if (!detail.allRecords && String(detail.recordId ?? '') !== String(recordChange.recordId ?? '')) return;
        if (detail.originInstance && detail.originInstance === recordChange.instanceId) return;

        const changedAt = Number(detail.changedAt);
        const observedAt = Number(recordChange.observedAt);
        if (!Number.isSafeInteger(changedAt) || changedAt <= observedAt || changedAt <= this.lastRecordEventAt) return;

        this.lastRecordEventAt = changedAt;
        document.dispatchEvent(new CustomEvent(warningEvent, {
            detail: {
                form: this.$el,
                changedAt,
            },
        }));
    },

    destroy() {
        if (!this.recordChangeHandler || !this.$el.id) return;
        document.body.removeEventListener(`record-changed-${this.$el.id}`, this.recordChangeHandler);
        document.body.removeEventListener(`record-deleted-${this.$el.id}`, this.recordDeleteHandler);
        this.recordChangeHandler = null;
        this.recordDeleteHandler = null;
    },

    getTouchedFields() {
        return Array.from(this.touched).join(',');
    }
})
