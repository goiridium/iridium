import { motionIsDisabled } from '../utils/motion.js';
import { onHtmxEvent } from '../utils/htmx_events.js';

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
    _resizeHandler: null,
    _beforeSwapHandler: null,
    _htmxListeners: [],
    _afterSwapHandler: null,
    _navRefreshFailureHandler: null,
    _navOrienting: false,
    _wasMobile: null,            // the last layout's breakpoint (null before the first)
    _resizeTimer: null,
    _headerSwapHold: null,
    _headerHeight: 0,
    _navRefreshHold: null,
    _navRefreshFailureEvents: ['htmx:response:error', 'htmx:error', 'htmx:swap:error'],

    init() {
        this.sideBarInitSide = parseNavigationSide(this.$el.dataset.navStyle);

        this.topBarVisibility = this.$el.dataset.topBarVisibility || 'visible';
        this.loadPersisted();
        this.recomputeLayout();
        this.loaded = true;

        this._resizeHandler = () => {
            this._headerHeight = 0;
            this.recomputeLayout();
        };
        window.addEventListener('resize', this._resizeHandler, { passive: true });
        this.topBarPointerMoveHandler = event => this.handleTopBarPointerMove(event);
        window.addEventListener('pointermove', this.topBarPointerMoveHandler, { passive: true });

        // The layout is saved when the user chooses one (switchTo and the
        // size controls), never on a swap: saving here kept a navigation style
        // the user never chose after the app changed it.
        this._beforeSwapHandler = event => {
            if (this.isNavRefreshTarget(event)) this.holdNavRefresh(event);
        };
        // Events whose element has left the page arrive on document.
        this._htmxListeners = [onHtmxEvent('htmx:before:swap', this._beforeSwapHandler)];
        this._afterSwapHandler = event => {
            this.recomputeLayout();
            if (!this.isNavRefreshTarget(event)) return;
            const finish = () => requestAnimationFrame(() => this.releaseNavRefresh());
            if (this.$nextTick) this.$nextTick(finish);
            else finish();
        };
        this._htmxListeners.push(onHtmxEvent('htmx:after:swap', this._afterSwapHandler));
        this._navRefreshFailureHandler = event => this.handleNavRefreshFailure(event);
        this._navRefreshFailureEvents.forEach(name => {
            this._htmxListeners.push(onHtmxEvent(name, this._navRefreshFailureHandler));
        });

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
        this._htmxListeners.forEach(remove => remove());
        this._htmxListeners = [];
        this._beforeSwapHandler = null;
        this._afterSwapHandler = null;
        if (this._navRefreshFailureHandler) {
            this._navRefreshFailureHandler = null;
        }
        if (this._navRefreshHold) {
            const hold = this._navRefreshHold;
            hold.main.style.marginLeft = hold.marginLeft;
            hold.main.style.paddingTop = hold.paddingTop;
            hold.main.style.transition = hold.transition;
            this._navRefreshHold = null;
        }
        this.$el?.removeAttribute?.('data-nav-refreshing');
    },

    isNavRefreshTarget(event) {
        const target = event?.detail?.ctx?.target || event?.detail?.target;
        return target?.id === 'sidebar' || target?.matches?.('[data-sidebar]');
    },

    holdNavRefresh(event = null) {
        if (this._navRefreshHold || this._navOrienting) return;

        const main = document.querySelector('[data-main]');
        if (!main) return;

        const computed = getComputedStyle(main);
        this._navRefreshHold = {
            main,
            marginLeft: main.style.marginLeft,
            paddingTop: main.style.paddingTop,
            transition: main.style.transition,
            retries: 0,
            request: event?.detail?.ctx?.request || event?.detail?.request,
        };
        main.style.marginLeft = computed.marginLeft;
        main.style.paddingTop = computed.paddingTop;
        main.style.transition = 'none';
        this.$el.setAttribute('data-nav-refreshing', 'true');
    },

    releaseNavRefresh() {
        const hold = this._navRefreshHold;
        if (!hold) return;

        const sidebar = document.querySelector('[data-sidebar]');
        if ((!sidebar?.hasAttribute('data-side') ||
            !sidebar.hasAttribute('data-sidebar-state')) && hold.retries < 8) {
            hold.retries++;
            requestAnimationFrame(() => this.releaseNavRefresh());
            return;
        }

        hold.main.style.marginLeft = hold.marginLeft;
        hold.main.style.paddingTop = hold.paddingTop;
        hold.main.style.transition = hold.transition;
        this.$el.removeAttribute('data-nav-refreshing');
        this._navRefreshHold = null;
    },

    handleNavRefreshFailure(event) {
        const hold = this._navRefreshHold;
        if (!hold) return;

        const detail = event?.detail || {};
        const ctx = detail.ctx || {};
        const sameRequest = hold.request &&
            (ctx.request === hold.request || detail.request === hold.request);
        if (sameRequest || this.isNavRefreshTarget(event)) this.releaseNavRefresh();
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

    // The saved layout belongs to one panel, since panels can set different
    // navigation styles.
    navLayoutKey() {
        const panel = globalThis.document?.querySelector?.('meta[name="iridium-panel-path"]')?.getAttribute('content') || '';
        return panel ? `navLayout:${panel}` : 'navLayout';
    },
    // The saved side is the switcher's choice: a panel that hides the
    // switcher keeps its own navigation style.
    switcherShown() {
        return this.$el?.dataset?.navSwitcher !== 'false';
    },

    savePersisted() {
        try {
            const payload = {
                sideBarInitSide: this.sideBarInitSide,
                lastDesktopState: this.lastDesktopState,
            };
            localStorage.setItem(this.navLayoutKey(), JSON.stringify(payload));
            if (!Alpine.store('navLayout')) Alpine.store('navLayout', payload);
            else Object.assign(Alpine.store('navLayout'), payload);
        } catch {}
    },
    loadPersisted() {
        try {
            const s = Alpine.store('navLayout');
            let payload = s ? { ...s } : null;
            if (!payload) {
                const raw = localStorage.getItem(this.navLayoutKey());
                if (raw) payload = JSON.parse(raw);
            }
            if (payload) {
                if (payload.sideBarInitSide && this.switcherShown()) {
                    this.sideBarInitSide = parseNavigationSide(payload.sideBarInitSide);
                }
                if (payload.lastDesktopState === 'mini' || payload.lastDesktopState === 'full') {
                    this.lastDesktopState = payload.lastDesktopState;
                }
            }
        } catch {}
    },

    // Derive current layout from intent and breakpoint
    recomputeLayout() {
        const previousSide = this.sidebarSide;
        const previousState = this.sidebarState;
        const mobile = Alpine.store('pageDim').isMobile();
        const becameMobile = mobile && this._wasMobile !== true;
        this._wasMobile = mobile;
        this.sidebarSide = (this.sideBarInitSide === 'top' && !mobile) ? 'top' : 'left';

        if (this.sidebarSide === 'top') {
            this.sidebarState = 'full';
        } else {
            if (mobile) {
                // The drawer starts closed and closes when the layout becomes
                // mobile. After that it stays as the user left it: this runs
                // after every htmx swap (live refreshes, polls) and every
                // resize (iOS Safari's toolbar as you scroll), which mustn't
                // close it. Nav links close it themselves.
                if (becameMobile || this.sidebarState === 'mini') this.sidebarState = 'hidden';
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
        const targetHeaderVisible = target === 'left' && this.topBarVisibility !== 'hidden' &&
            (this.topBarVisibility !== 'revealable' || this.topBarRevealed);
        this._navOrienting = true;
        sidebar.setAttribute('data-nav-orienting', target);
        const timing = { duration: NAV_ORIENTATION_PART_MS, easing: 'ease-in-out', fill: 'forwards' };
        const activeAnimations = [];
        const startAnimation = (element, keyframes) => {
            const animation = element.animate(keyframes, timing);
            activeAnimations.push(animation);
            return animation;
        };
        try {
            if (target === 'top') {
                // ---- left → top ----
                // 1. The in-main header slides up out of view. Its footprint
                //    keeps holding the space, so the content doesn't move.
                const headerHeight = headerVisible ? headerEl.getBoundingClientRect().height : 0;
                if (headerVisible) {
                    this._headerHeight = headerHeight;
                    await startAnimation(headerEl,
                        [{ transform: 'translateY(0)' }, { transform: `translateY(-${headerHeight}px)` }],
                    ).finished;
                }
                // 2. The left rail slides out of frame; the space above the
                //    content keeps its height (held by the header footprint).
                const outMain = getComputedStyle(main);
                const navOutAnim = startAnimation(navEl,
                    [{ transform: 'translateX(0)' }, { transform: 'translateX(-101%)' }],
                );
                const mainOutAnim = startAnimation(main,
                    [{ marginLeft: outMain.marginLeft }, { marginLeft: '0px' }],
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
                // Install every hold before the layout changes. Alpine's
                // $nextTick resolves on a timer, so frames paint between
                // switchTo() and the code after the await; without the holds
                // those frames show the top-mode padding on top of the old
                // header footprint and the content jumps down and back.
                main.style.paddingTop = '0px';
                if (headerVisible) {
                    this._headerSwapHold = 'shown';
                    headerEl.style.overflow = 'hidden';
                    headerEl.style.height = `${headerHeight}px`;
                    headerEl.style.transform = `translateY(-${headerHeight}px)`;
                }
                this.switchTo(target);
                if (this.$nextTick) await this.$nextTick();
                // Read the target padding without yielding a frame.
                main.style.paddingTop = '';
                const toPadding = getComputedStyle(main).paddingTop;
                main.style.paddingTop = '0px';
                void main.offsetWidth;
                await Promise.all([
                    startAnimation(navEl,
                        [{ transform: 'translateY(-101%)' }, { transform: 'translateY(0)' }],
                    ).finished,
                    startAnimation(main,
                        [{ paddingTop: '0px' }, { paddingTop: toPadding }],
                    ).finished,
                    headerVisible
                        ? startAnimation(headerEl,
                            [{ height: `${headerHeight}px` }, { height: '0px' }],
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
                const navOutAnim = startAnimation(navEl,
                    [{ transform: 'translateY(0)' }, { transform: 'translateY(-101%)' }],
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
                // Install every hold before Alpine changes the layout: its
                // $nextTick resolves on a timer, so frames paint between
                // switchTo() and the code after the await.
                //  - margin: keeps the left-side CSS margin from snapping in.
                //  - header: x-collapse is suppressed by CSS while orienting,
                //    so the header takes its full height as soon as x-show
                //    flips. It starts translated above the content and the
                //    padding gives up the header's height up front, so the
                //    content only drifts by the difference while it drops in.
                const headerShown = targetHeaderVisible && headerEl;
                const h0 = headerShown ? this.measureHeaderHeight(headerEl) : 0;
                const pStart = Math.max(p0 - h0, 0);
                const headerOffset = `translateY(-${h0 + pStart}px)`;
                main.style.marginLeft = '0px';
                main.style.paddingTop = `${pStart}px`;
                if (headerShown) headerEl.style.transform = headerOffset;
                this._headerSwapHold = headerShown ? 'shown' : 'hidden';
                this.switchTo(target);
                if (this.$nextTick) await this.$nextTick();
                // Read the target margin without yielding a frame, then put
                // the horizontal hold back before the scripted rail entry.
                main.style.marginLeft = '';
                const toMargin = getComputedStyle(main).marginLeft;
                main.style.marginLeft = '0px';
                void main.offsetWidth;
                await Promise.all([
                    headerShown
                        ? startAnimation(headerEl,
                            [{ transform: headerOffset }, { transform: 'translateY(0)' }],
                        ).finished
                        : Promise.resolve(),
                    startAnimation(main,
                        [{ paddingTop: `${pStart}px` }, { paddingTop: '0px' }],
                    ).finished,
                ]);
                if (headerShown) headerEl.style.transform = '';
                // 3. Once the header has settled, slide the rail in and let
                //    the main column narrow to its final left-side width.
                this._headerSwapHold = null;
                await Promise.all([
                    startAnimation(navEl,
                        [{ transform: 'translateX(-101%)' }, { transform: 'translateX(0)' }],
                    ).finished,
                    startAnimation(main,
                        [{ marginLeft: '0px' }, { marginLeft: toMargin }],
                    ).finished,
                ]);
                main.style.marginLeft = '';
                main.style.paddingTop = '';
            }
        } finally {
            // Release any fill-forwards holds so the next swap (or a resize)
            // measures the real CSS layout instead of the last animation's
            // final values. The header's held shrink would otherwise keep the
            // in-main header at height 0 and override the x-collapse growth.
            // Keep the orientation lock until every inline value is cleared;
            // otherwise the normal CSS transitions animate the cleanup itself.
            activeAnimations.forEach((animation) => animation.cancel());
            navEl.style.transform = '';
            main.style.marginLeft = '';
            main.style.paddingTop = '';
            if (headerEl) {
                // x-collapse can leave a one-pixel visible shell after the
                // scripted top-bar exit. Align its final hidden state before
                // releasing the orientation lock so the old border cannot
                // flash back into the layout.
                headerEl.hidden = target === 'top' || !targetHeaderVisible;
                headerEl.style.transform = '';
                headerEl.style.overflow = '';
                if (target === 'left') headerEl.style.height = '';
            }
            this._headerSwapHold = null;
            sidebar.removeAttribute('data-nav-orienting');
            this._navOrienting = false;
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
                // x-collapse marks the hidden header with [hidden], which
                // would keep the clone at display:none.
                clone.hidden = false;
                clone.style.cssText = 'position:absolute;visibility:hidden;left:-9999px;top:0;height:auto;display:flex;';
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
    // Escape also closes selects, pickers, menus and popovers, leaves a field
    // and ends table row navigation. Resize the sidebar only for an Escape
    // pressed with nothing else focused (or focus in the sidebar) that no
    // other handler used; handlers that run after this one can still claim it,
    // so decide once the event has been dispatched.
    handleEscape(event) {
        if (event?.defaultPrevented || document.querySelector('dialog[open]')) return;
        const focused = document.activeElement;
        const sidebar = this.$el?.querySelector?.('[data-sidebar]');
        const focusElsewhere = focused && focused !== document.body && focused !== document.documentElement &&
            !sidebar?.contains?.(focused);
        if (focusElsewhere) return;
        setTimeout(() => {
            if (!event?.defaultPrevented) this.toggleDesktopLeftSize(event);
        }, 0);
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
