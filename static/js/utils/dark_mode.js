import { motionIsDisabled } from './motion.js';
import { browserStorage, readStorage, writeStorage } from './storage.js';

const THEME_TRANSITION_MS = 200;
const THEME_REVEAL_DURATION = 550;
let themeTransitionTimer = null;

function flashThemeTransition() {
    const root = document.documentElement;
    root.classList.add('ir-theme-transition');
    if (themeTransitionTimer) clearTimeout(themeTransitionTimer);
    themeTransitionTimer = setTimeout(() => {
        root.classList.remove('ir-theme-transition');
        themeTransitionTimer = null;
    }, THEME_TRANSITION_MS);
}

function themeWipeReveal() {
    try {
        document.documentElement.animate(
            {
                clipPath: [
                    'inset(0 0 100% 0)',
                    'inset(0 0 0 0)',
                ],
            },
            {
                duration: THEME_REVEAL_DURATION,
                easing: 'ease-in-out',
                pseudoElement: '::view-transition-new(root)',
            },
        );
    } catch {}
}

export function syncBrowserThemeColour(documentRef = document, getStyle = globalThis.getComputedStyle) {
    const meta = documentRef.getElementById?.('iridium-theme-color');
    const source = documentRef.body || documentRef.documentElement;
    if (!meta || !source || typeof getStyle !== 'function') return '';

    const colour = getStyle(source).backgroundColor;
    if (!colour || colour === 'rgba(0, 0, 0, 0)') return '';

    meta.setAttribute('content', colour);
    return colour;
}

// chosenTheme is the theme the user picked with the theme switcher, or null
// when they haven't picked one and the page follows the operating system.
export function chosenTheme(storage = browserStorage()) {
    const theme = readStorage('theme', storage);
    return theme === 'dark' || theme === 'light' ? theme : null;
}

function systemDarkQuery(windowRef = globalThis.window) {
    try {
        return windowRef?.matchMedia?.('(prefers-color-scheme: dark)') || null;
    } catch {
        return null;
    }
}

// prefersDark applies the rule of the inline script in the page's head
// (view/root/theme_script.go): the user's choice, or else the system's.
export function prefersDark(storage = browserStorage(), windowRef = globalThis.window) {
    const chosen = chosenTheme(storage);
    if (chosen) return chosen === 'dark';
    return Boolean(systemDarkQuery(windowRef)?.matches);
}

function showTheme(dark) {
    document.documentElement.classList.toggle('dark', dark);
    document.documentElement.classList.toggle('light', !dark);
}

export function registerDarkMode(Alpine) {
    const syncThemeColour = () => {
        if (typeof requestAnimationFrame === 'function') {
            requestAnimationFrame(() => syncBrowserThemeColour());
            return;
        }
        syncBrowserThemeColour();
    };

    Alpine.store('darkMode', {
        on: false,

        init() {
            this.on = prefersDark();
            this.apply();
            // Until the user picks a theme, follow the system's as it changes.
            const query = systemDarkQuery();
            query?.addEventListener?.('change', () => {
                if (chosenTheme()) return;
                this.on = Boolean(query.matches);
                this.apply();
            });
            // Paper is white: a page prints in the light theme. The attribute
            // tells what redraws for it, such as a chart, to do so at once.
            globalThis.window?.addEventListener?.('beforeprint', () => {
                document.documentElement.toggleAttribute('data-printing', true);
                showTheme(false);
            });
            globalThis.window?.addEventListener?.('afterprint', () => {
                document.documentElement.toggleAttribute('data-printing', false);
                showTheme(this.on);
            });
        },

        toggle() {
            this.on = !this.on;
            writeStorage('theme', this.on ? 'dark' : 'light');

            const apply = () => this.apply();

            if (typeof document.startViewTransition === 'function' && !motionIsDisabled()) {
                const transition = document.startViewTransition(apply);
                transition.ready
                    .then(() => themeWipeReveal())
                    .catch(() => {});
                return;
            }

            if (!motionIsDisabled()) flashThemeTransition();
            apply();
        },

        apply() {
            showTheme(this.on);
            syncThemeColour();
        }
    });

    document.body?.addEventListener('iridium:theme-changed', syncThemeColour);

    Alpine.data('theme_switcher', () => ({
        toggle() {
            Alpine.store('darkMode').toggle();
        }
    }));
}
