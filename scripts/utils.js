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

// Alpine view port dimensions store
document.addEventListener('alpine:init', () => {
    const makeViewportStore = () => ({
        width: window.innerWidth,
        height: window.innerHeight,
        mobileBreakpoint: 768,
        _handler: null,
        _ro: null,
        _inited: false,

        _update() {
            // Use visual viewport if available (more accurate on mobile zoom)
            const vw = window.visualViewport?.width || window.innerWidth;
            const vh = window.visualViewport?.height || window.innerHeight;
            this.width = Math.round(vw);
            this.height = Math.round(vh);
        },

        init() {
            if (this._inited) return;
            this._inited = true;

            // Initial measurement
            this._update();

            // Attach resize listeners
            this._handler = () => this._update();
            window.addEventListener('resize', this._handler, { passive: true });
            window.addEventListener('orientationchange', this._handler, { passive: true });

            // Use ResizeObserver to catch layout-driven changes
            if ('ResizeObserver' in window) {
                this._ro = new ResizeObserver(() => this._update());
                // Observe root; you can also observe document.body if preferred
                this._ro.observe(document.documentElement);
            }
        },

        isMobile() {
            return this.width < this.mobileBreakpoint;
        },

        destroy() {
            if (!this._inited) return;
            this._inited = false;
            try { window.removeEventListener('resize', this._handler); } catch {}
            try { window.removeEventListener('orientationchange', this._handler); } catch {}
            try { this._ro?.disconnect(); } catch {}
            this._handler = null;
            this._ro = null;
        }
    });

    const store = makeViewportStore();
    Alpine.store('pageDim', store);
    store.init();
});

// Dark Mode
document.addEventListener('DOMContentLoaded', function() {
    // Initialize theme from localStorage or default to dark
    const storedTheme = localStorage.getItem('theme') || 'light';
    document.documentElement.className = storedTheme;

    // Theme toggle function
    window.toggleTheme = function() {
        const currentTheme = document.documentElement.className;
        const newTheme = currentTheme === 'dark' ? 'light' : 'dark';
        document.documentElement.className = newTheme;
        localStorage.setItem('theme', newTheme);
    };
});

Alpine.directive('shortcut', (el, { expression }, { evaluateLater, cleanup }) => {
    const getConfig = evaluateLater(expression);

    const handler = (e) => {
        getConfig(config => {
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
        });
    };

    window.addEventListener('keydown', handler);
    cleanup(() => window.removeEventListener('keydown', handler));
});