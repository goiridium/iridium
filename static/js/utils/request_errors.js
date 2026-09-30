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
