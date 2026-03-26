export function registerSecurity(Alpine) {
    // Clears HTMX session variables. Must be run on logout to avoid exposing sensitive info in local storage.
    // The HTMX history can easily expose private pages once a user logged out.
    // Trigger via HTMX header. HX-Trigger: ClearHTMXSession
    document.body.addEventListener("ClearHTMXSession", function(_) {
        const keys = Object.keys(sessionStorage).filter(k => k.startsWith('htmx'));
        keys.forEach(k => sessionStorage.removeItem(k));
    });

    // A new X-CSRF-Token is always returned from Iridium after a mutating request (basically not-GET).
    // We set this value in a global 'security' Alpine.Js store to avoid stale X-CSRF-Tokens
    document.body.addEventListener('htmx:afterRequest', (e) => {
        const newToken = e.detail.xhr.getResponseHeader('X-CSRF-Token');
        if (newToken) Alpine.store('security').csrf = newToken;
    });

    Alpine.store('security', {
        csrf: document.querySelector('meta[name="csrf-token"]')?.getAttribute('content') ?? '',
        nonce: '',

        getCSRF() {
            return JSON.stringify({'X-CSRF-Token': this.csrf})
        },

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

    // HTMX history restore also surfaces stale tokens.
    document.body.addEventListener('htmx:historyRestore', () => {
        Alpine.store('security').refreshToken();
    });
}
