// utils.js
import Alpine from 'alpinejs';

window.resolveCssColor = function (varName) {
    const raw = getComputedStyle(document.documentElement).getPropertyValue(varName).trim();
    return window.toRGB(raw);
};

window.toRGB = function (color) {
    const el = document.createElement("div");
    el.style.color = color;
    document.body.appendChild(el);
    const rgb = getComputedStyle(el).color;
    document.body.removeChild(el);
    return rgb;
};

window.isMobileView = function() {
    return window.matchMedia('(max-width: 767px)').matches;
};


// Theme init (toggle is handled by Alpine store 'darkMode' in dark_mode.js)
document.addEventListener('DOMContentLoaded', function() {
    const storedTheme = localStorage.getItem('theme') || 'light';
    document.documentElement.className = storedTheme;
});

// Keyboard shortcut directive: reads config from data-shortcut-* attributes
Alpine.directive('shortcut', (el, {}, { cleanup }) => {
    const config = {
        key:   el.dataset.shortcutKey   || '',
        meta:  el.dataset.shortcutMeta  === 'true',
        ctrl:  el.dataset.shortcutCtrl  === 'true',
        alt:   el.dataset.shortcutAlt   === 'true',
        shift: el.dataset.shortcutShift === 'true',
    };

    if (!config.key) return;

    const handler = (e) => {
        const matches =
            (!config.meta || e.metaKey) &&
            (!config.ctrl || e.ctrlKey) &&
            (!config.alt || e.altKey) &&
            (!config.shift || e.shiftKey) &&
            e.key.toLowerCase() === config.key.toLowerCase() &&
            !e.repeat;

        if (matches) {
            e.preventDefault();
            el.click();
        }
    };

    window.addEventListener('keydown', handler);
    cleanup(() => window.removeEventListener('keydown', handler));
});

