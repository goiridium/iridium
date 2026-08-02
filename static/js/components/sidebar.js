const TOP_BAR_REVEAL_HEIGHT = 12;
const TOP_BAR_HEIGHT = 56;
const SIDEBAR_RESIZE_MS = 260;

export function parseNavigationSide(raw) {
    let side = raw;
    if (raw) {
        try { side = JSON.parse(raw); } catch {}
    }
    return side === 'top' ? 'top' : 'left';
}

export default () => ({
    sideBarInitSide: 'left',
    sidebarSide: 'left',
    sidebarState: 'full',        // 'full' | 'mini' | 'hidden'
    lastDesktopState: 'full',    // remembered for LEFT on desktop
    loaded: false,
    topBarVisibility: 'visible',
    topBarRevealed: false,
    topBarPointerMoveHandler: null,
    _resizeTimer: null,

    init() {
        this.sideBarInitSide = parseNavigationSide(this.$el.dataset.navStyle);

        this.topBarVisibility = this.$el.dataset.topBarVisibility || 'visible';
        this.loadPersisted();
        this.recomputeLayout();
        this.loaded = true;

        this._resizeHandler = () => this.recomputeLayout();
        window.addEventListener('resize', this._resizeHandler, { passive: true });
        this.topBarPointerMoveHandler = event => this.handleTopBarPointerMove(event);
        window.addEventListener('pointermove', this.topBarPointerMoveHandler, { passive: true });

        this._beforeSwapHandler = () => {
            this.savePersisted();
        };
        document.body.addEventListener('htmx:beforeSwap', this._beforeSwapHandler);
        this._afterSwapHandler = () => {
            this.recomputeLayout();
        };
        document.body.addEventListener('htmx:afterSwap', this._afterSwapHandler);

        // Once the nav tree has initialized (which auto-expands the branch
        // containing the current page), bring that highlight into view.
        Alpine.store('nav').scrollActiveIntoView();
    },

    get pageClass() {
        return this.loaded ? 'page-loaded' : '';
    },

    get showSidebarHeader() {
        const mobile = Alpine.store('pageDim').isMobile();
        const available = this.sidebarSide === 'left' || this.sidebarSide === 'right' ||
            (this.sidebarSide === 'top' && mobile);

        if (!available || mobile || this.sidebarSide !== 'left') return available;
        if (this.topBarVisibility === 'hidden') return false;
        if (this.topBarVisibility === 'revealable') return this.topBarRevealed;
        return true;
    },

    get canRevealTopBar() {
        return this.topBarVisibility === 'revealable' &&
            this.sidebarSide === 'left' &&
            !Alpine.store('pageDim').isMobile();
    },

    revealTopBar() {
        if (this.canRevealTopBar) this.topBarRevealed = true;
    },

    handleTopBarPointerMove(event) {
        if (!this.canRevealTopBar) return;

        // These bounds match the former h-3 reveal target and the h-14 header.
        if (event.clientY <= TOP_BAR_REVEAL_HEIGHT) {
            this.revealTopBar();
            return;
        }

        if (this.topBarRevealed && event.clientY > TOP_BAR_HEIGHT) {
            this.topBarRevealed = false;
        }
    },

    destroy() {
        if (this._resizeTimer) clearTimeout(this._resizeTimer);
        this._resizeTimer = null;
        if (this._resizeHandler) {
            window.removeEventListener('resize', this._resizeHandler);
            this._resizeHandler = null;
        }
        if (this.topBarPointerMoveHandler) {
            window.removeEventListener('pointermove', this.topBarPointerMoveHandler);
            this.topBarPointerMoveHandler = null;
        }
        if (this._beforeSwapHandler) {
            document.body.removeEventListener('htmx:beforeSwap', this._beforeSwapHandler);
            this._beforeSwapHandler = null;
        }
        if (this._afterSwapHandler) {
            document.body.removeEventListener('htmx:afterSwap', this._afterSwapHandler);
            this._afterSwapHandler = null;
        }
    },

    get showLeftContent() {
        return this.sideBarInitSide === 'left' ||
            (this.sideBarInitSide === 'top' && Alpine.store('pageDim').isMobile());
    },

    get showTopContent() {
        return this.sideBarInitSide === 'top' && !Alpine.store('pageDim').isMobile();
    },

    get ariaHidden() {
        return this.sidebarState === 'hidden' ? 'true' : 'false';
    },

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
                if (payload.sideBarInitSide) this.sideBarInitSide = parseNavigationSide(payload.sideBarInitSide);
                if (payload.lastDesktopState) this.lastDesktopState = payload.lastDesktopState;
            }
        } catch {}
    },

    // Derive current layout from intent and breakpoint
    recomputeLayout() {
        const previousSide = this.sidebarSide;
        const previousState = this.sidebarState;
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
        if (previousSide !== this.sidebarSide || previousState !== this.sidebarState) {
            this.closeNavigationFlyouts();
        }
        if (this.loaded && !mobile && previousState !== this.sidebarState) {
            this.markSidebarResizing();
        }
        this.syncNavigationLayout();
    },

    closeNavigationFlyouts() {
        Alpine.store('nav').closeFlyout();
    },

    syncNavigationLayout() {
        Alpine.store('nav').setLayout(this.sidebarSide, this.sidebarState);
    },

    // Explicit orientation switch
    switchTo(side) {
        const target = (side === 'top' ? 'top' : 'left');
        if (this.sidebarSide === 'left' && !Alpine.store('pageDim').isMobile()) {
            this.lastDesktopState = (this.sidebarState === 'mini') ? 'mini' : 'full';
        }
        this.sideBarInitSide = target;
        this.closeNavigationFlyouts();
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
        if (this.sidebarSide === 'left' && !Alpine.store('pageDim').isMobile()) {
            this.markSidebarResizing();
            this.closeNavigationFlyouts();
            this.sidebarState = 'mini';
            this.lastDesktopState = 'mini';
            this.syncNavigationLayout();
            this.savePersisted();
        }
    },
    setFull() {
        if (this.sidebarSide === 'left' && !Alpine.store('pageDim').isMobile()) {
            this.markSidebarResizing();
            this.closeNavigationFlyouts();
            this.sidebarState = 'full';
            this.lastDesktopState = 'full';
            this.syncNavigationLayout();
            this.savePersisted();
        }
    },

    // Mobile sidebar close (called from @click.self on aside overlay)
    closeMobileSidebar() {
        this.setHidden(true);
    },

    // Set hidden state (primarily for mobile open/close)
    setHidden(hidden) {
        if (Alpine.store('pageDim').isMobile()) {
            this.closeNavigationFlyouts();
            this.sidebarState = hidden ? 'hidden' : 'full';
            this.syncNavigationLayout();
        }
    },
    toggleDesktopLeftSize(event) {
        if (event?.repeat) return;

        if (Alpine.store('pageDim').isMobile()) {
            this.setHidden(this.sidebarState !== 'hidden');
            return;
        }

        // Desktop behavior: only toggles size when on the left
        if (this.sidebarSide !== 'left') return;
        this.markSidebarResizing();
        this.closeNavigationFlyouts();
        this.sidebarState = (this.sidebarState === 'mini') ? 'full' : 'mini';
        this.lastDesktopState = this.sidebarState;
        this.syncNavigationLayout();
        this.savePersisted();
    },

    // The rail width animates over 200ms between mini and full. Hiding the
    // text from the layout during the change stops labels from reflowing on
    // top of each other; the CSS fades them back in once the width settles.
    markSidebarResizing() {
        const sidebar = this.$el?.querySelector?.('[data-sidebar]');
        if (!sidebar) return;
        sidebar.setAttribute('data-sidebar-resizing', 'true');
        if (this._resizeTimer) clearTimeout(this._resizeTimer);
        this._resizeTimer = setTimeout(() => {
            sidebar.removeAttribute('data-sidebar-resizing');
            this._resizeTimer = null;
        }, SIDEBAR_RESIZE_MS);
    },
})
