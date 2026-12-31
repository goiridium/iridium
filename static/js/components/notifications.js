import { t } from '../utils/i18n.js';
import { motionDuration, motionIsDisabled } from '../utils/motion.js';
import { sendsToSignIn } from '../utils/request_errors.js';
import { readStorage, writeStorage } from '../utils/storage.js';
import { isToastMarkup, markupOf, toastMarkup } from '../utils/toast_markup.js';
import { isHtmxNavigationRequest } from './form.js';

const COLLAPSED_PREVIEW_COUNT = 3;
const COLLAPSED_SCALE_STEP = 0.06;
const COLLAPSED_OFFSET = 16;
const STACK_ANIMATION_DURATION = 420;
const STACK_ANIMATION_STAGGER = 18;
const TOAST_EXIT_DURATION = 220;
const SPRING_EASING = 'cubic-bezier(0.22, 1, 0.36, 1)';
// A toast that fades out as the stack moves keeps its opacity until it has
// covered this much of its path, so it visibly travels back into the stack
// instead of vanishing where it was. The spring reaches it early, leaving the
// fade the slow tail of the animation.
const FADE_OUT_HOLD = 0.85;
const UNCLIPPED = 'inset(0px)';
// The positions a default can move to (enum.NotificationPosition).
const TOAST_POSITIONS = new Set(['top-left', 'top-right', 'bottom-left', 'bottom-right', 'top', 'bottom']);
// Toasts further than this many pixels beyond the viewport are snapped into
// place instead of animated. With an unbounded stack, only the handful of
// toasts the user can actually see get a FLIP animation — keeping the
// compositor from juggling hundreds of off-screen layers at once.
const REFLOW_CULL_PADDING = 80;

// A toast newer than this (milliseconds) as a redirect leaves the page has
// hardly been seen, so the next page shows it.
const HARDLY_SEEN = 1000;
// Where it waits, and for how long: a page without toasts leaves it there.
const CARRIED_KEY = 'iridium-carried-toasts';
const CARRIED_FOR = 10_000;
const tabStorage = () => globalThis.window?.sessionStorage ?? null;

const SIGN_IN_TOAST_ID = 'ir-sign-in';
const hasUnsavedEdits = () => Array.from(document.forms)
    .some(form => form.__iridiumFormStateCoordinator?.hasUnsavedEdits());
// Signing in again gives a user their open forms back only behind the CSRF
// middleware, which is what gives the page a token.
const formsOutliveSession = () => Boolean(globalThis.window?.Alpine?.store('security')?.csrf);

// Every stack position is written as `translate() scale()` so the FLIP start
// keyframe and the resting transform share one function list and interpolate
// linearly instead of through matrix decomposition.
function stackTarget(y, scale, opacity, clip = '') {
    return {
        y,
        scale,
        opacity: String(opacity),
        transform: `translate(0px, ${y}px) scale(${scale})`,
        clip,
    };
}

// A toast's untransformed layout box. The container's origin is included
// because bottom-anchored stacks grow upward: the container moves while the
// toasts' offsets inside it stay the same.
function layoutKey(el, origin) {
    return `${origin}|${el.offsetLeft},${el.offsetTop},${el.offsetWidth},${el.offsetHeight}`;
}

function containerOrigin(container) {
    if (!container?.getBoundingClientRect) return '';
    const rect = container.getBoundingClientRect();
    return `${rect.left},${rect.top},${container.scrollTop}`;
}

function currentOpacity(el) {
    return typeof getComputedStyle === 'function'
        ? getComputedStyle(el).opacity
        : (el.style.opacity || '1');
}

// The clip as drawn, as an inset() so an unclipped toast can animate to a
// clipped one.
function currentClip(el) {
    const clip = typeof getComputedStyle === 'function'
        ? getComputedStyle(el).clipPath
        : el.style.clipPath;
    return !clip || clip === 'none' ? UNCLIPPED : clip;
}

function sameTarget(a, b) {
    return a?.transform === b?.transform && a?.opacity === b?.opacity && a?.clip === b?.clip;
}

