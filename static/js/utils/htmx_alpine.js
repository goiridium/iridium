// HTMX owns swapped markup; process its attributes before Alpine initializes
// the new component tree.
export function registerHtmxAlpineProcessing(Alpine, htmx, documentRef = globalThis.document) {
    if (
        !documentRef?.body?.addEventListener ||
        typeof Alpine?.nextTick !== 'function' ||
        typeof Alpine?.initTree !== 'function' ||
        typeof htmx?.process !== 'function'
    ) {
        return () => {};
    }

    const handleAfterSettle = event => {
        const detail = event.detail ?? {};
        const target = detail.ctx?.target || detail.target || event.target;
        const newContent = Array.isArray(detail.newContent) ? detail.newContent : [];
        const roots = [...new Set((newContent.length > 0 ? newContent : [target]).filter(Boolean))];

        Alpine.nextTick(() => {
            roots.forEach(root => {
                if (root.isConnected === false) return;
                htmx.process(root);
                Alpine.initTree(root);
            });
        });
    };

    documentRef.body.addEventListener('htmx:after:settle', handleAfterSettle);
    return () => documentRef.body.removeEventListener('htmx:after:settle', handleAfterSettle);
}
