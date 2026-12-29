import { CONFIRMATION_CANCELLED_EVENT } from '../utils/popovers.js';
import {
    RECORD_CHANGE_WARNING_EVENT,
    RECORD_DELETE_WARNING_EVENT,
    RECORD_INVALID_WARNING_EVENT,
    UNSAVED_CHANGES_REQUEST_EVENT,
    findUnsavedFormForRequest,
    isFormDirty,
    leaveWithoutSaving,
} from './form.js';
import { onHtmxEvent } from '../utils/htmx_events.js';
import { t } from '../utils/i18n.js';
import { createPressOrigin } from '../utils/press_origin.js';
import { createHistoryReturn, isHistoryRestore } from '../utils/history_return.js';
import { currentPanelPath } from './panel_routes.js';

// A record advisory's URL arrives in the server's SSE payload. Follow it only
// to a page of this site: never a javascript: URL or another origin.
function sameSitePageURL(url) {
    if (!url) return null;
    try {
        const resolved = new URL(url, window.location.href);
        if (resolved.protocol !== 'http:' && resolved.protocol !== 'https:') return null;
        if (resolved.origin !== window.location.origin) return null;
        return resolved.href;
    } catch {
        return null;
    }
}

// The requests someone agreed to leave a changed form for.
const agreedRequests = new WeakSet();

