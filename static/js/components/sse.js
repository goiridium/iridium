export default () => ({
    endpoint: '/events',
    source: null,
    reconnectTimeout: null,
    startupTimeout: null,
    startupIdleCallback: null,
    pageLoadHandler: null,
    beforeUnloadHandler: null,
    destroyed: false,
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
        this.beforeUnloadHandler = () => this.disconnect();
        window.addEventListener('beforeunload', this.beforeUnloadHandler);
        this.scheduleInitialConnection();
    },

    scheduleInitialConnection() {
        if (document.readyState === 'complete') {
            this.connectWhenIdle();
            return;
        }

        this.pageLoadHandler = () => {
            this.pageLoadHandler = null;
            if (!this.destroyed) this.connectWhenIdle();
        };
        window.addEventListener('load', this.pageLoadHandler, { once: true });
    },

    connectWhenIdle() {
        const connect = () => {
            this.startupTimeout = null;
            this.startupIdleCallback = null;
            if (!this.destroyed) this.connect();
        };
        if (typeof window.requestIdleCallback === 'function') {
            this.startupIdleCallback = window.requestIdleCallback(connect, { timeout: 1000 });
            return;
        }
        this.startupTimeout = window.setTimeout(connect, 0);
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
						id: payload.id,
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
            case 'fe-event-prefix': {
                const prefix = payload.prefix;
                const eventName = payload.eventName;
                if (!prefix || !eventName) break;
                const escaped = (window.CSS && CSS.escape) ? CSS.escape(prefix) : prefix.replace(/"/g, '\\"');
                const detail = typeof payload.detail === 'object' && payload.detail !== null
                    ? payload.detail
                    : {};
                document.querySelectorAll(`[id^="${escaped}"]`).forEach((el) => {
                    if (el.hasAttribute('data-syncable')) {
                        document.body.dispatchEvent(new CustomEvent(`${eventName}-${el.id}`, {
                            bubbles: true,
                            composed: true,
                            detail: { ...detail, sse: true, prefix },
                        }));
                    }
                });
                break;
            }
            default:
                document.body.dispatchEvent(new CustomEvent(data.type, {
                    bubbles: true,
                    composed: true,
                    detail: {
                        ...(typeof payload === 'object' && payload !== null ? payload : {}),
                        sse: true,
                    }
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
    },

    destroy() {
        this.destroyed = true;
        if (this.pageLoadHandler) window.removeEventListener('load', this.pageLoadHandler);
        if (this.beforeUnloadHandler) window.removeEventListener('beforeunload', this.beforeUnloadHandler);
        if (this.startupTimeout) window.clearTimeout(this.startupTimeout);
        if (this.startupIdleCallback !== null && typeof window.cancelIdleCallback === 'function') {
            window.cancelIdleCallback(this.startupIdleCallback);
        }
        this.pageLoadHandler = null;
        this.beforeUnloadHandler = null;
        this.startupTimeout = null;
        this.startupIdleCallback = null;
        this.disconnect();
    }
});
