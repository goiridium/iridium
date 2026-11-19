import { autoUpdate, computePosition, flip, offset, shift } from '@floating-ui/dom';

// One submenu of an action menu (MenuItems in view/core/field/layout/menu.templ):
// x-data on the wrapper that holds the trigger and its panel.
//
// The panel is position: fixed, so the menu's scrolling panel doesn't clip
// it. Wide screens show it beside the trigger (flipping to the other side
// where it doesn't fit); narrow screens show it over the menu it opens from,
// with a row to go back. Handlers sit on the wrapper, not the trigger: a
// trigger with a tooltip is inside the tooltip's own x-data.

const OPEN_DELAY = 80;
const CLOSE_DELAY = 250;
const DRILL_MEDIA = '(max-width: 639px)';

export default () => ({
    open: false,
    drill: false,
    timer: null,
    openedAt: 0,
    stopPositioning: null,

    trigger() {
        // The wrapper's first trigger is its own; nested ones follow it.
        return this.$el.querySelector('[data-submenu-trigger]');
    },

    // The panel this submenu opens from.
    parentPanel() {
        return this.$el.parentElement?.closest('[data-submenu-panel], .ir-menu-panel');
    },

    // This panel's items, without those of the submenus inside it ($focus
    // would count their hidden items too).
    ownItems() {
        return Array.from(this.$refs.items?.querySelectorAll('.ir-menu-item') ?? [])
            .filter(item => item.closest('[data-submenu-panel]') === this.$refs.panel && !item.disabled);
    },

    isRtl() {
        return getComputedStyle(this.$el).direction === 'rtl';
    },

    show(focus = false) {
        if (this.trigger()?.disabled) return;
        this.clearTimer();
        if (!this.open) {
            this.open = true;
            this.openedAt = Date.now();
            this.syncTrigger();
            // Closes the submenus open beside this one.
            this.$dispatch('ir-submenu-opened', { el: this.$el });
            this.$nextTick(() => this.startPositioning());
        }
        if (focus) this.$nextTick(() => this.$focus.within(this.ownItems()).getFirst()?.focus());
    },

    hide() {
        this.clearTimer();
        if (!this.open) return;
        // Close the submenus opened from this one first.
        this.$refs.items?.querySelectorAll('[data-submenu]').forEach(el => window.Alpine.$data(el)?.hide?.());
        this.open = false;
        this.stopPositioning?.();
        this.stopPositioning = null;
        if (this.drill) this.parentPanel()?.removeAttribute('data-submenu-covered');
        this.drill = false;
        this.syncTrigger();
    },

    syncTrigger() {
        const trigger = this.trigger();
        if (!trigger) return;
        trigger.setAttribute('aria-expanded', String(this.open));
        trigger.toggleAttribute('data-open', this.open);
    },

    // Another submenu opened: close unless it is this one, inside this one,
    // or one this one is inside.
    closeIfUnrelated(event) {
        const other = event.detail?.el;
        if (!other || other === this.$el || this.$el.contains(other) || other.contains(this.$el)) return;
        this.hide();
    },

    later(delay, fn) {
        this.clearTimer();
        this.timer = setTimeout(() => {
            this.timer = null;
            fn();
        }, delay);
    },

    clearTimer() {
        if (this.timer === null) return;
        clearTimeout(this.timer);
        this.timer = null;
    },

    // The wrapper holds the panel, so the pointer stays "in" while it moves
    // from the trigger to the panel; crossing another item on the way only
    // starts the close delay.
    pointerEnter(event) {
        if (event.pointerType !== 'mouse' || window.matchMedia(DRILL_MEDIA).matches) return;
        if (this.open) this.clearTimer();
        else this.later(OPEN_DELAY, () => this.show());
    },

    pointerLeave(event) {
        if (event.pointerType !== 'mouse') return;
        if (this.open) this.later(CLOSE_DELAY, () => this.hide());
        else this.clearTimer();
    },

    onClick(event) {
        const target = event.target;
        if (target.closest('[data-submenu-back]')?.closest('[data-submenu]') === this.$el) {
            this.hide();
            this.trigger()?.focus();
            return;
        }
        if (target.closest('[data-submenu-trigger]') !== this.trigger()) return;
        const keyboard = event.detail === 0;
        // A click right after hovering it open leaves it open.
        if (this.open && !keyboard && Date.now() - this.openedAt > 400) this.hide();
        else this.show(keyboard);
    },

    onKeydown(event) {
        const onTrigger = event.target.closest('[data-submenu-trigger]') === this.trigger();
        const rtl = this.isRtl();
        const openKey = rtl ? 'ArrowLeft' : 'ArrowRight';
        const closeKey = rtl ? 'ArrowRight' : 'ArrowLeft';

        if (onTrigger) {
            if (event.key !== openKey) return;
            event.preventDefault();
            this.show(true);
            return;
        }
        // Only keys from inside this panel get here: a nested submenu stops
        // the ones it handles.
        if (event.key === closeKey || event.key === 'Escape') {
            event.preventDefault();
            event.stopPropagation();
            this.hide();
            this.trigger()?.focus();
            return;
        }
        // $focus picks the item; focusing it here, not in $focus's deferred
        // focus(), lets a held or quickly repeated key move on each press.
        const items = this.$focus.within(this.ownItems()).wrap();
        const moves = { ArrowDown: () => items.getNext(), ArrowUp: () => items.getPrevious(), Home: () => items.getFirst(), End: () => items.getLast() };
        if (!moves[event.key]) return;
        event.preventDefault();
        event.stopPropagation();
        moves[event.key]()?.focus();
    },

    startPositioning() {
        if (!this.open) return;
        const panel = this.$refs.panel;
        this.drill = window.matchMedia(DRILL_MEDIA).matches;
        if (this.drill) {
            const cover = this.parentPanel();
            cover?.setAttribute('data-submenu-covered', '');
            // Follow the menu it covers every frame: it may still be scaling in.
            this.stopPositioning = autoUpdate(cover, panel, () => {
                const rect = cover.getBoundingClientRect();
                panel.style.width = `${rect.width}px`;
                this.placeAt(rect.left, rect.top);
            }, { animationFrame: true });
            return;
        }
        panel.style.width = '';
        const rtl = this.isRtl();
        this.stopPositioning = autoUpdate(this.trigger(), panel, async () => {
            const { x, y } = await computePosition(this.trigger(), panel, {
                placement: rtl ? 'left-start' : 'right-start',
                strategy: 'fixed',
                middleware: [
                    // Line the first item up with the trigger.
                    offset({ mainAxis: 6, crossAxis: -5 }),
                    flip({ fallbackPlacements: [rtl ? 'right-start' : 'left-start'], padding: 8 }),
                    shift({ padding: 8 }),
                ],
            });
            if (this.open) this.placeAt(x, y);
        });
    },

    // While the menu's root is animating in it has a transform, which makes
    // it the fixed panel's containing block: check where the panel landed
    // and correct.
    placeAt(x, y) {
        const panel = this.$refs.panel;
        panel.style.left = `${x}px`;
        panel.style.top = `${y}px`;
        const rect = panel.getBoundingClientRect();
        if (Math.abs(rect.left - x) > 0.5) panel.style.left = `${2 * x - rect.left}px`;
        if (Math.abs(rect.top - y) > 0.5) panel.style.top = `${2 * y - rect.top}px`;
    },

    destroy() {
        this.hide();
    },
});