export default () => ({
    title: t('ui.confirm.title'),
    message: t('ui.confirm.message'),
    cancelLabel: t('ui.actions.cancel'),
    proceedLabel: t('ui.actions.continue'),
    singleOption: false,
    issueRequest: null,
    dropRequest: null,
    customCallback: null,
    confirmationElement: null,
    confirmationKind: null,
    queuedRecordAdvisory: null,
    dialog: null,
    _historyReturn: null,
    // The history entry to go back to if this confirmation, for a page Back
    // or Forward reached, is cancelled.
    _returnEntry: null,
    _dialogCancelHandler: null,
    _dialogClickHandler: null,
    _dialogKeydownHandler: null,
    _pressOrigin: null,
    _htmxConfirmHandler: null,
    _navigationGuardHandler: null,
    _fullLoadHandler: null,
    _removeAfterSwap: null,
    _unsavedChangesHandler: null,
    _formConfirmationHandler: null,
    _recordChangeHandler: null,
    _recordDeleteHandler: null,
    _recordInvalidHandler: null,

    init() {
        this.dialog = this.$refs.dialog

        this._dialogCancelHandler = (e) => {
            e.preventDefault()
            e.stopPropagation()
            this.cancel()
        };
        this.dialog.addEventListener('cancel', this._dialogCancelHandler)

        // A click on the backdrop targets the dialog itself. Only one whose
        // press began there too cancels: a drag from inside the dialog, such
        // as a text selection, released over the backdrop does not. While
        // the dialog is open every press lands on it or inside it.
        this._pressOrigin = createPressOrigin(this.dialog)
        this._pressOrigin.start()
        this._dialogClickHandler = (e) => {
            if (e.target !== this.dialog || this._pressOrigin?.target() !== this.dialog) return
            e.preventDefault()
            e.stopPropagation()
            this.cancel()
        };
        this.dialog.addEventListener('click', this._dialogClickHandler)

        this._dialogKeydownHandler = (e) => {
            if (e.key !== 'Escape') return
            e.stopPropagation()
        };
        this.dialog.addEventListener('keydown', this._dialogKeydownHandler)

        // Handle HTMX confirmations (both regular and custom)
        this._htmxConfirmHandler = (e) => {
            const confirmation = this.resolveConfirmation(e)
            if (!confirmation.message) return
            e.preventDefault()

            this.title = confirmation.title || t('ui.confirm.title')
            this.message = confirmation.message
            this.cancelLabel = t('ui.actions.cancel')
            this.proceedLabel = confirmation.button || t('ui.actions.continue')
            this.singleOption = false
            const { ctx, issueRequest } = e.detail
            this.issueRequest = () => {
                if (ctx && confirmation.kind === 'unsaved-changes') agreedRequests.add(ctx)
                issueRequest()
            }
            this.dropRequest = e.detail.dropRequest
            this.customCallback = null
            this.confirmationElement = e.detail?.ctx?.sourceElement
            this.confirmationKind = confirmation.kind || 'htmx'
            // Back and Forward have moved the address already. A second one
            // while the dialog asks keeps the first one's way back.
            if (!isHistoryRestore(e.detail?.ctx)) {
                this._returnEntry = null
            } else if (!this._returnEntry) {
                this._returnEntry = this._historyReturn?.entryLeft() ?? null
            }
            this.dialog.showModal()
        };
        document.addEventListener('htmx:confirm', this._htmxConfirmHandler)
        this._historyReturn = createHistoryReturn()
        this._historyReturn.start()

        this._navigationGuardHandler = (e) => {
            const ctx = e.detail?.ctx;
            if (!ctx) return;
            // HTMX only enters its confirmation flow when a question is set.
            if (!ctx.confirm && findUnsavedFormForRequest({ ctx })) {
                ctx.confirm = t('ui.form.unsaved_changes_message');
            }
        };
        document.addEventListener('htmx:config:request', this._navigationGuardHandler)

        // The answer can be a full page load, as it is for another panel's
        // page. The browser would ask what has just been answered here.
        this._fullLoadHandler = (e) => {
            const ctx = e.detail?.ctx;
            if (!agreedRequests.has(ctx)) return;
            if (ctx.hx?.redirect || ctx.hx?.refresh === 'true') leaveWithoutSaving();
        };
        document.addEventListener('htmx:after:request', this._fullLoadHandler)

        // Back or Forward replaced the page this asks about, so the question
        // goes with it, unanswered: also one that has a single answer.
        this._removeAfterSwap = onHtmxEvent('htmx:after:swap', (e) => {
            if (!this.dialog?.open || !isHistoryRestore(e.detail?.ctx)) return
            this.singleOption = false
            this.cancel()
        })

        this._unsavedChangesHandler = (e) => {
            const form = e.detail?.form
            if (!isFormDirty(form)) return

            // Keep the existing confirmation in control if another dialog is
            // already open. The caller can retry the close after it is settled.
            if (this.dialog.open) {
                e.detail.handled = true
                return
            }

            e.detail.handled = true
            this.title = t('ui.form.unsaved_changes_title')
            this.message = t('ui.form.unsaved_changes_message')
            this.cancelLabel = t('ui.actions.cancel')
            this.proceedLabel = t('ui.actions.continue')
            this.singleOption = false
            this.issueRequest = null
            this.customCallback = (confirmed) => {
                if (confirmed && form.isConnected) e.detail.proceed?.()
            }
            this.confirmationElement = form
            this.confirmationKind = 'unsaved-changes'
            this.dialog.showModal()
        };
        document.addEventListener(UNSAVED_CHANGES_REQUEST_EVENT, this._unsavedChangesHandler)

        this._formConfirmationHandler = (e) => {
            const form = e.target?.closest?.('form')
            if (!form || !e.detail?.message) return

            this.title = e.detail.title || t('ui.confirm.title')
            this.message = e.detail.message
            this.cancelLabel = t('ui.actions.cancel')
            this.proceedLabel = t('ui.actions.continue')
            this.singleOption = false
            this.issueRequest = null
            this.customCallback = (confirmed) => {
                if (!confirmed || !form.isConnected) return
                form.dataset.iridiumConfirmation = 'confirmed'
                form.requestSubmit()
            }
            this.confirmationElement = form
            this.confirmationKind = 'form'
            this.dialog.showModal()
        };
        document.addEventListener('iridium:form-confirmation', this._formConfirmationHandler)

        this._recordChangeHandler = (e) => {
            this.handleRecordAdvisory('record-change', e.detail)
        };
        document.addEventListener(RECORD_CHANGE_WARNING_EVENT, this._recordChangeHandler)

        this._recordDeleteHandler = (e) => {
            this.handleRecordAdvisory('record-delete', e.detail)
        };
        document.addEventListener(RECORD_DELETE_WARNING_EVENT, this._recordDeleteHandler)

        this._recordInvalidHandler = (e) => {
            this.handleRecordAdvisory('record-invalid', e.detail)
        };
        document.addEventListener(RECORD_INVALID_WARNING_EVENT, this._recordInvalidHandler)
    },

    destroy() {
        if (this._dialogCancelHandler) {
            this.dialog?.removeEventListener('cancel', this._dialogCancelHandler);
            this._dialogCancelHandler = null;
        }
        if (this._dialogClickHandler) {
            this.dialog?.removeEventListener('click', this._dialogClickHandler);
            this._dialogClickHandler = null;
        }
        if (this._dialogKeydownHandler) {
            this.dialog?.removeEventListener('keydown', this._dialogKeydownHandler);
            this._dialogKeydownHandler = null;
        }
        this._pressOrigin?.stop();
        this._pressOrigin = null;
        this._historyReturn?.stop();
        this._historyReturn = null;
        if (this._htmxConfirmHandler) {
            document.removeEventListener('htmx:confirm', this._htmxConfirmHandler);
            this._htmxConfirmHandler = null;
        }
        if (this._navigationGuardHandler) {
            document.removeEventListener('htmx:config:request', this._navigationGuardHandler);
            this._navigationGuardHandler = null;
        }
        if (this._fullLoadHandler) {
            document.removeEventListener('htmx:after:request', this._fullLoadHandler);
            this._fullLoadHandler = null;
        }
        this._removeAfterSwap?.();
        this._removeAfterSwap = null;
        if (this._formConfirmationHandler) {
            document.removeEventListener('iridium:form-confirmation', this._formConfirmationHandler);
            this._formConfirmationHandler = null;
        }
        if (this._unsavedChangesHandler) {
            document.removeEventListener(UNSAVED_CHANGES_REQUEST_EVENT, this._unsavedChangesHandler);
            this._unsavedChangesHandler = null;
        }
        if (this._recordChangeHandler) {
            document.removeEventListener(RECORD_CHANGE_WARNING_EVENT, this._recordChangeHandler);
            this._recordChangeHandler = null;
        }
        if (this._recordDeleteHandler) {
            document.removeEventListener(RECORD_DELETE_WARNING_EVENT, this._recordDeleteHandler);
            this._recordDeleteHandler = null;
        }
        if (this._recordInvalidHandler) {
            document.removeEventListener(RECORD_INVALID_WARNING_EVENT, this._recordInvalidHandler);
            this._recordInvalidHandler = null;
        }
        this.dialog = null;
    },

    handleRecordAdvisory(kind, detail) {
        if (!detail?.form?.id || detail.form.isConnected === false) return
        const terminal = kind === 'record-delete' || kind === 'record-invalid'
        if (this.confirmationKind === 'record-delete' || this.confirmationKind === 'record-invalid') return

        // Deletion and invalidation are terminal, so they replace a less severe
        // change warning without opening a second dialog.
        if (terminal && this.confirmationKind === 'record-change') {
            this.showRecordAdvisory(kind, detail, false)
            return
        }
        if (this.confirmationKind === 'record-change') return

        if (this.queuedRecordAdvisory) {
            if (terminal) {
                this.queuedRecordAdvisory = { kind, detail }
            }
            return
        }
        if (this.dialog.open) {
            this.queuedRecordAdvisory = { kind, detail }
            return
        }
        this.showRecordAdvisory(kind, detail)
    },

    showRecordAdvisory(kind, detail, openDialog = true) {
        const form = detail.form
        this.issueRequest = null
        this.confirmationElement = form
        this.confirmationKind = kind

        if (kind === 'record-delete') {
            const isModalForm = Boolean(form.closest?.('#modal-content'))
            this.title = detail.title || t('ui.confirm.record_deleted')
            this.message = detail.message || t('ui.confirm.record_deleted_message')
            this.cancelLabel = ''
            this.proceedLabel = t('ui.actions.close_form')
            this.singleOption = true
            this.customCallback = (close) => {
                if (!close || !form.isConnected) return
                if (isModalForm) {
                    document.body.dispatchEvent(new CustomEvent('iridium:modal-close', {
                        bubbles: true,
                        composed: true,
                        detail: { skipUnsaved: true },
                    }))
                }
                const url = sameSitePageURL(detail.url)
                if (url) {
                    window.location.href = url
                } else if (!isModalForm) {
                    // The page was the record's: loading it again is a 404.
                    window.location.href = currentPanelPath() || '/'
                }
            }
        } else if (kind === 'record-invalid') {
            const isModalForm = Boolean(form.closest?.('#modal-content'))
            this.title = detail.title || t('ui.confirm.record_invalid')
            this.message = detail.message || t('ui.confirm.record_invalid_message')
            this.cancelLabel = ''
            this.proceedLabel = t('ui.actions.close_form')
            this.singleOption = true
            this.customCallback = (close) => {
                if (!close || !form.isConnected) return
                if (isModalForm) {
                    document.body.dispatchEvent(new CustomEvent('iridium:modal-close', {
                        bubbles: true,
                        composed: true,
                        detail: { skipUnsaved: true },
                    }))
                }
                const url = sameSitePageURL(detail.url)
                if (url) {
                    window.location.href = url
                }
            }
        } else {
            this.title = detail.title || t('ui.confirm.record_changed')
            this.message = detail.message || t('ui.confirm.record_changed_message')
            this.cancelLabel = t('ui.actions.keep_editing')
            this.proceedLabel = t('ui.actions.reload_form')
            this.singleOption = false
            this.customCallback = (reload) => {
                if (!reload || !form.isConnected) return
                document.body.dispatchEvent(new CustomEvent(`sync-${form.id}`, {
                    bubbles: true,
                    composed: true,
                    detail: { recordChanged: true },
                }))
            }
        }

        if (openDialog) this.dialog.showModal()
    },

    showQueuedRecordAdvisory() {
        const queued = this.queuedRecordAdvisory
        this.queuedRecordAdvisory = null
        if (!queued?.detail?.form?.isConnected) return
        this.showRecordAdvisory(queued.kind, queued.detail)
    },

    resolveConfirmation(e) {
        const detail = e.detail || {}
        const ctx = detail.ctx || {}
        const element = ctx.sourceElement
        const triggeringEvent = ctx.sourceEvent
        let submitter = triggeringEvent?.submitter
        const question = ctx.confirm

        const unsavedForm = findUnsavedFormForRequest(detail)
        if (unsavedForm) {
            const unsavedMessage = t('ui.form.unsaved_changes_message')
            return {
                message: question && question !== unsavedMessage
                    ? `${question}\n\n${unsavedMessage}`
                    : unsavedMessage,
                title: element.getAttribute?.('hx-confirm-title') || t('ui.form.unsaved_changes_title'),
                button: element.getAttribute?.('hx-confirm-button'),
                kind: 'unsaved-changes',
            }
        }

        if (question) {
            return {
                message: question,
                title: element?.getAttribute?.('hx-confirm-title'),
                button: element?.getAttribute?.('hx-confirm-button'),
            }
        }

        if (element?.tagName !== 'FORM') {
            return { message: null, title: null }
        }

        if (!submitter && element.contains(document.activeElement)) {
            submitter = document.activeElement.closest('[data-iridium-confirm]')
        }
        if (!submitter) {
            submitter = element.querySelector('[type="submit"][data-iridium-confirm]')
        }

        if (submitter) {
            return {
                message: submitter.getAttribute('data-iridium-confirm'),
                title: submitter.getAttribute('data-iridium-confirm-title'),
            }
        }

        return { message: null, title: null }
    },

    proceed() {
        const issueRequest = this.issueRequest
        const customCallback = this.customCallback
        this.clearPendingConfirmation()
        try {
            // HTMX will not issue a request after its originating action has
            // been removed, so resume it before closing the modal can tear
            // down a teleported action menu.
            if (issueRequest) {
                issueRequest()
            } else if (customCallback) {
                customCallback(true)
            }
        } finally {
            this.dialog.close()
            this.showQueuedRecordAdvisory()
        }
    },

    cancel() {
        // A single-option confirmation is mandatory: Escape and backdrop
        // clicks resolve it exactly like the proceed button.
        if (this.singleOption) {
            this.proceed()
            return
        }

        const customCallback = this.customCallback
        const dropRequest = this.dropRequest
        const confirmationElement = this.confirmationElement
        const returnEntry = this._returnEntry
        this.dialog.close()
        this.clearPendingConfirmation()
        if (customCallback) {
            customCallback(false)
        }
        if (dropRequest) {
            dropRequest()
            // The page Back or Forward was leaving stays: so does its address.
            if (returnEntry) this._historyReturn?.returnTo(returnEntry)
        }
        if (confirmationElement) {
            window.dispatchEvent(new CustomEvent(CONFIRMATION_CANCELLED_EVENT, {
                detail: { elt: confirmationElement },
            }))
        }
        this.showQueuedRecordAdvisory()
    },

    clearPendingConfirmation() {
        this.issueRequest = null
        this.dropRequest = null
        this._returnEntry = null
        this.customCallback = null
        this.confirmationElement = null
        this.confirmationKind = null
        this.singleOption = false
    }
})
