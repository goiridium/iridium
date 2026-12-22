// A toast sent while the server answers a request reaches this page twice: at
// the end of the response (notification.InResponse), which arrives whatever
// the state of the notification stream, and over the stream, which also takes
// it to the person's other pages. Both copies have the same id.
const REMEMBERED_TOASTS = 200;
const received = new Set();

const TAIL_START = '<!--iridium-toasts:';
const TAIL_END = '-->';

// showServerToast shows a toast from the server (NotifySSE), once.
export function showServerToast(toast) {
    if (toast?.id) {
        if (received.has(toast.id)) return;
        received.add(toast.id);
        if (received.size > REMEMBERED_TOASTS) received.delete(received.values().next().value);
    }
    window.dispatchEvent(new CustomEvent('toast-show', {
        detail: {
            id: toast.id,
            position: toast.position,
            html: toast.html,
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
export function takeResponseToasts(ctx) {
    const text = ctx?.text;
    if (typeof text !== 'string' || !text.endsWith(TAIL_END)) return [];
    const start = text.lastIndexOf(TAIL_START);
    if (start < 0) return [];
    const encoded = text.slice(start + TAIL_START.length, -TAIL_END.length);
    if (!/^[A-Za-z0-9+/]+={0,2}$/.test(encoded)) return [];
    try {
        const bytes = Uint8Array.from(atob(encoded), char => char.charCodeAt(0));
        const toasts = JSON.parse(new TextDecoder().decode(bytes));
        ctx.text = text.slice(0, start);
        return Array.isArray(toasts) ? toasts : [];
    } catch {
        return [];
    }
}

// The listener is on the document and captures, so it runs before any other
// code reads the response. htmx dispatches the event on the document itself
// once the element that made the request has left the page.
export function registerResponseToasts(documentRef = globalThis.document) {
    documentRef.addEventListener('htmx:after:request', event => {
        takeResponseToasts(event.detail?.ctx).forEach(showServerToast);
    }, true);
}
