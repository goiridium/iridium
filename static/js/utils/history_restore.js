// Whether the page on screen is the one the address bar shows, or one the
// reader went back from while it loaded.
function showsItsAddress({ location, performance }) {
    const loaded = performance?.getEntriesByType?.('navigation')?.[0]?.name;
    if (!loaded) return true;
    const { pathname, search } = new URL(loaded);
    return pathname === location.pathname && search === location.search;
}

// htmx starts on a timer after the entry script has run, and only then
// restores pages on Back and Forward. A traversal in that gap (Back pressed
// right after a reload), or before the scripts have loaded, changes the
// address bar but leaves the previous page on screen. Note one until htmx has
// processed the body, then load the page the address bar shows.
export function registerEarlyHistoryRestore(windowRef = globalThis.window) {
    const documentRef = windowRef?.document;
    if (typeof windowRef?.addEventListener !== 'function' || !documentRef?.body?.addEventListener) {
        return () => {};
    }

    // htmx restores only the entries it wrote, which carry `htmx` in their state.
    let traversed = Boolean(windowRef.history?.state?.htmx) && !showsItsAddress(windowRef);
    const handlePopState = event => {
        if (event?.state?.htmx) traversed = true;
    };
    const handleProcessed = event => {
        if (event?.target !== documentRef.body) return;
        stop();
        // Not reload(), which in Firefox 148 loads the page the reader left.
        if (traversed) windowRef.location.replace(windowRef.location.pathname + windowRef.location.search);
    };
    const stop = () => {
        windowRef.removeEventListener('popstate', handlePopState);
        documentRef.body.removeEventListener('htmx:after:process', handleProcessed);
    };

    windowRef.addEventListener('popstate', handlePopState);
    documentRef.body.addEventListener('htmx:after:process', handleProcessed);
    return stop;
}
