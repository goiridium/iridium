// When a browser blocks site data, reading window.localStorage or
// sessionStorage throws a SecurityError. Alpine's CSP build reads every
// global once as it loads, so the page would never start. Such a property is
// replaced by undefined before Alpine loads: the entries import this module
// first, and storage.js treats the missing storage as unavailable.

export function guardBlockedStorage(target = globalThis) {
    const replaced = [];
    for (const name of ['localStorage', 'sessionStorage']) {
        try {
            void target[name];
        } catch {
            try {
                Object.defineProperty(target, name, { value: undefined, configurable: true, writable: true });
                replaced.push(name);
            } catch {
                // Nothing else can be done here.
            }
        }
    }
    return replaced;
}

guardBlockedStorage();
