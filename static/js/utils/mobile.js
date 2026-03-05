// utils/mobile.js
export function registerMobileStore(Alpine) {
    Alpine.store('pageDim', {
        width: window.innerWidth,
        height: window.innerHeight,
        mobileBreakpoint: 768,
        _handler: null,
        _ro: null,

        init() {
            this._update();
            this._handler = () => this._update();
            window.addEventListener('resize', this._handler, { passive: true });
            window.addEventListener('orientationchange', this._handler, { passive: true });

            if ('ResizeObserver' in window) {
                this._ro = new ResizeObserver(() => this._update());
                this._ro.observe(document.documentElement);
            }
        },

        _update() {
            this.width = Math.round(window.visualViewport?.width || window.innerWidth);
            this.height = Math.round(window.visualViewport?.height || window.innerHeight);
        },

        isMobile() {
            return this.width < this.mobileBreakpoint;
        },

        destroy() {
            try { window.removeEventListener('resize', this._handler); } catch {}
            try { window.removeEventListener('orientationchange', this._handler); } catch {}
            try { this._ro?.disconnect(); } catch {}
        }
    });
}