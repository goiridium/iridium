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

    const isMorphSwap = (detail, target) => {
        const task = (Array.isArray(detail.tasks) ? detail.tasks : [])
            .find(candidate => candidate?.target === target || candidate?.target === `#${target.id}`);
        const style = task?.swapSpec?.style || String(detail.ctx?.swap || '').trim().split(/\s+/)[0];
        return /Morph$/.test(style || '');
    };

    const handleBeforeSwap = event => {
        const detail = event.detail ?? {};
        const target = detail.ctx?.target || detail.target || event.target;
        if (!target?.matches?.('[data-content]')) return;
        // A morph (ctx.Reload's soft reload) keeps the existing nodes, and
        // alpine-compat copies each old node's Alpine scope onto its
        // replacement. Destroying the tree first would leave every kept
        // component without state, so only tear down replacing swaps.
        if (isMorphSwap(detail, target)) return;

        // Panel navigation replaces the page, rather than updating the
        // current form. Destroy the outgoing Alpine tree before the new one
        // initialises so the two never share refs or listeners.
        // Form and table requests target their own roots and are unaffected.
        // Page-local preserved runtimes must be released as well. FilePond
        // restores its native input during Alpine teardown; preserving that
        // restored node would carry a dead uploader into the replacement page.
        target.querySelectorAll?.('[hx-preserve]').forEach(element => {
            element.removeAttribute('hx-preserve');
        });
        Alpine.destroyTree?.(target);
    };

    const handleBeforeSettle = event => {
        rootsFor(event).forEach(initialise);
    };

    // Alpine can bind hx-* attributes in effects that run after initTree.
    // Process the roots again once those effects have flushed.
    const handleAfterSettle = event => {
        const roots = rootsFor(event);
        Alpine.nextTick(() => roots.forEach(initialise));
    };

    documentRef.body.addEventListener('htmx:before:swap', handleBeforeSwap);
    documentRef.body.addEventListener('htmx:before:settle', handleBeforeSettle);
    documentRef.body.addEventListener('htmx:after:settle', handleAfterSettle);
    return () => {
        documentRef.body.removeEventListener('htmx:before:swap', handleBeforeSwap);
        documentRef.body.removeEventListener('htmx:before:settle', handleBeforeSettle);
        documentRef.body.removeEventListener('htmx:after:settle', handleAfterSettle);
    };
}
