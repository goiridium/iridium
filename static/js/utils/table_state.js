import { browserStorage } from './storage.js';

// Persisted tables keep their search, filters and sorts in localStorage under
// the app's name and the table's front-end id. The app's name is its cookie
// prefix, so two apps on one origin, each with its own, keep theirs apart.
function appName() {
    return globalThis.document?.querySelector('meta[name="iridium-app"]')?.getAttribute('content') || 'ir-';
}

const statePrefix = () => `iridium:${appName()}table-state:`;

export function tableStateKey(feId) {
    return statePrefix() + feId;
}

// The saved states belong to the user they were saved for, whom each page
// names (a mark of the signed-in user, empty for a guest).
const ownerKey = () => `iridium:${appName()}table-state-owner`;

// Names without the app's, which every app on an origin shared.
const SHARED_PREFIX = 'iridium:table-state';

// adoptTableStateOwner clears the saved table states when the page's user
// isn't the one they were saved for (someone signed in or out since, here or
// on a site Iridium shares its sign-in with), and records owner. States saved
// before an owner was recorded are kept. It reports whether it cleared them.
export function adoptTableStateOwner(owner, storage = browserStorage()) {
    if (!storage) return false;
    try {
        const previous = storage.getItem(ownerKey());
        if (previous === owner) return false;
        if (previous !== null) clearSavedTableStates(storage);
        storage.setItem(ownerKey(), owner);
        return previous !== null;
    } catch {
        return false;
    }
}

// forgetTableStateOwner drops the recorded owner, so the next page adopts its
// user without clearing what was saved since.
export function forgetTableStateOwner(storage = browserStorage()) {
    try {
        storage?.removeItem(ownerKey());
    } catch {
        // Storage that refuses has nothing to forget.
    }
}

// clearSavedTableStates removes every state the app's tables saved, so the next
// person to sign in on this browser doesn't see the last user's searches.
export function clearSavedTableStates(storage = browserStorage()) {
    return removeKeys(statePrefix(), storage);
}

// dropSharedTableStates removes the table states whose names don't say which
// app saved them.
export function dropSharedTableStates(storage = browserStorage()) {
    return removeKeys(SHARED_PREFIX, storage);
}

function removeKeys(prefix, storage) {
    if (!storage) return 0;
    try {
        const keys = [];
        for (let index = 0; index < storage.length; index++) {
            const key = storage.key(index);
            if (typeof key === 'string' && key.startsWith(prefix)) keys.push(key);
        }
        keys.forEach(key => storage.removeItem(key));
        return keys.length;
    } catch {
        return 0;
    }
}
