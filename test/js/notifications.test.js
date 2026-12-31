import test from 'node:test';
import assert from 'node:assert/strict';

import notifications from '../../static/js/components/notifications.js';
import toastItem from '../../static/js/components/toast_item.js';
import { markupOf, toastMarkup } from '../../static/js/utils/toast_markup.js';

// Node has none. A toast that leaves asks for a frame once it has faded, which
// can be after its test has ended.
globalThis.requestAnimationFrame ??= () => 0;

test('dismissed notification stops intercepting clicks immediately', () => {
    const previousDocument = globalThis.document;
    const previousRequestAnimationFrame = globalThis.requestAnimationFrame;
    const previousSetTimeout = globalThis.setTimeout;
    const toastContent = { classList: { add() {} }, style: {} };
    const toastElement = { style: {}, firstElementChild: toastContent };

    globalThis.document = {
        getElementById(id) {
            return id === 'toast-1' ? toastElement : null;
        },
    };
    globalThis.requestAnimationFrame = callback => callback();
    globalThis.setTimeout = () => 0;

    try {
        const centre = notifications();
        centre.toasts = [{ id: 'toast-1' }];
        centre.$el = { style: {} };
        centre.burnToast('toast-1');

        assert.equal(toastElement.style.pointerEvents, 'none');
        assert.equal(centre.toasts[0].isRemoving, true);
    } finally {
        globalThis.document = previousDocument;
        globalThis.requestAnimationFrame = previousRequestAnimationFrame;
        globalThis.setTimeout = previousSetTimeout;
    }
});

test('horizontal touch gesture dismisses a notification in the swipe direction', () => {
    const content = { offsetWidth: 300, style: {} };
    const item = toastItem();
    let burned;
    item.toast = { id: 'toast-1', dismissable: true };
    item.$el = { firstElementChild: content };
    item.burnToast = (id, options) => { burned = { id, options }; };

    item.startSwipe({
        pointerType: 'touch',
        pointerId: 7,
        clientX: 220,
        clientY: 50,
        currentTarget: { setPointerCapture() {} },
    });
    item.trackSwipe({
        pointerId: 7,
        clientX: 110,
        clientY: 54,
        preventDefault() {},
    });
    item.finishSwipe({ pointerId: 7 });

    assert.deepEqual(burned, {
        id: 'toast-1',
        options: { direction: 'left' },
    });
    assert.equal(content.style.transform, 'translateX(-110px)');
});

// setPointerCapture throws when the pointer is no longer active (it ended
// before the handler ran, or the event came from script): the swipe threw an
// uncaught error. The gesture completes without the capture.
test('a swipe whose pointer cannot be captured still dismisses without an error', () => {
    const content = { offsetWidth: 300, style: {} };
    const item = toastItem();
    let burned;
    item.toast = { id: 'toast-1', dismissable: true };
    item.$el = { firstElementChild: content };
    item.burnToast = (id, options) => { burned = { id, options }; };

    item.startSwipe({
        pointerType: 'touch',
        pointerId: 7,
        clientX: 220,
        clientY: 50,
        currentTarget: { setPointerCapture() { throw new Error('No active pointer with the given id is found.'); } },
    });
    item.trackSwipe({ pointerId: 7, clientX: 110, clientY: 54, preventDefault() {} });
    item.finishSwipe({ pointerId: 7 });

    assert.deepEqual(burned, { id: 'toast-1', options: { direction: 'left' } });
});

test('expanded notifications use document flow instead of measured offsets', () => {
    const previousDocument = globalThis.document;
    const first = { style: { top: '120px', bottom: '30px' } };
    const second = { style: { top: '240px', bottom: '60px' } };

    globalThis.document = {
        getElementById(id) {
            return id === 'toast-1' ? first : second;
        },
    };

    try {
        const centre = notifications();
        centre.expanded = true;
        centre.toasts = [{ id: 'toast-1' }, { id: 'toast-2' }];
        centre.positionToasts();

        assert.equal(first.style.top, '');
        assert.equal(first.style.bottom, '');
        assert.equal(second.style.top, '');
        assert.equal(second.style.bottom, '');
        assert.equal(first.style.pointerEvents, 'auto');
        assert.equal(second.style.pointerEvents, 'auto');
    } finally {
        globalThis.document = previousDocument;
    }
});

