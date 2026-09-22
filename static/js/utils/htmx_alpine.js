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

    const resetRenderedControlValues = root => {
        const controls = [
            ...(root.matches?.('input, select, textarea') ? [root] : []),
            ...Array.from(root.querySelectorAll?.('input, select, textarea') || []),
        ];

        controls.forEach(control => {
            const tagName = String(control.tagName || '').toLowerCase();
            const type = String(control.type || '').toLowerCase();

            if (type === 'file') return;
            if (type === 'checkbox' || type === 'radio') {
                control.checked = Boolean(control.defaultChecked);
                return;
            }
            if (tagName === 'select') {
                Array.from(control.options || []).forEach(option => {
                    option.selected = Boolean(option.defaultSelected);
                });
                return;
            }
            if ('value' in control) control.value = control.defaultValue ?? '';
        });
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
        // current form. Destroy the outgoing Alpine tree first and reset its
        // controls so HTMX cannot preserve values such as a shared "Slug"
        // input by DOM identity.
        // Form and table requests target their own roots and are unaffected.
        // Page-local preserved runtimes must be released as well. FilePond
        // restores its native input during Alpine teardown; preserving that
        // restored node would carry a dead uploader into the replacement page.
        target.querySelectorAll?.('[hx-preserve]').forEach(element => {
            element.removeAttribute('hx-preserve');
        });
        Alpine.destroyTree?.(target);
        target.querySelectorAll?.('input, select, textarea').forEach(control => {
            const tagName = String(control.tagName || '').toLowerCase();
            const type = String(control.type || '').toLowerCase();

            if (type === 'file') return;
            if (type === 'checkbox' || type === 'radio') {
                control.checked = false;
                return;
            }
            if (tagName === 'select') {
                Array.from(control.options || []).forEach(option => { option.selected = false; });
                control.selectedIndex = -1;
                return;
            }
            if ('value' in control) control.value = '';
        });
    };

    const handleBeforeSettle = event => {
        const detail = event.detail ?? {};
        const target = detail.ctx?.target || detail.target || event.target;
        const pageNavigation = target?.matches?.('[data-content]');
        const roots = rootsFor(event);
        if (pageNavigation) roots.forEach(resetRenderedControlValues);
        roots.forEach(initialise);
    };

    const handleAfterSettle = event => {
        const detail = event.detail ?? {};
        const target = detail.ctx?.target || detail.target || event.target;
        const pageNavigation = target?.matches?.('[data-content]');
        const roots = rootsFor(event);

        Alpine.nextTick(() => {
            roots.forEach(initialise);
            if (!pageNavigation) return;

            const reset = () => roots.forEach(resetRenderedControlValues);
            if (typeof requestAnimationFrame === 'function') requestAnimationFrame(reset);
            else setTimeout(reset, 0);
        });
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
