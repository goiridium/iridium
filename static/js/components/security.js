
// Clears HTMX session variables. Must be run on logout to avoid exposing sensitive info in local storage.
// The HTMX history can easily expose private pages once a user logged out.
// Trigger via HTMX header. HX-Trigger: ClearHTMXSession
document.body.addEventListener("ClearHTMXSession", function(_) {
    const keys = Object.keys(sessionStorage).filter(k => k.startsWith('htmx'));
    keys.forEach(k => sessionStorage.removeItem(k));
});