test('only the front notification owns the collapsed stack hitbox', () => {
    const previousDocument = globalThis.document;
    const first = { style: {} };
    const second = { style: {} };

    globalThis.document = {
        getElementById(id) {
            return id === 'toast-1' ? first : second;
        },
    };

    try {
        const centre = notifications();
        centre.toasts = [{ id: 'toast-1' }, { id: 'toast-2' }];
        centre.positionToasts();

        assert.equal(first.style.pointerEvents, 'auto');
        assert.equal(second.style.pointerEvents, 'none');
    } finally {
        globalThis.document = previousDocument;
    }
});

test('collapsed preview retains every notification beyond its three visible layers', () => {
    const previousDocument = globalThis.document;
    const elements = new Map(
        Array.from({ length: 105 }, (_, index) => [`toast-${index}`, { style: {} }]),
    );

    globalThis.document = {
        getElementById(id) {
            return elements.get(id) ?? null;
        },
    };

    try {
        const centre = notifications();
        centre.toasts = Array.from({ length: 105 }, (_, index) => ({ id: `toast-${index}` }));
        centre.positionToasts();

        assert.equal(centre.toasts.length, 105);
        assert.equal(elements.get('toast-0').style.zIndex, 105);
        assert.equal(elements.get('toast-104').style.zIndex, 1);
        assert.equal(elements.get('toast-0').style.opacity, '1');
        assert.equal(elements.get('toast-2').style.opacity, '1');
        assert.equal(elements.get('toast-3').style.opacity, '0');
        assert.equal(elements.get('toast-104').style.opacity, '0');

        centre.expanded = true;
        centre.positionToasts();

        for (const element of elements.values()) {
            assert.equal(element.style.opacity, '1');
            assert.equal(element.style.pointerEvents, 'auto');
        }
    } finally {
        globalThis.document = previousDocument;
    }
});

test('collapsed notifications of mixed height peek out past the front toast', () => {
    const previousDocument = globalThis.document;
    const elements = {
        'toast-1': { style: {}, offsetHeight: 70 },
        'toast-2': { style: {}, offsetHeight: 40 },
    };

    globalThis.document = {
        getElementById(id) {
            return elements[id] ?? null;
        },
    };

    // Visual far edge (from the anchor) of a centre-scaled toast.
    const farEdge = (el, sign) => {
        const [, y, scale] = el.style.transform.match(/translate\(0px, (-?[\d.]+)px\) scale\(([\d.]+)\)/).map(Number);
        return sign * y + el.offsetHeight * (1 + scale) / 2;
    };

    try {
        for (const [position, sign] of [['top-right', 1], ['bottom-right', -1]]) {
            const centre = notifications();
            centre.position = position;
            centre.toasts = [{ id: 'toast-1' }, { id: 'toast-2' }];
            centre.positionToasts();

            const peek = farEdge(elements['toast-2'], sign) - farEdge(elements['toast-1'], sign);
            assert.ok(Math.abs(peek - 16 * 0.94) < 1e-9, `${position} peek was ${peek}`);
        }
    } finally {
        globalThis.document = previousDocument;
    }
});

test('collapsed notifications reveal only edge strips, then restore full cards on expansion', () => {
    const previousDocument = globalThis.document;
    const elements = [40, 220, 70].map(offsetHeight => ({ offsetHeight, style: { clipPath: '' } }));
    globalThis.document = { getElementById: id => elements[Number(id)] };
    try {
        for (const position of ['top-right', 'bottom-right']) {
            const centre = notifications();
            centre.position = position;
            centre.toasts = elements.map((_, id) => ({ id: String(id) }));
            centre.positionToasts();
            assert.equal(elements[0].style.clipPath, '');
            for (const element of elements.slice(1)) {
                const inset = element.offsetHeight - 16;
                assert.equal(element.style.clipPath, position.startsWith('bottom')
                    ? `inset(0px 0px ${inset}px)`
                    : `inset(${inset}px 0px 0px)`);
            }
            centre.expanded = true;
            centre.positionToasts();
            for (const element of elements) {
                assert.equal(element.style.clipPath, '');
                assert.equal(element.style.pointerEvents, 'auto');
                assert.equal(element.style.opacity, '1');
            }
            centre.toasts.shift();
            centre.expanded = false;
            centre.positionToasts();
            assert.equal(elements[1].style.clipPath, '', 'the new front card is fully visible');
        }
    } finally {
        globalThis.document = previousDocument;
    }
});

