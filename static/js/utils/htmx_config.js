// Iridium's global htmx configuration.
export function configureHtmx(htmx, body = globalThis.document?.body) {
    const clientErrorsWithoutValidation = Array.from(
        { length: 100 },
        (_, offset) => 400 + offset,
    ).filter((status) => status !== 422);
    htmx.config.noSwap = [204, 304, ...clientErrorsWithoutValidation, '5xx'];
    htmx.config.preload ??= {};
    htmx.config.preload.autoBoost = body?.dataset?.htmxPreload === 'true';

    // With a settle delay, innerHTML/outerHTML swaps copy every attribute of
    // the outgoing element with the same id onto its replacement until the
    // swap settles, so CSS can transition between them. Iridium initialises
    // Alpine in that window, which gave forms reached by navigation the
    // previous page's x-data arguments and input values. The form then
    // baselined the old record and looked dirty once the real values landed.
    // Iridium does not use settle transitions, so turn them off.
    htmx.config.defaultSettleDelay = 0;

    const documentRef = body?.ownerDocument || globalThis.document;
    registerMorphAttributeFallback(htmx, documentRef);
    keepHistoryForUnswappedErrors(htmx, documentRef);
}

// htmx pushes a boosted link's address into history before it swaps the
// answer, and pushes it for an answer it will not swap as well. A page the
// server refused then left the address, and the sidebar that follows it, on
// that page while the old one stayed on screen. Only an error is kept out:
// an app may answer 204 with HX-Push-Url to move the address on purpose.
export function keepHistoryForUnswappedErrors(htmx, documentRef = globalThis.document) {
    if (typeof documentRef?.addEventListener !== 'function') return false;
    documentRef.addEventListener('htmx:before:history:update', event => {
        const status = Number(event.detail?.response?.status);
        if (status >= 400 && unswappedStatus(htmx, status)) event.preventDefault();
    });
    return true;
}

// The patterns htmx matches a status against in config.noSwap: 403, 40x, 4xx.
function unswappedStatus(htmx, status) {
    const noSwap = (htmx?.config?.noSwap || []).map(String);
    const code = String(status);
    return [code, code.slice(0, 2) + 'x', code[0] + 'xx'].some(pattern => noSwap.includes(pattern));
}

// Alpine's shorthand attributes such as @click are valid HTML, but browsers
// without relaxed DOM name validation (Chromium 141, for one) reject them in
// setAttribute. htmx's morph copies each changed attribute with setAttribute,
// so a changed @click threw halfway through the swap and left old and new
// markup mixed: a removed repeater row stayed on screen with the next row's
// ID. Copy those attributes as Attr nodes before htmx compares them, since
// importing an existing attribute does not validate its name again.
export function registerMorphAttributeFallback(htmx, documentRef = globalThis.document) {
    if (typeof htmx?.registerExtension !== 'function' || typeof documentRef?.createElement !== 'function') return false;
    const settable = new Map();
    const canSetAttribute = name => {
        if (!settable.has(name)) {
            try {
                documentRef.createElement('div').setAttribute(name, '');
                settable.set(name, true);
            } catch {
                settable.set(name, false);
            }
        }
        return settable.get(name);
    };
    htmx.registerExtension('iridium-morph-attributes', {
        htmx_before_morph_node: (_elt, detail) => {
            const oldNode = detail?.oldNode;
            const newNode = detail?.newNode;
            if (typeof oldNode?.setAttributeNode !== 'function' || !newNode?.attributes) return;
            for (const attr of Array.from(newNode.attributes)) {
                if (canSetAttribute(attr.name) || oldNode.getAttribute(attr.name) === attr.value) continue;
                const owner = oldNode.ownerDocument || documentRef;
                oldNode.setAttributeNode(owner.importNode(attr, false));
            }
        },
    });
    return true;
}
