// Alpine rejects a hide transition's promise with
// { isFromCancelledTransition: true } when the element is shown again before
// the transition ends, and means to ignore that rejection, but attaches its
// handler only on the next animation frame. An element hidden and shown again
// within one frame (the infinite table's back-to-top button while a page is
// prepended above the rows) left the rejection unhandled: an uncaught error
// with no message. Only that marker is ignored; any other rejection is
// reported as before.
export function isCancelledTransition(reason) {
    return reason !== null && typeof reason === 'object' && reason.isFromCancelledTransition === true;
}

export function ignoreCancelledTransitions(target = globalThis.window) {
    if (typeof target?.addEventListener !== 'function') return () => {};
    const handler = event => {
        if (isCancelledTransition(event?.reason)) event.preventDefault();
    };
    target.addEventListener('unhandledrejection', handler);
    return () => target.removeEventListener?.('unhandledrejection', handler);
}
