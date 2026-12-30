import { createPressOrigin } from '../utils/press_origin.js';

export default () => ({
    slideOverOpen: false,
    _pressOrigin: null,
    _returnFocus: null,

    init() {
        this._pressOrigin = createPressOrigin();
        this._pressOrigin.start();
    },

    destroy() {
        this._pressOrigin?.stop();
        this._pressOrigin = null;
    },

    openPanel() {
        if (this.slideOverOpen) return;
        const active = document.activeElement;
        this._returnFocus = active && active !== document.body ? active : null;
        this.slideOverOpen = true;
        this.$nextTick(() => {
            document.body.dispatchEvent(new CustomEvent('persisted-notifications-opened', { bubbles: true }));
            // Focus moves into the dialog without scrolling. x-trap's own
            // first focus (off: .noautofocus) scrolled the frame to bring a
            // header button into view while the panel was still sliding in
            // from off its edge, and the frame snapped back when it landed.
            this.$refs?.panel?.focus?.({ preventScroll: true });
        });
    },

    // Focus goes back to what had it before the panel opened, without
    // scrolling to it. x-trap's own return (off: .noreturn) scrolls, and after
    // a page navigation that is the page's title, so a panel opened by a swipe
    // halfway down a page sent the page back to the top when it closed.
    closePanel() {
        if (!this.slideOverOpen) return;
        this.slideOverOpen = false;
        const target = this._returnFocus;
        this._returnFocus = null;
        if (!target) return;
        const restore = () => {
            if (target.isConnected) target.focus?.({ preventScroll: true });
        };
        if (this.$nextTick) this.$nextTick(restore);
        else restore();
    },

    // Only a press that began outside the panel closes it: one that began
    // inside and was released past its edge was a drag, such as a text
    // selection.
    handleClickOutside() {
        if (this._pressOrigin?.target()?.closest?.('#ir-persisted-notifications-panel')) return;
        this.closePanel();
    },

    handleEscape(event) {
        if (!this.slideOverOpen) return;
        event.preventDefault();
        event.stopImmediatePropagation();
        this.closePanel();
    },
});

const swipeTransitionMs = 180;
const swipeCollapseMs = 200;

function reducedMotion() {
    return !!window.matchMedia?.('(prefers-reduced-motion: reduce)').matches;
}

