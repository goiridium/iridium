function isSameOrigin(action, locationRef = globalThis.location) {
    if (!locationRef?.origin) return true;
    try {
        return new URL(action ?? '', locationRef.href).origin === locationRef.origin;
    } catch {
        return false;
    }
}

export function registerSecurity(Alpine) {
    // Clears HTMX session variables. Must be run on logout to avoid exposing sensitive info in local storage.
    // The HTMX history can easily expose private pages once a user logged out.
    // Trigger via HTMX header. HX-Trigger: ClearHTMXSession
    document.body.addEventListener("ClearHTMXSession", function(_) {
        const keys = Object.keys(sessionStorage).filter(k => k.startsWith('htmx'));
        keys.forEach(k => sessionStorage.removeItem(k));
    });

    // Set headers at dispatch rather than when the request is built: HTMX
    // can hold a request in its queue while an earlier response replaces it.
    document.body.addEventListener('htmx:before:request', (e) => {
        const ctx = e.detail?.ctx;
        if (!ctx?.request?.headers) return;

        // htmx's default same-origin mode refuses other origins; an app that
        // switches it to cors must still not send them the session's token.
        if (isSameOrigin(ctx.request.action)) {
            ctx.request.headers['X-CSRF-Token'] = Alpine.store('security').csrf;
        }
        const field = ctx.sourceElement?.dataset?.iridiumLiveField;
        if (field) ctx.request.headers['X-Iridium-Field'] = field;
    });

    // The CSRF token lasts for the session, but the server issues a new one
    // when the session changes. Every response advertises the current token.
    document.body.addEventListener('htmx:after:request', (e) => {
        const newToken = e.detail?.ctx?.response?.headers.get('X-CSRF-Token');
        if (newToken) Alpine.store('security').csrf = newToken;
    });

    Alpine.store('security', {
        csrf: document.querySelector('meta[name="csrf-token"]')?.getAttribute('content') ?? '',

        // Refresh the CSRF token by issuing a lightweight GET (which returns
        // the current token in the X-CSRF-Token response header).
        refreshToken() {
            fetch(location.href, {
                method: 'GET',
                headers: { 'X-Requested-With': 'XMLHttpRequest' },
                credentials: 'same-origin',
            }).then(res => {
                const token = res.headers.get('X-CSRF-Token');
                if (token) {
                    this.csrf = token;
                    const meta = document.querySelector('meta[name="csrf-token"]');
                    if (meta) meta.setAttribute('content', token);
                }
            }).catch(() => {});
        }
    });

    // When the browser restores a page from bfcache (back/forward nav) the
    // cached CSRF token is stale.  Fetch a fresh one so the next POST works.
    window.addEventListener('pageshow', (e) => {
        if (e.persisted) {
            Alpine.store('security').refreshToken();
        }
    });
}
