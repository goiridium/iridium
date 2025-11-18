export default () => ({
    title: 'Please confirm',
    message: 'Are you sure you want to continue?',
    issueRequest: null,
    customCallback: null,
    dialog: null,

    init() {
        this.dialog = this.$refs.dialog

        // Handle HTMX confirmations (both regular and custom)
        document.addEventListener('htmx:confirm', (e) => {
            if (!e.detail.question) return
            e.preventDefault()

            const element = e.detail.elt
            const customTitle = element.getAttribute('hx-confirm-title')

            this.title = customTitle || 'Please confirm'
            this.message = e.detail.question
            this.issueRequest = e.detail.issueRequest
            this.customCallback = null
            this.dialog.showModal()
        })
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