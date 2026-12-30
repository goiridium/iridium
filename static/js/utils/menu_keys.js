// Keys for an open action menu: the user menu or a table row's menu. The menu
// is moved to the end of the page, away from its trigger, so Tab alone never
// reaches it. A key that opens the menu focuses an item; the arrow keys, Home
// and End move between the menu's own items (a submenu moves between its
// own); Tab leaves the menu as if it sat right after its trigger. A menu that
// closes with focus inside it, by Escape or by an item, gives focus back to
// its trigger.

const FOCUSABLE = [
    'a[href]',
    'button:not([disabled])',
    'input:not([disabled]):not([type="hidden"])',
    'select:not([disabled])',
    'textarea:not([disabled])',
    '[tabindex]:not([tabindex="-1"])',
].join(',');

// A menu mounts hidden and shows on a later frame, after its enter
// transition starts; its items can take focus from then.
const SHOW_FRAMES = 30;

function nextFrame(callback) {
    if (typeof requestAnimationFrame === 'function') requestAnimationFrame(callback);
    else setTimeout(callback, 16);
}

// menuItems lists a menu's own items, without those of its submenus.
export function menuItems(menu) {
    return Array.from(menu?.querySelectorAll?.('.ir-menu-item') ?? [])
        .filter(item => !item.closest('[data-submenu-panel]') && !item.disabled && item.getClientRects().length > 0);
}

// menuTrigger is the control in a menu's anchor that opens the menu.
export function menuTrigger(anchor) {
    if (!anchor) return null;
    if (anchor.matches?.(FOCUSABLE)) return anchor;
    return anchor.querySelector?.(FOCUSABLE) ?? null;
}

// focusMenuItem focuses a menu's first or last item once the menu shows, or
// clicks a submenu's trigger, whose first item then takes the focus.
// stillOpen says whether the menu is still open from the same request.
export function focusMenuItem(getMenu, which, stillOpen) {
    let framesLeft = SHOW_FRAMES;
    const attempt = () => {
        if (!stillOpen()) return;
        const items = menuItems(getMenu());
        if (items.length > 0) {
            if (which === 'first') items[0].focus();
            else if (which === 'last') items[items.length - 1].focus();
            else which.click();
        } else if (framesLeft-- > 0) {
            nextFrame(attempt);
        }
    };
    nextFrame(attempt);
}

// openingKey is the item a key pressed on a menu's trigger opens the menu at:
// the down arrow the first, the up arrow the last.
export function openingKey(event) {
    if (event.key === 'ArrowDown') return 'first';
    if (event.key === 'ArrowUp') return 'last';
    return '';
}

// handleMenuKeydown handles a key pressed in an open menu. leave closes the
// menu without moving focus; trigger is the control that opened it.
export function handleMenuKeydown(event, menu, trigger, leave) {
    if (event.key === 'Tab') {
        event.preventDefault();
        leave();
        if (event.shiftKey) trigger?.focus();
        else focusAfter(trigger);
        return;
    }
    const items = menuItems(menu);
    if (items.length === 0) return;
    const index = items.indexOf(event.target?.closest?.('.ir-menu-item'));
    const last = items.length - 1;
    const moves = {
        ArrowDown: () => items[index < 0 ? 0 : (index + 1) % items.length],
        ArrowUp: () => items[index < 0 ? last : (index + last) % items.length],
        Home: () => items[0],
        End: () => items[last],
    };
    if (!moves[event.key]) return;
    event.preventDefault();
    moves[event.key]().focus();
}

// focusAfter focuses the control that follows the trigger in the page, where
// Tab would have gone from it. Menus are left out: the one closing is still
// in the page while it fades.
function focusAfter(trigger) {
    if (!trigger) return;
    const focusable = Array.from(document.querySelectorAll(FOCUSABLE))
        .filter(el => el === trigger || (el.getClientRects().length > 0
            && !el.closest('[aria-hidden="true"], [inert], .ir-menu-popover')));
    const index = focusable.indexOf(trigger);
    const next = index < 0 ? null : focusable[index + 1];
    (next ?? trigger).focus();
}
