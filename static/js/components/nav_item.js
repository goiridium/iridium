import { autoUpdate, computePosition, flip, offset, shift, size } from '@floating-ui/dom';

export const FLYOUT_MAX_HEIGHT = 448;
let nextFlyoutId = 0;

export function flyoutPlacementForSide(side, recursive = false) {
    if (side === 'top') return recursive ? 'right-start' : 'bottom-start';
    if (side === 'right') return 'left-start';
    return 'right-start';
}

export function flyoutBoundaryPadding(side, viewportHeight, appRect, navRect) {
    const margin = 8;
    const appTop = appRect?.top ?? 0;
    const appBottom = appRect?.bottom ?? viewportHeight;
    const safeTop = side === 'top' ? (navRect?.bottom ?? appTop) : appTop;

    return {
        top: Math.max(margin, Math.ceil(safeTop) + margin),
        right: margin,
        bottom: Math.max(margin, Math.ceil(viewportHeight - appBottom) + margin),
        left: margin,
    };
}

export function applyFlyoutAvailableHeight(flyout, availableHeight, boundaryHeight = availableHeight) {
    const height = Math.min(availableHeight, boundaryHeight, FLYOUT_MAX_HEIGHT);
    const maxHeight = Math.max(0, Math.floor(height)) + 'px';
    if (flyout.style.maxHeight !== maxHeight) flyout.style.maxHeight = maxHeight;
}

export function recursiveFlyoutReference(trigger) {
    const parentFlyout = trigger.closest?.('[data-flyout]');
    if (!parentFlyout) return trigger;

    return {
        contextElement: trigger,
        getBoundingClientRect() {
            const triggerRect = trigger.getBoundingClientRect();
            const parentRect = parentFlyout.getBoundingClientRect();
            return {
                x: parentRect.left,
                y: triggerRect.top,
                left: parentRect.left,
                right: parentRect.right,
                top: triggerRect.top,
                bottom: triggerRect.bottom,
                width: parentRect.width,
                height: triggerRect.height,
            };
        },
    };
}

