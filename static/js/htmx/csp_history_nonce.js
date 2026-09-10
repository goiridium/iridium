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

export function registerCSPHistoryNonceRefresh(doc = document) {
    if (doc.__iridiumCSPHistoryNonceRefreshRegistered) return;
    doc.__iridiumCSPHistoryNonceRefreshRegistered = true;

    doc.addEventListener('htmx:history:cache:hit', (event) => {
        const script = doc.querySelector?.('script[nonce]');
        const currentNonce = script?.nonce || script?.getAttribute?.('nonce') || '';
        refreshCachedHistoryNonces(event.detail?.item, currentNonce);
    });
}