function fakeToastElement(layout, rect) {
    const element = {
        style: {},
        animations: [],
        get offsetLeft() { return 0; },
        get offsetTop() { return layout.top; },
        get offsetWidth() { return 300; },
        get offsetHeight() { return 50; },
        getBoundingClientRect() {
            const { top, width = 300, height = 50 } = rect.current;
            // Scaling about the centre keeps a narrower rect horizontally centred.
            return { left: 20 + (300 - width) / 2, top, width, height, bottom: top + height };
        },
        animate(keyframes, options) {
            const animation = { keyframes, options, cancel() {} };
            element.animations.push(animation);
            return animation;
        },
    };
    return element;
}

test('expanded notifications animate from their previous position after insertion', () => {
    const previousDocument = globalThis.document;
    const layout = { top: 0 };
    const rect = { current: { top: 84 } };
    const toast = fakeToastElement(layout, rect);

    globalThis.document = {
        getElementById(id) {
            return id === 'toast-1' ? toast : null;
        },
    };

    try {
        const centre = notifications();
        centre.expanded = true;
        centre.toasts = [{ id: 'toast-1' }];
        centre.positionToasts();
        const before = centre.snapshotToasts();

        layout.top = 64;
        rect.current = { top: 148 };
        centre.animateToastReflow(before);

        assert.equal(toast.animations.length, 1);
        assert.deepEqual(toast.animations[0].keyframes, [
            { opacity: '1', transform: 'translate(0px, -64px) scale(1)' },
            { opacity: '1', transform: 'translate(0px, 0px) scale(1)' },
        ]);
        assert.equal(toast.animations[0].options.duration, 420);
        assert.equal(toast.animations[0].options.easing, 'cubic-bezier(0.22, 1, 0.36, 1)');
        assert.equal(toast.animations[0].options.fill, 'backwards');
    } finally {
        globalThis.document = previousDocument;
    }
});

test('hover expansion switches layout and starts the FLIP before the next paint', async () => {
    const previousDocument = globalThis.document;
    const previousRequestAnimationFrame = globalThis.requestAnimationFrame;
    const container = { dataset: {} };
    const layout = { top: 0 };
    // Collapsed at index 1: drawn at 94% scale, peeking below the front toast.
    const rect = { current: { top: 40, width: 282, height: 47 } };
    const toast = fakeToastElement(layout, rect);
    const front = fakeToastElement({ top: 0 }, { current: { top: 24 } });

    globalThis.document = {
        getElementById(id) {
            return id === 'toast-2' ? toast : front;
        },
    };
    // Deferring to a later frame is exactly what painted stale transforms.
    globalThis.requestAnimationFrame = () => {};

    try {
        const centre = notifications();
        centre.$el = container;
        centre.$watch = () => {};
        centre.init();
        centre.toasts = [{ id: 'toast-1' }, { id: 'toast-2' }];
        centre.positionToasts();

        centre.setExpanded(true);
        assert.equal(container.dataset.toastStacking, 'expanded');

        layout.top = 66;
        rect.current = { top: 90, width: 300, height: 50 };
        await Promise.resolve();

        assert.equal(toast.animations.length, 1);
        const [from, to] = toast.animations[0].keyframes;
        assert.equal(from.transform, 'translate(0px, -51.5px) scale(0.94)');
        assert.equal(to.transform, 'translate(0px, 0px) scale(1)');
    } finally {
        globalThis.document = previousDocument;
        globalThis.requestAnimationFrame = previousRequestAnimationFrame;
    }
});

