export default () => ({
    title: 'Please confirm',
    message: 'Are you sure you want to continue?',
    issueRequest: null,
    customCallback: null,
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
        this.dialog.close()
        if (this.issueRequest) {
            this.issueRequest(true)
        } else if (this.customCallback) {
            this.customCallback(true)
        }
    },

    cancel() {
        this.dialog.close()
        if (this.customCallback) {
            this.customCallback(false)
        }
    }
})
