function escapeRegExp(value) {
    return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

function cachedPageNonce(head) {
    if (typeof head !== 'string') return '';

    const scriptTags = head.match(/<script\b[^>]*>/gi) || [];
    for (const scriptTag of scriptTags) {
        const match = scriptTag.match(/(?:^|\s)nonce\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))/i);
        const nonce = match?.[1] || match?.[2] || match?.[3] || '';
        if (nonce) return nonce;
    }
    return '';
}

export function rewriteCachedNonceAttributes(markup, previousNonce, currentNonce) {
    if (typeof markup !== 'string' || !previousNonce || !currentNonce || previousNonce === currentNonce) {
        return markup;
    }

    const escapedNonce = escapeRegExp(previousNonce);
    const quoted = new RegExp(`((?<![\\w:-])(?:hx-)?nonce\\s*=\\s*)(["'])${escapedNonce}\\2`, 'gi');
    const unquoted = new RegExp(`((?<![\\w:-])(?:hx-)?nonce\\s*=\\s*)${escapedNonce}(?=\\s|>)`, 'gi');

    return markup
        .replace(quoted, (_match, prefix, quote) => `${prefix}${quote}${currentNonce}${quote}`)
        .replace(unquoted, (_match, prefix) => `${prefix}${currentNonce}`);
}

export function refreshCachedHistoryNonces(item, currentNonce) {
    if (!item || !currentNonce) return false;

    const previousNonce = cachedPageNonce(item.head);
    if (!previousNonce || previousNonce === currentNonce) return false;

    item.content = rewriteCachedNonceAttributes(item.content, previousNonce, currentNonce);
    item.head = rewriteCachedNonceAttributes(item.head, previousNonce, currentNonce);
    return true;
}

export function refreshResponseNonces(ctx, currentNonce, currentOrigin = globalThis.location?.origin) {
    const responseURL = ctx?.response?.raw?.url;
    if (!responseURL || !currentNonce || !currentOrigin) return false;

    let responseOrigin;
    try {
        responseOrigin = new URL(responseURL, currentOrigin).origin;
    } catch {
        return false;
    }
    if (responseOrigin !== currentOrigin) return false;

    const responseNonce = ctx.response.headers?.get?.('X-Iridium-CSP-Nonce') || '';
    if (!responseNonce || responseNonce === currentNonce) return false;

    ctx.text = rewriteCachedNonceAttributes(ctx.text, responseNonce, currentNonce);
    return true;
}

function currentPageNonce(doc) {
    const script = doc.querySelector?.('script[nonce]');
    return script?.nonce || script?.getAttribute?.('nonce') || '';
}

export function registerCSPHistoryNonceRefresh(doc = document) {
    if (doc.__iridiumCSPHistoryNonceRefreshRegistered) return;
    doc.__iridiumCSPHistoryNonceRefreshRegistered = true;

    doc.addEventListener('htmx:history:cache:hit', (event) => {
        refreshCachedHistoryNonces(event.detail?.item, currentPageNonce(doc));
    });
}

export function registerCSPResponseNonceRefresh(htmx, doc = document, currentOrigin = globalThis.location?.origin) {
    htmx.registerExtension('iridium-csp-nonce-refresh', {
        htmx_after_request(_element, detail) {
            refreshResponseNonces(detail?.ctx, currentPageNonce(doc), currentOrigin);
        },
    });
}