test('collapsing moves the rear toasts\' clip with them and fades them late', async () => {
    const previousDocument = globalThis.document;
    const previousRequestAnimationFrame = globalThis.requestAnimationFrame;
    const container = { dataset: {} };
    const elements = [0, 1, 2, 3].map(index => {
        const layout = { top: index * 66 };
        const rect = { current: { top: 24 + index * 66 } };
        const element = fakeToastElement(layout, rect);
        element.layout = layout;
        element.rect = rect;
        return element;
    });
    globalThis.document = { getElementById: id => elements[Number(id.slice(6))] };
    globalThis.requestAnimationFrame = () => {};

    try {
        const centre = notifications();
        centre.$el = container;
        centre.$watch = () => {};
        centre.init();
        centre.toasts = elements.map((_, index) => ({ id: `toast-${index}` }));
        centre.expanded = true;
        centre.positionToasts();

        centre.setExpanded(false);
        elements.forEach((element, index) => {
            element.layout.top = 0;
            element.rect.current = { top: 24 + Math.min(index, 3) * 14 };
        });
        await Promise.resolve();

        const [, second, , fourth] = elements.map(element => element.animations[0]?.keyframes);
        // The clip starts where the expanded card was unclipped, so the card
        // is not cut down to its peeking strip before it moves.
        assert.equal(second[0].clipPath, 'inset(0px)');
        assert.equal(second.at(-1).clipPath, 'inset(34px 0px 0px)');
        assert.equal(second.length, 2, 'a card that stays visible does not fade');
        // A card that leaves the preview keeps its opacity for most of the move.
        assert.deepEqual(fourth.map(frame => frame.opacity), ['1', '1', '0']);
        assert.equal(fourth[1].offset, 0.85);
    } finally {
        globalThis.document = previousDocument;
        globalThis.requestAnimationFrame = previousRequestAnimationFrame;
    }
});

test('hover pauses automatic dismissal and resumes the remaining lifetime', () => {
    const previousDateNow = Date.now;
    const previousSetTimeout = globalThis.setTimeout;
    const previousClearTimeout = globalThis.clearTimeout;
    const scheduled = [];
    const cleared = [];
    let now = 1_000;

    Date.now = () => now;
    globalThis.setTimeout = (callback, delay) => {
        const timer = { callback, delay };
        scheduled.push(timer);
        return timer;
    };
    globalThis.clearTimeout = timer => cleared.push(timer);

    try {
        const centre = notifications();
        const toast = { id: 'toast-1', timeout: 5_000, remainingTimeout: 5_000 };
        centre.toasts = [toast];
        centre.startToastTimer(toast);

        now = 2_750;
        centre.setHovered();

        assert.equal(toast.remainingTimeout, 3_250);
        assert.equal(cleared.length, 1);
        assert.equal(centre.toastTimers.size, 0);

        now = 20_000;
        centre.clearHovered();

        assert.equal(scheduled.length, 2);
        assert.equal(scheduled[1].delay, 3_250);
        assert.equal(toast.dismissAt, 23_250);
    } finally {
        Date.now = previousDateNow;
        globalThis.setTimeout = previousSetTimeout;
        globalThis.clearTimeout = previousClearTimeout;
    }
});

// The container's position was 'top-center' until a server toast moved it,
// so toasts the browser shows itself (request errors, a lost connection)
// ignored the app's NotificationPosition.
test('toasts without a position of their own appear at the app default', () => {
    const centre = notifications();
    centre.$el = { dataset: { defaultPosition: 'bottom' } };
    centre.$watch = () => {};
    centre.stackToasts = () => {};
    centre.reflow = mutate => mutate();
    centre.init();
    assert.equal(centre.position, 'bottom');

    const show = detail => centre.showToast({ stopPropagation() {}, detail });
    show({ message: 'Request failed' });
    assert.equal(centre.position, 'bottom');
    assert.equal(centre.toasts[0].position, 'bottom');

    show({ message: 'Pinned', position: 'top-left' });
    assert.equal(centre.position, 'top-left');

    show({ message: 'Saved' });
    assert.equal(centre.position, 'bottom', 'a toast without a position takes the stack back');
});

