// Sidebar controls //
//
// The modern sidebar's bottom row shows one line of controls: its pin button
// and the top bar's controls. When they don't all fit, a pointer over the row,
// keyboard focus in it or its chevron opens it upward to show every line. The
// row's lines stack from the bottom, so the first line, with the pin button,
// stays where it is.

const COLLAPSE_DELAY_MS = 150;

// fitsOnOneLine reports whether controls of these widths fit side by side.
export function fitsOnOneLine(widths, gap, available) {
    if (widths.length === 0) return true;
    const total = widths.reduce((sum, width) => sum + width, 0) + gap * (widths.length - 1);
    return total <= available + 0.5;
}

// linesHeight is the height of the row's box for this many lines.
export function linesHeight(lines, lineHeight, gap, padding) {
    return lines * lineHeight + Math.max(0, lines - 1) * gap + padding * 2;
}

export default () => ({
    overflowing: false,
    expanded: false,
    _lineHeight: 0,
    _measured: false,
    _pointerType: '',
    _collapseTimer: null,
    _frame: null,
    _observer: null,

    init() {
        if (typeof ResizeObserver === 'function') {
            this._observer = new ResizeObserver(() => this.scheduleMeasure());
            this._observer.observe(this.$el);
            // A control shown or hidden changes its own size, not the row's.
            this.items().forEach(item => this._observer.observe(item));
        }
        this.scheduleMeasure();
    },

    destroy() {
        this._observer?.disconnect();
        this._observer = null;
        if (this._frame) cancelAnimationFrame(this._frame);
        this._frame = null;
        this.cancelCollapse();
    },

    get overflowAttr() {
        return this.overflowing ? 'true' : false;
    },

    get expandedFlag() {
        return this.expanded ? 'true' : false;
    },

    get expandedAttr() {
        return this.expanded ? 'true' : 'false';
    },

    // The row's controls: the pin button and each action, whose wrapper takes
    // no box of its own.
    items() {
        const box = this.$refs.items;
        if (!box) return [];
        return Array.from(box.children).flatMap(child =>
            child.hasAttribute?.('data-sidebar-actions') ? Array.from(child.children) : [child]);
    },

    shownItems() {
        return this.items().filter(item => item.getClientRects().length > 0);
    },

    // Whether the controls beside the pin button show: the stylesheet leaves
    // them out while the sidebar is collapsed, and until it has opened far
    // enough.
    controlsShown() {
        const actions = Array.from(this.$refs.items?.children ?? [])
            .find(child => child.hasAttribute?.('data-sidebar-actions'));
        return !actions || getComputedStyle(actions).display !== 'none';
    },

    scheduleMeasure() {
        if (this._frame) return;
        this._frame = requestAnimationFrame(() => {
            this._frame = null;
            this.measure();
        });
    },

    measure() {
        const box = this.$refs.items;
        const items = this.shownItems();
        if (!box || items.length === 0) {
            this.expanded = false;
            return;
        }
        const { gap, padding } = this.boxMetrics(box);
        const heights = items.map(item => item.getBoundingClientRect().height);
        this._lineHeight = Math.max(this._lineHeight, ...heights);
        box.style.setProperty('--ir-controls-line', linesHeight(1, this._lineHeight, gap, padding) + 'px');
        // The row eases between heights only once it has one: its first is
        // applied before the easing is on, or the user button above it would
        // slide as the page loads.
        if (!this._measured) {
            void box.offsetHeight;
            this.$el?.setAttribute?.('data-measured', '');
            this._measured = true;
        }

        // The pin button alone says nothing of whether the controls fit, and
        // the collapsed sidebar is too narrow even for it. What the row last
        // decided with its controls in it stands until they show again.
        if (!this.controlsShown()) {
            this.expanded = false;
            return;
        }
        const widths = items.map(item => item.getBoundingClientRect().width);
        this.overflowing = !fitsOnOneLine(widths, gap, this.availableWidth());
        if (!this.overflowing) this.expanded = false;
        if (this.expanded) this.setFullHeight(items);
    },

    boxMetrics(box) {
        const style = getComputedStyle(box);
        return { gap: parseFloat(style.columnGap) || 0, padding: parseFloat(style.paddingTop) || 0 };
    },

    // The width the controls have without the chevron, once the sidebar has
    // finished opening, so the row decides once rather than again as it widens.
    availableWidth() {
        return this.$el.getBoundingClientRect().width + this.pendingWidening();
    },

    pendingWidening() {
        const nav = this.$el.closest?.('nav');
        const widening = nav?.getAnimations?.().find(animation => animation.transitionProperty === 'width');
        const frames = widening?.effect?.getKeyframes?.() || [];
        const target = parseFloat(frames[frames.length - 1]?.width);
        if (!Number.isFinite(target)) return 0;
        return Math.max(0, target - nav.getBoundingClientRect().width);
    },

    // Controls of different heights share a line's centre, not its top.
    setFullHeight(items) {
        const box = this.$refs.items;
        const { gap, padding } = this.boxMetrics(box);
        const lines = new Set(items.map(item => Math.round(item.offsetTop + item.offsetHeight / 2))).size;
        box.style.setProperty('--ir-controls-full', linesHeight(lines, this._lineHeight, gap, padding) + 'px');
    },

    expand() {
        this.cancelCollapse();
        if (!this.overflowing) return;
        this.setFullHeight(this.shownItems());
        this.expanded = true;
    },

    collapse() {
        this.cancelCollapse();
        this.expanded = false;
    },

    scheduleCollapse() {
        this.cancelCollapse();
        this._collapseTimer = setTimeout(() => {
            this._collapseTimer = null;
            this.expanded = false;
        }, COLLAPSE_DELAY_MS);
    },

    cancelCollapse() {
        if (this._collapseTimer) clearTimeout(this._collapseTimer);
        this._collapseTimer = null;
    },

    // A touch screen's tap also enters the row; only a mouse or pen opens it
    // by hovering.
    pointerEnter(event) {
        if (event?.pointerType !== 'touch') this.expand();
    },

    pointerLeave(event) {
        if (event?.pointerType !== 'touch') this.scheduleCollapse();
    },

    focusIn() {
        this.expand();
    },

    focusOut(event) {
        if (!this.$el.contains(event?.relatedTarget)) this.scheduleCollapse();
    },

    notePointer(event) {
        this._pointerType = event?.pointerType || '';
    },

    // The chevron opens the row, and closes it for touch and the keyboard; a
    // mouse closes it by leaving.
    toggle() {
        if (this.expanded && this._pointerType !== 'mouse') this.collapse();
        else this.expand();
        this._pointerType = '';
    },
});
