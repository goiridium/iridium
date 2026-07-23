// utils.js
import Alpine from 'alpinejs';
import { registerShortcutDirective } from './shortcut.js';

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

registerShortcutDirective(Alpine);