// A polled table that lost its connection added a toast for each failed
// poll: the corner filled with the same error and the live region announced
// it every two seconds. A toast with the id of one on screen updates it and
// starts its time again.
test('a toast with the id of one on screen takes its place', () => {
    const previousSetTimeout = globalThis.setTimeout;
    const previousClearTimeout = globalThis.clearTimeout;
    const scheduled = [];
    globalThis.setTimeout = (callback, delay) => {
        const timer = { callback, delay };
        scheduled.push(timer);
        return timer;
    };
    globalThis.clearTimeout = () => {};

    try {
        const centre = notifications();
        centre.reflow = mutate => mutate();
        const show = detail => centre.showToast({ stopPropagation() {}, detail });

        show({ id: 'ir-request-network-error', message: 'Request failed', description: 'Network error.' });
        const toast = centre.toasts[0];
        centre.startToastTimer(toast);
        toast.remainingTimeout = 1_200;

        show({ id: 'ir-request-network-error', message: 'Request failed', description: 'Still no network.' });
        assert.equal(centre.toasts.length, 1);
        assert.equal(centre.toasts[0], toast);
        assert.equal(toast.description, 'Still no network.');
        assert.equal(toast.remainingTimeout, 5_000);
        assert.equal(scheduled.at(-1).delay, 5_000, 'its time starts again');

        show({ message: 'Saved' });
        show({ message: 'Saved' });
        assert.equal(centre.toasts.length, 3, 'toasts without an id of their own still stack');
    } finally {
        globalThis.setTimeout = previousSetTimeout;
        globalThis.clearTimeout = previousClearTimeout;
    }
});

// The stack removes a leaving toast by its id once it has faded: a new toast
// with that id, added meanwhile, went with it.
test('a toast whose id belongs to one leaving waits for it to go', () => {
    const previousSetTimeout = globalThis.setTimeout;
    const scheduled = [];
    globalThis.setTimeout = (callback, delay) => {
        scheduled.push({ callback, delay });
        return scheduled.length;
    };

    try {
        const centre = notifications();
        centre.reflow = mutate => mutate();
        centre.toasts = [{ id: 'ir-request-network-error', message: 'Request failed', isRemoving: true }];
        centre.showToast({ stopPropagation() {}, detail: { id: 'ir-request-network-error', message: 'Request failed' } });
        assert.equal(centre.toasts.length, 1, 'nothing is added beside the leaving toast');

        centre.toasts = [];
        scheduled.at(-1).callback();
        assert.equal(centre.toasts.length, 1);
        assert.equal(centre.toasts[0].isRemoving, undefined);
    } finally {
        globalThis.setTimeout = previousSetTimeout;
    }
});

// Safari on an iPhone keeps a flat strip above its toolbar until the fixed
// element that lay on the bottom of the screen leaves the layout. The toasts
// left it, but their container never did.
test('the container steps out of the layout for a frame after its last toast', () => {
    const previousDocument = globalThis.document;
    const previousRequestAnimationFrame = globalThis.requestAnimationFrame;
    const previousSetTimeout = globalThis.setTimeout;
    const timers = [];
    const frames = [];
    globalThis.document = { getElementById: () => null };
    globalThis.requestAnimationFrame = callback => frames.push(callback);
    globalThis.setTimeout = callback => timers.push(callback);

    try {
        const centre = notifications();
        centre.reflow = mutate => mutate();
        const leave = id => {
            centre.burnToast(id);
            timers.shift()();
        };

        centre.toasts = [{ id: 'first' }, { id: 'last' }];
        leave('first');
        assert.equal(centre.steppedOut, false, 'a toast is still on screen');

        leave('last');
        assert.equal(centre.steppedOut, true);
        frames.shift()();
        assert.equal(centre.steppedOut, true, 'nothing has been drawn without it yet');
        frames.shift()();
        assert.equal(centre.steppedOut, false, 'the next toast needs the live region');

        centre.toasts = [{ id: 'another' }];
        leave('another');
        centre.show({ message: 'Saved' });
        assert.equal(centre.steppedOut, false, 'a toast that comes meanwhile shows at once');
    } finally {
        globalThis.document = previousDocument;
        globalThis.requestAnimationFrame = previousRequestAnimationFrame;
        globalThis.setTimeout = previousSetTimeout;
    }
});

