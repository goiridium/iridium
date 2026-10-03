// Browser storage can be unavailable: when a browser blocks site data, even
// reading window.localStorage throws a SecurityError. These helpers return
// null (or do nothing) instead, so a page still starts without storage.

export function browserStorage(windowRef = globalThis.window) {
    try {
        return windowRef?.localStorage ?? null;
    } catch {
        return null;
    }
}

export function readStorage(key, storage = browserStorage()) {
    try {
        return storage?.getItem(key) ?? null;
    } catch {
        return null;
    }
}

export function writeStorage(key, value, storage = browserStorage()) {
    try {
        storage?.setItem(key, value);
        return Boolean(storage);
    } catch {
        return false;
    }
}
