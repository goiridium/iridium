import { t } from '../utils/i18n.js';
import { showServerToast } from '../utils/server_toasts.js';
import { toastMarkup } from '../utils/toast_markup.js';

// The broker sends this in place of events it could not deliver.
export const RESYNC_EVENT = 'iridium-resync';

// The server sends this, and ends the stream, once the stream's authorization
// has changed (the session expired, the user lost access to the panel) or the
// browser has another user.
export const RECONNECT_EVENT = 'iridium-reconnect';

// Asked to reconnect again within this time, a page waits it out. Two pages
// whose panels have different users would otherwise keep each other
// reconnecting: the requests one catches up with change the browser's user
// for the other.
const RECONNECT_SPACING_MS = 10000;

const isHidden = (documentRef = globalThis.document) => documentRef?.visibilityState === 'hidden';

// config.HideConnectionNotifications turns off the toasts about the stream
// dropping and coming back.
const connectionNotificationsOff = (documentRef = globalThis.document) =>
    documentRef?.documentElement?.dataset?.iridiumConnectionNotifications === 'off';

// resyncPage refreshes every live component on the page: the events it
// missed (while its tab was hidden or its stream was down) are gone, so it
// asks for the current state instead.
export function resyncPage(documentRef = globalThis.document) {
    documentRef?.querySelectorAll?.('[data-syncable][id]').forEach(el => {
        documentRef.body?.dispatchEvent(new CustomEvent('sync-' + el.id, {
            bubbles: true,
            composed: true,
            detail: { sse: true, resync: true },
        }));
    });
}

// streamMarkup returns the token for the HTML of a toast the stream delivered.
// The page's content is inside this component, so an Alpine expression in it
// can call the component's methods and the stream's onmessage: only an event
// the browser dispatched on the stream itself counts as the server's.
export function streamMarkup(event, source, data) {
    const delivered = typeof MessageEvent === 'function' && event instanceof MessageEvent &&
        event.isTrusted === true && event.target === source;
    if (!delivered || data.type !== 'notify') return undefined;
    return toastMarkup(data.payload?.html, data.payload?.nonce);
}