test('without a configured position toasts appear top-right', () => {
    const centre = notifications();
    centre.$el = { dataset: {} };
    centre.$watch = () => {};
    centre.stackToasts = () => {};
    centre.init();
    assert.equal(centre.position, 'top-right');
});

// The default position moves for the next toast; toasts already on screen
// stay where they are, and an unknown position is ignored.
test('the toast container takes a new default position', () => {
    const centre = notifications();
    centre.defaultPosition = 'top-right';
    centre.position = 'top-right';

    centre.handleDefaultPosition({ detail: { position: 'bottom-left' } });
    assert.equal(centre.defaultPosition, 'bottom-left');
    assert.equal(centre.position, 'bottom-left');

    centre.handleDefaultPosition({ detail: { position: 'middle' } });
    assert.equal(centre.defaultPosition, 'bottom-left');

    centre.toasts = [{ id: 'toast-1' }];
    centre.handleDefaultPosition({ detail: { position: 'top' } });
    assert.equal(centre.defaultPosition, 'top');
    assert.equal(centre.position, 'bottom-left', 'the stack on screen moved');
});

// A save that moves on to another panel, or ends in a hard redirect, loads
// the next page in full, and its toast went with the page it was on, there
// for a blink. The next page shows it, and no page after that one.
test('a toast a redirect cuts short shows on the next page, once', () => {
    const previous = { window: globalThis.window, now: Date.now };
    const stored = new Map();
    globalThis.window = {
        sessionStorage: {
            getItem: key => stored.get(key) ?? null,
            setItem: (key, value) => stored.set(key, value),
        },
    };
    let now = 50_000;
    Date.now = () => now;
    const load = () => {
        const centre = notifications();
        centre.$el = { dataset: {} };
        centre.$watch = () => {};
        centre.stackToasts = () => {};
        centre.reflow = mutate => mutate();
        centre.init();
        return centre;
    };
    const saved = { id: 'toast-saved', html: toastMarkup('<p>Saved</p>', 'toast-nonce'), type: 'success', timeout: 4_000, position: 'bottom' };
    // Shows a toast that was up for a while, a browser's own and the save's,
    // then leaves the page.
    const leave = (centre, { redirect, after = 300 }) => {
        centre.show({ id: 'toast-read', html: toastMarkup('<p>Read</p>') });
        now += 2_000;
        centre.show({ message: 'Request failed' });
        centre.show(saved);
        centre.noteAnswer({ detail: { ctx: { hx: { redirect } } } });
        now += after;
        centre.carryOver();
        return centre;
    };

    try {
        const left = leave(load(), { redirect: '/other/orders' });
        now += 400;
        const [toast, ...others] = load().toasts;
        assert.equal(others.length, 0, 'only the toast that was hardly seen');
        assert.deepEqual(
            [toast.id, markupOf(toast.html), toast.type, toast.timeout, toast.position],
            ['toast-saved', { html: '<p>Saved</p>', nonce: 'toast-nonce' }, 'success', 4_000, 'bottom'],
        );
        assert.equal(load().toasts.length, 0, 'the page after shows it no more');
        assert.ok(!left.toasts.some(t => t.id === 'toast-saved'), 'nor does Back');

        leave(load(), { redirect: undefined });
        assert.equal(load().toasts.length, 0, 'a page left without a redirect keeps its toasts');
        leave(load(), { redirect: '/other/orders', after: 1_500 });
        assert.equal(load().toasts.length, 0, 'a toast that was seen has had its time');
        leave(load(), { redirect: 'https://elsewhere.test/' });
        now += 60_000;
        assert.equal(load().toasts.length, 0, 'it belongs to the page that comes next');
    } finally {
        globalThis.window = previous.window;
        Date.now = previous.now;
    }
});

