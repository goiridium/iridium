import test from 'node:test';
import assert from 'node:assert/strict';

import persistedNotifications, {
    persistedNotificationItem,
} from '../../static/js/components/persisted_notifications.js';
import { registerI18n } from '../../static/js/utils/i18n.js';

registerI18n({
    getElementById() {
        return {
            getAttribute: () => JSON.stringify({
                'ui.notifications.clear_aria': 'Clear notification',
                'ui.notifications.mark_read_aria': 'Mark notification as read',
            }),
        };
    },
});

function createSwipeItem({ read = false, width = 320 } = {}) {
    const clicked = [];
    // As in Alpine: $el is the element the handler is on (the content);
    // $root is the <li> carrying x-data, data-read and the swipe state.
    const content = {
        dataset: {},
        offsetWidth: width,
        style: {
            removeProperty(name) {
                delete this[name];
            },
        },
    };
    const item = persistedNotificationItem();
    item.$refs = { swipeContent: content };
    item.$el = content;
    item.$root = {
        dataset: { read: String(read) },
        style: {
            removeProperty(name) {
                delete this[name];
            },
        },
        offsetHeight: 96,
        scrollHeight: 96,
        querySelector(selector) {
            return {
                click() {
                    clicked.push(selector);
                },
            };
        },
    };
    return { item, content, clicked };
}

function pointerEvent(overrides = {}) {
    return {
        pointerId: 7,
        pointerType: 'touch',
        clientX: 0,
        clientY: 0,
        target: { closest: () => null },
        currentTarget: { setPointerCapture() {} },
        preventDefault() {},
        ...overrides,
    };
}

test('opening the persisted notification centre requests the lazy inbox', () => {
    const previousDocument = globalThis.document;
    const dispatched = [];
    globalThis.document = {
        body: {
            dispatchEvent(event) {
                dispatched.push(event.type);
            },
        },
    };

    try {
        const centre = persistedNotifications();
        centre.$nextTick = callback => callback();
        const focusCalls = [];
        centre.$refs = { panel: { focus: options => focusCalls.push(options) } };
        centre.openPanel();

        assert.equal(centre.slideOverOpen, true);
        assert.deepEqual(focusCalls, [{ preventScroll: true }], 'focus moves into the panel without scrolling');
        assert.deepEqual(dispatched, ['persisted-notifications-opened']);
        centre.openPanel();
        assert.deepEqual(dispatched, ['persisted-notifications-opened']);
        centre.closePanel();
        assert.equal(centre.slideOverOpen, false);
    } finally {
        globalThis.document = previousDocument;
    }
});

test('closing the notification centre returns focus without scrolling to it', () => {
    const previousDocument = globalThis.document;
    const focusCalls = [];
    const title = { isConnected: true, focus(options) { focusCalls.push(options); } };
    globalThis.document = { body: { dispatchEvent() {} }, activeElement: title };

    try {
        const centre = persistedNotifications();
        centre.$nextTick = callback => callback();
        centre.openPanel();
        centre.closePanel();
        assert.deepEqual(focusCalls, [{ preventScroll: true }]);
        centre.closePanel();
        assert.equal(focusCalls.length, 1, 'a second close does nothing');
    } finally {
        globalThis.document = previousDocument;
    }
});

test('escape closes an open notification centre and owns the event', () => {
    const centre = persistedNotifications();
    centre.slideOverOpen = true;
    const calls = [];
    centre.handleEscape({
        preventDefault() { calls.push('preventDefault'); },
        stopImmediatePropagation() { calls.push('stopImmediatePropagation'); },
    });

    assert.equal(centre.slideOverOpen, false);
    assert.deepEqual(calls, ['preventDefault', 'stopImmediatePropagation']);
});

test('escape is ignored while the notification centre is closed', () => {
    const centre = persistedNotifications();
    centre.handleEscape({
        preventDefault() { assert.fail('closed centre should not prevent escape'); },
        stopImmediatePropagation() { assert.fail('closed centre should not stop escape'); },
    });
});