export default () => ({
    parentUrl: '',
    subUrls: [],
    branchPrefix: '',
    flyoutName: '',
    flyoutId: '',
    expanded: false,
    stopFlyoutAutoUpdate: null,
    stopFlyoutWatch: null,
    positionRequestId: 0,

    init() {
        // Read all config from data attributes on the x-data element (CSP-safe)
        this.parentUrl = this.$el.dataset.menuUrl || '';
        this.subUrls = JSON.parse(this.$el.dataset.subUrls || '[]');
        this.branchPrefix = this.$el.dataset.branchPrefix || '';
        this.flyoutName = this.$el.dataset.flyoutName || '';
        this.flyoutId = `nav-flyout-${++nextFlyoutId}`;
        // Auto-expand the branch that contains the current page on first render.
        this.expanded = this.isActiveBranch();
        this.stopFlyoutWatch = this.$watch('flyoutOpen', (open) => {
            if (!open) this.stopFlyoutPositioning();
        });
    },

    destroy() {
        this.stopFlyoutWatch?.();
        this.stopFlyoutPositioning();
    },

    // isActiveBranch reports whether this group is, or contains, the current
    // page. A resource is also the branch of every page under its URL, such
    // as its record pages, which aren't in the sidebar.
    isActiveBranch() {
        const nav = Alpine.store('nav');
        const cur = nav.normalize(nav.path || location.pathname);
        if (nav.normalize(this.parentUrl) === cur) return true;
        if (this.subUrls.map(u => nav.normalize(u)).includes(cur)) return true;
        const prefix = nav.normalize(this.branchPrefix);
        return prefix !== '' && (cur === prefix || cur.startsWith(prefix + '/'));
    },

    // Bound to x-effect so the branch opens whenever navigation lands inside
    // it. A method keeps the expression within Alpine's CSP parser.
    expandActiveBranch() {
        if (this.isActiveBranch()) this.expanded = true;
    },

    // The sidebar uses an inline accordion; top navigation uses a flyout.
    toggle() {
        if (this.isTopNavigation()) {
            const nav = Alpine.store('nav');
            if (nav.isFlyoutOpen(this.parentUrl, this.flyoutId)) {
                nav.closeFlyout();
                this.stopFlyoutPositioning();
            } else {
                return this.openFlyout();
            }
            return;
        }
        this.expanded = !this.expanded;
    },

    isTopNavigation() {
        return Alpine.store('nav').sidebarSide === 'top';
    },

    // Computed: is the parent link the current page?
    get currentPage() {
        return Alpine.store('nav').isCurrentPath(this.parentUrl) ? 'page' : null;
    },

    // Computed: does any child link match the current path?
    get activeChildAttr() {
        const nav = Alpine.store('nav');
        const cur = nav.normalize(nav.path || location.pathname);
        return this.subUrls.map(u => nav.normalize(u)).includes(cur) ? 'true' : null;
    },

    // Instance IDs keep the active render branch visible without assuming its
    // page URLs mirror the recursive navigation structure.
    get flyoutClass() {
        return this.flyoutOpen
            ? 'opacity-100 visible pointer-events-auto'
            : '';
    },

    get flyoutOpen() {
        return Alpine.store('nav').isFlyoutOpen(this.parentUrl, this.flyoutId);
    },

    get sidebarState() {
        return Alpine.store('nav').sidebarState;
    },

    get sidebarSide() {
        return Alpine.store('nav').sidebarSide;
    },

    // Event handlers (CSP-safe: no arguments from template)
    async openFlyout() {
        if (!this.usesFlyouts()) {
            Alpine.store('nav').closeFlyout();
            this.stopFlyoutPositioning();
            return;
        }
        const nav = Alpine.store('nav');
        const { flyout } = this.flyoutElements();
        if (!nav.isFlyoutOpen(this.parentUrl, this.flyoutId) && flyout) {
            flyout.dataset.flyoutPositioned = 'false';
            this.activateFlyout();
            await this.$nextTick();
            if (!await this.positionFlyout()) return;
        } else {
            this.activateFlyout();
        }
        if (this.flyoutOpen) this.startFlyoutPositioning();
    },

    usesFlyouts() {
        return Alpine.store('nav').usesFlyouts();
    },

    activateFlyout() {
        const { trigger } = this.flyoutElements();
        const nav = Alpine.store('nav');
        const parentId = trigger?.closest('[data-flyout]')?.dataset.flyoutInstance;
        const parentIndex = parentId ? nav.activeFlyoutIds.indexOf(parentId) : -1;
        const ancestors = parentIndex >= 0 ? nav.activeFlyoutIds.slice(0, parentIndex + 1) : [];
        nav.openFlyoutFor(this.parentUrl, this.flyoutId, ancestors);
    },

    flyoutElements() {
        const flyout = this.$refs?.flyout;
        const triggerElement = this.$el?.querySelector(':scope > [data-sidebar-item] > [data-sidebar-link]');
        return { flyout, trigger: triggerElement || this.$el };
    },

    startFlyoutPositioning() {
        if (this.stopFlyoutAutoUpdate) return;

        const { flyout, trigger } = this.flyoutElements();
        if (!flyout || !trigger) return;

        this.stopFlyoutAutoUpdate = autoUpdate(
            trigger,
            flyout,
            () => { void this.positionFlyout(); },
            // The size middleware changes max-height itself. Observing that
            // mutation can create a resize/position feedback loop.
            { elementResize: false },
        );
    },

    stopFlyoutPositioning() {
        // Invalidate a calculation that may still be awaiting Floating UI.
        this.positionRequestId++;
        if (!this.stopFlyoutAutoUpdate) return;
        this.stopFlyoutAutoUpdate();
        this.stopFlyoutAutoUpdate = null;
    },

    // Floating UI is the same positioning engine used by Alpine's x-anchor,
    // with its size middleware added so recursive panels respect the app shell.
    async positionFlyout() {
        const { flyout, trigger } = this.flyoutElements();
        if (!flyout || !trigger) return false;
        const requestId = ++this.positionRequestId;

        const sidebar = document.querySelector('[data-sidebar]');
        const side = Alpine.store('nav').sidebarSide;
        const appRect = document.querySelector('[data-app]')?.getBoundingClientRect();
        const navRect = sidebar?.querySelector('nav')?.getBoundingClientRect();
        const padding = flyoutBoundaryPadding(side, window.innerHeight, appRect, navRect);
        const boundaryHeight = window.innerHeight - padding.top - padding.bottom;
        const reference = recursiveFlyoutReference(trigger);
        const recursive = reference !== trigger;
        const result = await computePosition(reference, flyout, {
            strategy: 'fixed',
            placement: flyoutPlacementForSide(side, recursive),
            middleware: [
                offset(4),
                flip({ padding, flipAlignment: !recursive }),
                shift({ padding, mainAxis: !recursive, crossAxis: recursive }),
                size({
                    padding,
                    apply({ availableHeight, elements }) {
                        applyFlyoutAvailableHeight(elements.floating, availableHeight, boundaryHeight);
                    },
                }),
            ],
        });

        // autoUpdate callbacks may overlap. Only the newest calculation for an
        // open panel is allowed to publish coordinates.
        if (requestId !== this.positionRequestId || !this.flyoutOpen) return false;

        Object.assign(flyout.style, {
            position: result.strategy,
            left: result.x + 'px',
            top: result.y + 'px',
        });
        flyout.dataset.flyoutPositioned = 'true';
        return true;
    },

    scheduleFlyoutClose() {
        Alpine.store('nav').scheduleFlyoutClose();
    },

    clearFlyoutClose() {
        Alpine.store('nav').clearFlyoutClose();
    },

    closeFlyout() {
        Alpine.store('nav').closeFlyout();
        this.stopFlyoutPositioning();
    },

    handleClick() {
        // The label always navigates to the parent page now (the chevron handles
        // expand/collapse separately), so always record the path.
        Alpine.store('nav').setPath(this.parentUrl);
        if (Alpine.store('pageDim').isMobile()) {
            window.dispatchEvent(new CustomEvent('iridium:nav-link-click'));
        }
    }
})
