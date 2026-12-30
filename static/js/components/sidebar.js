import { motionIsDisabled } from '../utils/motion.js';
import { onHtmxEvent } from '../utils/htmx_events.js';
import { drawerSwipeAction, hasOwnSidewaysGesture } from '../utils/drawer_swipe.js';

const TOP_BAR_REVEAL_HEIGHT = 12;
const TOP_BAR_HEIGHT = 56;
const SIDEBAR_RESIZE_MS = 260;
// The modern sidebar shows its labels after a short hold, rather than once
// its widening has settled, so it reads as open sooner.
const SIDEBAR_REVEAL_RESIZE_MS = 90;
const NAV_ORIENTATION_PART_MS = 280;
// The modern sidebar: how far past the collapsed sidebar the pointer opens it and
// how long it must stay there first, so a pointer passing on its way to the
// content's left edge doesn't open it; how far past the open sidebar it may
// wander before it closes, and how long it waits before closing, so a brief
// overshoot doesn't close it; and how long the open sidebar's edge outlasts
// it, covering the 220ms the sidebar takes to narrow or the content to slide.
const SIDEBAR_REVEAL_MARGIN = 8;
const SIDEBAR_REVEAL_DELAY_MS = 100;
const SIDEBAR_LEAVE_MARGIN = 24;
const SIDEBAR_PEEK_CLOSE_MS = 200;
const SIDEBAR_EDGE_HOLD_MS = 240;
// How soon after a swipe opens the drawer a back or forward still counts as
// that swipe's own (the browser's edge gesture) and closes it again.
const SWIPE_THEN_HISTORY_MS = 1000;

function nowMs() {
    return globalThis.performance?.now?.() ?? Date.now();
}

