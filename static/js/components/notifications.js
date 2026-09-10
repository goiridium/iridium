import { motionDuration, motionIsDisabled } from '../utils/motion.js';

const COLLAPSED_PREVIEW_COUNT = 3;
const COLLAPSED_SCALE_STEP = 0.06;
const COLLAPSED_OFFSET = 16;
const STACK_ANIMATION_DURATION = 420;
const STACK_ANIMATION_STAGGER = 18;
const TOAST_EXIT_DURATION = 220;
const SPRING_EASING = 'cubic-bezier(0.22, 1, 0.36, 1)';
// Toasts further than this many pixels beyond the viewport are snapped into
// place instead of animated. With an unbounded stack, only the handful of
// toasts the user can actually see get a FLIP animation/transition — keeping
// the compositor from juggling hundreds of off-screen layers at once.
const REFLOW_CULL_PADDING = 80;

export default () => ({
    toasts: [],
    toastsHovered: false,
    expanded: false,
    layout: 'default',
    position: 'top-center',
    toastTimers: new Map(),
    // Coalesces positionToasts so a burst of inserts/removals in one frame only
    // re-positions the stack once instead of stacking up several heavy passes.
    positionScheduled: false,

    init() {
        if(this.layout === 'expanded'){
            this.expanded = true;
        }

        this.stackToasts();

        this.$watch('toastsHovered', (value) => {
            if(this.layout === 'default'){
                this.setExpanded(value);
            }
        });
    },

    get positionClass() {
        const map = {
            'top-right':     'right-0 top-0 sm:mt-6 sm:mr-6',
            'top-left':      'left-0 top-0 sm:mt-6 sm:ml-6',
            'top-center':    'left-1/2 -translate-x-1/2 top-0 sm:mt-6',
            'top':           'left-1/2 -translate-x-1/2 top-0 sm:mt-6',
            'bottom-right':  'right-0 bottom-0 sm:mr-6 sm:mb-6',
            'bottom-left':   'left-0 bottom-0 sm:ml-6 sm:mb-6',
            'bottom-center': 'left-1/2 -translate-x-1/2 bottom-0 sm:mb-6',
            'bottom':        'left-1/2 -translate-x-1/2 bottom-0 sm:mb-6',
        };
        return map[this.position] || '';
    },

    get stackingAttr() {
        return this.expanded ? 'expanded' : 'default';
    },

    get hasActiveToasts() {
        return this.toasts.some(toast => !toast.isRemoving);
    },

    setHovered(event) {
        if (event?.pointerType && event.pointerType !== 'mouse') return;
        if (this.toastsHovered) return;
        this.toastsHovered = true;
        this.pauseToastTimers();
    },
    clearHovered(event) {
        if (event?.pointerType && event.pointerType !== 'mouse') return;
        if (!this.toastsHovered) return;
        this.toastsHovered = false;
        this.resumeToastTimers();
    },
    handleSetLayout(event) { this.setLayout(event.detail); },
    handleBurnEvent(event) { this.burnToast(event.detail.id); },
    handleNotify(event) {
        window.dispatchEvent(new CustomEvent('toast-show', { detail: event.detail }));
    },

    initToast(toast) {
        const el = this.$el;
        const isBottom = this.position.includes('bottom');
        const child = el.firstElementChild;

        if (isBottom) {
            child.setAttribute('data-toast-position', 'bottom');
        }

        if (!motionIsDisabled() && child.animate) {
            child.animate([
                {
                    opacity: 0,
                    transform: `translateY(${isBottom ? '100%' : '-100%'}) scale(0.96)`,
                },
                { opacity: 1, transform: 'translateY(0) scale(1)' },
            ], {
                duration: motionDuration(STACK_ANIMATION_DURATION),
                easing: SPRING_EASING,
                fill: 'backwards',
            });
        }

        this.stackToasts();

        this.startToastTimer(toast);
    },

    showToast(event) {
        event.stopPropagation();
        const detail = event.detail
        let newPosition = detail.position || this.position || 'top-right';
        if (detail.position) this.position = newPosition;

        // Capture viewport positions BEFORE the new toast enters the DOM so the
        // FLIP animation (expanded mode only) can interpolate the shift.
        const previousPositions = this.expanded ? this.captureToastPositions() : null;

        const timeout = detail.timeout ?? 5000;
        this.toasts.unshift({
            id: detail.id || 'toast-' + Date.now() + '-' + Math.random().toString(16).slice(2),
            html: detail.html,
            message: detail.message,
            description: detail.description,
            timeout,
            remainingTimeout: timeout,
            dismissable: detail.dismissable !== undefined ? detail.dismissable : true,
            mustBeDismissed: detail.mustBeDismissed || false,
            type: detail.type || 'default',
            padHtml: detail.padHtml !== undefined ? detail.padHtml : true,
            position: newPosition,
        });

        if (this.expanded) {
            // Expanded mode switches between absolute and document flow, so the
            // layout jump must be covered by a FLIP animation.
            this.afterLayout(() => {
                this.positionToasts();
                this.animateToastReflow(previousPositions, true);
            });
        } else {
            // Collapsed stack only changes transform/opacity on absolutely
            // positioned items — the CSS transition on .ir-toast-item drives the
            // motion on the compositor, so we just write the final styles.
            this.stackToasts();
        }
    },

    captureToastPositions() {
        const positions = new Map();

        this.toasts.filter(toast => !toast.isRemoving).forEach(toast => {
            const el = document.getElementById(toast.id);
            if (!el) return;

            const rect = el.getBoundingClientRect();
            positions.set(toast.id, {
                x: rect.x,
                y: rect.y,
                top: rect.top,
                bottom: rect.bottom,
                opacity: el.style.opacity || '1',
            });
        });

        return positions;
    },

    animateToastReflow(previousPositions, stagger = false) {
        if (motionIsDisabled() || !previousPositions?.size) return;

        const activeIndexes = new Map(
            this.toasts
                .filter(toast => !toast.isRemoving)
                .map((toast, index) => [toast.id, index]),
        );

        const viewportH = typeof window !== 'undefined'
            ? window.innerHeight
            : Number.POSITIVE_INFINITY;
        const offscreen = (rect) =>
            rect.bottom < -REFLOW_CULL_PADDING || rect.top > viewportH + REFLOW_CULL_PADDING;

        // First pass: read each toast's current geometry. Doing all layout
        // reads up-front (before any animation writes) avoids interleaving
        // getBoundingClientRect() with WAAPI calls, which would otherwise force
        // a layout recalculation per element.
        const moving = [];
        previousPositions.forEach((previous, id) => {
            const el = document.getElementById(id);
            if (!el || !el.animate) return;

            const current = el.getBoundingClientRect();

            // Snap off-screen toasts instead of animating them. When a stack
            // contains dozens of notifications, expanding only the few the user
            // can see keeps the compositor from running hundreds of concurrent
            // animations for invisible layers.
            if (offscreen(previous) && offscreen(current)) return;

            const deltaX = previous.x - current.x;
            const deltaY = previous.y - current.y;
            const targetTransform = el.style.transform || 'none';
            const targetOpacity = el.style.opacity || '1';
            if (deltaX === 0 && deltaY === 0 && previous.opacity === targetOpacity) return;

            const activeIndex = activeIndexes.get(id) ?? 0;
            const delay = stagger
                ? Math.min(activeIndex * STACK_ANIMATION_STAGGER, 120)
                : 0;

            const translatedTransform = targetTransform === 'none'
                ? `translate(${deltaX}px, ${deltaY}px)`
                : `translate(${deltaX}px, ${deltaY}px) ${targetTransform}`;

            moving.push({ el, previous, translatedTransform, targetTransform, targetOpacity, delay });
        });

        // Second pass: kick off the FLIP animations with no layout reads
        // in between.
        moving.forEach(({ el, previous, translatedTransform, targetTransform, targetOpacity, delay }) => {
            el._irToastReflowAnimation?.cancel();
            // The .ir-toast-item carries a CSS `transition` for the collapsed
            // stack (which has no WAAPI). The instant we run a FLIP the two
            // systems would otherwise both animate the same transform/opacity —
            // doubling compositor work per toast and producing the stutter seen
            // on large expanded stacks. Disable the CSS transition for the
            // duration of the FLIP, then restore it so subsequent collapsed
            // repositioning keeps interpolating.
            el.style.transition = 'none';
            const animation = el.animate([
                {
                    opacity: previous.opacity,
                    transform: translatedTransform,
                },
                { opacity: targetOpacity, transform: targetTransform },
            ], {
                duration: motionDuration(STACK_ANIMATION_DURATION),
                delay,
                easing: SPRING_EASING,
                fill: 'backwards',
            });
            const restoreTransition = () => { el.style.transition = ''; };
            animation.onfinish = restoreTransition;
            animation.oncancel = restoreTransition;
            el._irToastReflowAnimation = animation;
        });
    },

    setExpanded(expanded) {
        if (this.expanded === expanded) return;

        const previousPositions = this.captureToastPositions();
        this.expanded = expanded;
        this.afterLayout(() => {
            this.positionToasts();
            this.animateToastReflow(previousPositions, true);
        });
    },

    afterLayout(callback) {
        this.$nextTick(() => {
            if (typeof requestAnimationFrame === 'function') {
                requestAnimationFrame(callback);
            } else {
                callback();
            }
        });
    },

    startToastTimer(toast) {
        if (toast.mustBeDismissed || toast.isRemoving || this.toastsHovered) return;

        const remaining = toast.remainingTimeout ?? toast.timeout;
        if (remaining <= 0) {
            this.burnToast(toast.id);
            return;
        }

        this.clearToastTimer(toast.id);
        toast.dismissAt = Date.now() + remaining;
        const timer = setTimeout(() => {
            this.toastTimers.delete(toast.id);
            toast.remainingTimeout = 0;
            this.burnToast(toast.id);
        }, remaining);
        this.toastTimers.set(toast.id, timer);
    },

    clearToastTimer(id) {
        const timer = this.toastTimers.get(id);
        if (timer === undefined) return;

        clearTimeout(timer);
        this.toastTimers.delete(id);
    },

    pauseToastTimers() {
        const now = Date.now();
        this.toasts.forEach(toast => {
            if (!this.toastTimers.has(toast.id)) return;

            toast.remainingTimeout = Math.max(0, toast.dismissAt - now);
            this.clearToastTimer(toast.id);
        });
    },

    resumeToastTimers() {
        this.toasts.forEach(toast => this.startToastTimer(toast));
    },

    setLayout(detail) {
        this.layout = detail.layout;
        this.setExpanded(detail.layout === 'expanded');
    },

    deleteToastWithId(id){
        this.clearToastTimer(id);
        for(let i = 0; i < this.toasts.length; i++){
            if(this.toasts[i].id === id){
                this.toasts.splice(i, 1);
                break;
            }
        }
        if (!this.hasActiveToasts) {
            this.toastsHovered = false;
            this.expanded = false;
        }
        // Reposition once Alpine has removed the node from the DOM. A single
        // nextTick defers just enough for the x-for to reconcile — no extra
        // rAF layers, which previously delayed the re-stack by 2+ frames.
        this.$nextTick(() => this.positionToasts());
    },

    resetElementStyles(el) {
        el.style.top = ''; el.style.bottom = '';
        el.style.transform = ''; el.style.opacity = '';
        el.style.zIndex = '';
    },

    getToastWithId(id){
        for(let i = 0; i < this.toasts.length; i++){
            if(this.toasts[i].id === id){
                return this.toasts[i];
            }
        }
        return null; // Return null if not found
    },

    stackToasts(){
        if (this.positionScheduled) return;
        this.positionScheduled = true;
        requestAnimationFrame(() => {
            this.positionScheduled = false;
            this.positionToasts();
        });
    },

    burnToast(id, { direction = '' } = {}) {
        const toast = this.toasts.find(t => t.id === id);
        if (!toast || toast.isRemoving) return;

        this.clearToastTimer(id);
        toast.isRemoving = true;
        const el = document.getElementById(id);

        if (el) {
            el.style.pointerEvents = 'none';
            const child = el.firstElementChild;
            if (child && !motionIsDisabled() && child.animate) {
                const initialTransform = child.style.transform || 'translateY(0) scale(1)';
                const initialOpacity = child.style.opacity || 1;
                const exitTransform = direction === 'left'
                    ? 'translateX(-110%) scale(0.96)'
                    : direction === 'right'
                        ? 'translateX(110%) scale(0.96)'
                        : `translateY(${this.position.includes('bottom') ? '12px' : '-12px'}) scale(0.96)`;
                child.animate([
                    { opacity: initialOpacity, transform: initialTransform },
                    {
                        opacity: 0,
                        transform: exitTransform,
                    },
                ], {
                    duration: motionDuration(TOAST_EXIT_DURATION),
                    easing: 'cubic-bezier(0.4, 0, 1, 1)',
                    fill: 'forwards',
                });
            }
        }

        setTimeout(() => {
            if (this.expanded) {
                const previousPositions = this.captureToastPositions();
                this.toasts = this.toasts.filter(t => t.id !== id);
                if (!this.hasActiveToasts) {
                    this.toastsHovered = false;
                    this.expanded = false;
                }
                this.afterLayout(() => {
                    this.positionToasts();
                    this.animateToastReflow(previousPositions, true);
                });
            } else {
                this.toasts = this.toasts.filter(t => t.id !== id);
                if (!this.hasActiveToasts) {
                    this.toastsHovered = false;
                }
                this.stackToasts();
            }
        }, motionDuration(TOAST_EXIT_DURATION));
    },

    dismissAll() {
        // Filter out ones already leaving
        const activeToasts = this.toasts.filter(t => !t.isRemoving);

        activeToasts.reverse().forEach((toast, index) => {
            setTimeout(() => {
                this.burnToast(toast.id);
            }, index * 50);
        });
    },

    positionToasts() {
        const activeToasts = this.toasts.filter(t => !t.isRemoving);
        if (activeToasts.length === 0) return;
        const activeIndexes = new Map(activeToasts.map((toast, index) => [toast.id, index]));

        this.toasts.forEach((toast) => {
            const el = document.getElementById(toast.id);
            if (!el) return;

            if (toast.isRemoving) {
                el.style.zIndex = 0;
                el.style.pointerEvents = 'none';
                return;
            }

            const activeIndex = activeIndexes.get(toast.id);
            if (activeIndex === undefined) return;

            this.resetElementStyles(el);
            el.style.zIndex = activeToasts.length - activeIndex;

            if (this.expanded) {
                el.style.opacity = '1';
                el.style.transform = 'scale(1)';
                el.style.pointerEvents = 'auto';
            } else {
                const visualIndex = Math.min(activeIndex, COLLAPSED_PREVIEW_COUNT);
                el.style.transform = `scale(${1 - visualIndex * COLLAPSED_SCALE_STEP})`;
                el.style.opacity = activeIndex < COLLAPSED_PREVIEW_COUNT ? '1' : '0';
                // Only the front toast should own the hitbox while the stack is collapsed.
                el.style.pointerEvents = activeIndex === 0 ? 'auto' : 'none';

                const offset = visualIndex * COLLAPSED_OFFSET;
                if (this.position.includes('bottom')) {
                    el.style.bottom = '0px';
                    el.style.transform += ` translateY(-${offset}px)`;
                } else {
                    el.style.top = '0px';
                    el.style.transform += ` translateY(${offset}px)`;
                }
            }
        });
    },
});
