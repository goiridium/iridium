export default () => ({
    parentUrl: '',
    subUrls: [],
    flyoutName: '',
    expanded: false,

    init() {
        // Read all config from data attributes on the x-data element (CSP-safe)
        this.parentUrl = this.$el.dataset.menuUrl || '';
        this.subUrls = JSON.parse(this.$el.dataset.subUrls || '[]');
        this.flyoutName = this.$el.dataset.flyoutName || '';
        // Auto-expand the branch that contains the current page on first render.
        this.expanded = this.isActiveBranch();
    },

    // isActiveBranch reports whether this group is, or contains, the current page.
    isActiveBranch() {
        const nav = Alpine.store('nav');
        const cur = nav.normalize(nav.path || location.pathname);
        if (nav.normalize(this.parentUrl) === cur) return true;
        return this.subUrls.map(u => nav.normalize(u)).includes(cur);
    },

    // The sidebar uses an inline accordion; top navigation uses a flyout.
    toggle() {
        if (this.isTopNavigation()) {
            const nav = Alpine.store('nav');
            if (nav.isFlyoutOpen(this.parentUrl)) {
                nav.closeFlyout();
            } else {
                nav.openFlyoutFor(this.parentUrl);
                this.$nextTick(() => this.positionFlyout());
            }
            return;
        }
        this.expanded = !this.expanded;
    },

    isTopNavigation() {
        return document.querySelector('[data-sidebar]')?.dataset.side === 'top';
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

    // Computed: flyout visibility classes (replaces inline object literal).
    // Keyed by the group's URL so the whole open cascade stays visible.
    get flyoutClass() {
        return Alpine.store('nav').isFlyoutOpen(this.parentUrl)
            ? 'opacity-100 visible pointer-events-auto'
            : '';
    },

    // Event handlers (CSP-safe: no arguments from template)
    openFlyout() {
        Alpine.store('nav').openFlyoutFor(this.parentUrl);
        // The flyout is position:fixed so it escapes the sidebar's scroll
        // container; compute its coordinates from the trigger's rect.
        this.$nextTick(() => this.positionFlyout());
    },

    // positionFlyout places the fixed flyout next to its trigger item, on the
    // opposite side of the sidebar, clamped to stay within the viewport.
    positionFlyout() {
        const flyout = this.$el.querySelector('[data-flyout]');
        if (!flyout) return;

        const side = document.querySelector('[data-sidebar]')?.dataset.side;
        const trigger = this.$el.getBoundingClientRect();
        const gap = 4;

        if (side === 'top') {
            const margin = 8;
            const width = flyout.offsetWidth || 192;
            flyout.style.right = 'auto';
            flyout.style.left = Math.max(margin, Math.min(trigger.left, window.innerWidth - width - margin)) + 'px';
            flyout.style.top = Math.min(window.innerHeight - margin, trigger.bottom + gap) + 'px';
            return;
        }

        if (side === 'right') {
            flyout.style.left = 'auto';
            flyout.style.right = (window.innerWidth - trigger.left + gap) + 'px';
        } else {
            flyout.style.right = 'auto';
            flyout.style.left = (trigger.right + gap) + 'px';
        }

        // Vertically align with the trigger, but clamp so a tall flyout never
        // runs off the bottom (or top) of the viewport.
        const margin = 8;
        const height = flyout.offsetHeight;
        let top = trigger.top;
        if (top + height > window.innerHeight - margin) {
            top = Math.max(margin, window.innerHeight - height - margin);
        }
        flyout.style.top = top + 'px';
    },

    scheduleFlyoutClose() {
        Alpine.store('nav').scheduleFlyoutClose();
    },

    clearFlyoutClose() {
        Alpine.store('nav').clearFlyoutClose();
    },

    closeFlyout() {
        Alpine.store('nav').closeFlyout();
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
