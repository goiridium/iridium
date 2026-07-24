import { CONFIRMATION_CANCELLED_EVENT } from '../utils/popovers.js';
import { RECORD_CHANGE_WARNING_EVENT } from './form.js';

export default () => ({
    title: 'Please confirm',
    message: 'Are you sure you want to continue?',
    cancelLabel: 'Cancel',
    proceedLabel: 'Continue',
    issueRequest: null,
    customCallback: null,
    confirmationElement: null,
    confirmationKind: null,
    queuedRecordChange: null,
    dialog: null,

    init() {
        this.dialog = this.$refs.dialog
        this.dialog.addEventListener('cancel', (e) => {
            e.preventDefault()
            e.stopPropagation()
            this.cancel()
        })
        this.dialog.addEventListener('click', (e) => {
            if (e.target !== this.dialog) return
            e.preventDefault()
            e.stopPropagation()
            this.cancel()
        })
        this.dialog.addEventListener('keydown', (e) => {
            if (e.key !== 'Escape') return
            e.stopPropagation()
        })

        // Handle HTMX confirmations (both regular and custom)
        document.addEventListener('htmx:confirm', (e) => {
            const confirmation = this.resolveConfirmation(e)
            if (!confirmation.message) return
            e.preventDefault()

            this.title = confirmation.title || 'Please confirm'
            this.message = confirmation.message
            this.cancelLabel = 'Cancel'
            this.proceedLabel = 'Continue'
            this.issueRequest = e.detail.issueRequest
            this.customCallback = null
            this.confirmationElement = e.detail.elt
            this.confirmationKind = 'htmx'
            this.dialog.showModal()
        })

        document.addEventListener('iridium:form-confirmation', (e) => {
            const form = e.target?.closest?.('form')
            if (!form || !e.detail?.message) return

            this.title = e.detail.title || 'Please confirm'
            this.message = e.detail.message
            this.cancelLabel = 'Cancel'
            this.proceedLabel = 'Continue'
            this.issueRequest = null
            this.customCallback = (confirmed) => {
                if (!confirmed || !form.isConnected) return
                form.dataset.iridiumConfirmation = 'confirmed'
                form.requestSubmit()
            }
            this.confirmationElement = form
            this.confirmationKind = 'form'
            this.dialog.showModal()
        })

        document.addEventListener(RECORD_CHANGE_WARNING_EVENT, (e) => {
            if (!e.detail?.form?.id) return
            if (this.confirmationKind === 'record-change' || this.queuedRecordChange) return
            if (this.dialog.open) {
                this.queuedRecordChange = e.detail
                return
            }
            this.showRecordChange(e.detail)
        })
    },

    showRecordChange(detail) {
        const form = detail.form
        this.title = 'Record changed'
        this.message = 'This record was changed elsewhere after you opened it. Reload the form to use the latest values.'
        this.cancelLabel = 'Keep editing'
        this.proceedLabel = 'Reload form'
        this.issueRequest = null
        this.customCallback = (reload) => {
            if (!reload || !form.isConnected) return
            document.body.dispatchEvent(new CustomEvent(`sync-${form.id}`, {
                bubbles: true,
                composed: true,
                detail: { recordChanged: true },
            }))
        }
        this.confirmationElement = form
        this.confirmationKind = 'record-change'
        this.dialog.showModal()
    },

    showQueuedRecordChange() {
        const queued = this.queuedRecordChange
        this.queuedRecordChange = null
        if (!queued?.form?.isConnected) return
        this.showRecordChange(queued)
    },

    resolveConfirmation(e) {
        const element = e.detail.elt
        const triggeringEvent = e.detail.triggeringEvent
        let submitter = triggeringEvent?.submitter

        if (e.detail.question) {
            return {
                message: e.detail.question,
                title: element.getAttribute('hx-confirm-title'),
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
                issueRequest(true)
            } else if (customCallback) {
                customCallback(true)
            }
        } finally {
            this.dialog.close()
            this.showQueuedRecordChange()
        }
    },

    cancel() {
        const customCallback = this.customCallback
        const confirmationElement = this.confirmationElement
        this.dialog.close()
        this.clearPendingConfirmation()
        if (customCallback) {
            customCallback(false)
        }
        if (confirmationElement) {
            window.dispatchEvent(new CustomEvent(CONFIRMATION_CANCELLED_EVENT, {
                detail: { elt: confirmationElement },
            }))
        }
        this.showQueuedRecordChange()
    },

    clearPendingConfirmation() {
        this.issueRequest = null
        this.customCallback = null
        this.confirmationElement = null
        this.confirmationKind = null
    }
})
