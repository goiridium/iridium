import { autoUpdate, computePosition, flip, offset, shift } from '@floating-ui/dom';
import { afterShown } from '../utils/shown.js';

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

// Lays the panel over its reference, the menu it opens from.
const coverReference = {
    name: 'coverReference',
    fn: ({ rects }) => ({ x: rects.reference.x, y: rects.reference.y }),
};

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
            // A shortcut opens it from outside the submenu that holds it.
            const holder = this.$el.parentElement?.closest('[data-submenu]');
            if (holder) window.Alpine.$data(holder).show();
            this.open = true;
            this.openedAt = Date.now();
            this.syncTrigger();
            // Closes the submenus open beside this one.
            this.$dispatch('ir-submenu-opened', { el: this.$el });
            this.$nextTick(() => this.startPositioning());
        }
        if (focus) afterShown(() => this.$focus.within(this.ownItems()).getFirst()?.focus());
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

    // A mouse opens a submenu beside its menu by resting on the trigger and
    // closes it by leaving. One that replaces its menu on a narrow screen
    // ignores the pointer, as the menu does: a click opens it, and its back
    // row, a key, an item or the menu closing closes it.
    followsPointer(event) {
        return event.pointerType === 'mouse' && !this.drill && !window.matchMedia(DRILL_MEDIA).matches;
    },

    // The wrapper holds the panel, so the pointer stays "in" while it moves
    // from the trigger to the panel; crossing another item on the way only
    // starts the close delay.
    pointerEnter(event) {
        if (!this.followsPointer(event)) return;
        if (this.open) this.clearTimer();
        else this.later(OPEN_DELAY, () => this.show());
    },

    pointerLeave(event) {
        if (!this.followsPointer(event)) return;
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
        // the ones it handles. Escape closes one level, back to the item that
        // opened it, as the arrow does.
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
        const reference = this.drill ? this.parentPanel() : this.trigger();
        if (!reference) return;
        if (this.drill) reference.setAttribute('data-submenu-covered', '');
        const rtl = this.isRtl();
        const options = this.drill
            ? { middleware: [coverReference] }
            : {
                placement: rtl ? 'left-start' : 'right-start',
                middleware: [
                    // Line the first item up with the trigger.
                    offset({ mainAxis: 6, crossAxis: -5 }),
                    flip({ fallbackPlacements: [rtl ? 'right-start' : 'left-start'], padding: 8 }),
                    shift({ padding: 8 }),
                ],
            };

        // computePosition gives coordinates in the panel's containing block:
        // the window, or the menu's root while it animates in or out, as the
        // transition's transform makes it contain fixed elements.
        const place = async () => {
            if (!this.open) return;
            // The layout width, which a transform doesn't scale.
            panel.style.width = this.drill ? `${reference.offsetWidth}px` : '';
            const { x, y } = await computePosition(reference, panel, { strategy: 'fixed', ...options });
            if (!this.open) return;
            panel.style.left = `${x}px`;
            panel.style.top = `${y}px`;
        };
        // The containing block changes when the transition adds or removes the
        // root's classes, though the reference doesn't move, so place the
        // panel again then. A drilled panel also follows the menu it covers
        // every frame.
        const root = this.$el.closest('.ir-menu-popover');
        const rootClasses = root ? new MutationObserver(place) : null;
        rootClasses?.observe(root, { attributes: true, attributeFilter: ['class'] });
        const stopAutoUpdate = autoUpdate(reference, panel, place, { animationFrame: this.drill });
        this.stopPositioning = () => {
            stopAutoUpdate();
            rootClasses?.disconnect();
        };
    },

    destroy() {
        this.hide();
    },
});
