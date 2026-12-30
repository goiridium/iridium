import { t } from '../utils/i18n.js';

// How long a save waits for uploads before the form says so.
const uploadsNoticeDelay = 1000;

export function appendFormConfirmation(form, formData) {
    if (form.dataset.iridiumConfirmation !== 'confirmed') return;

    formData.set('_iridium_confirmation', 'confirmed');
    delete form.dataset.iridiumConfirmation;
}

export const UNSAVED_CHANGES_REQUEST_EVENT = 'iridium:unsaved-changes-request';

const internalFormFieldNames = new Set([
    '_touched',
    '_iridium_state',
    '_iridium_meta',
    '_iridium_confirmation',
]);

function formControls(form) {
    if (form?.elements) return Array.from(form.elements);
    return Array.from(form?.querySelectorAll?.('input[name], select[name], textarea[name]') || []);
}

function fileSnapshot(files) {
    return Array.from(files || []).map(file => ({
        name: file?.name || '',
        size: Number(file?.size || 0),
        lastModified: Number(file?.lastModified || 0),
        type: file?.type || '',
    }));
}

const unsavedChangesBaselineKey = Symbol('iridiumUnsavedChangesBaseline');

// Keep the comparison independent of FormData so disabled controls and file
// metadata can be handled consistently before a request is submitted.
export function serializeFormState(form) {
    const values = [];

    formControls(form).forEach(control => {
        const name = control?.name;
        if (!name || internalFormFieldNames.has(name) || control.disabled) return;

        const tag = String(control.tagName || '').toLowerCase();
        const type = String(control.type || '').toLowerCase();
        if (!['input', 'select', 'textarea'].includes(tag)) return;
        if (['button', 'submit', 'reset', 'image'].includes(type)) return;
        if (type === 'radio' || type === 'checkbox') {
            if (!control.checked) return;
            values.push([name, control.value || (type === 'checkbox' ? 'true' : 'on')]);
            return;
        }
        if (type === 'file') {
            values.push([name, fileSnapshot(control.files)]);
            return;
        }
        if (tag === 'select' && control.multiple) {
            const options = control.selectedOptions || Array.from(control.options || []).filter(option => option.selected);
            values.push([name, Array.from(options).map(option => option.value)]);
            return;
        }
        values.push([name, control.value ?? '']);
    });

    return JSON.stringify(values);
}

export function isFormDirty(form) {
    return form?.dataset?.iridiumUnsavedChanges === 'true' &&
        form?.dataset?.iridiumFormDirty === 'true';
}

export function getDirtyForms(root = globalThis.document) {
    if (!root) return [];
    const forms = [];
    if (root.matches?.('form[data-iridium-unsaved-changes="true"][data-iridium-form-dirty="true"]')) {
        forms.push(root);
    }
    forms.push(...Array.from(root.querySelectorAll?.(
        'form[data-iridium-unsaved-changes="true"][data-iridium-form-dirty="true"]',
    ) || []));
    return forms;
}

// Set from when someone agrees to leave their changes until the page unloads.
let leaving = false;

// Keeps the browser from asking about unsaved changes for the page load that
// follows. Only that one: the page stays if it is a download, say.
export function leaveWithoutSaving() {
    leaving = true;
    globalThis.window?.addEventListener?.('beforeunload', () => {
        setTimeout(() => { leaving = false; });
    }, { once: true });
}

function requestTargetSelector(element) {
    return element?.getAttribute?.('hx-target') || element?.closest?.('[hx-target]')?.getAttribute?.('hx-target') || '';
}

function requestSource(detail = {}) {
    return detail?.ctx?.sourceElement;
}

function requestEvent(detail = {}) {
    return detail?.ctx?.sourceEvent;
}

function requestTarget(detail = {}) {
    return detail?.ctx?.target;
}

function requestResponse(detail = {}) {
    return detail?.ctx?.response;
}

function responseHeader(response, name) {
    return response?.headers?.get?.(name);
}

