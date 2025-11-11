
// Clears HTMX history. Must be run on logout to avoid exposing sensitive info in local storage.
// Trigger via HTMX header. HX-Trigger: ClearHTMXHistory
document.body.addEventListener("ClearHTMXSession", function(_){
    for (let key in sessionStorage) {
        if (key.startsWith('htmx')) {
            sessionStorage.removeItem(key);
        }
    }
})