import { autoUpdate, computePosition, flip, offset, shift } from '@floating-ui/dom';

// Submenus of an action menu (MenuItems in view/core/field/layout/menu.templ).
//
// The server renders each submenu's panel hidden after its trigger. The
// menu's panel scrolls, so a panel inside it would be clipped: when the menu
// opens, createSubmenus moves every submenu panel to the menu's root element,
// which keeps it inside the menu for click-away, htmx events and the pointer
// distance check. The moved panels carry no Alpine directives, so a click on
// one of their items is passed to the menu through onItemClick.
//
// Wide screens show a submenu beside its trigger, on the right or, where
// that doesn't fit, the left. Narrow screens show it in place of the menu
// it opens from, with a row to go back.

const OPEN_DELAY = 80;
const CLOSE_DELAY = 250;
const DRILL_MEDIA = '(max-width: 639px)';
const PANEL_SELECTOR = '[data-submenu-panel]';
const TRIGGER_SELECTOR = '[data-submenu-trigger]';
const ITEM_SELECTOR = '.ir-menu-item';

// A trigger's panel, remembered once moved: the menu's root is kept when the
// menu reopens before its leave transition ends.
const panelOfTrigger = new WeakMap();
let nextMenuNumber = 0;

export function usesDrillIn() {
    return Boolean(window.matchMedia?.(DRILL_MEDIA).matches);
}

