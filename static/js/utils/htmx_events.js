// htmx dispatches a request's events on its source element, and its settle
// events on the swap's target, but on `document` once that element has left
// the page. A listener on the body never sees those: every event of a request
// htmx held in its queue while an earlier response replaced its source, the
// end of a request whose own swap removed its source, and the swap and settle
// events of an outer swap that replaced its target.
//
// onHtmxEvent listens on the body as before, and on the document for events
// dispatched on the document itself, so each event is handled once. It
// returns a function that removes both listeners.
export function onHtmxEvent(name, handler, documentRef = globalThis.document) {
    const body = documentRef?.body;
    if (!body?.addEventListener) return () => {};
    const onDocument = event => {
        if (event.target === documentRef) handler(event);
    };
    body.addEventListener(name, handler);
    documentRef.addEventListener?.(name, onDocument);
    return () => {
        body.removeEventListener?.(name, handler);
        documentRef.removeEventListener?.(name, onDocument);
    };
}