export function isHtmxNavigationRequest(detail = {}) {
    const element = requestSource(detail);
    if (!element) return false;
    const containingForm = element.closest?.('form');
    const triggeringEvent = requestEvent(detail);
    if (containingForm?.dataset?.iridiumConfirmation === 'confirmed') return false;
    if (containingForm && (
        element === containingForm ||
        triggeringEvent?.type === 'submit' ||
        triggeringEvent?.submitter === element
    )) return false;

    const target = requestTarget(detail);
    const targetSelector = requestTargetSelector(element);
    if (target?.id === 'modal-content' || targetSelector === '#modal-content') return false;
    if (target?.id === 'sidebar' || targetSelector === '#sidebar') return false;
    if (target?.id === 'content' || target?.matches?.('[data-content]') || targetSelector === '#content') return true;

    const pushURL = element.getAttribute?.('hx-push-url') || element.closest?.('[hx-push-url]')?.getAttribute?.('hx-push-url');
    if (pushURL && pushURL !== 'false') return true;

    if (element.matches?.('a[hx-get], a[hx-boost], [hx-boost="true"]')) return true;
    return element.matches?.('a') && Boolean(element.closest?.('[hx-boost="true"]'));
}

export function findUnsavedFormForRequest(detail = {}, root = globalThis.document) {
    if (!isHtmxNavigationRequest(detail)) return null;
    return getDirtyForms(root)[0] || null;
}

// The form data will keep track of the fields the user has touched.
// We can't rely on just afterStateUpdated chains to know what validation errors to display.
// If a user fails another field, then goes elsewhere to update another field, that validation error
// will disappear on the original field. This implicitly indicates there is no longer an error with that field, which is untrue.
export const RECORD_CHANGE_WARNING_EVENT = 'iridium:record-change-warning';
export const RECORD_DELETE_WARNING_EVENT = 'iridium:record-delete-warning';
export const RECORD_INVALID_WARNING_EVENT = 'iridium:record-invalid-warning';

