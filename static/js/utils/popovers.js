export const POPOVER_OPENED_EVENT = 'iridium:popover-opened';
export const POPOVER_CLOSE_ALL_EVENT = 'iridium:popover-close-all';
export const CONFIRMATION_CANCELLED_EVENT = 'iridium:confirmation-cancelled';

let globalCloseEventsRegistered = false;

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
