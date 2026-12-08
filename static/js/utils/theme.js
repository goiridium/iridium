import { browserStorage } from './storage.js';

const THEME_STORAGE_KEY = 'iridium-theme';
const BUILT_IN_THEME = 'default';
const THEME_EVENT = 'iridium:theme';
const THEME_CHANGED_EVENT = 'iridium:theme-changed';

function requestedTheme(detail) {
    if (typeof detail === 'string') return detail;
    if (!detail || typeof detail !== 'object') return '';
    return detail.theme || detail.value || '';
}

export function registerThemeSwitcher(Alpine, {
    documentRef = document,
    windowRef = window,
    storage = browserStorage(),
} = {}) {
    const link = documentRef.getElementById('iridium-theme');
    if (!link) return null;

    let options;
    try {
        options = JSON.parse(link.dataset.themes || '[]');
    } catch {
        options = [];
    }

    const themes = Object.create(null);
    const available = [];
    for (const option of Array.isArray(options) ? options : []) {
        if (!option || typeof option.name !== 'string' || typeof option.href !== 'string') continue;
        if (Object.prototype.hasOwnProperty.call(themes, option.name)) continue;
        themes[option.name] = option.href;
        available.push(option.name);
    }

    const hasTheme = name =>
        typeof name === 'string' &&
        Object.prototype.hasOwnProperty.call(themes, name) &&
        typeof themes[name] === 'string';

    let themeStore;
    const dispatchThemeChanged = name => {
        const Event = windowRef.CustomEvent;
        if (Event && documentRef.body) {
            documentRef.body.dispatchEvent(new Event(THEME_CHANGED_EVENT, {
                bubbles: true,
                detail: { theme: name },
            }));
        }
    };

    link.addEventListener?.('load', () => {
        dispatchThemeChanged(link.dataset.theme || '');
    });

    const clearTheme = () => {
        link.removeAttribute('href');
        link.dataset.theme = '';
        delete documentRef.documentElement.dataset.theme;
        if (themeStore) themeStore.current = '';

        try {
            storage.setItem(THEME_STORAGE_KEY, BUILT_IN_THEME);
        } catch {
            // Browsers can deny storage in private or restricted contexts.
        }

        dispatchThemeChanged('');
        return true;
    };

    const setTheme = name => {
        if (name === '' || name === BUILT_IN_THEME) return clearTheme();
        if (!hasTheme(name)) return false;

        // The head script already gave the link the saved theme; setting the
        // same href again can fetch the stylesheet a second time.
        if (link.getAttribute('href') !== themes[name]) link.href = themes[name];
        link.dataset.theme = name;
        documentRef.documentElement.dataset.theme = name;
        if (themeStore) themeStore.current = name;

        try {
            storage.setItem(THEME_STORAGE_KEY, name);
        } catch {
            // Browsers can deny storage in private or restricted contexts.
        }

        dispatchThemeChanged(name);
        return true;
    };

    const iridium = windowRef.Iridium || {};
    iridium.setTheme = setTheme;
    iridium.clearTheme = clearTheme;
    iridium.themes = available;
    windowRef.Iridium = iridium;

    if (Alpine?.store) {
        themeStore = {
            current: link.dataset.theme,
            available: iridium.themes,
            set: setTheme,
            clear: clearTheme,
        };
        Alpine.store('theme', themeStore);
        // Alpine keeps a reactive copy; writes must go through it so bindings
        // on $store.theme.current update.
        themeStore = Alpine.store('theme') || themeStore;
    }

    documentRef.body?.addEventListener(THEME_EVENT, event => {
        setTheme(requestedTheme(event.detail));
    });

    let initialTheme = link.dataset.theme;
    try {
        initialTheme = storage.getItem(THEME_STORAGE_KEY) || initialTheme;
    } catch {
        // Keep the server-selected default when storage is unavailable.
    }
    if (initialTheme === BUILT_IN_THEME) clearTheme();
    else if (!setTheme(initialTheme)) setTheme(link.dataset.theme);

    return { setTheme, clearTheme, themes: iridium.themes };
}
