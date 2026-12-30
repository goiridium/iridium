const LOCK_POLICY = 'lock';

const registeredDocuments = new WeakMap();
let activeCoordinator = null;

function liveField(source) {
    return source?.dataset?.iridiumLiveField ||
        source?.getAttribute?.('data-iridium-live-field') || '';
}

function livePolicy(source) {
    return source?.dataset?.iridiumLivePolicy ||
        source?.getAttribute?.('data-iridium-live-policy') || '';
}

function formFor(source) {
    return source?.closest?.('form') || null;
}

function interactionRoot(source) {
    if (!source?.closest) return source;

    return source.closest(
        '[data-iridium-live-root], [x-data="global_select"], ' +
        '[x-data="global_date_picker"], [x-data="global_file_upload"]',
    ) || source;
}

function sourceFromEvent(event) {
    const ctx = event?.detail?.ctx;
    return ctx?.sourceElement || event?.detail?.elt || event?.target || null;
}

function interactionSource(target) {
    if (!target?.closest) return null;
    return target.closest('[data-iridium-live-field][data-iridium-live-policy="lock"]');
}

export function liveRequestSource(root) {
    if (!root) return null;
    if (root.matches?.('[data-iridium-live-field]')) return root;
    return root.querySelector?.('[data-iridium-live-field]') || null;
}

export function createLiveRequestCoordinator(documentRef = globalThis.document) {
    const pending = new Map();
    const fallbackKeys = new WeakMap();
    const listeners = [];

    function requestKey(source) {
        const field = liveField(source);
        if (!field) return null;

        const form = formFor(source);
        const formID = form?.id || form?.dataset?.iridiumStateFeid || '';
        if (formID) return `form:${formID}\u0000field:${field}`;

        if (form) {
            let keys = fallbackKeys.get(form);
            if (!keys) {
                keys = new Map();
                fallbackKeys.set(form, keys);
            }
            if (!keys.has(field)) keys.set(field, {});
            return keys.get(field);
        }

        return source;
    }

    function currentSource(entry) {
        const form = entry.form && entry.form.isConnected !== false
            ? entry.form
            : entry.formID
                ? documentRef.getElementById?.(entry.formID)
                : null;
        if (!form) return entry.source?.isConnected !== false ? entry.source : null;

        const candidates = Array.from(
            form.querySelectorAll?.('[data-iridium-live-field]') || [],
        );
        return candidates.find(candidate => liveField(candidate) === entry.field) || null;
    }

    function markRoot(entry, source) {
        const root = interactionRoot(source);
        if (!root) return;

        entry.roots.add(root);
        root.dataset ||= {};
        root.dataset.iridiumLivePending = 'true';
        root.setAttribute?.('aria-busy', 'true');
    }

    function clearRoot(root) {
        if (!root) return;
        if (root.dataset?.iridiumLivePending === 'true') {
            delete root.dataset.iridiumLivePending;
            root.removeAttribute?.('data-iridium-live-pending');
        }
        if (root.getAttribute?.('aria-busy') === 'true') {
            root.removeAttribute?.('aria-busy');
        }
    }

    function refreshRoots() {
        pending.forEach(entry => {
            const source = currentSource(entry);
            if (source) markRoot(entry, source);
        });
    }

    function pendingEntryFor(source, request = null) {
        const key = requestKey(source);
        if (key !== null && pending.has(key)) return { key, entry: pending.get(key) };

        if (request) {
            for (const [entryKey, entry] of pending) {
                if (entry.request === request) return { key: entryKey, entry };
            }
        }
        for (const [entryKey, entry] of pending) {
            if (entry.source === source) return { key: entryKey, entry };
        }
        return { key, entry: null };
    }

    function isPending(source) {
        return livePolicy(source) === LOCK_POLICY && pendingEntryFor(source).entry !== null;
    }

    function onConfigRequest(event) {
        const source = sourceFromEvent(event);
        if (livePolicy(source) !== LOCK_POLICY) return;
        // HTMX has already built the request body by this point. Rejecting a
        // later event keeps a second snapshot from entering the request queue.
        if (isPending(source)) event.preventDefault?.();
    }

    function onBeforeRequest(event) {
        const source = sourceFromEvent(event);
        if (livePolicy(source) !== LOCK_POLICY) return;

        const { key, entry: existing } = pendingEntryFor(source);
        if (existing) {
            event.preventDefault?.();
            return;
        }
        if (key === null) return;

        // The first request owns this control until its morph and finalisation
        // complete. The body has been captured, so locking here cannot omit
        // the value from the request that is about to be sent.
        const ctx = event.detail?.ctx;
        const form = formFor(source);
        const entry = {
            field: liveField(source),
            form,
            formID: form?.id || form?.dataset?.iridiumStateFeid || '',
            request: ctx?.request || ctx || event,
            source,
            roots: new Set(),
        };
        pending.set(key, entry);
        markRoot(entry, source);
    }

    function onAfterSwap() {
        // outerMorph can replace the live source, so carry the visual lock to
        // the server-rendered source before finally:request releases it.
        refreshRoots();
    }

    function onFinallyRequest(event) {
        const source = sourceFromEvent(event);
        const request = event.detail?.ctx?.request || null;
        const { key, entry } = pendingEntryFor(source, request);
        if (!entry || (request && entry.request && entry.request !== request)) return;

        pending.delete(key);
        entry.roots.forEach(clearRoot);
        clearRoot(interactionRoot(currentSource(entry)));
    }

    function onInteraction(event) {
        const source = interactionSource(event.target);
        if (!source || !isPending(source)) return;
        // Files chosen in the browser's dialog are not an edit the lock can
        // refuse: the dialog may have opened before the request began, and
        // the files were lost without a word. Their upload waits its turn.
        if ((event.type === 'change' || event.type === 'input') && event.target?.type === 'file') return;

        event.preventDefault?.();
        event.stopPropagation?.();
    }

    function init() {
        if (!documentRef?.addEventListener) return;

        [
            ['htmx:config:request', onConfigRequest, true],
            ['htmx:before:request', onBeforeRequest, true],
            ['htmx:after:swap', onAfterSwap, true],
            ['htmx:finally:request', onFinallyRequest, true],
            ['click', onInteraction, true],
            ['pointerdown', onInteraction, true],
            ['mousedown', onInteraction, true],
            ['touchstart', onInteraction, true],
            ['keydown', onInteraction, true],
            ['beforeinput', onInteraction, true],
            ['input', onInteraction, true],
            ['change', onInteraction, true],
        ].forEach(([name, listener, capture]) => {
            documentRef.addEventListener(name, listener, capture);
            listeners.push([name, listener, capture]);
        });
    }

    function destroy() {
        listeners.forEach(([name, listener, capture]) => {
            documentRef.removeEventListener?.(name, listener, capture);
        });
        listeners.length = 0;
        pending.forEach(entry => entry.roots.forEach(clearRoot));
        pending.clear();
    }

    return {
        destroy,
        init,
        isPending,
        onAfterSwap,
        onBeforeRequest,
        onConfigRequest,
        onFinallyRequest,
    };
}

export function registerLiveRequestCoordinator(documentRef = globalThis.document) {
    if (!documentRef) return null;
    const existing = registeredDocuments.get(documentRef);
    if (existing) return existing;

    const coordinator = createLiveRequestCoordinator(documentRef);
    coordinator.init();
    registeredDocuments.set(documentRef, coordinator);
    activeCoordinator = coordinator;
    return coordinator;
}

export function isLiveRequestPending(source) {
    return activeCoordinator?.isPending(source) || false;
}