export default (touchedFields = [], recordChange = {}, warnOnUnsavedChanges = false) => ({
    touched: new Set(),
    recordChangeHandler: null,
    recordDeleteHandler: null,
    recordInvalidHandler: null,
    lastRecordEventAt: 0,
    _submitInFlight: false,
    _submitBeforeRequestHandler: null,
    _submitAfterRequestHandler: null,
    unsavedChangesEnabled: Boolean(warnOnUnsavedChanges),
    unsavedChangesBaseline: '',
    unsavedChangesDirty: false,
    serverDirty: false,
    unsavedChangesInitialising: false,
    _beforeUnloadHandler: null,
    _focusoutHandler: null,
    _inputHandler: null,
    _changeHandler: null,
    _fileUploadHandler: null,
    _touchedHandler: null,
    _afterRequestHandler: null,
    _afterSettleHandler: null,
    _resetHandler: null,
    // Declared so each form keeps its own: Alpine stores a property a
    // component never declared on the outermost component, shared by all.
    _savePending: false,
    _localEditGeneration: 0,
    _savedFormHandler: null,
    // What the form says beside its submit button.
    submitNotice: '',
    _uploadsWaitHandler: null,
    _uploadsNoticeTimer: null,

    markTouched(name) {
        if (!name) return;
        this.touched.add(name);
        this.$el.__iridiumFormStateTouched ||= new Set();
        this.$el.__iridiumFormStateTouched.add(name);
    },

    isTouched(name) {
        return this.touched.has(name);
    },

    isDirty() {
        return this.unsavedChangesEnabled && this.unsavedChangesDirty;
    },

    updateDirtyState(event) {
        if (!this.unsavedChangesEnabled) return;
        if (this._savePending && !event?.isTrusted) return;
        if (event?.isTrusted) this._savePending = false;
        // Alpine and HTMX use synthetic events while controls are being
        // hydrated. Ignore those until the first settled baseline, while
        // retaining support for a real user edit that happens immediately.
        if (this.unsavedChangesInitialising && (!event || event.isTrusted === false)) return;
        if (this.$el.dataset?.iridiumStateDirty !== undefined) {
            this.serverDirty = this.$el.dataset.iridiumStateDirty === 'true';
        }
        const dirty = this.serverDirty || serializeFormState(this.$el) !== this.unsavedChangesBaseline;
        if (dirty === this.unsavedChangesDirty) {
            // HTMX morphs can reset the server-rendered marker without changing
            // the client-side dirty state.
            if (this.$el.dataset) this.$el.dataset.iridiumFormDirty = dirty ? 'true' : 'false';
            return;
        }

        this.unsavedChangesDirty = dirty;
        if (this.$el.dataset) this.$el.dataset.iridiumFormDirty = dirty ? 'true' : 'false';
        this.$el.dispatchEvent?.(new CustomEvent('iridium:form-dirty-change', {
            bubbles: true,
            detail: { form: this.$el, dirty },
        }));
    },

    markClean() {
        if (!this.unsavedChangesEnabled) return;
        this.unsavedChangesBaseline = serializeFormState(this.$el);
        this.$el[unsavedChangesBaselineKey] = this.unsavedChangesBaseline;
        this.serverDirty = false;
        this.unsavedChangesDirty = false;
        if (this.$el.dataset) this.$el.dataset.iridiumFormDirty = 'false';
    },

    handleSavedForm() {
        const editGeneration = this._localEditGeneration;
        this._savePending = true;
        this.$el[unsavedChangesBaselineKey] = '';
        this.serverDirty = false;
        this.unsavedChangesDirty = false;
        if (this.$el.dataset) this.$el.dataset.iridiumFormDirty = 'false';
        const settle = () => {
            // Always release the hold: a stuck _savePending would ignore every
            // later edit that arrives as a synthetic event (date pickers,
            // custom selects, uploads), so the form could never turn dirty.
            this._savePending = false;
            if (this._localEditGeneration !== editGeneration || this.$el.isConnected === false) return;
            if (this.$el.dataset?.iridiumStateDirty === 'true') return;
            this.markClean();
        };
        // The accepted checkpoint can arrive before Alpine has finished
        // restoring controls in the morphed form.
        if (typeof requestAnimationFrame === 'function') {
            requestAnimationFrame(() => requestAnimationFrame(settle));
        } else {
            setTimeout(settle, 0);
        }
    },

    handleAfterRequest(event) {
        if (!this.unsavedChangesEnabled) return;
        if (this.$el.__iridiumFormStateCoordinator) return;
        const source = requestSource(event.detail);
        const triggeringEvent = requestEvent(event.detail);
        // A live-field refresh can target the form itself, but it does not save the user's edits.
        // Only an explicitly submitted form is allowed to replace the initial baseline.
        const isFormSubmit = source === this.$el && triggeringEvent?.type === 'submit';
        if (!isFormSubmit) return;
        const response = requestResponse(event.detail);
        const status = Number(response?.status || 0);
        const reswap = responseHeader(response, 'HX-Reswap');
        const successful = status >= 200 && status < 400;
        if (successful && status !== 422 && reswap !== 'none') this.markClean();
    },

    isSubmitRequest(event) {
        const source = requestSource(event.detail);
        const triggeringEvent = requestEvent(event.detail);
        return source === this.$el && triggeringEvent?.type === 'submit';
    },

    setSubmitInFlight(event) {
        if (!this.isSubmitRequest(event)) return;
        this._submitInFlight = true;
    },

    clearSubmitInFlight(event) {
        if (!this.isSubmitRequest(event)) return;
        this._submitInFlight = false;
    },

    // Says that a save waits for uploads, once it has for a while. The form's
    // state (form_state.js) keeps the time it began to on the form.
    followUploadsWait() {
        clearTimeout(this._uploadsNoticeTimer);
        const since = this.$el.__iridiumUploadsWaitSince;
        if (!since) {
            this.submitNotice = '';
            return;
        }
        this._uploadsNoticeTimer = setTimeout(() => {
            this.submitNotice = t('ui.form.saving_after_uploads');
        }, since + uploadsNoticeDelay - Date.now());
    },

    isBusy() {
        return this.submitNotice !== '';
    },

    init() {
        this._localEditGeneration = 0;
        touchedFields.forEach(name => this.markTouched(name));

        this._uploadsWaitHandler = () => this.followUploadsWait();
        this.$el.addEventListener('iridium:form-uploads-wait', this._uploadsWaitHandler);
        // Alpine can set the component up again while a save waits.
        this.followUploadsWait();

        this._submitBeforeRequestHandler = event => this.setSubmitInFlight(event);
        this._submitAfterRequestHandler = event => this.clearSubmitInFlight(event);
        this.$el.addEventListener('htmx:before:request', this._submitBeforeRequestHandler);
        // finally:request fires for every request that reached before:request,
        // including ones stopped or failed before a response arrived.
        this.$el.addEventListener('htmx:finally:request', this._submitAfterRequestHandler);

        this._focusoutHandler = (e) => {
            const name = e.target.dataset?.name || e.target.name;
            this.markTouched(name);
        };
        this.$el.addEventListener('focusout', this._focusoutHandler, true);

        this._changeHandler = event => {
            if (event.isTrusted) this._localEditGeneration++;
            const name = event.target?.dataset?.name || event.target?.name;
            this.markTouched(name);
            if (this.unsavedChangesEnabled) this.updateDirtyState(event);
        };
        this.$el.addEventListener('change', this._changeHandler, true);

        // Listen for custom touched events (for components like date picker)
        this._touchedHandler = (e) => {
            if (!this.unsavedChangesInitialising) this._localEditGeneration++;
            this.markTouched(e.detail?.name);
            if (this.unsavedChangesEnabled) this.updateDirtyState(e);
        };
        this.$el.addEventListener('touched', this._touchedHandler, true);

        if (this.unsavedChangesEnabled) {
            // Alpine can reinitialize this component while morphing a live
            // response. Keep the baseline on the form node, which survives the
            // morph and is discarded naturally when the form is removed.
            // Ignore component-generated input/change events until the initial
            // Alpine/HTMX pass has settled. Those events describe hydration,
            // not a user edit, and must not make a freshly rendered form dirty.
            this.unsavedChangesInitialising = true;
            const persistedBaseline = this.$el[unsavedChangesBaselineKey] || '';
            const hasPersistedBaseline = persistedBaseline !== '';
            this.unsavedChangesBaseline = hasPersistedBaseline
                ? persistedBaseline
                : serializeFormState(this.$el);
            if (!hasPersistedBaseline) this.$el[unsavedChangesBaselineKey] = this.unsavedChangesBaseline;
            this.serverDirty = this.$el.dataset?.iridiumStateDirty === 'true';
            this.unsavedChangesDirty = this.serverDirty;
            if (this.$el.dataset) this.$el.dataset.iridiumFormDirty = this.serverDirty ? 'true' : 'false';

            this._inputHandler = event => {
                if (event.isTrusted) this._localEditGeneration++;
                this.updateDirtyState(event);
            };
            this._fileUploadHandler = event => {
                this._localEditGeneration++;
                this.updateDirtyState(event);
            };
            this.$el.addEventListener('input', this._inputHandler, true);
            this.$el.addEventListener('iridium:file-upload-complete', this._fileUploadHandler, true);

            this._afterRequestHandler = event => this.handleAfterRequest(event);
            this.$el.addEventListener('htmx:after:request', this._afterRequestHandler);
            this._savedFormHandler = () => this.handleSavedForm();
            this.$el.addEventListener('iridium:form-saved', this._savedFormHandler);
            // Morph responses re-apply server-rendered data attributes. Reconcile
            // the client dirty marker after the live response has settled.
            this._afterSettleHandler = event => this.updateDirtyState(event);
            this.$el.addEventListener('htmx:after:settle', this._afterSettleHandler);
            this._resetHandler = () => {
                if (typeof queueMicrotask === 'function') queueMicrotask(() => this.markClean());
                else setTimeout(() => this.markClean(), 0);
            };
            this.$el.addEventListener('reset', this._resetHandler);

            this._beforeUnloadHandler = event => {
                if (leaving || !this.isDirty()) return;
                event.preventDefault();
                event.returnValue = '';
            };
            globalThis.window?.addEventListener?.('beforeunload', this._beforeUnloadHandler);

            const settleBaseline = () => {
                this.unsavedChangesInitialising = false;
                if (hasPersistedBaseline) {
                    this.updateDirtyState();
                } else if (!this.serverDirty && !this.unsavedChangesDirty) {
                    this.markClean();
                }
            };
            if (typeof requestAnimationFrame === 'function') requestAnimationFrame(settleBaseline);
            else if (typeof queueMicrotask === 'function') queueMicrotask(settleBaseline);
        }

        if (recordChange.enabled && recordChange.recordId && this.$el.id) {
            this.recordChangeHandler = event => this.handleRecordEvent(event.detail, RECORD_CHANGE_WARNING_EVENT);
            this.recordDeleteHandler = event => this.handleRecordEvent(event.detail, RECORD_DELETE_WARNING_EVENT);
            this.recordInvalidHandler = event => this.handleRecordEvent(event.detail, RECORD_INVALID_WARNING_EVENT);
            document.body.addEventListener(`record-changed-${this.$el.id}`, this.recordChangeHandler);
            document.body.addEventListener(`record-deleted-${this.$el.id}`, this.recordDeleteHandler);
            document.body.addEventListener(`record-invalid-${this.$el.id}`, this.recordInvalidHandler);
        }

        this.$el.dispatchEvent?.(new CustomEvent('iridium:form-hydrated', {
            bubbles: true,
            detail: { form: this.$el },
        }));
    },

    handleRecordEvent(detail = {}, warningEvent) {
        const closingModal = this.$el.closest?.('[data-iridium-modal-closing="true"]');
        if (this.$el.isConnected === false || closingModal) {
            this.destroy();
            return;
        }
        // A submit is in flight: the save handler itself broadcasts
        // record-change/record-invalid/record-delete events as it works, and
        // the SSE stream can deliver them before the submit's 200 response
        // arrives. The response re-renders or closes the form anyway, so an
        // advisory landing in that window that could be our own save's echo is
        // dropped. One stamped by another copy of the form is someone else's
        // save crossing ours, and still warns.
        const fromAnotherForm = Boolean(detail.originInstance) && detail.originInstance !== recordChange.instanceId;
        if (this._submitInFlight && !fromAnotherForm) return;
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
                url: detail.url,
                title: detail.title,
                message: detail.message,
            },
        }));
    },

    destroy() {
        if (this.recordChangeHandler && this.$el.id) {
            document.body.removeEventListener(`record-changed-${this.$el.id}`, this.recordChangeHandler);
            document.body.removeEventListener(`record-deleted-${this.$el.id}`, this.recordDeleteHandler);
            document.body.removeEventListener(`record-invalid-${this.$el.id}`, this.recordInvalidHandler);
        }
        clearTimeout(this._uploadsNoticeTimer);
        if (this._uploadsWaitHandler) this.$el.removeEventListener?.('iridium:form-uploads-wait', this._uploadsWaitHandler);
        if (this._focusoutHandler) this.$el.removeEventListener?.('focusout', this._focusoutHandler, true);
        if (this._submitBeforeRequestHandler) this.$el.removeEventListener?.('htmx:before:request', this._submitBeforeRequestHandler);
        if (this._submitAfterRequestHandler) this.$el.removeEventListener?.('htmx:finally:request', this._submitAfterRequestHandler);
        if (this._inputHandler) this.$el.removeEventListener?.('input', this._inputHandler, true);
        if (this._changeHandler) this.$el.removeEventListener?.('change', this._changeHandler, true);
        if (this._fileUploadHandler) this.$el.removeEventListener?.('iridium:file-upload-complete', this._fileUploadHandler, true);
        if (this._touchedHandler) this.$el.removeEventListener?.('touched', this._touchedHandler, true);
        if (this._afterRequestHandler) this.$el.removeEventListener?.('htmx:after:request', this._afterRequestHandler);
        if (this._savedFormHandler) this.$el.removeEventListener?.('iridium:form-saved', this._savedFormHandler);
        if (this._afterSettleHandler) this.$el.removeEventListener?.('htmx:after:settle', this._afterSettleHandler);
        if (this._resetHandler) this.$el.removeEventListener?.('reset', this._resetHandler);
        if (this._beforeUnloadHandler) globalThis.window?.removeEventListener?.('beforeunload', this._beforeUnloadHandler);
        this.recordChangeHandler = null;
        this.recordDeleteHandler = null;
        this.recordInvalidHandler = null;
        this._uploadsWaitHandler = null;
        this._uploadsNoticeTimer = null;
        this._submitInFlight = false;
        this._submitBeforeRequestHandler = null;
        this._submitAfterRequestHandler = null;
        this._focusoutHandler = null;
        this._inputHandler = null;
        this._changeHandler = null;
        this._fileUploadHandler = null;
        this._touchedHandler = null;
        this._afterRequestHandler = null;
        this._afterSettleHandler = null;
        this._resetHandler = null;
        this._beforeUnloadHandler = null;
        delete this.$el.__iridiumFormStateTouched;
    },

    getTouchedFields() {
        return Array.from(this.touched).join(',');
    }
})
