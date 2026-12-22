import DOMPurify from 'dompurify';
import { bindPanelRelativeActions } from '../components/panel_routes.js';

// The htmx attributes a notification's action buttons use. Everything else
// htmx acts on is dropped: hx-on handlers run script, hx-get or hx-trigger
// could fire requests without a click, js: values in hx-vals are evaluated,
// and the data-hx- forms are htmx attributes too.
export const TOAST_HTMX_ATTRIBUTES = new Set([
    'hx-post',
    'hx-swap',
    'hx-push-url',
    'hx-target',
    'hx-confirm',
    'hx-confirm-title',
    'hx-confirm-button',
    'hx-nonce',
]);

// Confirmation text is not held to the URL rules DOMPurify applies to other
// values, which dropped any text with a colon after its first word, such as
// "Warning: ...". Text written as script is removed afterwards instead. The
// URL rules still apply to hx-post, where they refuse js: and javascript:.
const TOAST_TEXT_ATTRIBUTES = ['hx-confirm', 'hx-confirm-title', 'hx-confirm-button'];

export function sanitizeToastHtml(html, purifier = DOMPurify) {
    return purifier.sanitize(html, {
        ADD_ATTR: attributeName => TOAST_HTMX_ATTRIBUTES.has(attributeName),
        ADD_URI_SAFE_ATTR: TOAST_TEXT_ATTRIBUTES,
    });
}

// htmx runs a js: or javascript: confirmation as script when no dialog
// handles the confirm event (a page without Iridium's confirm dialog), and a
// toast button carries the page nonce, so such text must not survive.
const SCRIPT_VALUE = /^[\x00-\x20]*(?:js|javascript):/i;

// DOMPurify keeps data- attributes, so drop the ones htmx reads, and drop
// confirmation text written as script.
export function removeUnsafeHtmxAttributes(root) {
    const elements = [root, ...(root.querySelectorAll?.('*') || [])];
    elements.forEach(element => {
        Array.from(element.attributes || [])
            .filter(attribute => attribute.name.startsWith('data-hx-') ||
                (TOAST_TEXT_ATTRIBUTES.includes(attribute.name) && SCRIPT_VALUE.test(attribute.value)))
            .forEach(attribute => element.removeAttribute(attribute.name));
    });
}

// With CSPMode, hx-csp activates only htmx attributes carrying this page's
// nonce. A toast arrives over SSE or an HX-Trigger header, rendered by another
// request (or by none, for a recipient's notification), so its buttons carry
// no nonce or another one and hx-csp would strip them. Once the markup holds
// only the attributes above, give the elements using them this page's nonce.
export function stampPageNonce(root, documentRef = globalThis.document) {
    const nonce = documentRef?.querySelector?.('script[nonce]')?.nonce;
    if (!nonce) return;
    const elements = [root, ...(root.querySelectorAll?.('*') || [])];
    elements.forEach(element => {
        const usesHtmx = Array.from(element.attributes || [])
            .some(attribute => attribute.name !== 'hx-nonce' && TOAST_HTMX_ATTRIBUTES.has(attribute.name));
        if (usesHtmx) element.setAttribute('hx-nonce', nonce);
    });
}

// safe-html: a DOMPurify-sanitized replacement for x-html, used for toasts.
export function renderSafeHtml(element, html, {
    purifier = DOMPurify,
    htmx = globalThis.window?.htmx,
    documentRef = globalThis.document,
} = {}) {
    element.innerHTML = sanitizeToastHtml(html, purifier);
    removeUnsafeHtmxAttributes(element);
    stampPageNonce(element, documentRef);
    bindPanelRelativeActions(element, documentRef);
    htmx?.process(element);
}
