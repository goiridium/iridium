import { motionIsDisabled } from './motion.js';
import { readStorage, writeStorage } from './storage.js';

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
            this.on = readStorage('theme') === 'dark';
            this.apply();
        },

        toggle() {
            this.on = !this.on;
            writeStorage('theme', this.on ? 'dark' : 'light');

            const apply = () => {
                document.documentElement.classList.toggle('dark', this.on);
                document.documentElement.classList.toggle('light', !this.on);
                syncThemeColour();
            };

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
            document.documentElement.classList.toggle('dark', this.on);
            document.documentElement.classList.toggle('light', !this.on);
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