// Commits the cleared inline holds of an orientation swap while the
// [data-nav-orienting] lock still turns the CSS transitions off. Without it
// Safari starts the restored transitions from the held values under the
// cancelled animations (the rail off screen, the content's margin at 0), so
// the rail slides in a second time after the swap has finished.
function settleOrientationStyles(...elements) {
    elements.forEach(element => {
        if (element) void getComputedStyle(element).transform;
    });
}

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
    pointerHovers: true,         // false on a touch screen
    _hoverQuery: null,
    _hoverHandler: null,
    _pointerOnTopBar: false,
    sidebarReveal: false,        // the panel's modern sidebar style
    sidebarPeek: false,          // the modern sidebar is open over the content
    sidebarPinned: false,        // the user pinned the modern sidebar open
    _peekOpenTimer: null,
    _peekCloseTimer: null,
    _edgeHeld: false,
    _edgeHoldTimer: null,
    _lastPointerX: null,
    _pointerDownHandler: null,
    _tapClickHandler: null,
    _swallowTapClick: false,
    _closePeekAfterTap: false,
    _sidebarLengths: {},
    _focusInHandler: null,
    _focusOutHandler: null,
    _resizeHandler: null,
    _topBar: null,
    _topBarObserver: null,
    _swipeStart: null,
    _touchStartHandler: null,
    _touchEndHandler: null,
    _touchCancelHandler: null,
    _historyHandler: null,
    _historyNavigations: 0,      // back/forward traversals seen
    _swipeOpenedAt: null,        // when a swipe last opened the drawer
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
        this.sidebarReveal = this.$el.dataset.sidebarStyle === 'modern';
        this.loadPersisted();
        this.recomputeLayout();
        this.loaded = true;

        this._resizeHandler = () => {
            this._headerHeight = 0;
            this._sidebarLengths = {};
            this.recomputeLayout();
        };
        window.addEventListener('resize', this._resizeHandler, { passive: true });
        // A field scrolled to stops below the top bar (scroll-padding-top in
        // the stylesheet), however many lines the bar's actions wrap onto.
        this._topBar = this.$el?.querySelector?.('[data-main] > .ir-nav-header');
        if (this._topBar && typeof ResizeObserver === 'function') {
            this._topBarObserver = new ResizeObserver(() => this.trackTopBarHeight());
            this._topBarObserver.observe(this._topBar);
        }
        this._hoverQuery = window.matchMedia?.('(hover: none)') || null;
        this._hoverHandler = () => { this.pointerHovers = !this._hoverQuery?.matches; };
        this._hoverHandler();
        this._hoverQuery?.addEventListener?.('change', this._hoverHandler);
        this.topBarPointerMoveHandler = event => {
            this.handleTopBarPointerMove(event);
            this.handleSidebarRevealPointerMove(event);
        };
        window.addEventListener('pointermove', this.topBarPointerMoveHandler, { passive: true });
        this._touchStartHandler = event => this.handleDrawerSwipeStart(event);
        this._touchEndHandler = event => this.handleDrawerSwipeEnd(event);
        this._touchCancelHandler = () => { this._swipeStart = null; };
        window.addEventListener('touchstart', this._touchStartHandler, { passive: true });
        window.addEventListener('touchend', this._touchEndHandler, { passive: true });
        window.addEventListener('touchcancel', this._touchCancelHandler, { passive: true });
        this._historyHandler = () => this.handleHistoryNavigation();
        window.addEventListener('popstate', this._historyHandler);
        if (this.sidebarReveal) {
            this._focusInHandler = event => this.handleSidebarRevealFocusIn(event);
            this._focusOutHandler = event => this.handleSidebarRevealFocusOut(event);
            this.$el.addEventListener('focusin', this._focusInHandler);
            this.$el.addEventListener('focusout', this._focusOutHandler);
            this._pointerDownHandler = event => this.handleSidebarRevealPointerDown(event);
            this._tapClickHandler = event => this.handleSidebarRevealClick(event);
            window.addEventListener('pointerdown', this._pointerDownHandler, true);
            window.addEventListener('click', this._tapClickHandler, true);
        }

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

    trackTopBarHeight() {
        if (!this._topBar) return;
        document.documentElement.style.setProperty('--ir-nav-header-height', this._topBar.offsetHeight + 'px');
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
        // The modern sidebar carries the top bar's controls instead.
        if (this.sidebarReveal) return false;
        return this.topBarVisibility !== 'hidden';
    },

    // A screen without a hovering pointer has nothing to bring the bar out
    // with, so the bar stays out there, as on a phone.
    get canRevealTopBar() {
        return this.topBarVisibility === 'revealable' &&
            this.sidebarSide === 'left' &&
            !Alpine.store('pageDim').isMobile() &&
            this.pointerHovers;
    },

    // A revealable bar waits in the page with no height rather than hidden, so
    // Tab reaches its controls, which brings it out.
    get topBarCollapsed() {
        return this.canRevealTopBar && !this.topBarRevealed;
    },

    revealTopBar() {
        if (this.canRevealTopBar) this.topBarRevealed = true;
    },

    collapseTopBar() {
        this.topBarRevealed = false;
        // A control clicked in the bar would go on taking key presses unseen.
        this._topBar?.querySelector?.(':focus')?.blur?.();
    },

    // The bar stays out under the pointer, while the keyboard's focus is in it
    // and while a menu opened from it is.
    topBarHeld() {
        if (this._pointerOnTopBar) return true;
        if (!this._topBar) return false;
        try {
            if (this._topBar.matches(':has(:focus-visible)')) return true;
        } catch {}
        return this.sidebarMenuOpen(this._topBar);
    },

    handleTopBarFocusOut(event) {
        if (!this.canRevealTopBar || !this.topBarRevealed) return;
        if (this._topBar?.contains?.(event.relatedTarget) || this.topBarHeld()) return;
        this.collapseTopBar();
    },

    handleTopBarPointerMove(event) {
        if (!this.canRevealTopBar) return;

        // An app can put markup above the panel, so the pointer is measured
        // from the bar's own top.
        const y = event.clientY - (this._topBar?.getBoundingClientRect?.().top ?? 0);
        this._pointerOnTopBar = y <= TOP_BAR_HEIGHT;

        // These bounds match the former h-3 reveal target and the h-14 header.
        if (y <= TOP_BAR_REVEAL_HEIGHT) {
            this.revealTopBar();
            return;
        }

        if (this.topBarRevealed && !this.topBarHeld()) this.collapseTopBar();
    },

    // Phone drawer swipe //

    // A sideways swipe anywhere on a phone opens the drawer, and one back
    // closes it; one the other way opens the notification centre, and one
    // back closes that. See
    // utils/drawer_swipe.js for what it leaves alone.
    get drawerSwipeEnabled() {
        return Alpine.store('pageDim').isMobile() &&
            (this.sidebarSide === 'left' || this.sidebarSide === 'right');
    },

    handleDrawerSwipeStart(event) {
        this._swipeStart = null;
        if (!this.drawerSwipeEnabled || event.touches?.length !== 1) return;
        // Leave open dialogs alone: the drawer would lie over a modal.
        if (globalThis.document?.querySelector?.('dialog[open], #global-modal.pointer-events-auto')) return;
        if (hasOwnSidewaysGesture(event.target)) return;
        // With the notification centre open, a swipe only closes it, and a
        // notification keeps its own swipes.
        const notificationsOpen = !!globalThis.document?.querySelector?.('.ir-persisted-notifications-layer-open');
        if (notificationsOpen && event.target?.closest?.('.ir-persisted-notification')) return;
        const touch = event.touches[0];
        this._swipeStart = {
            x: touch.clientX,
            y: touch.clientY,
            t: event.timeStamp ?? Date.now(),
            open: this.sidebarState !== 'hidden',
            rtl: this.sidebarSide === 'right',
            notifications: this.hasNotificationCentre(),
            notificationsOpen,
            href: globalThis.location?.href,
            historyNavigations: this._historyNavigations,
        };
    },

    // Whether the page changed while the touch was down: a swipe from the
    // screen's edge is also the browser's back (or forward) gesture, and the
    // page it lands on must not open its drawer.
    pageChangedSince(start) {
        return this._historyNavigations !== start.historyNavigations ||
            (start.href !== undefined && globalThis.location?.href !== start.href);
    },

    // iOS finishes its back gesture, and fires popstate, after the touch has
    // ended, so a drawer the swipe has just opened closes again, at once.
    handleHistoryNavigation() {
        this._historyNavigations++;
        const openedAt = this._swipeOpenedAt;
        this._swipeOpenedAt = null;
        if (openedAt === null || nowMs() - openedAt > SWIPE_THEN_HISTORY_MS) return;
        if (this.sidebarState === 'hidden') return;
        const nav = this.$el?.querySelector?.('[data-sidebar] nav, nav');
        if (nav?.style) nav.style.transition = 'none';
        this.setHidden(true);
        if (nav?.style) {
            requestAnimationFrame(() => requestAnimationFrame(() => { nav.style.transition = ''; }));
        }
    },

    handleDrawerSwipeEnd(event) {
        const start = this._swipeStart;
        this._swipeStart = null;
        if (!start || !this.drawerSwipeEnabled) return;
        const touch = event.changedTouches?.[0];
        if (!touch) return;
        const end = { x: touch.clientX, y: touch.clientY, t: event.timeStamp ?? Date.now() };
        if (this.pageChangedSince(start)) return;
        const action = drawerSwipeAction(start, end, start);
        if (action === 'open') {
            this.setHidden(false);
            this._swipeOpenedAt = nowMs();
        }
        else if (action === 'close') this.setHidden(true);
        else if (action === 'notifications') {
            window.dispatchEvent(new CustomEvent('iridium:persisted-notifications-open'));
        } else if (action === 'close-notifications') {
            window.dispatchEvent(new CustomEvent('iridium:persisted-notifications-close'));
        }
    },

    hasNotificationCentre() {
        return !!globalThis.document?.querySelector?.('.ir-persisted-notifications-layer');
    },

    // Reveal sidebar //

    // The modern sidebar sits collapsed on the left of a desktop layout until
    // the user pins it open.
    get revealsSidebar() {
        return this.sidebarReveal && !this.sidebarPinned &&
            this.sidebarSide === 'left' && !Alpine.store('pageDim').isMobile();
    },

    // Marks the open sidebar as lying over the content, which keeps the
    // collapsed sidebar's margin. False removes the attribute.
    get sidebarOverlay() {
        return this.revealsSidebar && this.sidebarPeek ? 'true' : false;
    },

    get sidebarPinPressed() {
        return this.sidebarPinned ? 'true' : 'false';
    },

    // Marks the sidebar's right edge as lying over the content, which draws the
    // edge: the frame curving down into it at the top and bottom, so the
    // content keeps its rounded corners. It lasts while the sidebar narrows
    // after closing, or the content slides out after pinning, so no square
    // corner shows on the way. False removes the attribute.
    get sidebarEdge() {
        if (!this.sidebarReveal || this.sidebarSide !== 'left' || Alpine.store('pageDim').isMobile()) return false;
        return (this.revealsSidebar && this.sidebarPeek) || this._edgeHeld ? 'true' : false;
    },

    holdSidebarEdge() {
        this._edgeHeld = true;
        if (this._edgeHoldTimer) clearTimeout(this._edgeHoldTimer);
        this._edgeHoldTimer = setTimeout(() => {
            this._edgeHeld = false;
            this._edgeHoldTimer = null;
        }, SIDEBAR_EDGE_HOLD_MS);
    },

    handleSidebarRevealPointerMove(event) {
        if (!this.sidebarReveal || event.pointerType === 'touch') return;
        this._lastPointerX = event.clientX;
        if (!this.revealsSidebar) return;

        if (this.pointerNearCollapsedSidebar(event)) {
            if (this.sidebarPeek) this.cancelSidebarPeekClose();
            else this.scheduleSidebarPeekOpen();
            return;
        }
        this.cancelSidebarPeekOpen();
        if (!this.sidebarPeek) return;
        if (this.pointerOverOpenSidebar(event.clientX)) {
            this.cancelSidebarPeekClose();
            return;
        }
        this.scheduleSidebarPeekClose();
    },

    pointerNearCollapsedSidebar(event) {
        if (event.clientX > this.sidebarLength('--sidebar-icon-width', 48) + SIDEBAR_REVEAL_MARGIN) return false;
        // Only beside the sidebar: not over a header or footer the app put
        // above or below the layout.
        const rect = this.$el?.querySelector?.('[data-sidebar] nav')?.getBoundingClientRect?.();
        return !rect || (event.clientY >= rect.top && event.clientY <= rect.bottom);
    },

    pointerOverOpenSidebar(x) {
        return x !== null && x <= this.sidebarLength('--sidebar-width', 256) + SIDEBAR_LEAVE_MARGIN;
    },

    // The pixel width of a sidebar length, which a theme may set in any unit.
    sidebarLength(name, fallback) {
        if (this._sidebarLengths[name]) return this._sidebarLengths[name];
        let width = 0;
        try {
            const probe = document.createElement('div');
            probe.style.cssText = `position:absolute;visibility:hidden;pointer-events:none;height:0;width:var(${name})`;
            this.$el.appendChild(probe);
            width = probe.getBoundingClientRect().width;
            probe.remove();
        } catch {}
        if (!(width > 0)) return fallback;
        this._sidebarLengths[name] = width;
        return width;
    },

    // The keyboard opens the sidebar as it tabs into it, and closes it as it
    // tabs out. A pointer click focuses without :focus-visible and opens nothing.
    handleSidebarRevealFocusIn(event) {
        const sidebar = this.$el?.querySelector?.('[data-sidebar]');
        if (!sidebar?.contains?.(event.target)) return;
        let visible = false;
        try { visible = event.target.matches(':focus-visible'); } catch {}
        if (visible) this.openSidebarPeek();
    },

    handleSidebarRevealFocusOut(event) {
        const sidebar = this.$el?.querySelector?.('[data-sidebar]');
        if (!this.sidebarPeek || !sidebar?.contains?.(event.target)) return;
        if (sidebar.contains(event.relatedTarget)) return;
        this.scheduleSidebarPeekClose();
    },

    // Touch screens have no pointer to come near the sidebar, so a tap on the
    // collapsed sidebar opens it (the tap is not passed on to the link or
    // button under it), a link chosen in the open sidebar closes it, and a tap
    // outside it closes it.
    handleSidebarRevealPointerDown(event) {
        if (!this.revealsSidebar || event.pointerType !== 'touch') return;
        const sidebar = this.$el?.querySelector?.('[data-sidebar]');
        if (!sidebar?.contains?.(event.target)) {
            if (this.sidebarPeek && !this.sidebarMenuOpen(sidebar)) this.closeSidebarPeek();
            return;
        }
        if (!this.sidebarPeek) {
            this.openSidebarPeek();
            this._swallowTapClick = true;
            return;
        }
        if (event.target?.closest?.('a[href]')) this._closePeekAfterTap = true;
    },

    handleSidebarRevealClick(event) {
        if (this._swallowTapClick) {
            this._swallowTapClick = false;
            event.preventDefault?.();
            event.stopPropagation?.();
            return;
        }
        if (this._closePeekAfterTap) {
            this._closePeekAfterTap = false;
            setTimeout(() => this.closeSidebarPeek(), 0);
        }
    },

    sidebarMenuOpen(sidebar) {
        return Array.from(sidebar?.querySelectorAll?.('.ir-menu, .ir-nav-header-more') || [])
            .some(menu => Alpine.$data?.(menu)?.dropdownOpen);
    },

    // A menu opened from the sidebar (the user menu) or keyboard focus in it
    // keeps it open; so does the pointer coming back over it.
    sidebarHoldsPeek() {
        if (this.pointerOverOpenSidebar(this._lastPointerX)) return true;
        const sidebar = this.$el?.querySelector?.('[data-sidebar]');
        if (!sidebar) return false;
        try {
            if (sidebar.matches(':has(:focus-visible)')) return true;
        } catch {}
        return this.sidebarMenuOpen(sidebar);
    },

    openSidebarPeek() {
        this.cancelSidebarPeekOpen();
        this.cancelSidebarPeekClose();
        if (!this.revealsSidebar || this.sidebarPeek) return;
        this.sidebarPeek = true;
        this.recomputeLayout();
    },

    closeSidebarPeek() {
        this.cancelSidebarPeekOpen();
        this.cancelSidebarPeekClose();
        if (!this.sidebarPeek) return;
        this.sidebarPeek = false;
        this.holdSidebarEdge();
        this.recomputeLayout();
    },

    scheduleSidebarPeekOpen() {
        if (this._peekOpenTimer) return;
        this._peekOpenTimer = setTimeout(() => {
            this._peekOpenTimer = null;
            this.openSidebarPeek();
        }, SIDEBAR_REVEAL_DELAY_MS);
    },

    cancelSidebarPeekOpen() {
        if (this._peekOpenTimer) clearTimeout(this._peekOpenTimer);
        this._peekOpenTimer = null;
    },

    scheduleSidebarPeekClose() {
        if (this._peekCloseTimer) return;
        this._peekCloseTimer = setTimeout(() => {
            this._peekCloseTimer = null;
            if (!this.sidebarHoldsPeek()) this.closeSidebarPeek();
        }, SIDEBAR_PEEK_CLOSE_MS);
    },

    cancelSidebarPeekClose() {
        if (this._peekCloseTimer) clearTimeout(this._peekCloseTimer);
        this._peekCloseTimer = null;
    },

    // Unpinned under the pointer, the sidebar stays open over the content
    // until the pointer leaves.
    setSidebarPinned(pinned) {
        this.cancelSidebarPeekOpen();
        this.cancelSidebarPeekClose();
        if (pinned) this.holdSidebarEdge();
        this.sidebarPinned = pinned;
        this.sidebarPeek = !pinned && this.pointerOverOpenSidebar(this._lastPointerX);
        this.savePersisted();
        this.recomputeLayout();
    },

    destroy() {
        if (this._resizeTimer) clearTimeout(this._resizeTimer);
        this._resizeTimer = null;
        this._topBarObserver?.disconnect();
        this._topBarObserver = null;
        this._hoverQuery?.removeEventListener?.('change', this._hoverHandler);
        this._hoverQuery = null;
        this._hoverHandler = null;
        this.cancelSidebarPeekOpen();
        this.cancelSidebarPeekClose();
        if (this._edgeHoldTimer) clearTimeout(this._edgeHoldTimer);
        this._edgeHoldTimer = null;
        if (this._focusInHandler) {
            this.$el?.removeEventListener?.('focusin', this._focusInHandler);
            this.$el?.removeEventListener?.('focusout', this._focusOutHandler);
            this._focusInHandler = null;
            this._focusOutHandler = null;
        }
        if (this._pointerDownHandler) {
            window.removeEventListener('pointerdown', this._pointerDownHandler, true);
            window.removeEventListener('click', this._tapClickHandler, true);
            this._pointerDownHandler = null;
            this._tapClickHandler = null;
        }
        if (this._resizeHandler) {
            window.removeEventListener('resize', this._resizeHandler);
            this._resizeHandler = null;
        }
        if (this._touchStartHandler) {
            window.removeEventListener('touchstart', this._touchStartHandler);
            window.removeEventListener('touchend', this._touchEndHandler);
            window.removeEventListener('touchcancel', this._touchCancelHandler);
            this._touchStartHandler = null;
            this._touchEndHandler = null;
            this._touchCancelHandler = null;
        }
        if (this._historyHandler) {
            window.removeEventListener('popstate', this._historyHandler);
            this._historyHandler = null;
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
                revealPinned: this.sidebarPinned,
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
                this.sidebarPinned = payload.revealPinned === true;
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
        if (!this.revealsSidebar) this.sidebarPeek = false;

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
            } else if (this.revealsSidebar) {
                // Collapsed, and full only while it is open over the content.
                this.sidebarState = this.sidebarPeek ? 'full' : 'mini';
            } else {
                this.sidebarState = this.lastDesktopState || 'full';
            }
        }
        if (previousSide !== this.sidebarSide || previousState !== this.sidebarState) {
            this.closeNavigationFlyouts();
        }
        // The modern style swaps sides by sliding whole bars, so the new one
        // arrives laid out: holding its labels back would show it half-built
        // as it slides in.
        if (this.loaded && !mobile && previousState !== this.sidebarState && !(this.sidebarReveal && this._navOrienting)) {
            this.markSidebarResizing();
        }
        this.syncNavigationLayout();
    },

    closeNavigationFlyouts() {
        Alpine.store('nav').closeFlyout();
    },

    syncNavigationLayout() {
        Alpine.store('nav').setLayout(this.sidebarSide, this.sidebarState, this.revealsSidebar);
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
        if (this.sidebarReveal) {
            await this.orientModernNav(target, sidebar, main, navEl);
            return;
        }

        const headerVisible = this.showSidebarHeader && !this.topBarCollapsed && headerEl;
        const targetHeaderVisible = target === 'left' && this.topBarVisibility !== 'hidden' &&
            (this.topBarVisibility !== 'revealable' || this.topBarRevealed || !this.pointerHovers);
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
            settleOrientationStyles(navEl, main, headerEl);
            sidebar.removeAttribute('data-nav-orienting');
            this._navOrienting = false;
        }
    },

    // The modern style keeps its frame through the swap and has no in-page
    // header to move: the old bar slides out while the content's edge beside it
    // follows it to the frame; the layout flips with the content held framed on
    // every side; then the new bar slides in while the content makes room.
    async orientModernNav(target, sidebar, main, navEl) {
        this._navOrienting = true;
        sidebar.setAttribute('data-nav-orienting', target);
        const timing = { duration: NAV_ORIENTATION_PART_MS, easing: 'ease-in-out', fill: 'forwards' };
        const activeAnimations = [];
        const startAnimation = (element, keyframes) => {
            const animation = element.animate(keyframes, timing);
            activeAnimations.push(animation);
            return animation;
        };
        const px = value => `${value}px`;
        const toTop = target === 'top';
        const holdFramed = height => {
            main.style.marginTop = px(frame);
            main.style.marginLeft = px(frame);
            main.style.height = px(height);
        };
        const releaseFramed = () => {
            main.style.marginTop = '';
            main.style.marginLeft = '';
            main.style.height = '';
        };
        const start = getComputedStyle(main);
        const frame = parseFloat(start.marginRight) || 0;
        const startTop = parseFloat(start.marginTop) || 0;
        const startLeft = parseFloat(start.marginLeft) || 0;
        const startHeight = main.getBoundingClientRect().height;
        // Leaving the top, the content grows up into the bar's space.
        const midHeight = toTop ? startHeight : startHeight + startTop - frame;
        const outgoing = toTop ? 'translateX(-101%)' : 'translateY(-101%)';
        const incoming = toTop ? 'translateY(-101%)' : 'translateX(-101%)';
        const rest = toTop ? 'translateY(0)' : 'translateX(0)';
        try {
            // 1. The old bar slides out; the content's edge beside it follows.
            const navOut = startAnimation(navEl, [{ transform: toTop ? 'translateX(0)' : 'translateY(0)' }, { transform: outgoing }]);
            const mainOut = startAnimation(main, toTop
                ? [{ marginLeft: px(startLeft) }, { marginLeft: px(frame) }]
                : [{ marginTop: px(startTop), height: px(startHeight) }, { marginTop: px(frame), height: px(midHeight) }]);
            await Promise.all([navOut.finished, mainOut.finished]);

            // 2. Flip with every hold in place, then read the new layout's
            //    geometry without yielding a frame.
            navOut.cancel();
            navEl.style.transform = incoming;
            holdFramed(midHeight);
            this.switchTo(target);
            if (this.$nextTick) await this.$nextTick();
            releaseFramed();
            const end = getComputedStyle(main);
            const endTop = parseFloat(end.marginTop) || 0;
            const endLeft = parseFloat(end.marginLeft) || 0;
            const endHeight = main.getBoundingClientRect().height;
            holdFramed(midHeight);
            void main.offsetWidth;

            // 3. The new bar slides in; the content makes room for it.
            await Promise.all([
                startAnimation(navEl, [{ transform: incoming }, { transform: rest }]).finished,
                startAnimation(main, [
                    { marginTop: px(frame), marginLeft: px(frame), height: px(midHeight) },
                    { marginTop: px(endTop), marginLeft: px(endLeft), height: px(endHeight) },
                ]).finished,
            ]);
        } finally {
            activeAnimations.forEach(animation => animation.cancel());
            navEl.style.transform = '';
            releaseFramed();
            settleOrientationStyles(navEl, main);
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
        if (this.sidebarReveal && this.sidebarSide === 'left' && !Alpine.store('pageDim').isMobile()) {
            this.setSidebarPinned(false);
            return;
        }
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
        if (this.sidebarReveal && this.sidebarSide === 'left' && !Alpine.store('pageDim').isMobile()) {
            this.setSidebarPinned(true);
            return;
        }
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
        // The sidebar's own element handles the key, so $el is the sidebar.
        const sidebar = this.$el?.closest?.('[data-sidebar]') ?? this.$el?.querySelector?.('[data-sidebar]');
        const focusElsewhere = focused && focused !== document.body && focused !== document.documentElement &&
            !sidebar?.contains?.(focused);
        if (focusElsewhere) return;
        setTimeout(() => {
            if (event?.defaultPrevented) return;
            if (this.dismissRevealedSidebar(event)) return;
            this.toggleDesktopLeftSize(event);
        }, 0);
    },

    // On a desktop, Escape closes the modern sidebar, whether it is open over
    // the content or pinned; it never pins it. Reports whether it handled it.
    dismissRevealedSidebar(event) {
        if (!this.sidebarReveal || this.sidebarSide !== 'left' || Alpine.store('pageDim').isMobile()) return false;
        if (event?.repeat) return true;
        if (this.sidebarPinned) this.setSidebarPinned(false);
        this.closeSidebarPeek();
        return true;
    },

    toggleDesktopLeftSize(event) {
        if (event?.repeat) return;

        if (Alpine.store('pageDim').isMobile()) {
            this.setHidden(this.sidebarState !== 'hidden');
            return;
        }

        // Desktop behavior: only toggles size when on the left
        if (this.sidebarSide !== 'left') return;
        // The modern sidebar pins open and unpins instead.
        if (this.sidebarReveal) {
            this.setSidebarPinned(!this.sidebarPinned);
            return;
        }
        this.markSidebarResizing();
        this.closeNavigationFlyouts();
        this.sidebarState = (this.sidebarState === 'mini') ? 'full' : 'mini';
        this.lastDesktopState = this.sidebarState;
        this.syncNavigationLayout();
        this.savePersisted();
    },

    // The rail width animates over 200ms between mini and full (220ms for the
    // modern sidebar). Hiding the text from the layout during the change stops
    // labels from reflowing on top of each other; the CSS fades them back in as
    // the width settles, or after a shorter hold in the modern sidebar.
    markSidebarResizing() {
        const sidebar = this.$el?.querySelector?.('[data-sidebar]');
        if (!sidebar) return;
        sidebar.setAttribute('data-sidebar-resizing', 'true');
        if (this._resizeTimer) clearTimeout(this._resizeTimer);
        this._resizeTimer = setTimeout(() => {
            sidebar.removeAttribute('data-sidebar-resizing');
            this._resizeTimer = null;
        }, this.sidebarReveal ? SIDEBAR_REVEAL_RESIZE_MS : SIDEBAR_RESIZE_MS);
    },
})