// A save, a live field or a polled table whose session had ended took the page
// to the sign-in page, and what was typed on it was gone.
test('a page with unsaved edits stays when its user must sign in again, and says so once', () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    let unsaved = true;
    const security = { csrf: 'token' };
    globalThis.window = { Alpine: { store: name => (name === 'security' ? security : undefined) } };
    globalThis.document = {
        forms: [{}, { __iridiumFormStateCoordinator: { hasUnsavedEdits: () => unsaved } }],
        getElementById: () => null,
    };
    const centre = notifications();
    centre.reflow = mutate => mutate();
    const login = '/login?return=%2Forders%2F7';
    // Answers a request, and returns whether the page still follows it.
    const answer = (sourceEvent, { status = 200, ends = true, sourceElement } = {}) => {
        let follows = true;
        centre.noteAnswer({
            detail: {
                ctx: {
                    sourceEvent,
                    sourceElement,
                    hx: ends ? { redirect: login } : {},
                    response: { status, headers: new Headers(ends ? { 'X-Iridium-Sign-In': 'true' } : {}) },
                },
            },
            preventDefault() { follows = false; },
        });
        return follows;
    };
    const shown = () => centre.toasts.filter(toast => !toast.isRemoving);
    const poll = { type: 'poll', isTrusted: false };
    const save = { type: 'submit', isTrusted: true };
    const bell = { type: 'persisted-notifications-changed', isTrusted: false };

    try {
        // Side by side with the window its user signed out in, a page they
        // hadn't touched told them to log in.
        assert.equal(answer(bell), false);
        assert.equal(shown().length, 0, 'the bell asks by itself, so the page says nothing');

        assert.equal(answer(poll), false);
        assert.deepEqual(
            shown().map(toast => [toast.message, toast.signInURL, toast.mustBeDismissed]),
            [['ui.session.logged_out', login, true]],
        );
        assert.equal(answer(save), false);
        assert.equal(shown().length, 1, 'it is shown once');

        centre.toasts = [];
        assert.equal(answer(poll), false);
        assert.equal(shown().length, 0, 'a poll leaves it closed');
        for (const again of [save, { type: 'submit', isTrusted: false }, { type: 'input', isTrusted: true }]) {
            centre.toasts = [];
            assert.equal(answer(again), false);
            assert.equal(shown().length, 1, `${again.type} says it again`);
        }

        answer(poll, { status: 403, ends: false });
        assert.equal(shown().length, 1, 'a refusal is no sign of a user');
        answer(save, { status: 422, ends: false });
        assert.equal(shown().length, 0, 'it goes once the server knows the user again');

        const link = { closest: () => null, getAttribute: () => null, matches: selector => selector.startsWith('a[') };
        assert.equal(answer({ type: 'click', isTrusted: true }, { sourceElement: link }), true, 'a link leaves the page');
        // Without the CSRF middleware a sign-in starts every form over, so
        // "save here" would be untrue.
        security.csrf = '';
        assert.equal(answer(save), true, 'a page whose forms do not outlive the session goes to sign in');
        assert.equal(shown().length, 0);
        security.csrf = 'token';
        unsaved = false;
        centre.redirecting = false;
        assert.equal(answer(bell), false, 'the bell takes no page to sign in');
        assert.equal(answer(poll), true, 'with nothing unsaved the page goes to sign in');
        assert.equal(centre.redirecting, true);
        assert.equal(shown().length, 0);
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
    }
});

// Page scripts and Alpine's $dispatch can send toast events, so HTML in one is
// not known to be escaped.
test('a toast shows HTML from the server only', () => {
    const centre = notifications();
    centre.reflow = mutate => mutate();
    const show = detail => centre.showToast({ stopPropagation() {}, detail });
    const previousWarn = console.warn;
    const warnings = [];
    console.warn = message => warnings.push(message);
    try {
        show({ message: 'Saved', html: '<img src=x onerror=alert(1)>' });
        assert.equal(centre.toasts[0].html, undefined);
        assert.equal(centre.toasts[0].message, 'Saved');
        assert.equal(warnings.length, 1);

        const markup = toastMarkup('<b>Saved</b>');
        show({ html: markup });
        assert.equal(centre.toasts[0].html, markup);
        assert.equal(warnings.length, 1);
    } finally {
        console.warn = previousWarn;
    }
});
