import { browserStorage } from './storage.js';

// Persisted tables keep their search, filters and sorts in localStorage under
// this prefix and the table's front-end id.
export const TABLE_STATE_KEY_PREFIX = 'iridium:table-state:';

export function tableStateKey(feId) {
    return TABLE_STATE_KEY_PREFIX + feId;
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
