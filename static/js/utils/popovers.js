export const POPOVER_OPENED_EVENT = 'iridium:popover-opened';
export const POPOVER_CLOSE_ALL_EVENT = 'iridium:popover-close-all';
export const CONFIRMATION_CANCELLED_EVENT = 'iridium:confirmation-cancelled';

let globalCloseEventsRegistered = false;

// createPopoverPointerDistanceCloser closes a popover once the mouse has gone
// some way from it and its anchor. A mouse that has been on neither since the
// popover opened, as when a key opened it, leaves it open.
export function createPopoverPointerDistanceCloser({
    getAnchor,
    getPopover,
    isOpen,
    close,
    shouldIgnore = () => false,
    distance = 96,
}) {
    let pointerMoveHandler = null;

    const containsTarget = (element, target) => Boolean(element && target && element.contains?.(target));
    const isPointerNear = (event, element) => {
        if (!element?.getBoundingClientRect) return false;
        const rect = element.getBoundingClientRect();
        return event.clientX >= rect.left - distance
            && event.clientX <= rect.right + distance
            && event.clientY >= rect.top - distance
            && event.clientY <= rect.bottom + distance;
    };

    const stop = () => {
        if (!pointerMoveHandler) return;
        window.removeEventListener('pointermove', pointerMoveHandler);
        pointerMoveHandler = null;
    };

    const start = () => {
        stop();
        let entered = [getAnchor(), getPopover()].some(element => element?.matches?.(':hover'));
        pointerMoveHandler = (event) => {
            if (event.pointerType && event.pointerType !== 'mouse') return;
            if (!isOpen()) {
                stop();
                return;
            }
            if (shouldIgnore(event)) return;

            const anchor = getAnchor();
            const popover = getPopover();
            if (containsTarget(anchor, event.target) || containsTarget(popover, event.target)) {
                entered = true;
                return;
            }
            if (!entered) return;
            // A field's tooltip opens in the document body, and the pointer
            // may be over it, far from the popover it was shown from.
            if (event.target?.closest?.('.ir-tooltip')) return;
            if (isPointerNear(event, anchor) || isPointerNear(event, popover)) return;
            // An open submenu sits outside its menu's rectangle.
            const submenus = popover?.querySelectorAll?.('[data-submenu-panel][data-open]') ?? [];
            if (Array.from(submenus).some(panel => isPointerNear(event, panel))) return;

            close();
            stop();
        };
        window.addEventListener('pointermove', pointerMoveHandler, { passive: true });
    };

    return { start, stop };
}

export function announcePopoverOpen(detail = {}) {
    closeAllPopovers('popover-opened', detail.id, detail);
    window.dispatchEvent(new CustomEvent(POPOVER_OPENED_EVENT, { detail }));
}

// closeAllPopovers closes every open popup but the one with the id exceptId.
// Each one that closes marks the event used, so it returns whether any did.
export function closeAllPopovers(reason = 'global', exceptId = '', detail = {}) {
    return !window.dispatchEvent(new CustomEvent(POPOVER_CLOSE_ALL_EVENT, {
        cancelable: true,
        detail: { ...detail, reason, exceptId },
    }));
}

// Swap styles that add content beside what a target holds, and replace none
// of it.
const insertingSwaps = new Set(['beforebegin', 'afterbegin', 'beforeend', 'afterend', 'none']);

// swapReplacesAny reports whether an htmx swap replaces any of the given
// elements, such as a menu's trigger or its popover. Swaps elsewhere, like a
// live widget's poll or the notification bell's count, don't, and neither do
// swaps that only add content, like the rows an infinite table loads beside
// the row whose menu is open. A swap whose targets can't be read counts as
// replacing them.
export function swapReplacesAny(event, elements) {
    const detail = event?.detail ?? {};
    const tasks = (detail.tasks ?? []).filter(task => !insertingSwaps.has(task?.swapSpec?.style));
    if (detail.tasks?.length > 0 && tasks.length === 0) return false;
    const targets = tasks.map(task => task?.target).filter(Boolean);
    if (targets.length === 0 && detail.ctx?.target) targets.push(detail.ctx.target);
    if (targets.length === 0) return true;
    const kept = elements.filter(Boolean);
    return targets.some(target => typeof target.contains !== 'function' ||
        kept.some(element => target.contains(element)));
}

export function isDifferentPopover(event, id) {
    const detail = event.detail || {};
    const eventId = detail.exceptId || detail.id || '';
    return eventId !== id;
}

export function registerGlobalPopoverCloseEvents() {
    if (globalCloseEventsRegistered) return;
    globalCloseEventsRegistered = true;

    // Escape closes what is open over the page, or over a modal, and is marked
    // used, so the modal stays open until the next one.
    window.addEventListener('keydown', (event) => {
        if (event.key !== 'Escape') return;
        // A submenu closes itself, back to the item that opened it.
        const used = Boolean(event.target?.closest?.('[data-submenu-panel]')) || closeAllPopovers('escape');
        // The browser wouldn't cancel a confirmation for a used key, and a
        // menu may be open behind one.
        if (used && !document.querySelector('[data-iridium-dialog][open]')) event.preventDefault();
    }, true);
}
