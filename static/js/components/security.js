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
        console.log('new csrf token:', newToken);
        if (newToken) Alpine.store('security').csrf = newToken;
    });

    Alpine.store('security', {
        csrf: document.querySelector('meta[name="csrf-token"]')?.getAttribute('content') ?? '',
        nonce: '',

        getCSRF() {
            return JSON.stringify({'X-CSRF-Token': this.csrf})
        }
    })
}