export default () => {
    // Kept out of the returned object so Alpine never wraps them in reactive
    // proxies (a proxied DOM node throws on native method calls).
    let container = null;
    let pendingReflow = null;

    return {
    toasts: [],
    toastsHovered: false,
    expanded: false,
    layout: 'default',
    // Where toasts without a position of their own appear: the app's
    // NotificationPosition, rendered on the container (top-right unless set).
    defaultPosition: 'top-right',
    position: 'top-right',
    toastTimers: new Map(),
    // The empty container is out of the layout, for a frame (stepOut).
    steppedOut: false,
    // Coalesces positionToasts so a burst of inserts/removals in one frame only
    // re-positions the stack once instead of stacking up several heavy passes.
    positionScheduled: false,
    redirecting: false,
    signInAsked: false,

    init() {
        container = this.$el;
        this.defaultPosition = this.$el?.dataset?.defaultPosition || 'top-right';
        this.position = this.defaultPosition;
        if(this.layout === 'expanded'){
            this.expanded = true;
        }

        this.stackToasts();

        this.$watch('toastsHovered', (value) => {
            if(this.layout === 'default'){
                this.setExpanded(value);
            }
        });

        this.showCarried();
    },

    // Leaving for the sign-in page would lose what was typed here. It can still
    // be saved once the page's user has signed in again in another tab, so the
    // page stays and says so. A link the person follows leaves it all the same.
    // The bell asks by itself each time the page's stream comes back: with
    // nobody signed in the page waits as it is, and says nothing.
    noteAnswer(event) {
        const ctx = event.detail?.ctx;
        const status = ctx?.response?.status;
        if (sendsToSignIn(ctx) && ctx.sourceEvent?.type === 'persisted-notifications-changed') {
            event.preventDefault();
        } else if (sendsToSignIn(ctx) && !isHtmxNavigationRequest(event.detail) && hasUnsavedEdits() && formsOutliveSession()) {
            event.preventDefault();
            this.askToSignIn(ctx);
        } else if (ctx?.hx?.redirect) {
            this.redirecting = true;
        } else if (status < 400 || status === 422) {
            this.signInAsked = false;
            this.burnToast(SIGN_IN_TOAST_ID);
        }
    },
    // Once, unless the person asks for something again: a table that polls
    // would bring back a message they have closed. A save that had to wait for
    // another request is sent by a script.
    askToSignIn({ hx, sourceEvent }) {
        if (this.signInAsked && !sourceEvent?.isTrusted && sourceEvent?.type !== 'submit') return;
        this.signInAsked = true;
        this.show({
            id: SIGN_IN_TOAST_ID,
            type: 'warning',
            message: t('ui.session.logged_out'),
            description: t('ui.session.log_in_again'),
            signInURL: hx.redirect,
            mustBeDismissed: true,
        });
    },

    // A redirect to another panel, or a hard one (noteAnswer), loads the next
    // page in full, and a toast sent with it went with this page. The page it
    // leads to takes over the server's toasts that have only just appeared.
    carryOver() {
        if (!this.redirecting) return;
        const now = Date.now();
        const isCarried = toast => isToastMarkup(toast.html) && !toast.isRemoving && now - toast.shownAt < HARDLY_SEEN;
        const toasts = this.toasts.filter(isCarried).map(toast => ({ ...toast, html: markupOf(toast.html) }));
        if (!toasts.length || !writeStorage(CARRIED_KEY, JSON.stringify({ now, toasts }), tabStorage())) return;
        // Back may bring this page back as it was left.
        this.toasts = this.toasts.filter(toast => !isCarried(toast));
    },
    showCarried() {
        const stored = readStorage(CARRIED_KEY, tabStorage());
        if (!stored) return;
        writeStorage(CARRIED_KEY, '', tabStorage());
        const { now, toasts } = JSON.parse(stored);
        if (Date.now() - now > CARRIED_FOR) return;
        toasts.reverse().forEach(toast => this.show({ ...toast, html: toastMarkup(toast.html.html, toast.html.nonce) }));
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
    // The user changed where they want toasts (notification.SyncDefaultPosition).
    // Toasts already on screen stay put; the next one goes to the new place.
    handleDefaultPosition(event) {
        const position = event.detail?.position;
        if (!TOAST_POSITIONS.has(position)) return;
        this.defaultPosition = position;
        if (!this.hasActiveToasts) this.position = position;
    },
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

        // The reflow started by showToast normally positions this element in
        // the same task; this is only a fallback for inserts that bypass it.
        this.stackToasts();

        this.startToastTimer(toast);
    },

    showToast(event) {
        event.stopPropagation();
        this.show(event.detail);
    },

    show(detail) {
        // The stack shares one position; a toast without its own goes to the
        // app's default and takes the stack back there.
        const newPosition = detail.position || this.defaultPosition;
        this.position = newPosition;
        this.steppedOut = false;

        // Any script can send this event, and HTML from one isn't known to be
        // escaped.
        const hasMarkup = isToastMarkup(detail.html);
        if (detail.html && !hasMarkup) {
            console.warn('Iridium: ignored the html of a toast that did not come from the server. Send the notification from Go, or use message and description.');
        }

        const timeout = detail.timeout ?? 5000;
        const toast = {
            id: detail.id || 'toast-' + Date.now() + '-' + Math.random().toString(16).slice(2),
            html: hasMarkup ? detail.html : undefined,
            message: detail.message,
            description: detail.description,
            timeout,
            remainingTimeout: timeout,
            dismissable: detail.dismissable !== undefined ? detail.dismissable : true,
            mustBeDismissed: detail.mustBeDismissed || false,
            type: detail.type || 'default',
            reloads: detail.reloads || false,
            signInURL: detail.signInURL || '',
            padHtml: detail.padHtml !== undefined ? detail.padHtml : true,
            position: newPosition,
            shownAt: Date.now(),
        };

        // A toast with the id of one on screen takes its place, so a failure
        // that repeats (a polled table while offline) keeps one toast up
        // rather than adding another each time.
        const shown = detail.id ? this.toasts.find(t => t.id === detail.id) : null;
        if (shown?.isRemoving) {
            // Two toasts can't share an id: this one waits for the other to go.
            setTimeout(() => this.show(detail), motionDuration(TOAST_EXIT_DURATION));
            return;
        }
        if (shown) {
            this.reflow(() => Object.assign(shown, toast));
            this.startToastTimer(shown);
            return;
        }

        this.reflow(() => {
            this.toasts.unshift(toast);
        }, { stagger: this.expanded });
    },

    // Every change to the stack's shape goes through here. The "before"
    // snapshot, the DOM change and the start of the FLIP animations all run
    // before the browser's next paint: Alpine renders x-for in a microtask and
    // the reflow is queued as a microtask after it. Never defer this with
    // $nextTick (setTimeout-backed) or requestAnimationFrame — either lets a
    // frame of the new layout paint with stale transforms, which is what made
    // the stack jump on hover.
    reflow(mutate, { stagger = false } = {}) {
        if (pendingReflow) {
            // Several changes in one task share the first snapshot, which is
            // the last state the user actually saw.
            pendingReflow.stagger ||= stagger;
            mutate();
            return;
        }

        pendingReflow = { before: this.snapshotToasts(), stagger };
        // Mutate before queueing so Alpine's render microtask (queued by the
        // reactive change) runs ahead of ours.
        mutate();
        queueMicrotask(() => {
            const { before, stagger: shouldStagger } = pendingReflow;
            pendingReflow = null;
            this.positionToasts();
            this.animateToastReflow(before, shouldStagger);
        });
    },

    // Records where each toast is currently drawn — including any in-flight
    // animation — so an interrupted animation (e.g. hovering in and out
    // quickly) resumes from the on-screen position instead of jumping.
    snapshotToasts() {
        const snapshot = new Map();
        const origin = containerOrigin(container);

        this.toasts.forEach(toast => {
            if (toast.isRemoving) return;
            const el = document.getElementById(toast.id);
            if (!el?.getBoundingClientRect) return;

            snapshot.set(toast.id, {
                rect: el.getBoundingClientRect(),
                opacity: currentOpacity(el),
                clip: currentClip(el),
                layout: layoutKey(el, origin),
                target: el._irStackTarget,
            });
        });

        return snapshot;
    },

    animateToastReflow(before, stagger = false) {
        if (!before?.size) return;

        const viewportH = typeof window !== 'undefined'
            ? window.innerHeight
            : Number.POSITIVE_INFINITY;
        const offscreen = (rect) =>
            rect.bottom < -REFLOW_CULL_PADDING || rect.top > viewportH + REFLOW_CULL_PADDING;

        // Pass 1 (read): find toasts whose layout box or resting transform
        // changed. Untouched toasts keep any animation they are already running.
        const changed = [];
        const origin = containerOrigin(container);
        let activeIndex = 0;
        this.toasts.forEach(toast => {
            if (toast.isRemoving) return;
            const index = activeIndex++;
            const el = document.getElementById(toast.id);
            const previous = before.get(toast.id);
            if (!el?.animate || !previous || !el._irStackTarget) return;
            if (layoutKey(el, origin) === previous.layout && sameTarget(el._irStackTarget, previous.target)) return;

            changed.push({ el, previous, target: el._irStackTarget, index });
        });

        // Pass 2 (write): drop superseded animations so the reads below see
        // the resting position.
        changed.forEach(({ el }) => {
            el._irStackAnimation?.cancel();
            el._irStackAnimation = null;
        });
        if (motionIsDisabled()) return;

        // Pass 3 (read): resting geometry, all in one layout.
        const moves = changed.map(move => ({ ...move, rect: move.el.getBoundingClientRect() }));

        // Pass 4 (write): FLIP from the snapshot back to the resting transform.
        // With transform-origin at the centre, `translate(t) scale(s)` draws the
        // layout box centred at (layout centre + t) and s times its size.
        moves.forEach(({ el, previous, target, index, rect }) => {
            if (offscreen(previous.rect) && offscreen(rect)) return;

            const width = rect.width / target.scale;
            const centerX = rect.left + rect.width / 2;
            const centerY = rect.top + rect.height / 2 - target.y;
            const fromX = previous.rect.left + previous.rect.width / 2 - centerX;
            const fromY = previous.rect.top + previous.rect.height / 2 - centerY;
            const fromScale = width ? previous.rect.width / width : target.scale;

            const settled = Math.abs(fromX) < 0.5
                && Math.abs(fromY - target.y) < 0.5
                && Math.abs(fromScale - target.scale) < 0.001;
            const toClip = target.clip || UNCLIPPED;
            const clipChanged = (previous.clip || UNCLIPPED) !== toClip;
            if (settled && previous.opacity === target.opacity && !clipChanged) return;
            if (previous.opacity === '0' && target.opacity === '0') return;

            const from = {
                opacity: previous.opacity,
                transform: `translate(${fromX}px, ${fromY}px) scale(${fromScale})`,
            };
            const to = { opacity: target.opacity, transform: target.transform };
            // Rear toasts are clipped to the strip that peeks out of the
            // stack; the clip moves with them rather than cutting them down
            // before they move.
            if (clipChanged) {
                from.clipPath = previous.clip;
                to.clipPath = toClip;
            }
            const keyframes = Number(target.opacity) < Number(previous.opacity)
                ? [from, { opacity: previous.opacity, offset: FADE_OUT_HOLD }, to]
                : [from, to];

            el._irStackAnimation = el.animate(keyframes, {
                duration: motionDuration(STACK_ANIMATION_DURATION),
                delay: stagger ? Math.min(index * STACK_ANIMATION_STAGGER, 120) : 0,
                easing: SPRING_EASING,
                fill: 'backwards',
            });
        });
    },

    setExpanded(expanded) {
        if (this.expanded === expanded) return;
        this.reflow(() => this.applyExpanded(expanded), { stagger: true });
    },

    applyExpanded(expanded) {
        this.expanded = expanded;
        // Written directly as well as through the :data-toast-stacking binding:
        // the binding only lands on Alpine's next flush, and the reflow must
        // measure the new flow/absolute layout in this task.
        if (container) container.dataset.toastStacking = expanded ? 'expanded' : 'default';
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
        this.reflow(() => {
            this.toasts = this.toasts.filter(t => t.id !== id);
            if (!this.hasActiveToasts) {
                this.toastsHovered = false;
                this.applyExpanded(false);
            }
        });
        this.stepOut();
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
        const el = document.getElementById(id);

        // Collapsed: close the gap while the toast fades, so the next toast
        // slides forward over it. Expanded toasts sit in document flow, so the
        // stack can only close up once the element is actually removed.
        const markRemoving = () => { toast.isRemoving = true; };
        if (this.expanded) markRemoving();
        else this.reflow(markRemoving);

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
            this.reflow(() => {
                this.toasts = this.toasts.filter(t => t.id !== id);
                if (!this.hasActiveToasts) {
                    this.toastsHovered = false;
                    this.applyExpanded(false);
                }
            }, { stagger: this.expanded });
            this.stepOut();
        }, motionDuration(TOAST_EXIT_DURATION));
    },

    // Safari on an iPhone fills the space behind its toolbar with a flat strip
    // while something fixed lies on the bottom of the screen, and keeps the
    // strip until that leaves the layout. The toasts go, but their container
    // stays in the page: it is the live region that announces the next one. So
    // once it is empty it steps out until the browser has drawn a frame
    // without it.
    stepOut() {
        if (this.toasts.length > 0) return;
        this.steppedOut = true;
        requestAnimationFrame(() => requestAnimationFrame(() => { this.steppedOut = false; }));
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

    // Writes each toast's resting styles. Motion between states is handled
    // entirely by animateToastReflow; the items deliberately have no CSS
    // transition, which would otherwise race the FLIP animations.
    positionToasts() {
        const activeToasts = this.toasts.filter(t => !t.isRemoving);
        if (activeToasts.length === 0) return;
        const activeIndexes = new Map(activeToasts.map((toast, index) => [toast.id, index]));
        const isBottom = this.position.includes('bottom');

        // Collapsed toasts line up on the edge the stack peeks out of (bottoms
        // for top stacks, tops for bottom stacks) rather than their anchor
        // edge, so a toast shorter than the one in front still peeks out
        // instead of hiding behind it. Heights are read before any style
        // writes so this costs a single layout.
        const heights = this.expanded ? null : new Map(activeToasts.map(toast => [
            toast.id,
            document.getElementById(toast.id)?.offsetHeight || 0,
        ]));
        const frontHeight = heights?.get(activeToasts[0].id) ?? 0;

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

            let target;
            if (this.expanded) {
                target = stackTarget(0, 1, 1, '');
                el.style.top = '';
                el.style.bottom = '';
                el.style.pointerEvents = 'auto';
                el.style.clipPath = '';
            } else {
                const visualIndex = Math.min(activeIndex, COLLAPSED_PREVIEW_COUNT);
                const scale = 1 - visualIndex * COLLAPSED_SCALE_STEP;
                const peek = visualIndex * COLLAPSED_OFFSET * scale;
                // Scaling about the centre leaves the peek edge h(1+s)/2 from
                // the anchor edge; shift it to sit `peek` beyond the front toast.
                const height = heights.get(toast.id);
                const alignedEdge = height * (1 + scale) / 2;
                const y = frontHeight + peek - alignedEdge;
                // Rear cards reveal only their edge, regardless of their full height.
                const inset = Math.max(0, height - COLLAPSED_OFFSET);
                const clip = activeIndex === 0 ? '' : (isBottom
                    ? `inset(0px 0px ${inset}px)`
                    : `inset(${inset}px 0px 0px)`);
                target = stackTarget(
                    isBottom ? -y : y,
                    scale,
                    activeIndex < COLLAPSED_PREVIEW_COUNT ? 1 : 0,
                    clip,
                );
                el.style.top = isBottom ? '' : '0px';
                el.style.bottom = isBottom ? '0px' : '';
                // Only the front toast should own the hitbox while the stack is collapsed.
                el.style.pointerEvents = activeIndex === 0 ? 'auto' : 'none';
                el.style.clipPath = clip;
            }

            el.style.zIndex = activeToasts.length - activeIndex;
            el.style.transform = target.transform;
            el.style.opacity = target.opacity;
            el._irStackTarget = target;
        });
    },
    };
};
