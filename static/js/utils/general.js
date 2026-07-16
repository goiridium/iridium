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
    document.documentElement.classList.toggle('dark', storedTheme === 'dark');
    document.documentElement.classList.toggle('light', storedTheme !== 'dark');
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

    // The trigger is "inactive" when it is disabled or not visible. A disabled
    // native button already ignores a programmatic .click(), but we guard
    // explicitly so the shortcut is a true no-op for disabled/hidden controls
    // (incl. elements hidden client-side via x-show / display:none, and <a>
    // links marked aria-disabled which .click() would otherwise still follow).
    const isInactive = () => {
        if (el.disabled || el.getAttribute('aria-disabled') === 'true') return true;
        // offsetParent is null when the element or an ancestor is display:none.
        // Allow position:fixed (whose offsetParent is also null) through.
        if (el.offsetParent === null && getComputedStyle(el).position !== 'fixed') return true;
        return false;
    };

    const handler = (e) => {
        const matches =
            (!config.meta || e.metaKey) &&
            (!config.ctrl || e.ctrlKey) &&
            (!config.alt || e.altKey) &&
            (!config.shift || e.shiftKey) &&
            e.key.toLowerCase() === config.key.toLowerCase() &&
            !e.repeat;

        if (matches) {
            if (isInactive()) return;
            e.preventDefault();
            el.click();
        }
    };

    window.addEventListener('keydown', handler);
    cleanup(() => window.removeEventListener('keydown', handler));
});
