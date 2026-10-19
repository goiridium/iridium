import test from 'node:test';
import assert from 'node:assert/strict';

import { createPopoverPointerDistanceCloser } from '../../static/js/utils/popovers.js';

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
        const closer = createPopoverPointerDistanceCloser({
            getAnchor: () => elementAt(0, 0, 10, 10),
            getPopover: () => elementAt(0, 20, 100, 100),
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
        const closer = createPopoverPointerDistanceCloser({
            getAnchor: () => elementAt(0, 0, 10, 10),
            getPopover: () => elementAt(0, 20, 100, 100),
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
