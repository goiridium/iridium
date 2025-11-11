
// Clears HTMX session variables. Must be run on logout to avoid exposing sensitive info in local storage.
// The HTMX history can easily expose private pages once a user logged out.
// Trigger via HTMX header. HX-Trigger: ClearHTMXSession
document.body.addEventListener("ClearHTMXSession", function(_){
    for (let key in sessionStorage) {
        if (key.startsWith('htmx')) {
            sessionStorage.removeItem(key);
        }
    }
})