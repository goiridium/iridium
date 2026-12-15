import { browserStorage } from './storage.js';

// Persisted tables keep their search, filters and sorts in localStorage under
// this prefix and the table's front-end id.
export const TABLE_STATE_KEY_PREFIX = 'iridium:table-state:';

export function tableStateKey(feId) {
    return TABLE_STATE_KEY_PREFIX + feId;
}

// The saved states belong to the user they were saved for, whom each page
// names (a mark of the signed-in user, empty for a guest).
export const TABLE_STATE_OWNER_KEY = 'iridium:table-state-owner';

// adoptTableStateOwner clears the saved table states when the page's user
// isn't the one they were saved for (someone signed in or out since, here or
// on a site Iridium shares its sign-in with), and records owner. States saved
// before an owner was recorded are kept. It reports whether it cleared them.
export function adoptTableStateOwner(owner, storage = browserStorage()) {
    if (!storage) return false;
    try {
        const previous = storage.getItem(TABLE_STATE_OWNER_KEY);
        if (previous === owner) return false;
        if (previous !== null) clearSavedTableStates(storage);
        storage.setItem(TABLE_STATE_OWNER_KEY, owner);
        return previous !== null;
    } catch {
        return false;
    }
}

// forgetTableStateOwner drops the recorded owner, so the next page adopts its
// user without clearing what was saved since.
export function forgetTableStateOwner(storage = browserStorage()) {
    try {
        storage?.removeItem(TABLE_STATE_OWNER_KEY);
    } catch {
        // Storage that refuses has nothing to forget.
    }
}

// clearSavedTableStates removes every table's saved state, so the next
// person to sign in on this browser doesn't see the last user's searches.
export function clearSavedTableStates(storage = browserStorage()) {
    if (!storage) return 0;
    try {
        const keys = [];
        for (let index = 0; index < storage.length; index++) {
            const key = storage.key(index);
            if (typeof key === 'string' && key.startsWith(TABLE_STATE_KEY_PREFIX)) keys.push(key);
        }
        keys.forEach(key => storage.removeItem(key));
        return keys.length;
    } catch {
        return 0;
    }
}
