// utils/drawer_swipe.js
//
// Horizontal swipes on a phone, starting anywhere on the page: one toward the
// navigation drawer's far side opens the drawer, and one back closes it; one
// the other way opens the notification centre, when the panel has one. With
// the notification centre open, a swipe back toward its edge closes it,
// unless it starts on a notification, which has swipes of its own.
//
// A touch that starts on something with its own sideways gesture is left to
// it: anything that scrolls sideways (a wide table), a form control, editable
// text, a toast (a swipe dismisses it), or an element marked data-no-swipe. The screen's very edge belongs to
// the browser's back gesture (iOS Safari, Android's gesture navigation), which
// a page cannot cancel.

export const DRAWER_SWIPE_MIN_DISTANCE = 60;
export const DRAWER_SWIPE_MAX_MS = 700;

// The action a finished swipe asks for: 'open', 'close', 'notifications',
// 'close-notifications' or null. `start` and `end` are {x, y, t}; `open` is
// whether the drawer was open when the touch began, `notifications` whether a
// swipe may open the notification centre, `notificationsOpen` whether it was
// open, and `rtl` puts the drawer on the right.
export function drawerSwipeAction(start, end, { open, rtl = false, notifications = false, notificationsOpen = false } = {}) {
    if (!start || !end) return null;
    const dx = (end.x - start.x) * (rtl ? -1 : 1);
    const dy = Math.abs(end.y - start.y);
    if (end.t - start.t > DRAWER_SWIPE_MAX_MS) return null;
    if (Math.abs(dx) < DRAWER_SWIPE_MIN_DISTANCE) return null;
    // Mostly sideways: a scroll that drifts is not a swipe.
    if (dy > Math.abs(dx) * 0.5) return null;
    if (notificationsOpen) return dx > 0 ? 'close-notifications' : null;
    if (open) return dx < 0 ? 'close' : null;
    if (dx > 0) return 'open';
    return notifications ? 'notifications' : null;
}

const OWN_GESTURE = 'input, textarea, select, [contenteditable=""], [contenteditable="true"], .ir-toast-item, [data-no-swipe]';

// Whether the touch began on something with a sideways gesture of its own.
export function hasOwnSidewaysGesture(target) {
    for (let el = target; el && el.nodeType === 1; el = el.parentElement) {
        if (el.matches?.(OWN_GESTURE)) return true;
        if (el.scrollWidth > el.clientWidth + 1 && scrollsSideways(el)) return true;
    }
    return false;
}

function scrollsSideways(el) {
    const style = globalThis.getComputedStyle?.(el);
    if (!style) return true;
    return style.overflowX === 'auto' || style.overflowX === 'scroll';
}
