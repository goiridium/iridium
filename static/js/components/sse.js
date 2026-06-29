export default () => ({
    endpoint: '/events',
    source: null,
    reconnectTimeout: null,
    connected: false,
    networkFailureToastId: null,

    // Backoff State
    reconnectAttempts: 0,
    maxReconnectAttempts: 7,
    baseDelay: 1000,
    maxDelay: 30000,

    init() {
        // Read endpoint from data attribute
        const raw = this.$el.dataset.sseRoute;
        if (raw) {
            try { this.endpoint = JSON.parse(raw); } catch { this.endpoint = raw; }
        }
        if (!this.endpoint) return;
        this.connect();
        window.addEventListener('beforeunload', () => this.disconnect());
    },

    connect() {
        if (this.reconnectTimeout) clearTimeout(this.reconnectTimeout);
        if (this.source) this.disconnect();

        this.source = new EventSource(this.endpoint);

        this.source.onopen = () => {
            // Send a successful reconnection message if we've been attempting, not on boot.
            if (this.reconnectAttempts > 0) {
                if (this.networkFailureToastId) {
                    window.dispatchEvent(new CustomEvent('toast-burn', { detail: { id: this.networkFailureToastId } }));
                }
                this.notifyUser({
                    type: 'success',
                    message: 'Connection Restored',
                    description: 'Live updates are back online.',
                    timeoutMs: 3000
                });
            }

            this.connected = true;
            this.reconnectAttempts = 0;
            console.debug(`[Iridium] SSE Connected`);
        };

        this.source.onmessage = (event) => {
            try {
                const data = JSON.parse(event.data);
                if (!data.type) throw new Error('Missing type');
                this.handleSseMessage(data);
            } catch (e) {
                console.error('[Iridium] SSE Parse Error', e);
            }
        };

        this.source.onerror = (err) => {
            this.connected = false;
            this.source.close();
            this.reconnectAttempts++;

            if (this.reconnectAttempts <= this.maxReconnectAttempts) {
                const delay = Math.min(this.baseDelay * Math.pow(2, this.reconnectAttempts - 1), this.maxDelay);

                // Notify user on the FIRST failure
                if (this.reconnectAttempts === 1) {
                    this.networkFailureToastId = 'toast-' + Date.now() + '-' + Math.random().toString(16).slice(2);
                    this.notifyUser({
                        id: this.networkFailureToastId,
                        type: 'warning',
                        message: 'Connection Lost',
                        description: 'Attempting to reconnect to the server...',
                        dismissable: false,    // Hide the 'X' button
                        mustBeDismissed: true,
                    });
                }

                console.warn(`[Iridium] Connection lost. Retry ${this.reconnectAttempts}/${this.maxReconnectAttempts} in ${delay}ms`);
                this.reconnectTimeout = setTimeout(() => this.connect(), delay);
            } else {
                // Final Failure
                if (this.networkFailureToastId) {
                    window.dispatchEvent(new CustomEvent('toast-burn', { detail: { id: this.networkFailureToastId } }));
                }
                this.notifyUser({
                    type: 'error',
                    message: 'Connection Failed',
                    description: 'Could not reconnect after multiple attempts. Please refresh the page.',
                    dismissable: false,
                    mustBeDismissed: true,
                });
            }
        };
    },

    handleSseMessage(data) {
        const payload = data.payload || {};
        switch (data.type) {
            case 'notify':
                window.dispatchEvent(new CustomEvent('toast-show', {
                    detail: {
                        position: payload.position,
                        html: payload.html,
                        timeout: payload.timeoutMs || 5000,
                        dismissable: payload.dismissable ,
                        mustBeDismissed: payload.mustBeDismissed ,
                        padHtml: payload.padHtml,
                        type: payload.type
                    }
                }));
                break;
            case 'fe-sync-prefix': {
                // Prefix-matched refresh: the server asked us to refresh every
                // component whose FeID (element id) starts with payload.prefix,
                // in one shot. We translate that into the normal per-component
                // "sync-<feid>" body event each component already listens for
                // (hx-trigger="sync-<FeId> from:body"), so no component needs
                // special wiring.
                const prefix = payload.prefix;
                if (!prefix) break;
                const escaped = (window.CSS && CSS.escape) ? CSS.escape(prefix) : prefix.replace(/"/g, '\\"');
                document.querySelectorAll(`[id^="${escaped}"]`).forEach((el) => {
                    if (el.hasAttribute('data-syncable')) {
                        document.body.dispatchEvent(new CustomEvent('sync-' + el.id, {
                            bubbles: true,
                            composed: true,
                            detail: { sse: true, prefix }
                        }));
                    }
                });
                break;
            }
            default:
                document.body.dispatchEvent(new CustomEvent(data.type, {
                    bubbles: true,
                    composed: true,
                    detail: { sse: true }
                }));
        }
    },

    // Helper to send standard notifications
    notifyUser({id, type, message, description, mustBeDismissed = false, timeoutMs = 5000 }) {
        window.dispatchEvent(new CustomEvent('notify', {
            detail: {
                id: id,
                type: type,
                message: message,
                position: 'top',
                description: description,
                mustBeDismissed: mustBeDismissed,
                timeout: timeoutMs
            }
        }));
    },

    disconnect() {
        if (this.reconnectTimeout) clearTimeout(this.reconnectTimeout);
        if (this.source) {
            this.source.close();
            this.source = null;
        }
        this.connected = false;
    }
});