test('mobile swipe left invokes the existing clear action', () => {
    const previousWindow = globalThis.window;
    globalThis.window = {
        matchMedia: () => ({ matches: true }),
        setTimeout: callback => callback(),
    };

    try {
        const { item, content, clicked } = createSwipeItem();
        item.startSwipe(pointerEvent({ clientX: 200 }));
        item.trackSwipe(pointerEvent({ clientX: 90 }));
        item.finishSwipe(pointerEvent({ clientX: 90 }));

        assert.equal(clicked.length, 1);
        assert.equal(clicked[0], 'button[data-notification-action="clear"]');
        assert.equal(item.$root.dataset.swipePending, 'left');
        assert.equal(content.style.transform, 'translateX(-320px)');
        assert.equal(item.$root.style.height, '0px', 'the row folds away before the delete is sent');
    } finally {
        globalThis.window = previousWindow;
    }
});

test('mobile swipe right marks an unread notification as read', () => {
    const previousWindow = globalThis.window;
    globalThis.window = {
        matchMedia: () => ({ matches: true }),
        setTimeout,
    };

    try {
        const { item, clicked } = createSwipeItem();
        item.startSwipe(pointerEvent({ clientX: 40 }));
        item.trackSwipe(pointerEvent({ clientX: 150 }));
        item.finishSwipe(pointerEvent({ clientX: 150 }));

        assert.equal(clicked.length, 1);
        assert.equal(clicked[0], 'button[data-notification-action="mark-read"]');
        assert.equal(item.$root.dataset.swipePending, 'right');
    } finally {
        globalThis.window = previousWindow;
    }
});

// The CSS colours the item behind a sliding notification from the <li>'s
// data-swipe-direction; it was set on the content the handlers sit on, so the
// colour and icon never showed.
test('dragging a notification marks the <li> with the direction it is going', () => {
    const previousWindow = globalThis.window;
    globalThis.window = { matchMedia: () => ({ matches: true }), setTimeout };

    try {
        const { item, content } = createSwipeItem();
        item.startSwipe(pointerEvent({ clientX: 200 }));
        item.trackSwipe(pointerEvent({ clientX: 180 }));
        assert.equal(item.$root.dataset.swipeDirection, 'left');
        assert.equal(item.$root.dataset.swipeReady, 'false');
        item.trackSwipe(pointerEvent({ clientX: 100 }));
        assert.equal(item.$root.dataset.swipeReady, 'true');
        assert.equal(content.dataset.swipeDirection, undefined);

        item.trackSwipe(pointerEvent({ clientX: 300 }));
        assert.equal(item.$root.dataset.swipeDirection, 'right');
        item.cancelSwipe(pointerEvent());
        assert.equal(item.$root.dataset.swipeDirection, undefined);
    } finally {
        globalThis.window = previousWindow;
    }
});

test('a cleared row is sent only after it has folded away, and comes back if the delete fails', () => {
    const previousWindow = globalThis.window;
    const timers = [];
    globalThis.window = {
        matchMedia: query => ({ matches: !query.includes('reduced-motion') }),
        setTimeout: (callback, ms) => timers.push({ callback, ms }),
    };
    const runNextTimer = () => timers.shift().callback();

    try {
        const { item, content, clicked } = createSwipeItem();
        item.startSwipe(pointerEvent({ clientX: 200 }));
        item.trackSwipe(pointerEvent({ clientX: 90 }));
        item.finishSwipe(pointerEvent({ clientX: 90 }));
        assert.equal(content.style.transform, 'translateX(-320px)');
        assert.equal(clicked.length, 0, 'not while it slides');

        runNextTimer();
        assert.equal(item.$root.style.height, '0px');
        assert.equal(clicked.length, 0, 'not while it folds');

        runNextTimer();
        assert.equal(clicked.length, 1);

        item.finishSwipeRequest({ detail: { ctx: { response: { status: 500 } } } });
        assert.equal(item.$root.style.height, '96px', 'unfolds again');
        assert.equal(item.$root.style.opacity, '');
        assert.equal(content.style.transform, '');
        assert.equal(item.swipePending, false);
    } finally {
        globalThis.window = previousWindow;
    }
});

