import { motionIsDisabled } from '../utils/motion.js';

const TOP_BAR_REVEAL_HEIGHT = 12;
const TOP_BAR_HEIGHT = 56;
const SIDEBAR_RESIZE_MS = 260;
const NAV_ORIENTATION_PART_MS = 280;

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
    _headerSwapHold: null,
    _headerHeight: 0,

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
        // During an orientation swap the scripted choreography controls the
        // header's visibility; the reactive binding re-evaluates once the
        // swap resets the hold.
        if (this._headerSwapHold === 'shown') return true;
        if (this._headerSwapHold === 'hidden') return false;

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
    // Orientation swaps run as three discrete, sequential parts so the space
    // above the content is always held (by the header's footprint when the
    // rail is leaving, by the padding when the top bar is leaving):
    //
    //   left → top: 1. header slides up   2. rail slides out  3. top bar in
    //   top → left: 1. top bar slides up  2. header drops in  3. rail slides in
    //
    // Falls back to an instant swap when motion is disabled, on mobile, or
    // when the layout elements are missing.
    async toggleNavOrientation() {
        if (this.sidebarSide === 'hidden' || this._navOrienting) return;
        const target = this.sideBarInitSide === 'top' ? 'left' : 'top';
        if (target === this.sidebarSide) return;

        const sidebar = document.querySelector('[data-sidebar]');
        const main = document.querySelector('[data-main]');
        const navEl = sidebar?.querySelector('nav');
        const headerEl = main?.querySelector('.ir-nav-header');
        const animate = !motionIsDisabled() &&
            !Alpine.store('pageDim').isMobile() &&
            sidebar && main && navEl;

        if (!animate) {
            this.switchTo(target);
            return;
        }

        const headerVisible = this.showSidebarHeader && headerEl;
        this._navOrienting = true;
        sidebar.setAttribute('data-nav-orienting', 'true');
        const timing = { duration: NAV_ORIENTATION_PART_MS, easing: 'ease-in-out', fill: 'forwards' };
        try {
            if (target === 'top') {
                // ---- left → top ----
                // 1. The in-main header slides up out of view. Its footprint
                //    keeps holding the space, so the content doesn't move.
                const headerHeight = headerVisible ? headerEl.getBoundingClientRect().height : 0;
                if (headerVisible) {
                    this._headerHeight = headerHeight;
                    await headerEl.animate(
                        [{ transform: 'translateY(0)' }, { transform: `translateY(-${headerHeight}px)` }],
                        timing,
                    ).finished;
                }
                // 2. The left rail slides out of frame; the space above the
                //    content keeps its height (held by the header footprint).
                const outMain = getComputedStyle(main);
                const navOutAnim = navEl.animate(
                    [{ transform: 'translateX(0)' }, { transform: 'translateX(-101%)' }],
                    timing,
                );
                const mainOutAnim = main.animate(
                    [{ marginLeft: outMain.marginLeft }, { marginLeft: '0px' }],
                    timing,
                );
                await Promise.all([
                    navOutAnim.finished,
                    mainOutAnim.finished,
                ]);
                // 3. The new top bar slides down into the held space while the
                //    header footprint converts to padding (content drifts by
                //    the difference only).
                // Release the horizontal fill before changing layout. The
                // vertical hold keeps the rail hidden while it becomes a
                // top bar, so the incoming animation never snaps it onscreen
                // at the old dimensions.
                navOutAnim.cancel();
                navEl.style.transform = 'translateY(-101%)';
                if (headerVisible) this._headerSwapHold = 'shown';
                this.switchTo(target);
                if (this.$nextTick) await this.$nextTick();
                const toPadding = getComputedStyle(main).paddingTop;
                main.style.paddingTop = '0px';
                if (headerVisible) {
                    headerEl.style.overflow = 'hidden';
                    headerEl.style.transform = `translateY(-${headerHeight}px)`;
                }
                void main.offsetWidth;
                await Promise.all([
                    navEl.animate(
                        [{ transform: 'translateY(-101%)' }, { transform: 'translateY(0)' }],
                        timing,
                    ).finished,
                    main.animate(
                        [{ paddingTop: '0px' }, { paddingTop: toPadding }],
                        timing,
                    ).finished,
                    headerVisible
                        ? headerEl.animate(
                            [{ height: `${headerHeight}px` }, { height: '0px' }],
                            timing,
                        ).finished
                        : Promise.resolve(),
                ]);
                if (headerVisible) headerEl.style.height = '0px';
                main.style.paddingTop = '';
            } else {
                // ---- top → left ----
                // 1. The top bar slides up out of view; the padding keeps
                //    holding the height, so the content doesn't move.
                const p0 = parseFloat(getComputedStyle(main).paddingTop) || 0;
                const navOutAnim = navEl.animate(
                    [{ transform: 'translateY(0)' }, { transform: 'translateY(-101%)' }],
                    timing,
                );
                await navOutAnim.finished;
                // 2. Reveal the left header while the main area still spans
                //    the viewport. The later margin animation then lets the
                //    header shrink naturally as the rail takes its space.
                // Release the vertical fill before changing layout. The
                // horizontal hold keeps the top bar hidden while it becomes
                // a rail, so its height cannot flash into the viewport.
                navOutAnim.cancel();
                navEl.style.transform = 'translateX(-101%)';
                this._headerSwapHold = 'shown';
                this.switchTo(target);
                if (this.$nextTick) await this.$nextTick();
                const toMargin = getComputedStyle(main).marginLeft;
                main.style.marginLeft = '0px';
                if (p0) main.style.paddingTop = `${p0}px`;
                void main.offsetWidth;
                const headerShown = this.showSidebarHeader && headerEl;
                if (headerShown) {
                    const h0 = this.measureHeaderHeight(headerEl);
                    if (h0 > 0) {
                        headerEl.style.transform = `translateY(-${h0 + p0}px)`;
                        void main.offsetWidth;
                        await Promise.all([
                            headerEl.animate(
                                [{ transform: `translateY(-${h0 + p0}px)` }, { transform: 'translateY(0)' }],
                                timing,
                            ).finished,
                            main.animate(
                                [{ paddingTop: `${p0}px` }, { paddingTop: '0px' }],
                                timing,
                            ).finished,
                        ]);
                        headerEl.style.transform = '';
                    } else {
                        await main.animate(
                            [{ paddingTop: `${p0}px` }, { paddingTop: '0px' }],
                            timing,
                        ).finished;
                    }
                } else {
                    await main.animate(
                        [{ paddingTop: `${p0}px` }, { paddingTop: '0px' }],
                        timing,
                    ).finished;
                }
                // 3. Once the header has settled, slide the rail in and let
                //    the main column narrow to its final left-side width.
                this._headerSwapHold = null;
                await Promise.all([
                    navEl.animate(
                        [{ transform: 'translateX(-101%)' }, { transform: 'translateX(0)' }],
                        timing,
                    ).finished,
                    main.animate(
                        [{ marginLeft: '0px' }, { marginLeft: toMargin }],
                        timing,
                    ).finished,
                ]);
                main.style.marginLeft = '';
                main.style.paddingTop = '';
            }
        } finally {
            sidebar.removeAttribute('data-nav-orienting');
            this._navOrienting = false;
            this._headerSwapHold = null;
            main.style.marginLeft = '';
            main.style.paddingTop = '';
            // Release any fill-forwards holds so the next swap (or a resize)
            // measures the real CSS layout instead of the last animation's
            // final values. The header's held shrink would otherwise keep the
            // in-main header at height 0 and override the x-collapse growth.
            navEl?.getAnimations?.().forEach((animation) => animation.cancel());
            main?.getAnimations?.().forEach((animation) => animation.cancel());
            headerEl?.getAnimations?.().forEach((animation) => animation.cancel());
            navEl.style.transform = '';
            if (headerVisible && headerEl) {
                headerEl.style.transform = '';
                headerEl.style.overflow = '';
            }
        }
    },

    // Natural height of the in-main header even while it is hidden (top mode).
    // Falls back to a cloned measurement, then to whatever was last measured
    // while the header was on screen.
    measureHeaderHeight(headerEl) {
        if (this._headerHeight > 0) return this._headerHeight;
        if (document.body && typeof headerEl.cloneNode === 'function') {
            try {
                const clone = headerEl.cloneNode(true);
                clone.style.cssText = 'position:absolute;visibility:hidden;left:-9999px;top:0;height:auto;display:block;';
                document.body.appendChild(clone);
                const height = clone.getBoundingClientRect().height;
                clone.remove();
                if (height > 0) {
                    this._headerHeight = height;
                    return height;
                }
            } catch {}
        }
        return 0;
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
