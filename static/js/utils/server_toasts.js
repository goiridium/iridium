import { toastMarkup } from './toast_markup.js';

// A toast sent while the server answers a request reaches this page twice: at
// the end of the response (notification.InResponse), which arrives whatever
// the state of the notification stream, and over the stream, which also takes
// it to the person's other pages. Both copies have the same id.
const REMEMBERED_TOASTS = 200;
const received = new Set();

const TAIL_START = '<!--iridium-toasts:';
const TAIL_END = '-->';
const TAIL = /^(?:nonce="([^"]*)" )?([A-Za-z0-9+/]+={0,2})$/;

// showServerToast shows a toast from the server (NotifySSE), once. markup is
// the token for its HTML; without one the toast gets the HTML as text, which
// the notification component refuses.
export function showServerToast(toast, markup) {
    if (toast?.id) {
        if (received.has(toast.id)) return;
        received.add(toast.id);
        if (received.size > REMEMBERED_TOASTS) received.delete(received.values().next().value);
    }
    window.dispatchEvent(new CustomEvent('toast-show', {
        detail: {
            id: toast.id,
            position: toast.position,
            html: markup ?? toast.html,
            timeout: toast.timeoutMs || 5000,
            dismissable: toast.dismissable,
            mustBeDismissed: toast.mustBeDismissed,
            padHtml: toast.padHtml,
            type: toast.type,
        },
    }));
}

// takeResponseToasts returns the toasts a response ends with, and takes them
// off its text, so that what htmx swaps in is the rest.
//
// In CSPMode pageNonce is this page's, and the toasts must carry it. The
// server gives them the response's nonce, which hx-csp has by now replaced
// with the page's if the response came from this server. A comment in what the
// response shows can't know it, and would otherwise pass for one.
export function takeResponseToasts(ctx, pageNonce) {
    const text = ctx?.text;
    if (typeof text !== 'string' || !text.endsWith(TAIL_END)) return [];
    const start = text.lastIndexOf(TAIL_START);
    if (start < 0) return [];
    const [, nonce, encoded] = text.slice(start + TAIL_START.length, -TAIL_END.length).match(TAIL) ?? [];
    if (!encoded || (pageNonce && nonce !== pageNonce)) return [];
    try {
        const bytes = Uint8Array.from(atob(encoded), char => char.charCodeAt(0));
        const toasts = JSON.parse(new TextDecoder().decode(bytes));
        ctx.text = text.slice(0, start);
        return Array.isArray(toasts) ? toasts : [];
    } catch {
        return [];
    }
}

// An extension, not a listener: a script in the page can dispatch an event
// like htmx's, and a toast's HTML is put on the page as it is. htmx calls its
// extensions only for a response it received, before any other code reads it.
export function registerResponseToasts(htmx, documentRef = globalThis.document) {
    htmx.registerExtension('iridium-response-toasts', {
        htmx_after_request(_element, detail) {
            const pageNonce = documentRef.querySelector('script[nonce]')?.nonce;
            takeResponseToasts(detail?.ctx, pageNonce)
                .forEach(toast => showServerToast(toast, toastMarkup(toast.html, toast.nonce)));
        },
    });
}
