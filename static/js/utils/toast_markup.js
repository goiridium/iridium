import { bindPanelRelativeActions } from '../components/panel_routes.js';

// A toast's HTML is put on the page as it is, like any markup the server
// renders, so it must come from the server. A toast reaches its component
// through a window event, which page scripts and Alpine's $dispatch can also
// send, so the event carries a token and the HTML stays here. Tokens are made
// only for what the server sent: over the event stream (streamMarkup in
// components/sse.js) or at the end of a response (server_toasts.js).
const markups = new WeakMap();

// toastMarkup returns the token for HTML the server delivered, and the nonce
// it was rendered with. It is frozen so that Alpine keeps the
// token itself in a toast's data, not a reactive proxy of it.
export function toastMarkup(html, nonce = '') {
    if (!html) return undefined;
    const token = Object.freeze({});
    markups.set(token, { html, nonce });
    return token;
}

export function isToastMarkup(value) {
    return value !== null && typeof value === 'object' && markups.has(value);
}

// markupOf returns the HTML and nonce behind a token, for a toast that waits
// in the tab's storage while a redirect loads the next page (carryOver in
// components/notifications.js). That page makes a token of them again: only a
// script can write there, nothing in a page's markup can.
export function markupOf(token) {
    return markups.get(token);
}

// nonce and hx-nonce, as data-hx-nonce and with htmx's :inherited and :append.
const NONCE_ATTRIBUTE = /^(?:(?:data-)?hx-)?nonce(?::|$)/i;

// With CSPMode, htmx ignores every element without this page's nonce. A toast
// was rendered by another request (or by none, for a recipient's), so it has
// a nonce of its own: elements that carry it get the page's. Any other nonce
// is markup the server didn't write, and is removed. Alpine renders x-if and
// x-for from their templates later, so templates are searched too.
export function adoptPageNonce(root, toastNonce, pageNonce) {
    root.querySelectorAll('*').forEach(element => {
        Array.from(element.attributes)
            .filter(attribute => NONCE_ATTRIBUTE.test(attribute.name))
            .forEach(({ name, value }) => {
                if (toastNonce && pageNonce && value === toastNonce) element.setAttribute(name, pageNonce);
                else element.removeAttribute(name);
            });
        if (element.content) adoptPageNonce(element.content, toastNonce, pageNonce);
    });
}

// renderToastMarkup shows a toast's HTML in element and starts htmx and then
// Alpine on it, in the order a swap does. Alpine's own x-html can't do this:
// its CSP build refuses the directive.
export function renderToastMarkup(element, token, {
    Alpine = globalThis.window?.Alpine,
    htmx = globalThis.window?.htmx,
    documentRef = globalThis.document,
} = {}) {
    const { html = '', nonce = '' } = markups.get(token) ?? {};
    const template = documentRef.createElement('template');
    template.innerHTML = html;
    adoptPageNonce(template.content, nonce, documentRef.querySelector('script[nonce]')?.nonce);

    Alpine.mutateDom(() => {
        Array.from(element.children).forEach(child => Alpine.destroyTree(child));
        element.replaceChildren(template.content);
    });
    bindPanelRelativeActions(element, documentRef);
    htmx.process(element);
    Alpine.mutateDom(() => {
        Array.from(element.children).forEach(child => Alpine.initTree(child));
    });
    // Alpine binds attributes such as :hx-post in effects that run later.
    Alpine.nextTick(() => htmx.process(element));
}
