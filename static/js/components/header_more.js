// Header "More" menu //
//
// The top bar keeps one line. When its controls don't all fit, the ones that
// give way go into a menu at the end of the bar, which works as the other
// menus do (menu.js). The controls themselves move, so each keeps its state,
// its shortcut and what it does, and none is on the page twice.
//
// Each control sits in a box (.ir-nav-header-item) that says when it gives way
// (data-fold): the lowest number first, and never without one.
import createMenu from './menu.js';

const CONTROLS = 'button, a[href]';

// foldedItems picks the items that go into the menu so that the rest, and the
// button that opens it, fit in available, and reports whether they do. Items
// of one rank go from the last.
export function foldedItems(items, { gap, available, moreWidth }) {
    const folded = new Set();
    const shown = items.filter(item => item.width > 0);
    let over = shown.reduce((sum, item) => sum + item.width + gap, -gap) - available;
    if (over <= 0) return { folded, fits: true };
    over += moreWidth + gap;
    const leaving = shown.filter(item => item.rank > 0).reverse().sort((a, b) => a.rank - b.rank);
    for (const item of leaving) {
        if (over <= 0) break;
        folded.add(item);
        over -= item.width + gap;
    }
    // A wide item can leave room for one that went before it.
    for (const item of leaving.reverse()) {
        if (!folded.has(item) || over + item.width + gap > 0) continue;
        folded.delete(item);
        over += item.width + gap;
    }
    return { folded, fits: over <= 0 };
}

const widthOf = element => element.getBoundingClientRect().width;
const columnGap = element => parseFloat(getComputedStyle(element).columnGap) || 0;

export default () => {
    const menu = createMenu();
    return {
        ...menu,
        _items: [],
        _textSize: '',
        _frame: null,
        _observer: null,

        init() {
            menu.init.call(this);
            this._items = Array.from(this.$el.querySelectorAll('.ir-nav-header-item'), element => ({
                element, rank: Number(element.dataset.fold) || 0, width: 0,
            }));
            // A bar that is hidden for now opens at the height of its one line.
            this.$el.toggleAttribute('data-one-line', true);
            // The page is hidden until Alpine has started (x-cloak). It shows
            // in a microtask queued before this one, so the first paint of the
            // bar has what fits.
            queueMicrotask(() => this.fold());
            if (typeof ResizeObserver !== 'function') return;
            this._observer = new ResizeObserver(() => this.scheduleFold());
            const bar = this.$el.parentElement;
            [bar, ...bar.children].forEach(element => this._observer.observe(element));
        },

        destroy() {
            this._observer?.disconnect();
            this._observer = null;
            if (this._frame) cancelAnimationFrame(this._frame);
            this._frame = null;
            menu.destroy.call(this);
        },

        get openAttr() {
            return this.dropdownOpen ? 'true' : false;
        },

        get expandedAttr() {
            return this.dropdownOpen ? 'true' : 'false';
        },

        scheduleFold() {
            if (this._frame) return;
            this._frame = requestAnimationFrame(() => {
                this._frame = null;
                this.fold();
            });
        },

        // fold moves what doesn't fit into the menu, and back what does. An
        // item in the menu counts with the width it had in the bar. One that
        // comes back may have another by now, so the bar is measured again.
        fold() {
            const bar = this.$el.parentElement;
            if (!bar?.getClientRects().length) {
                this.closeMenu(false);
                return;
            }
            const textSize = getComputedStyle(document.documentElement).fontSize;
            if (textSize !== this._textSize) this._items.forEach(item => { item.width = 0; });
            this._textSize = textSize;
            for (let pass = 0; pass < 3; pass++) {
                this.measure();
                const { folded, fits } = foldedItems(this._items, {
                    gap: columnGap(this.$el),
                    available: this.availableWidth(bar),
                    moreWidth: widthOf(this.$refs.end),
                });
                this.$el.toggleAttribute('data-one-line', fits);
                this.$el.toggleAttribute('data-folding', folded.size > 0);
                if (!this.place(folded)) break;
            }
            if (this.dropdownOpen && !this.$el.hasAttribute('data-folding')) this.closeMenu();
        },

        // An item is as wide as what it shows: its box takes no room.
        measure() {
            const gap = columnGap(this.$el);
            for (const item of this._items) {
                const shown = Array.from(item.element.children).filter(child => child.getClientRects().length > 0);
                if (shown.length === 0) item.width = 0;
                else if (!this.isFolded(item)) item.width = shown.reduce((sum, child) => sum + widthOf(child) + gap, -gap);
            }
        },

        // The room the bar has for its end: all but its start's. What an app
        // puts in the centre gives way before a control does.
        availableWidth(bar) {
            const style = getComputedStyle(bar);
            const taken = Array.from(bar.children).filter(zone => zone !== this.$el).reduce((sum, zone) =>
                sum + columnGap(bar) + (zone.classList.contains('ir-nav-header-centre') ? 0 : widthOf(zone)), 0);
            return widthOf(bar) - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight) - taken;
        },

        isFolded(item) {
            return this.$refs.menuPopover.contains(item.element);
        },

        // place puts each item in the bar or the menu, in the order the page
        // has them, and reports whether any moved.
        place(folded) {
            const moved = this._items.filter(item => this.isFolded(item) !== folded.has(item));
            if (moved.length === 0) return false;
            const focused = document.activeElement;
            for (const item of moved) {
                const [box, end] = folded.has(item) ? [this.$refs.menuPopover, null] : [this.$el, this.$refs.end];
                const next = this._items.slice(this._items.indexOf(item) + 1).find(({ element }) => element.parentElement === box);
                box.insertBefore(item.element, next?.element ?? end);
                this.dress(item.element, folded.has(item));
            }
            if (focused !== document.activeElement && this.$el.contains(focused)) focused.focus({ preventScroll: true });
            return true;
        },

        // In the menu a control looks like an item of one, and the arrow keys
        // reach it. One that shows only an icon shows its name beside it.
        dress(element, folded) {
            for (const control of element.querySelectorAll(CONTROLS)) {
                control.classList.toggle('ir-menu-item', folded);
                const hasText = Array.from(control.childNodes)
                    .some(node => !node.matches?.('[data-shortcut-hint]') && node.textContent.trim() !== '');
                control.toggleAttribute('data-shows-name', folded && !hasText && control.hasAttribute('aria-label'));
            }
        },

        // A control that opens something of its own, such as a menu, does so
        // beside this one, which stays open. Any other is done with it.
        handleActionClick(event) {
            const control = event.target.closest(CONTROLS);
            if (control && !control.matches('[aria-haspopup], [aria-expanded]')) menu.handleActionClick.call(this, event);
        },

        // The menu follows its button in the page, so Tab moves through it and
        // on, as it does in the bar. The arrow keys move between its items; a
        // field an app put there keeps them.
        onMenuKeydown(event) {
            if (event.key !== 'Tab' && event.target.closest('.ir-menu-item')) menu.onMenuKeydown.call(this, event);
        },

        // The focus or a click went to target. The menu closes, unless that is
        // in it, in a menu opened from one of its items, or in a dialog, which
        // an action that asks first opens and gives the focus back from.
        closeWhenLeftFor(target) {
            if (!this.dropdownOpen || !target) return;
            if (!this.$refs.end.contains(target) && !target.closest('.ir-menu-popover, dialog')) this.closeMenu(false);
        },

        closeWhenAnotherPopoverOpens(event) {
            if (!this.$refs.menuPopover.contains(event.detail?.origin ?? null)) menu.closeWhenAnotherPopoverOpens.call(this, event);
        },
    };
};
