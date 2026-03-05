export default (sidebarInitSide) => ({
    // Default from server
    sideBarInitSide: sidebarInitSide || 'left',
    // Runtime state
    sidebarSide: 'left',
    sidebarState: 'full',        // 'full' | 'mini' | 'hidden'
    lastDesktopState: 'full',    // remembered for LEFT on desktop
    init() {
        this.loadPersisted();
        this.recomputeLayout();
        const onResize = () => this.recomputeLayout();
        window.addEventListener('resize', onResize, { passive: true });

        // Keep state sticky across htmx swaps
        document.body.addEventListener('htmx:beforeSwap', (e) => {
            // only content swaps; layout persists
            // ensure our state is saved before DOM mutations
            this.savePersisted();
        });
        document.body.addEventListener('htmx:afterSwap', (e) => {
            // re-apply derived classes if needed after new content is in
            this.recomputeLayout();
        });
    },

    // Persistence (global store + localStorage)
    savePersisted() {
        try {
            const payload = {
                sideBarInitSide: this.sideBarInitSide,
                lastDesktopState: this.lastDesktopState,
            };
            localStorage.setItem('navLayout', JSON.stringify(payload));
            if (!Alpine.store('navLayout')) Alpine.store('navLayout', payload);
            else Object.assign(Alpine.store('navLayout'), payload);
        } catch {}
    },
    loadPersisted() {
        try {
            const s = Alpine.store('navLayout');
            let payload = s ? { ...s } : null;
            if (!payload) {
                const raw = localStorage.getItem('navLayout');
                if (raw) payload = JSON.parse(raw);
            }
            if (payload) {
                if (payload.sideBarInitSide) this.sideBarInitSide = payload.sideBarInitSide;
                if (payload.lastDesktopState) this.lastDesktopState = payload.lastDesktopState;
            }
        } catch {}
    },

    // Derive current layout from intent and breakpoint
    recomputeLayout() {
        const mobile = Alpine.store('pageDim').isMobile();
        this.sidebarSide = (this.sideBarInitSide === 'top' && !mobile) ? 'top' : 'left';

        if (this.sidebarSide === 'top') {
            this.sidebarState = 'full';
        } else {
            if (mobile) {
                this.sidebarState = 'hidden';
            } else {
                this.sidebarState = this.lastDesktopState || 'full';
            }
        }
    },

    // Explicit orientation switch
    switchTo(side) {
        const target = (side === 'top' ? 'top' : 'left');
        if (this.sidebarSide === 'left' && ! Alpine.store('pageDim').isMobile()) {
            this.lastDesktopState = (this.sidebarState === 'mini') ? 'mini' : 'full';
        }
        this.sideBarInitSide = target;
        try { document.querySelectorAll('[data-flyout]').forEach(el => el.classList.remove('opacity-100')); } catch {}
        this.savePersisted();
        this.recomputeLayout();
    },
    toggleNavOrientation() {
        if (this.sidebarSide === 'hidden') return;
        const sidebar = document.querySelector('[data-sidebar]');
        const main = document.querySelector('[data-main]');
        if (sidebar) sidebar.setAttribute('data-no-transition', 'true');
        if (main) main.setAttribute('data-no-transition', 'true');

        this.switchTo(this.sideBarInitSide === 'top' ? 'left' : 'top');

        // Re-enable transitions after a brief delay
        setTimeout(() => {
            if (sidebar) sidebar.removeAttribute('data-no-transition');
            if (main) main.removeAttribute('data-no-transition');
        }, 50);
        window.location.reload();
    },

    // Desktop-left size controls (persist)
    setMini() {
        if (this.sidebarSide === 'left' && ! Alpine.store('pageDim').isMobile()) {
            this.sidebarState = 'mini';
            this.lastDesktopState = 'mini';
            this.savePersisted();
        }
    },
    setFull() {
        if (this.sidebarSide === 'left' && ! Alpine.store('pageDim').isMobile()) {
            this.sidebarState = 'full';
            this.lastDesktopState = 'full';
            this.savePersisted();
        }
    },
    // Set hidden state (primarily for mobile open/close)
    setHidden(hidden) {
        if (Alpine.store('pageDim').isMobile()) {
            this.sidebarState = hidden ? 'hidden' : 'full';
        }
    },
    toggleDesktopLeftSize() {
        // On mobile: toggle opening of the nav panel regardless of intended side (top/left)
        if (this.$store.pageDim.isMobile()) {
            this.setHidden(this.sidebarState !== 'hidden');
            return;
        }
        // Desktop behavior: only toggles size when on the left
        if (this.sidebarSide !== 'left') return;
        this.sidebarState = (this.sidebarState === 'mini') ? 'full' : 'mini';
        this.lastDesktopState = this.sidebarState;
        this.savePersisted();
    },

})