export default () => ({
    endpoint: '/events',
    source: null,
    reconnectTimeout: null,
    startupTimeout: null,
    startupIdleCallback: null,
    pageLoadHandler: null,
    pageHideHandler: null,
    pageShowHandler: null,
    destroyed: false,
    connected: false,
    networkFailureToastId: null,
    finalFailureToastId: null,
    // Streams are closed while the tab is hidden: over HTTP/1.1 a browser
    // allows six connections per site, and each open tab's stream holds one.
    pausedWhileHidden: false,
    resyncOnOpen: false,
    visibilityHandler: null,
    onlineHandler: null,

    // When the next request from the server to reconnect is met at once.
    reconnectAtOnceFrom: 0,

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
        // A page that leaves is hidden, and pauses its stream as a hidden tab
        // does; pagehide covers a browser that doesn't say so. Not
        // beforeunload: the person can still stay ("Leave site?"), and the
        // stream would stay closed. A page the browser kept, shown again with
        // Back, reconnects and catches up.
        this.pageHideHandler = () => this.pause();
        window.addEventListener('pagehide', this.pageHideHandler);
        this.pageShowHandler = event => { if (event?.persisted) this.handleVisibilityChange(); };
        window.addEventListener('pageshow', this.pageShowHandler);
        this.visibilityHandler = () => this.handleVisibilityChange();
        globalThis.document?.addEventListener?.('visibilitychange', this.visibilityHandler);
        this.onlineHandler = () => this.handleOnline();
        window.addEventListener('online', this.onlineHandler);
        this.scheduleInitialConnection();
    },

    handleVisibilityChange() {
        if (this.destroyed) return;
        if (isHidden()) {
            this.pause();
            return;
        }
        if (!this.pausedWhileHidden) return;
        // Back in view: reconnect now, with no retry delay, and catch up.
        this.pausedWhileHidden = false;
        this.reconnectAttempts = 0;
        this.resyncOnOpen = true;
        this.connect();
    },

    // Closes the stream until the page is shown again.
    pause() {
        if (this.destroyed || (!this.source && !this.reconnectTimeout)) return;
        this.disconnect();
        this.pausedWhileHidden = true;
    },

    // After the retries gave up, coming back online tries again.
    handleOnline() {
        if (this.destroyed || this.connected || this.source?.readyState === 0) return;
        if (isHidden()) {
            this.pausedWhileHidden = true;
            return;
        }
        this.reconnectAttempts = 0;
        this.resyncOnOpen = true;
        this.connect();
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
            if (this.destroyed) return;
            // A tab opened in the background connects when it's first shown.
            if (isHidden()) {
                this.pausedWhileHidden = true;
                return;
            }
            this.connect();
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

        const source = new EventSource(this.endpoint);
        this.source = source;

        this.source.onopen = () => {
            if (this.finalFailureToastId) {
                window.dispatchEvent(new CustomEvent('toast-burn', { detail: { id: this.finalFailureToastId } }));
                this.finalFailureToastId = null;
            }
            // Retries stopped while the tab was hidden: the warning goes quietly.
            if (this.reconnectAttempts === 0 && this.networkFailureToastId) {
                window.dispatchEvent(new CustomEvent('toast-burn', { detail: { id: this.networkFailureToastId } }));
                this.networkFailureToastId = null;
            }
            // Events sent while the stream was down are gone: catch up.
            if (this.reconnectAttempts > 0 || this.resyncOnOpen) {
                this.resyncOnOpen = false;
                resyncPage();
            }
            // Send a successful reconnection message if we've been attempting, not on boot.
            if (this.reconnectAttempts > 0) {
                if (this.networkFailureToastId) {
                    window.dispatchEvent(new CustomEvent('toast-burn', { detail: { id: this.networkFailureToastId } }));
                }
                this.notifyUser({
                    type: 'success',
                    message: t('ui.sse.connection_restored'),
                    description: t('ui.sse.back_online'),
                    timeoutMs: 3000
                });
            }

            this.connected = true;
            this.reconnectAttempts = 0;
        };

        this.source.onmessage = (event) => {
            try {
                const data = JSON.parse(event.data);
                if (!data.type) throw new Error('Missing type');
                this.handleSseMessage(data, streamMarkup(event, source, data));
            } catch (e) {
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
                        message: t('ui.sse.connection_lost'),
                        description: t('ui.sse.reconnect_attempt'),
                        dismissable: false,    // Hide the 'X' button
                        mustBeDismissed: true,
                    });
                }

                this.reconnectTimeout = setTimeout(() => this.connect(), delay);
            } else {
                // Final Failure
                if (this.networkFailureToastId) {
                    window.dispatchEvent(new CustomEvent('toast-burn', { detail: { id: this.networkFailureToastId } }));
                }
                this.finalFailureToastId = 'toast-' + Date.now() + '-' + Math.random().toString(16).slice(2);
                this.notifyUser({
                    id: this.finalFailureToastId,
                    type: 'error',
                    message: t('ui.sse.connection_failed'),
                    description: t('ui.sse.refresh_page'),
                    dismissable: false,
                    mustBeDismissed: true,
                });
            }
        };
    },

    // markup is the token for a toast's HTML. Without one the toast gets the
    // HTML as text, which the notification component refuses.
    handleSseMessage(data, markup) {
        const payload = data.payload || {};
        switch (data.type) {
            case RESYNC_EVENT:
                resyncPage();
                break;
            case RECONNECT_EVENT: {
                // Not a lost connection: open the new stream at once, with
                // the cookies the browser has now, and catch up. A page whose
                // session has gone is sent to sign in by the catch-up.
                this.reconnectAttempts = 0;
                this.resyncOnOpen = true;
                const wait = Math.max(0, this.reconnectAtOnceFrom - Date.now());
                this.reconnectAtOnceFrom = Date.now() + wait + RECONNECT_SPACING_MS;
                this.disconnect();
                if (wait > 0) this.reconnectTimeout = setTimeout(() => this.connect(), wait);
                else this.connect();
                break;
            }
            case 'notify':
                showServerToast(payload, markup);
                break;
            case 'notify-default-position':
                window.dispatchEvent(new CustomEvent('toast-default-position', {
                    detail: { position: payload.position },
                }));
                break;
            case 'fe-sync-prefix': {
                // Prefix-matched refresh: the server asked us to refresh every
                // component whose FeID (element id) starts with payload.prefix,
                // in one shot. We translate that into the normal per-component
                // "sync-<feid>" body event each component already listens for
                // (hx-trigger="sync-<FeId> from:document"), so no component needs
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
    notifyUser({id, type, message, description, dismissable = true, mustBeDismissed = false, timeoutMs = 5000 }) {
        if (connectionNotificationsOff()) return;
        window.dispatchEvent(new CustomEvent('notify', {
            detail: {
                id: id,
                type: type,
                message: message,
                description: description,
                dismissable: dismissable,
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
        if (this.pageHideHandler) window.removeEventListener('pagehide', this.pageHideHandler);
        if (this.pageShowHandler) window.removeEventListener('pageshow', this.pageShowHandler);
        if (this.visibilityHandler) globalThis.document?.removeEventListener?.('visibilitychange', this.visibilityHandler);
        if (this.onlineHandler) window.removeEventListener('online', this.onlineHandler);
        this.visibilityHandler = null;
        this.onlineHandler = null;
        if (this.startupTimeout) window.clearTimeout(this.startupTimeout);
        if (this.startupIdleCallback !== null && typeof window.cancelIdleCallback === 'function') {
            window.cancelIdleCallback(this.startupIdleCallback);
        }
        this.pageLoadHandler = null;
        this.pageHideHandler = null;
        this.pageShowHandler = null;
        this.startupTimeout = null;
        this.startupIdleCallback = null;
        this.disconnect();
    }
});
