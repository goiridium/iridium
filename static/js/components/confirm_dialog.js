import { CONFIRMATION_CANCELLED_EVENT } from '../utils/popovers.js';

export default () => ({
    title: 'Please confirm',
    message: 'Are you sure you want to continue?',
    issueRequest: null,
    customCallback: null,
    confirmationElement: null,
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
            this.issueRequest = e.detail.issueRequest
            this.customCallback = null
            this.confirmationElement = e.detail.elt
            this.dialog.showModal()
        })

        document.addEventListener('iridium:form-confirmation', (e) => {
            const form = e.target?.closest?.('form')
            if (!form || !e.detail?.message) return

            this.title = e.detail.title || 'Please confirm'
            this.message = e.detail.message
            this.issueRequest = null
            this.customCallback = (confirmed) => {
                if (!confirmed || !form.isConnected) return
                form.dataset.iridiumConfirmation = 'confirmed'
                form.requestSubmit()
            }
            this.confirmationElement = form
            this.dialog.showModal()
        })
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
    },

    clearPendingConfirmation() {
        this.issueRequest = null
        this.customCallback = null
        this.confirmationElement = null
    }
})
