export const POPOVER_OPENED_EVENT = 'iridium:popover-opened';
export const POPOVER_CLOSE_ALL_EVENT = 'iridium:popover-close-all';
export const CONFIRMATION_CANCELLED_EVENT = 'iridium:confirmation-cancelled';

let globalCloseEventsRegistered = false;

export function createPopoverPointerDistanceCloser({
    getAnchor,
    getPopover,
    isOpen,
    close,
    shouldIgnore = () => false,
    closeImmediately = () => false,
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
        pointerMoveHandler = (event) => {
            if (event.pointerType && event.pointerType !== 'mouse') return;
            if (!isOpen()) {
                stop();
                return;
            }
            if (shouldIgnore(event)) return;
            if (closeImmediately(event)) {
                close();
                stop();
                return;
            }

            const anchor = getAnchor();
            const popover = getPopover();
            if (containsTarget(anchor, event.target) || containsTarget(popover, event.target)) return;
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

export function closeAllPopovers(reason = 'global', exceptId = '', detail = {}) {
    window.dispatchEvent(new CustomEvent(POPOVER_CLOSE_ALL_EVENT, {
        detail: { ...detail, reason, exceptId },
    }));
}

export function isDifferentPopover(event, id) {
    const detail = event.detail || {};
    const eventId = detail.exceptId || detail.id || '';
    return eventId !== id;
}

export function registerGlobalPopoverCloseEvents() {
    if (globalCloseEventsRegistered) return;
    globalCloseEventsRegistered = true;

    window.addEventListener('keydown', (event) => {
        if (event.key === 'Escape') {
            closeAllPopovers('escape');
        }
    }, true);
}
