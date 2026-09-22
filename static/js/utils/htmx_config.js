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
}
