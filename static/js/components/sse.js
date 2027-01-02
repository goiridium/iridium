import { t } from '../utils/i18n.js';
import { followArrivals, liveComponents, RESYNC_EVENT, tellComponents } from '../utils/live_components.js';
import { showServerToast } from '../utils/server_toasts.js';
import { toastMarkup } from '../utils/toast_markup.js';

// The server sends this, and ends the stream, once the stream's authorization
// has changed (the session expired, the user lost access to the panel) or the
// browser has another user.
export const RECONNECT_EVENT = 'iridium-reconnect';

// The server says this every half minute, so that a page can tell a stream with
// nothing to say from one whose connection has died.
const HEARTBEAT_EVENT = 'iridium-heartbeat';

// A stream silent for this long is dead, though the browser has it open: a
// proxy or a VPN can forget a connection without closing it.
const SILENCE_LIMIT_MS = 75000;

// A stream that hasn't opened by now isn't going to.
const OPENING_LIMIT_MS = 30000;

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
    silenceTimeout: null,
    startupTimeout: null,
    startupIdleCallback: null,
    pageLoadHandler: null,
    pageHideHandler: null,
    pageShowHandler: null,
    destroyed: false,
    connected: false,
    // The toast that says how the connection is doing, while there is one.
    connectionToastId: null,
    // Streams are closed while the tab is hidden: over HTTP/1.1 a browser
    // allows six connections per site, and each open tab's stream holds one.
    pausedWhileHidden: false,
    resyncOnOpen: false,
    visibilityHandler: null,
    onlineHandler: null,

    // When the next request from the server to reconnect is met at once.
    reconnectAtOnceFrom: 0,

    // When the server got the request for this page, until its first stream.
    pageRequested: null,
    arrivals: null,

    // Backoff State
    reconnectAttempts: 0,
    // After this many in vain the page says the connection failed. It goes on
    // trying, every maxDelay.
    attemptsBeforeFailure: 7,
    baseDelay: 1000,
    maxDelay: 30000,

    init() {
        // Read endpoint from data attribute
        const raw = this.$el.dataset.sseRoute;
        if (raw) {
            try { this.endpoint = JSON.parse(raw); } catch { this.endpoint = raw; }
        }
        if (!this.endpoint) return;
        this.pageRequested = this.$el.dataset.sseSince || null;
        this.arrivals = followArrivals(callback => this.$nextTick(callback));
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

    // Coming back online tries again at once.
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

    // What the page shows was read before it had a stream. Its first stream
    // asks for the changes since; any later one refreshes everything instead.
    streamURL() {
        const since = this.pageRequested;
        this.pageRequested = null;
        if (!since || this.resyncOnOpen || this.reconnectAttempts > 0) return this.endpoint;
        return `${this.endpoint}${this.endpoint.includes('?') ? '&' : '?'}since=${encodeURIComponent(since)}`;
    },

    connect() {
        this.disconnect();

        const source = new EventSource(this.streamURL());
        this.source = source;
        this.expectSignWithin(OPENING_LIMIT_MS);

        this.source.onopen = () => {
            this.expectSignWithin(SILENCE_LIMIT_MS);
            this.burnConnectionToast();
            // Events sent while the stream was down are gone: catch up.
            if (this.reconnectAttempts > 0 || this.resyncOnOpen) {
                this.resyncOnOpen = false;
                this.handleSseMessage({ type: RESYNC_EVENT });
            }
            // Send a successful reconnection message if we've been attempting,
            // not on boot, nor when the retries stopped while the tab was hidden.
            if (this.reconnectAttempts > 0) {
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
            this.expectSignWithin(SILENCE_LIMIT_MS);
            try {
                const data = JSON.parse(event.data);
                if (!data.type) throw new Error('Missing type');
                if (data.type === HEARTBEAT_EVENT) return;
                this.handleSseMessage(data, streamMarkup(event, source, data));
            } catch (e) {
            }
        };

        this.source.onerror = () => this.retryLater();
    },

    // expectSignWithin waits for the stream's next sign of life, and no longer
    // than this.
    expectSignWithin(limit) {
        clearTimeout(this.silenceTimeout);
        this.silenceTimeout = setTimeout(() => this.handleSilence(), limit);
    },

    handleSilence() {
        if (!this.connected) {
            this.retryLater();
            return;
        }
        // The server may be well, and only this connection dead. Nobody is
        // told unless a new one fails too.
        this.resyncOnOpen = true;
        this.connect();
    },

    // retryLater tries again after a stream that dropped or didn't open: soon
    // at first, then every maxDelay for as long as the page is in view.
    retryLater() {
        this.disconnect();
        this.reconnectAttempts++;
        if (this.reconnectAttempts === 1) {
            this.showConnectionToast('warning', t('ui.sse.connection_lost'), t('ui.sse.reconnect_attempt'));
        } else if (this.reconnectAttempts === this.attemptsBeforeFailure + 1) {
            this.showConnectionToast('error', t('ui.sse.connection_failed'), t('ui.sse.still_trying'));
        }
        const delay = Math.min(this.baseDelay * Math.pow(2, this.reconnectAttempts - 1), this.maxDelay);
        this.reconnectTimeout = setTimeout(() => this.connect(), delay);
    },

    // showConnectionToast says how the connection is doing, in place of what
    // the page said before. The toast stays until the stream is back.
    showConnectionToast(type, message, description) {
        this.burnConnectionToast();
        this.connectionToastId = 'toast-' + Date.now() + '-' + Math.random().toString(16).slice(2);
        this.notifyUser({
            id: this.connectionToastId,
            type,
            message,
            description,
            dismissable: false,    // Hide the 'X' button
            mustBeDismissed: true,
        });
    },

    burnConnectionToast() {
        if (!this.connectionToastId) return;
        window.dispatchEvent(new CustomEvent('toast-burn', { detail: { id: this.connectionToastId } }));
        this.connectionToastId = null;
    },

    // markup is the token for a toast's HTML. Without one the toast gets the
    // HTML as text, which the notification component refuses.
    handleSseMessage(data, markup) {
        const payload = data.payload || {};
        this.arrivals?.note(data);
        switch (data.type) {
            case RESYNC_EVENT:
            case 'fe-sync-prefix':
            case 'fe-event-prefix':
                tellComponents(data, liveComponents());
                // The bell has no id of its own to be told by.
                if (data.type === RESYNC_EVENT) this.handleSseMessage({ type: 'persisted-notifications-changed' });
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
        clearTimeout(this.reconnectTimeout);
        clearTimeout(this.silenceTimeout);
        if (this.source) {
            this.source.close();
            this.source = null;
        }
        this.connected = false;
    },

    destroy() {
        this.destroyed = true;
        this.arrivals?.stop();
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
