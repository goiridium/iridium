// Back and Forward move the address before htmx asks the server for the page
// there, so before Iridium asks whether to leave a form with unsaved changes.
// Cancelling kept the form on screen under the address of the page the reader
// stayed off: a reload loaded that page instead, and the next Back left the
// app. A cancelled traversal goes back to the entry it left, and htmx is kept
// from loading that entry's page again over the form.
//
// The entry left is known from the Navigation API. Without it the address
// stays where the traversal put it.
export function createHistoryReturn(windowRef = globalThis.window) {
    const navigation = windowRef?.navigation;
    const documentRef = windowRef?.document;
    // The keys of the entries the last traversal left and reached.
    let lastTraversal = null;
    // The key of the entry a cancelled traversal is going back to.
    let returning = null;

    const handleEntryChange = (event) => {
        const reached = navigation.currentEntry?.key;
        // A change to another entry ends a return htmx never restored.
        if (returning && reached !== returning) returning = null;
        lastTraversal = event?.navigationType === 'traverse' && event.from
            ? { left: event.from.key, reached }
            : null;
    };
    const handleRestore = (event) => {
        if (!returning || navigation.currentEntry?.key !== returning) return;
        returning = null;
        event.preventDefault();
    };
    const supported = typeof navigation?.addEventListener === 'function'
        && typeof navigation.traverseTo === 'function'
        && typeof documentRef?.addEventListener === 'function';

    return {
        start() {
            if (!supported) return;
            navigation.addEventListener('currententrychange', handleEntryChange);
            documentRef.addEventListener('htmx:before:history:restore', handleRestore);
        },

        stop() {
            if (!supported) return;
            navigation.removeEventListener('currententrychange', handleEntryChange);
            documentRef.removeEventListener('htmx:before:history:restore', handleRestore);
        },

        // The key of the entry the reader left for the one being restored,
        // or null when the current entry wasn't reached by a traversal.
        entryLeft() {
            if (!supported || !lastTraversal) return null;
            return lastTraversal.reached === navigation.currentEntry?.key ? lastTraversal.left : null;
        },

        // Traverses back to the entry with this key without loading its page.
        returnTo(key) {
            if (!supported || !key) return false;
            if (!navigation.entries?.().some(entry => entry.key === key)) return false;
            returning = key;
            const result = navigation.traverseTo(key);
            const failed = () => {
                if (returning === key) returning = null;
            };
            result?.committed?.catch?.(failed);
            result?.finished?.catch?.(failed);
            return true;
        },
    };
}

// Whether an htmx request is the one restoring a page on Back or Forward.
export function isHistoryRestore(ctx) {
    return ctx?.request?.headers?.['HX-History-Restore-Request'] === 'true';
}