export const persistedNotificationItem = () => ({
    swipePointerId: null,
    swipeStartX: 0,
    swipeStartY: 0,
    swipeDeltaX: 0,
    swipeAxis: '',
    swipePending: false,

    startSwipe(event) {
        if (!this.canSwipe(event)) return;

        this.swipePointerId = event.pointerId;
        this.swipeStartX = event.clientX;
        this.swipeStartY = event.clientY;
        this.swipeDeltaX = 0;
        this.swipeAxis = '';
        this.swipeContent()?.style.removeProperty('transition');
    },

    trackSwipe(event) {
        if (event.pointerId !== this.swipePointerId) return;

        const deltaX = event.clientX - this.swipeStartX;
        const deltaY = event.clientY - this.swipeStartY;
        if (!this.swipeAxis && Math.max(Math.abs(deltaX), Math.abs(deltaY)) >= 8) {
            this.swipeAxis = Math.abs(deltaX) > Math.abs(deltaY) * 1.15 ? 'horizontal' : 'vertical';
            if (this.swipeAxis === 'horizontal') {
                this.captureSwipePointer(event);
            }
        }
        if (this.swipeAxis !== 'horizontal') return;

        event.preventDefault();
        const content = this.swipeContent();
        if (!content) return;

        const width = Math.max(content.offsetWidth || 1, 1);
        const limit = Math.min(144, width * 0.45);
        this.swipeDeltaX = Math.max(-limit, Math.min(limit, deltaX));
        content.style.transform = `translateX(${this.swipeDeltaX}px)`;
        this.setSwipeState(this.swipeDeltaX, width);
    },

    finishSwipe(event) {
        if (event.pointerId !== this.swipePointerId) return;

        const content = this.swipeContent();
        const width = Math.max(content?.offsetWidth || 1, 1);
        const threshold = Math.min(72, width * 0.2);
        const direction = this.swipeDeltaX < 0 ? 'left' : 'right';
        const shouldAct = this.swipeAxis === 'horizontal'
            && Math.abs(this.swipeDeltaX) >= threshold
            && (direction === 'left' || this.swipeItem().dataset.read === 'false');

        this.resetSwipeTracking();
        if (!shouldAct) {
            this.restoreSwipePosition(content);
            return;
        }

        this.commitSwipe(direction, content, width);
    },

    cancelSwipe(event) {
        if (event.pointerId !== this.swipePointerId) return;

        const content = this.swipeContent();
        this.resetSwipeTracking();
        this.restoreSwipePosition(content);
    },

    finishSwipeRequest(event) {
        if (!this.swipePending) return;
        const status = event.detail?.ctx?.response?.status || 0;
        if (status >= 200 && status < 400) {
            // A read one stays in the list and can be swiped again.
            if (this.swipeItem().dataset.swipePending === 'right') {
                this.swipePending = false;
                delete this.swipeItem().dataset.swipePending;
            }
            return;
        }

        this.swipePending = false;
        this.restoreSwipePosition(this.swipeContent());
    },

    // The <li> the component sits on. Not $el: the swipe handlers are on the
    // content inside it, and there $el is that content, so the state the
    // CSS reads (and data-read) would be looked for on the wrong element.
    swipeItem() {
        return this.$root;
    },

    canSwipe(event) {
        if (this.swipePending || event.pointerType === 'mouse') return false;
        if (!window.matchMedia?.('(max-width: 767px)').matches) return false;
        return !event.target?.closest?.('button, a, input, select, textarea');
    },

    captureSwipePointer(event) {
        try {
            this.swipeContent()?.setPointerCapture?.(event.pointerId);
        } catch {
            // The gesture can still complete if the pointer ended before capture.
        }
    },

    // A cleared notification slides out, then folds its height away, and only
    // then is the delete sent: the list reloads after it, and by then there is
    // nothing left to jump. A read one glides back while its request runs, as
    // it stays in the list.
    commitSwipe(direction, content, width) {
        // The buttons are found by what they do, not by their translated label.
        const actionName = direction === 'left' ? 'clear' : 'mark-read';
        const item = this.swipeItem();
        const action = item.querySelector(`button[data-notification-action="${actionName}"]`);
        if (!action) {
            this.restoreSwipePosition(content);
            return;
        }

        this.swipePending = true;
        item.dataset.swipePending = direction;
        if (direction === 'right') {
            action.click();
            this.restoreSwipePosition(content, { keepPending: true });
            return;
        }

        const slideMs = reducedMotion() ? 0 : swipeTransitionMs;
        const collapseMs = reducedMotion() ? 0 : swipeCollapseMs;
        content.style.transition = `transform ${slideMs}ms ease-out`;
        content.style.transform = `translateX(-${width}px)`;
        window.setTimeout(() => {
            if (!this.swipePending) return;
            item.style.height = `${item.offsetHeight}px`;
            void item.offsetHeight;
            item.style.transition = `height ${collapseMs}ms ease-in-out, opacity ${collapseMs}ms ease-in`;
            item.style.height = '0px';
            item.style.opacity = '0';
            window.setTimeout(() => {
                if (this.swipePending) action.click();
            }, collapseMs);
        }, slideMs);
    },

    setSwipeState(deltaX, width) {
        const direction = deltaX < 0 ? 'left' : 'right';
        const threshold = Math.min(72, width * 0.2);
        this.swipeItem().dataset.swipeDirection = direction;
        this.swipeItem().dataset.swipeReady = String(
            Math.abs(deltaX) >= threshold
            && (direction === 'left' || this.swipeItem().dataset.read === 'false'),
        );
    },

    resetSwipeTracking() {
        this.swipePointerId = null;
        this.swipeDeltaX = 0;
        this.swipeAxis = '';
    },

    restoreSwipePosition(content, { keepPending = false } = {}) {
        const item = this.swipeItem();
        if (!keepPending) {
            this.swipePending = false;
            delete item.dataset.swipePending;
        }
        // Unfold a row whose delete failed.
        if (item.style?.height) {
            item.style.transition = `height ${swipeCollapseMs}ms ease-out, opacity ${swipeCollapseMs}ms ease-out`;
            item.style.height = `${item.scrollHeight}px`;
            item.style.opacity = '';
            window.setTimeout(() => {
                item.style.removeProperty?.('height');
                item.style.removeProperty?.('transition');
            }, swipeCollapseMs);
        }
        delete this.swipeItem().dataset.swipeDirection;
        delete this.swipeItem().dataset.swipeReady;
        if (!content) return;

        content.style.transition = `transform ${swipeTransitionMs}ms ease-out`;
        content.style.transform = '';
        window.setTimeout(() => {
            content.style.removeProperty('transition');
        }, swipeTransitionMs);
    },

    swipeContent() {
        return this.$refs?.swipeContent || null;
    },
});
