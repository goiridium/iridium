import { motionIsDisabled } from './motion.js';

export function createLoadingBarController(bar) {
    let active = 0;

    function render() {
        if (motionIsDisabled()) {
            bar.classList.remove('ir-loading-bar-active');
            return;
        }
        bar.classList.toggle('ir-loading-bar-active', active > 0);
    }

    return {
        requestStart() {
            active++;
            render();
        },
        requestEnd() {
            active = Math.max(0, active - 1);
            render();
        },
        get activeCount() {
            return active;
        },
    };
}

export function registerLoadingBar() {
    if (document.querySelector('.ir-loading-bar')) return;

    const bar = document.createElement('div');
    bar.className = 'ir-loading-bar';
    bar.setAttribute('aria-hidden', 'true');
    document.body.appendChild(bar);

    const controller = createLoadingBarController(bar);
    trackHtmxRequests(document, controller);
}

// Listen on the document, not the body: htmx dispatches a request's events on
// `document` once the swap has removed the element that started it, so a
// body listener never sees that request end.
export function trackHtmxRequests(root, controller) {
    const inFlight = new WeakSet();
    root.addEventListener('htmx:before:request', event => {
        const ctx = event.detail?.ctx;
        if (!ctx || inFlight.has(ctx)) return;
        inFlight.add(ctx);
        controller.requestStart();
    });
    root.addEventListener('htmx:finally:request', event => {
        const ctx = event.detail?.ctx;
        if (!ctx || !inFlight.has(ctx)) return;
        inFlight.delete(ctx);
        controller.requestEnd();
    });
}
