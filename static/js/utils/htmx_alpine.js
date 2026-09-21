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

    const rootsFor = event => {
        const detail = event.detail ?? {};
        const target = detail.ctx?.target || detail.target || event.target;
        const newContent = Array.isArray(detail.newContent) ? detail.newContent : [];
        return [...new Set((newContent.length > 0 ? newContent : [target]).filter(Boolean))];
    };

    const initialise = root => {
        if (root.isConnected === false) return;
        htmx.process(root);
        // HTMX 4 emits before:settle after inserting the nodes but before it
        // processes them. Initialising here prevents Alpine from evaluating a
        // child expression without the new component's parent state.
        if (typeof root.matches === 'function') Alpine.initTree(root);
    };

    const handleBeforeSettle = event => {
        rootsFor(event).forEach(initialise);
    };

    const handleAfterSettle = event => {
        const roots = rootsFor(event);

        Alpine.nextTick(() => {
            roots.forEach(initialise);
        });
    };

    documentRef.body.addEventListener('htmx:before:settle', handleBeforeSettle);
    documentRef.body.addEventListener('htmx:after:settle', handleAfterSettle);
    return () => {
        documentRef.body.removeEventListener('htmx:before:settle', handleBeforeSettle);
        documentRef.body.removeEventListener('htmx:after:settle', handleAfterSettle);
    };
}