// The swipe found its button by the translated label: a label with a double
// quote made the selector invalid (querySelector throws) and the swipe broke.
test('a swipe finds its button whatever the labels say', () => {
    const previousWindow = globalThis.window;
    globalThis.window = { matchMedia: () => ({ matches: true }), setTimeout: callback => callback() };
    registerI18n({
        getElementById: () => ({
            getAttribute: () => JSON.stringify({
                'ui.notifications.clear_aria': 'Clear the "done" notification',
                'ui.notifications.mark_read_aria': 'Mark as "read"',
            }),
        }),
    });

    try {
        const { item, clicked } = createSwipeItem();
        const buttons = [
            { action: 'clear', label: 'Clear the "done" notification' },
            { action: 'mark-read', label: 'Mark as "read"' },
        ];
        item.$root.querySelector = selector => {
            // As the DOM does: a quote inside a quoted value ends it early.
            if ((selector.match(/"/g) || []).length !== 2) throw new SyntaxError(`'${selector}' is not a valid selector`);
            const button = buttons.find(b => selector === `button[data-notification-action="${b.action}"]`);
            return button ? { click: () => clicked.push(button.action) } : null;
        };
        item.startSwipe(pointerEvent({ clientX: 200 }));
        item.trackSwipe(pointerEvent({ clientX: 90 }));
        item.finishSwipe(pointerEvent({ clientX: 90 }));
        assert.deepEqual(clicked, ['clear']);
    } finally {
        globalThis.window = previousWindow;
        registerI18n({
            getElementById: () => ({
                getAttribute: () => JSON.stringify({
                    'ui.notifications.clear_aria': 'Clear notification',
                    'ui.notifications.mark_read_aria': 'Mark notification as read',
                }),
            }),
        });
    }
});

test('right swipe on a read notification and vertical scrolling do not act', () => {
    const previousWindow = globalThis.window;
    globalThis.window = {
        matchMedia: () => ({ matches: true }),
        setTimeout,
    };

    try {
        const { item, clicked } = createSwipeItem({ read: true });
        let prevented = false;
        item.startSwipe(pointerEvent({ clientX: 40, clientY: 40 }));
        item.trackSwipe(pointerEvent({
            clientX: 48,
            clientY: 150,
            preventDefault() { prevented = true; },
        }));
        item.finishSwipe(pointerEvent({ clientX: 48, clientY: 150 }));

        assert.equal(prevented, false);
        assert.deepEqual(clicked, []);

        item.startSwipe(pointerEvent({ clientX: 40 }));
        item.trackSwipe(pointerEvent({ clientX: 150 }));
        item.finishSwipe(pointerEvent({ clientX: 150 }));
        assert.deepEqual(clicked, []);
    } finally {
        globalThis.window = previousWindow;
    }
});

test('swipe stays disabled for mouse pointers and desktop viewports', () => {
    const previousWindow = globalThis.window;
    globalThis.window = {
        matchMedia: () => ({ matches: false }),
        setTimeout,
    };

    try {
        const { item } = createSwipeItem();
        item.startSwipe(pointerEvent());
        assert.equal(item.swipePointerId, null);

        globalThis.window.matchMedia = () => ({ matches: true });
        item.startSwipe(pointerEvent({ pointerType: 'mouse' }));
        assert.equal(item.swipePointerId, null);
    } finally {
        globalThis.window = previousWindow;
    }
});

test('a press that began inside the notification centre and ended outside it leaves it open', () => {
    const previousWindow = globalThis.window;
    const windowListeners = new Map();
    globalThis.window = {
        addEventListener(name, callback) { windowListeners.set(name, callback); },
        removeEventListener(name) { windowListeners.delete(name); },
    };

    try {
        const centre = persistedNotifications();
        centre.init();
        centre.slideOverOpen = true;

        const panelText = { closest: selector => (selector === '#ir-persisted-notifications-panel' ? {} : null) };
        windowListeners.get('pointerdown')({ target: panelText });
        centre.handleClickOutside();
        assert.equal(centre.slideOverOpen, true);

        windowListeners.get('pointerdown')({ target: { closest: () => null } });
        centre.handleClickOutside();
        assert.equal(centre.slideOverOpen, false);

        centre.destroy();
        assert.equal(windowListeners.has('pointerdown'), false);
    } finally {
        globalThis.window = previousWindow;
    }
});
