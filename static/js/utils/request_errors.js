// Longer than any message Iridium's error handling writes.
const MAX_ERROR_DESCRIPTION_LENGTH = 300;

// An error response's body becomes the error toast's description only when it
// is a short plain-text message, as Iridium's error handling writes (a
// translated i18n.Error, or ErrorPages' answer to an htmx request). A reverse
// proxy's HTML error page or any other body gets the fallback instead.
export function errorResponseDescription(ctx, fallback) {
    const contentType = String(ctx?.response?.headers?.get?.('Content-Type') || '').toLowerCase();
    const text = String(ctx?.text ?? '').trim();
    if (!contentType.startsWith('text/plain')) return fallback;
    if (text === '' || text.length > MAX_ERROR_DESCRIPTION_LENGTH) return fallback;
    return text;
}

// The id of the toast a failed request shows, from what it reports: the same
// failure again (a polled table whose server is down) updates that toast
// rather than adding another.
export function requestErrorToastID(status, description) {
    let hash = 0;
    for (const char of String(description ?? '')) hash = (Math.imul(hash, 31) + char.codePointAt(0)) | 0;
    return `ir-request-error-${status || 0}-${(hash >>> 0).toString(36)}`;
}

// Whether the event stream asked for this request (a live refresh, or a page
// catching up with what it missed), rather than the person.
export function isLiveRefresh(ctx) {
    return ctx?.sourceEvent?.detail?.sse === true;
}

// Whether a live refresh was refused because the browser's user is no longer
// the page's: it was sent with another token than the browser has now. The
// page waits as it is, and says nothing, since its user may sign in again.
export function isRefusedForItsUser(ctx) {
    const token = ctx?.response?.headers?.get?.('X-CSRF-Token');
    return isLiveRefresh(ctx) && ctx?.response?.status === 403 &&
        Boolean(token) && token !== ctx?.request?.headers?.['X-CSRF-Token'];
}

// Whether an answer sends the browser to sign in, for want of a user.
export function sendsToSignIn(ctx) {
    return ctx?.response?.headers?.get?.('X-Iridium-Sign-In') === 'true';
}

// A request that never reached the server; see requestErrorToastID.
export const NETWORK_ERROR_TOAST_ID = 'ir-request-network-error';
