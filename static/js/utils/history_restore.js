// htmx starts on a timer after the entry script has run, and only then
// restores pages on Back and Forward. A traversal in that gap (Back pressed
// right after a reload) changes the address bar but leaves the previous page
// on screen. Note one until htmx has processed the body, then load the page
// the address bar shows.
export function registerEarlyHistoryRestore(windowRef = globalThis.window) {
    const documentRef = windowRef?.document;
    if (typeof windowRef?.addEventListener !== 'function' || !documentRef?.body?.addEventListener) {
        return () => {};
    }

    let traversed = false;
    // htmx restores only the entries it wrote, which carry `htmx` in their state.
    const handlePopState = event => {
        if (event?.state?.htmx) traversed = true;
    };
    const handleProcessed = event => {
        if (event?.target !== documentRef.body) return;
        stop();
        if (traversed) windowRef.location.reload();
    };
    const stop = () => {
        windowRef.removeEventListener('popstate', handlePopState);
        documentRef.body.removeEventListener('htmx:after:process', handleProcessed);
    };

    windowRef.addEventListener('popstate', handlePopState);
    documentRef.body.addEventListener('htmx:after:process', handleProcessed);
    return stop;
}
