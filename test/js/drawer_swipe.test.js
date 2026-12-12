import test from 'node:test';
import assert from 'node:assert/strict';

import {
    drawerSwipeAction,
    hasOwnSidewaysGesture,
} from '../../static/js/utils/drawer_swipe.js';
import createSidebar from '../../static/js/components/sidebar.js';

const at = (x, y = 300, t = 0) => ({ x, y, t });

test('a sideways swipe anywhere opens the drawer, closes it, or opens notifications', () => {
    assert.equal(drawerSwipeAction(at(150), at(260, 310, 200), { open: false }), 'open');
    assert.equal(drawerSwipeAction(at(250), at(120, 300, 200), { open: true }), 'close');
    assert.equal(drawerSwipeAction(at(120), at(250, 300, 200), { open: true }), null);
    assert.equal(drawerSwipeAction(at(250), at(120, 300, 200), { open: false, notifications: true }), 'notifications');
    assert.equal(drawerSwipeAction(at(250), at(120, 300, 200), { open: false }), null,
        'without a notification centre a leftward swipe does nothing');
    assert.equal(drawerSwipeAction(at(120), at(250, 300, 200), { open: false, notificationsOpen: true }), 'close-notifications');
    assert.equal(drawerSwipeAction(at(250), at(120, 300, 200), { open: false, notificationsOpen: true }), null,
        'with notifications open, a leftward swipe does nothing');
    assert.equal(drawerSwipeAction(at(250), at(120, 300, 200), { open: false, rtl: true }), 'open',
        'a right-hand drawer opens the other way');
});

test('short, slow or mostly vertical moves are not swipes', () => {
    assert.equal(drawerSwipeAction(at(150), at(190, 300, 100), { open: false }), null, 'too short');
    assert.equal(drawerSwipeAction(at(150), at(290, 300, 2000), { open: false }), null, 'too slow');
    assert.equal(drawerSwipeAction(at(150), at(260, 380, 200), { open: false }), null, 'a scroll that drifts');
});

const node = (props = {}) => ({
    nodeType: 1, scrollWidth: 10, clientWidth: 10, parentElement: null,
    matches: () => false, overflowX: 'visible', ...props,
});

test('a touch on something with its own sideways gesture is left to it', t => {
    const saved = globalThis.getComputedStyle;
    globalThis.getComputedStyle = el => ({ overflowX: el.overflowX });
    t.after(() => { globalThis.getComputedStyle = saved; });

    const table = node({ scrollWidth: 900, clientWidth: 390, overflowX: 'auto' });
    assert.equal(hasOwnSidewaysGesture(node({ parentElement: table })), true, 'inside a wide table');
    const clipped = node({ scrollWidth: 900, clientWidth: 390, overflowX: 'clip' });
    assert.equal(hasOwnSidewaysGesture(node({ parentElement: clipped })), false, 'clipped overflow does not scroll');
    assert.equal(hasOwnSidewaysGesture(node({ matches: selector => selector.includes('input') })), true, 'a form control');
    const toast = node({ matches: selector => selector.split(', ').includes('.ir-toast-item') });
    assert.equal(hasOwnSidewaysGesture(node({ parentElement: toast })), true, 'a toast, which a swipe dismisses');
    assert.equal(hasOwnSidewaysGesture(node()), false);
});

