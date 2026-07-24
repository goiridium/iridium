import test from 'node:test';
import assert from 'node:assert/strict';

import notifications from '../../static/js/components/notifications.js';
import toastItem from '../../static/js/components/toast_item.js';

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

test('expanded notifications animate from their previous position after insertion', () => {
    const previousDocument = globalThis.document;
    let currentY = 84;
    let animation;
    const toast = {
        style: {},
        getBoundingClientRect() {
            return { x: 20, y: currentY };
        },
        animate(keyframes, options) {
            animation = { keyframes, options };
            return { cancel() {} };
        },
    };

    globalThis.document = {
        getElementById(id) {
            return id === 'toast-1' ? toast : null;
        },
    };

    try {
        const centre = notifications();
        centre.expanded = true;
        centre.toasts = [{ id: 'toast-1' }];
        const previousPositions = centre.captureToastPositions();
        currentY = 148;
        centre.animateToastReflow(previousPositions);

        assert.deepEqual(animation.keyframes, [
            { opacity: '1', transform: 'translate(0px, -64px)' },
            { opacity: '1', transform: 'none' },
        ]);
        assert.equal(animation.options.duration, 420);
        assert.equal(animation.options.easing, 'cubic-bezier(0.22, 1, 0.36, 1)');
        assert.equal(animation.options.fill, 'backwards');
    } finally {
        globalThis.document = previousDocument;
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
