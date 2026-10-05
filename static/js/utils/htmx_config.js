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

    registerMorphAttributeFallback(htmx, body?.ownerDocument || globalThis.document);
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
