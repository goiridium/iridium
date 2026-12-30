// How long Alpine waits for the page's scripts, in milliseconds: about as
// long as browsers hide text for a font that is still loading.
export const LONGEST_WAIT = 3000;

let waiting = false;

// Whether Alpine is still waiting for the page's scripts. It sets up
// everything on the page when it starts, so nothing should do so before.
export const alpineIsWaiting = () => waiting;

// Calls back once Alpine has started and the panel shows.
export function afterAlpineStarts(callback) {
    if (!waiting) callback();
    else document.addEventListener('alpine:initialized', () => window.Alpine.nextTick(callback), { once: true });
}

// DOMContentLoaded has fired. readyState can't tell: it is "interactive" from
// before the page's deferred scripts run until everything has loaded. The
// newer navigation entry has no time for the event in WebKit.
const contentHasLoaded = windowRef => windowRef.document.readyState === 'complete'
    || windowRef.performance?.timing?.domContentLoadedEventStart > 0;

// Starts Alpine once the page's own scripts have run, so that a script an app
// registers can add its components however it is loaded: on alpine:init, or,
// as a module or deferred, with Alpine.data as it runs. Those run after
// Iridium's entry, in the page's order, and DOMContentLoaded comes after the
// last. Alpine starts before the event's own listeners, so they still find
// the panel shown.
//
// The panel is hidden (x-cloak) until then, so a script that is slow, or
// never comes, is waited for only so long. As with any script that loads
// later, its components are there for content swapped in after it.
export function startAlpine(Alpine, htmx, windowRef = globalThis.window) {
    const body = windowRef.document.body;
    let processed = false;
    const noteProcessed = event => {
        if (event.target === body) processed = true;
    };

    const start = () => {
        if (!waiting) return;
        waiting = false;
        clearTimeout(timer);
        windowRef.removeEventListener('DOMContentLoaded', start, true);
        body.removeEventListener('htmx:after:process', noteProcessed);
        Alpine.start();
        // htmx starts on a timer of its own. Where that came first, it passed
        // over the elements whose hx-* attributes Alpine binds.
        if (processed) Alpine.nextTick(() => htmx.process(body));
    };

    waiting = true;
    const timer = setTimeout(start, LONGEST_WAIT);
    body.addEventListener('htmx:after:process', noteProcessed);
    windowRef.addEventListener('DOMContentLoaded', start, true);
    if (contentHasLoaded(windowRef)) start();
}