function phoneSidebar({ mobile = true, notifications = false, notificationsOpen = false } = {}) {
    const saved = ['window', 'document', 'Alpine', 'localStorage', 'requestAnimationFrame', 'CustomEvent'].map(name => [name, globalThis[name]]);
    const dispatched = [];
    const layer = {};
    const windowListeners = {};
    const target = { addEventListener() {}, removeEventListener() {} };
    globalThis.window = {
        innerWidth: 390,
        addEventListener: (name, handler) => { (windowListeners[name] ||= []).push(handler); },
        removeEventListener() {},
        dispatchEvent: event => dispatched.push(event.type),
    };
    globalThis.CustomEvent = class { constructor(type) { this.type = type; } };
    globalThis.document = {
        ...target,
        body: target,
        querySelector: selector => {
            if (notifications && selector === '.ir-persisted-notifications-layer') return layer;
            if (notificationsOpen && selector === '.ir-persisted-notifications-layer-open') return layer;
            return null;
        },
        // dialog[open] and an open notification centre: none here.
    };
    globalThis.localStorage = { getItem: () => null, setItem() {} };
    globalThis.requestAnimationFrame = () => {};
    const stores = {
        pageDim: { isMobile: () => mobile },
        nav: { setLayout() {}, closeFlyout() {}, scrollActiveIntoView() {} },
    };
    globalThis.Alpine = { store: (name, value) => (value === undefined ? stores[name] ?? null : (stores[name] = value)) };
    const sidebar = createSidebar();
    sidebar.$el = { dataset: { navStyle: '"left"' }, querySelector: () => null };
    sidebar.init();
    const fire = (name, event) => (windowListeners[name] || []).forEach(handler => handler(event));
    const swipe = (fromX, toX, ms = 200, { onNotification = false } = {}) => {
        const target = {
            nodeType: 1, scrollWidth: 0, clientWidth: 0, parentElement: null, matches: () => false,
            closest: selector => (onNotification && selector === '.ir-persisted-notification' ? {} : null),
        };
        fire('touchstart', { target, timeStamp: 0, touches: [{ clientX: fromX, clientY: 300 }] });
        fire('touchend', { timeStamp: ms, changedTouches: [{ clientX: toX, clientY: 305 }] });
    };
    return {
        sidebar,
        swipe,
        dispatched,
        restore: () => saved.forEach(([name, value]) => { globalThis[name] = value; }),
    };
}

test('on a phone, a swipe right from mid-screen opens the drawer and a swipe back closes it', () => {
    const phone = phoneSidebar();
    try {
        assert.equal(phone.sidebar.sidebarState, 'hidden');
        phone.swipe(150, 170);
        assert.equal(phone.sidebar.sidebarState, 'hidden', 'a short move does nothing');
        phone.swipe(150, 300);
        assert.equal(phone.sidebar.sidebarState, 'full');
        phone.swipe(250, 80);
        assert.equal(phone.sidebar.sidebarState, 'hidden');
    } finally {
        phone.restore();
    }
});

test('the swipe does nothing on a desktop', () => {
    const desktop = phoneSidebar({ mobile: false });
    try {
        const before = desktop.sidebar.sidebarState;
        desktop.swipe(30, 180);
        desktop.swipe(250, 80);
        assert.equal(desktop.sidebar.sidebarState, before);
    } finally {
        desktop.restore();
    }
});

test('on a phone, a swipe left from mid-screen opens the notification centre', () => {
    const phone = phoneSidebar({ notifications: true });
    try {
        phone.swipe(250, 100);
        assert.deepEqual(phone.dispatched, ['iridium:persisted-notifications-open']);
        assert.equal(phone.sidebar.sidebarState, 'hidden');
    } finally {
        phone.restore();
    }

    const without = phoneSidebar();
    try {
        without.swipe(250, 100);
        assert.deepEqual(without.dispatched, [], 'a panel without a notification centre ignores it');
    } finally {
        without.restore();
    }
});

test('with the notification centre open, a swipe right off a notification closes it', () => {
    const phone = phoneSidebar({ notifications: true, notificationsOpen: true });
    try {
        phone.swipe(120, 280, 200, { onNotification: true });
        assert.deepEqual(phone.dispatched, [], 'a notification keeps its own swipe');
        phone.swipe(120, 280);
        assert.deepEqual(phone.dispatched, ['iridium:persisted-notifications-close']);
        assert.equal(phone.sidebar.sidebarState, 'hidden', 'the drawer stays closed');
    } finally {
        phone.restore();
    }
});