export function createSubmenus(root, { onItemClick = () => {} } = {}) {
    if (!root?.querySelectorAll) return null;

    const menuNumber = ++nextMenuNumber;
    const entries = [];
    const entryByTrigger = new Map();
    const entryByPanel = new Map();
    // Open submenus, outermost first.
    const stack = [];
    let timer = null;

    for (const trigger of root.querySelectorAll(TRIGGER_SELECTOR)) {
        const wrapper = trigger.closest('[data-submenu]');
        const panel = panelOfTrigger.get(trigger) ?? wrapper?.querySelector(`:scope > ${PANEL_SELECTOR}`);
        if (!panel) continue;
        panelOfTrigger.set(trigger, panel);
        const entry = { trigger, panel, parentPanel: wrapper.parentElement?.closest(PANEL_SELECTOR) ?? null, stopPositioning: null };
        entries.push(entry);
        entryByTrigger.set(trigger, entry);
        entryByPanel.set(panel, entry);
    }
    if (entries.length === 0) return null;

    entries.forEach((entry, index) => {
        if (!entry.panel.id) entry.panel.id = `ir-submenu-${menuNumber}-${index}`;
        entry.trigger.setAttribute('aria-controls', entry.panel.id);
        if (entry.panel.parentElement !== root) root.appendChild(entry.panel);
    });

    const rootPanel = () => root.querySelector('.ir-menu-panel');
    const panelOf = element => element?.closest?.(`${PANEL_SELECTOR}, .ir-menu-panel`) ?? null;
    const isOpen = entry => stack.includes(entry);
    // The open submenu shown from panel, if any.
    const openChildOf = panel => stack.find(entry => (entry.parentPanel ?? rootPanel()) === panel) ?? null;

    const clearTimer = () => {
        if (timer === null) return;
        clearTimeout(timer);
        timer = null;
    };
    const later = (delay, fn) => {
        clearTimer();
        timer = setTimeout(() => {
            timer = null;
            fn();
        }, delay);
    };

    const items = panel => Array.from(panel?.querySelectorAll?.(ITEM_SELECTOR) ?? []).filter(item =>
        panelOf(item) === panel && !item.disabled && !item.hasAttribute('data-disabled') && item.getClientRects().length > 0);

    const focusFirstItem = panel => {
        const first = items(panel).find(item => !item.hasAttribute('data-submenu-back')) ?? items(panel)[0];
        first?.focus();
    };

    // Place a panel's top left corner at viewport x, y. The menu's root can
    // be the containing block of a fixed panel (during its open transition
    // it has a transform), so check where the panel landed and correct.
    function placeAt(panel, x, y) {
        panel.style.left = `${x}px`;
        panel.style.top = `${y}px`;
        const rect = panel.getBoundingClientRect();
        if (Math.abs(rect.left - x) > 0.5) panel.style.left = `${2 * x - rect.left}px`;
        if (Math.abs(rect.top - y) > 0.5) panel.style.top = `${2 * y - rect.top}px`;
    }

    async function position(entry) {
        if (!isOpen(entry) || entry.panel.hasAttribute('data-drill')) return;
        // A submenu opens toward the end of the line: right, or left in a
        // right-to-left page.
        const rtl = getComputedStyle(entry.trigger).direction === 'rtl';
        const { x, y } = await computePosition(entry.trigger, entry.panel, {
            placement: rtl ? 'left-start' : 'right-start',
            strategy: 'fixed',
            middleware: [
                // Line the first item up with the trigger: the panel's
                // padding and border sit above it.
                offset({ mainAxis: 6, crossAxis: -5 }),
                flip({ fallbackPlacements: [rtl ? 'right-start' : 'left-start'], padding: 8 }),
                shift({ padding: 8 }),
            ],
        });
        if (!isOpen(entry)) return;
        placeAt(entry.panel, x, y);
    }

    function placeOver(entry, cover) {
        const rect = cover.getBoundingClientRect();
        entry.panel.style.width = `${rect.width}px`;
        placeAt(entry.panel, rect.left, rect.top);
    }

    function close(entry) {
        const index = stack.indexOf(entry);
        if (index === -1) return;
        // Close the submenus opened from this one first.
        for (const inner of stack.splice(index).reverse()) {
            inner.stopPositioning?.();
            inner.stopPositioning = null;
            inner.panel.hidden = true;
            inner.panel.removeAttribute('data-open');
            inner.panel.removeAttribute('data-drill');
            inner.panel.style.width = '';
            inner.trigger.setAttribute('aria-expanded', 'false');
            inner.trigger.removeAttribute('data-open');
            (inner.parentPanel ?? rootPanel())?.removeAttribute('data-submenu-covered');
        }
    }

    function open(entry, { focus = false } = {}) {
        if (entry.trigger.disabled) return;
        if (isOpen(entry)) {
            const child = openChildOf(entry.panel);
            if (child) close(child);
            if (focus) focusFirstItem(entry.panel);
            return;
        }
        const from = entry.parentPanel ?? rootPanel();
        const sibling = openChildOf(from);
        if (sibling) close(sibling);

        stack.push(entry);
        entry.trigger.setAttribute('aria-expanded', 'true');
        entry.trigger.setAttribute('data-open', '');
        entry.panel.hidden = false;
        entry.panel.setAttribute('data-open', '');

        if (usesDrillIn() && from) {
            entry.panel.setAttribute('data-drill', '');
            from.setAttribute('data-submenu-covered', '');
            // Follow the menu it covers every frame: it may still be scaling
            // in, or move as the page scrolls.
            entry.stopPositioning = autoUpdate(from, entry.panel, () => placeOver(entry, from), { animationFrame: true });
        } else {
            position(entry);
            entry.stopPositioning = autoUpdate(entry.trigger, entry.panel, () => position(entry));
        }
        if (focus) focusFirstItem(entry.panel);
    }

    function closeAll() {
        clearTimer();
        if (stack.length > 0) close(stack[0]);
    }

    const onClick = event => {
        const target = event.target;
        const trigger = target?.closest?.(TRIGGER_SELECTOR);
        const entry = trigger && entryByTrigger.get(trigger);
        if (entry) {
            event.preventDefault();
            clearTimer();
            // A click on the trigger of an open submenu closes it, except
            // when the pointer has just opened it on the way to clicking.
            const keyboard = event.detail === 0;
            if (isOpen(entry) && (keyboard || usesDrillIn() || entry.openedAt === undefined || Date.now() - entry.openedAt > 400)) {
                if (keyboard) open(entry, { focus: true });
                else close(entry);
                return;
            }
            entry.openedAt = Date.now();
            open(entry, { focus: keyboard });
            return;
        }

        const back = target?.closest?.('[data-submenu-back]');
        if (back) {
            event.preventDefault();
            const owner = entryByPanel.get(back.closest(PANEL_SELECTOR));
            if (owner) {
                close(owner);
                owner.trigger.focus();
            }
            return;
        }

        if (target?.closest?.(PANEL_SELECTOR) && target.closest('.ir-menu-submenu')) onItemClick(event);
    };

    const onPointerOver = event => {
        if (event.pointerType && event.pointerType !== 'mouse') return;
        if (usesDrillIn()) return;
        const target = event.target;
        const trigger = target?.closest?.(TRIGGER_SELECTOR);
        const entry = trigger && entryByTrigger.get(trigger);
        if (entry) {
            if (isOpen(entry)) {
                clearTimer();
                const child = openChildOf(entry.panel);
                if (child) later(CLOSE_DELAY, () => close(child));
                return;
            }
            later(OPEN_DELAY, () => {
                entry.openedAt = Date.now();
                open(entry);
            });
            return;
        }
        const panel = panelOf(target);
        if (!panel) return;
        clearTimer();
        // Over another item of a menu with a submenu open: close it, after a
        // moment, so a pointer crossing an item on its way into the submenu
        // doesn't close it.
        const child = openChildOf(panel);
        if (child) later(CLOSE_DELAY, () => close(child));
    };

    const onKeyDown = event => {
        const target = event.target;
        const panel = panelOf(target);
        if (!panel) return;
        const trigger = target.closest?.(TRIGGER_SELECTOR);
        const entry = trigger && entryByTrigger.get(trigger);
        const owner = entryByPanel.get(panel);
        const rtl = getComputedStyle(panel).direction === 'rtl';
        const openKey = rtl ? 'ArrowLeft' : 'ArrowRight';
        const closeKey = rtl ? 'ArrowRight' : 'ArrowLeft';

        if (event.key === openKey && entry) {
            event.preventDefault();
            open(entry, { focus: true });
            return;
        }
        if ((event.key === closeKey || event.key === 'Escape') && owner) {
            event.preventDefault();
            event.stopPropagation();
            close(owner);
            owner.trigger.focus();
            return;
        }
        if (['ArrowDown', 'ArrowUp', 'Home', 'End'].includes(event.key)) {
            const list = items(panel);
            if (list.length === 0) return;
            event.preventDefault();
            const index = list.indexOf(target.closest(ITEM_SELECTOR));
            let next = 0;
            if (event.key === 'End') next = list.length - 1;
            else if (event.key === 'ArrowDown') next = index === -1 ? 0 : (index + 1) % list.length;
            else if (event.key === 'ArrowUp') next = index === -1 ? list.length - 1 : (index - 1 + list.length) % list.length;
            list[next].focus();
        }
    };

    root.addEventListener('click', onClick);
    root.addEventListener('pointerover', onPointerOver);
    root.addEventListener('keydown', onKeyDown);

    return {
        closeAll,
        hasOpen: () => stack.length > 0,
        openPanels: () => stack.map(entry => entry.panel),
        destroy() {
            closeAll();
            root.removeEventListener('click', onClick);
            root.removeEventListener('pointerover', onPointerOver);
            root.removeEventListener('keydown', onKeyDown);
        },
    };
}
