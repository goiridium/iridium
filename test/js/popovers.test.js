import test from 'node:test';
import assert from 'node:assert/strict';

import { createPopoverPointerDistanceCloser, POPOVER_CLOSE_ALL_EVENT, registerGlobalPopoverCloseEvents } from '../../static/js/utils/popovers.js';

const elementAt = (left, top, right, bottom) => {
    const element = {
        getBoundingClientRect: () => ({ left, top, right, bottom }),
    };
    element.contains = target => target === element;
    return element;
};

test('popover pointer distance keeps the trigger and panel as one safe region', () => {
    let pointerMove;
    let closed = 0;
    let open = true;
    const previousWindow = globalThis.window;
    globalThis.window = {
        addEventListener(name, handler) {
            assert.equal(name, 'pointermove');
            pointerMove = handler;
        },
        removeEventListener() {},
    };

    try {
        const anchor = elementAt(10, 10, 40, 40);
        const popover = elementAt(10, 50, 210, 250);
        const closer = createPopoverPointerDistanceCloser({
            getAnchor: () => anchor,
            getPopover: () => popover,
            isOpen: () => open,
            close: () => { closed++; open = false; },
        });

        closer.start();
        pointerMove({ clientX: 45, clientY: 45, target: anchor });
        pointerMove({ clientX: 45, clientY: 45, target: {} });
        assert.equal(closed, 0);

        pointerMove({ clientX: 500, clientY: 500, target: {} });
        assert.equal(closed, 1);
    } finally {
        globalThis.window = previousWindow;
    }
});

test('popover pointer distance can pause while a nested popover is open', () => {
    let pointerMove;
    let ignored = true;
    let closed = 0;
    const previousWindow = globalThis.window;
    globalThis.window = {
        addEventListener(_name, handler) { pointerMove = handler; },
        removeEventListener() {},
    };

    try {
        const popover = elementAt(0, 20, 100, 100);
        popover.matches = selector => selector === ':hover';
        const closer = createPopoverPointerDistanceCloser({
            getAnchor: () => elementAt(0, 0, 10, 10),
            getPopover: () => popover,
            isOpen: () => true,
            close: () => { closed++; },
            shouldIgnore: () => ignored,
        });

        closer.start();
        pointerMove({ clientX: 500, clientY: 500, target: {} });
        assert.equal(closed, 0);

        ignored = false;
        pointerMove({ clientX: 500, clientY: 500, target: {} });
        assert.equal(closed, 1);
    } finally {
        globalThis.window = previousWindow;
    }
});

// A key opened the menu while the mouse rested elsewhere, and its first move
// closed it.
test('a mouse that has not been on a popover does not close it', () => {
    let pointerMove;
    let closed = 0;
    let hovered = false;
    const previousWindow = globalThis.window;
    globalThis.window = {
        addEventListener(_name, handler) { pointerMove = handler; },
        removeEventListener() {},
    };

    try {
        const anchor = elementAt(0, 0, 10, 10);
        anchor.matches = selector => selector === ':hover' && hovered;
        const popover = elementAt(0, 20, 100, 100);
        const closer = createPopoverPointerDistanceCloser({
            getAnchor: () => anchor,
            getPopover: () => popover,
            isOpen: () => true,
            close: () => { closed++; },
        });
        const farAway = { clientX: 500, clientY: 500, target: {} };

        closer.start();
        pointerMove(farAway);
        assert.equal(closed, 0);
        pointerMove({ clientX: 50, clientY: 50, target: popover });
        pointerMove(farAway);
        assert.equal(closed, 1, 'it has been on it and left');

        closer.start();
        pointerMove(farAway);
        assert.equal(closed, 1, 'opened again, it counts from there');

        hovered = true;
        closer.start();
        pointerMove(farAway);
        assert.equal(closed, 2, 'it was on the trigger, which it clicked');
    } finally {
        globalThis.window = previousWindow;
    }
});

// A field's tooltip opens in the document body, and can reach far from the
// popover it was shown from.
test('popover pointer distance stays open while the pointer is over a tooltip', () => {
    let pointerMove;
    let closed = 0;
    const previousWindow = globalThis.window;
    globalThis.window = {
        addEventListener(_name, handler) { pointerMove = handler; },
        removeEventListener() {},
    };

    try {
        const popover = elementAt(0, 20, 100, 100);
        popover.matches = selector => selector === ':hover';
        const closer = createPopoverPointerDistanceCloser({
            getAnchor: () => elementAt(0, 0, 10, 10),
            getPopover: () => popover,
            isOpen: () => true,
            close: () => { closed++; },
        });

        closer.start();
        const tooltip = { closest: selector => (selector === '.ir-tooltip' ? {} : null) };
        pointerMove({ clientX: 500, clientY: 500, target: tooltip });
        assert.equal(closed, 0);

        pointerMove({ clientX: 500, clientY: 500, target: {} });
        assert.equal(closed, 1);
    } finally {
        globalThis.window = previousWindow;
    }
});

// A modal closed for the Escape that closed a list, a calendar or a menu open
// in it. It leaves a key that is marked used.
test('an Escape that closes a popup is marked used, any other is not', () => {
    const previousWindow = globalThis.window;
    const previousDocument = globalThis.document;
    let confirming = false;
    globalThis.window = new EventTarget();
    globalThis.document = { querySelector: () => (confirming ? {} : null) };
    const used = (key, within = '') => {
        const event = new Event('keydown', { cancelable: true });
        event.key = key;
        Object.defineProperty(event, 'target', { value: { closest: selector => (selector === within ? {} : null) } });
        window.dispatchEvent(event);
        return event.defaultPrevented;
    };

    try {
        registerGlobalPopoverCloseEvents();
        assert.equal(used('Escape'), false, 'nothing is open');

        let open = true;
        window.addEventListener(POPOVER_CLOSE_ALL_EVENT, event => {
            if (!open) return;
            open = false;
            event.preventDefault();
        });
        assert.equal(used('Tab'), false);
        assert.equal(open, true);
        assert.equal(used('Escape'), true);
        assert.equal(open, false);
        assert.equal(used('Escape'), false, 'the popup has closed');

        open = true;
        assert.equal(used('Escape', '[data-submenu-panel]'), true, 'a submenu closes for it');
        assert.equal(open, true, 'and its menu stays');

        confirming = true;
        assert.equal(used('Escape'), false, 'the browser cancels a confirmation');
        assert.equal(open, false);
    } finally {
        globalThis.window = previousWindow;
        globalThis.document = previousDocument;
    }
});
