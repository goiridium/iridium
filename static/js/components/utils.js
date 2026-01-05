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

/**
 * Generic Alpine Bootloader
 * @param {string} componentName - The name the component was registered with via Alpine.data().
 * @param {...any} args - Arguments to pass to the component factory.
 */
window.iridium_boot = (componentName, ...args) => {
    return {
        _booted: false,
        _componentInstance: null,

        init() {
            // Don't use x-ignore, instead delay the real init
            this.waitForComponent(componentName, args);
        },

        waitForComponent(componentName, args) {
            let attempts = 0;
            const maxAttempts = 100;

            const tryBoot = () => {
                // Check if component is registered
                const componentFactory = window.Alpine?.store?._data?.[componentName]
                    || window.Alpine?._x_dataStack?.[0]?.[componentName]
                    || window[componentName];

                // Try getting it from Alpine's internal registry
                let component = null;
                try {
                    // Access Alpine's internal component registry
                    if (window.Alpine && window.Alpine.bound) {
                        const bound = window.Alpine.bound(this.$el);
                        if (bound && bound.$data && bound.$data[componentName]) {
                            component = bound.$data[componentName];
                        }
                    }

                    // Fallback: direct check
                    if (!component && typeof window.Alpine?.data === 'function') {
                        // Alpine.data() returns the factory, we need to check if it exists
                        const testEl = document.createElement('div');
                        testEl.setAttribute('x-data', componentName);
                        try {
                            window.Alpine.initTree(testEl);
                            component = window.Alpine.data;
                        } catch (e) {
                            // Component not found yet
                        }
                    }
                } catch (e) {
                    // Silent fail, will retry
                }

                // Simpler approach: just check the registry directly
                if (!component && window.Alpine?.$dataRegistry?.[componentName]) {
                    component = window.Alpine.$dataRegistry[componentName];
                }

                if (typeof component === 'function') {
                    this.bootComponent(component, args);
                    return;
                }

                attempts++;
                if (attempts < maxAttempts) {
                    requestAnimationFrame(tryBoot);
                } else {
                    console.error(`Iridium: Component [${componentName}] failed to load after ${maxAttempts} attempts.`);
                }
            };

            // Listen for component load event
            const onComponentLoad = (e) => {
                if (e.detail.componentName === componentName) {
                    window.removeEventListener('alpine-component-loaded', onComponentLoad);
                    tryBoot();
                }
            };
            window.addEventListener('alpine-component-loaded', onComponentLoad);

            // Also start polling immediately in case it's already loaded
            tryBoot();
        },

        bootComponent(componentFactory, args) {
            if (this._booted) return;
            this._booted = true;

            // Get the component instance
            const instance = componentFactory(...args);
            this._componentInstance = instance;

            // Merge the instance properties/methods into this component
            Object.keys(instance).forEach(key => {
                if (key !== 'init') {
                    this[key] = instance[key];
                }
            });

            // Call the real component's init
            if (typeof instance.init === 'function') {
                instance.init.call(this);
            }

            // Trigger Alpine to re-evaluate bindings
            this.$nextTick(() => {
                if (this.$el && window.Alpine) {
                    window.Alpine.initTree(this.$el);
                }
            });
        },

        destroy() {
            if (this._componentInstance && typeof this._componentInstance.destroy === 'function') {
                this._componentInstance.destroy();
            }
        }
    };
};