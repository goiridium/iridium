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
            this.on = localStorage.getItem('theme') === 'dark';
            this.apply();
        },

        toggle() {
            this.on = !this.on;
            localStorage.setItem('theme', this.on ? 'dark' : 'light');
            this.apply();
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
