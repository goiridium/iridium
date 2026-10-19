import test from 'node:test';
import assert from 'node:assert/strict';

import createTooltip from '../../static/js/components/tooltip.js';

function navigationTooltip(side, sidebarState) {
    const tooltip = createTooltip();
    tooltip.$el = {
        dataset: {
            tooltipDelay: '0',
            tooltipMiniOnly: 'true',
        },
        closest: () => ({ dataset: { side, sidebarState } }),
    };
    return tooltip;
}

test('navigation tooltip opens in a mini side navigation', () => {
    const tooltip = navigationTooltip('left', 'mini');

    tooltip.show();

    assert.equal(tooltip.open, true);
});

test('navigation tooltip stays closed when labels are already visible', () => {
    for (const [side, state] of [['left', 'full'], ['top', 'full']]) {
        const tooltip = navigationTooltip(side, state);

        tooltip.show();

        assert.equal(tooltip.open, false);
    }
});

test('teleported tooltip stays mounted until its leave transition finishes', () => {
    const previousSetTimeout = globalThis.setTimeout;
    const previousClearTimeout = globalThis.clearTimeout;
    let finishLeave;
    globalThis.setTimeout = callback => {
        finishLeave = callback;
        return 1;
    };
    globalThis.clearTimeout = () => {};

    try {
        const tooltip = navigationTooltip('left', 'mini');
        tooltip.show();
        tooltip.hide();

        assert.equal(tooltip.open, false);
        assert.equal(tooltip.rendered, true);

        finishLeave();
        assert.equal(tooltip.rendered, false);
    } finally {
        globalThis.setTimeout = previousSetTimeout;
        globalThis.clearTimeout = previousClearTimeout;
    }
});

test('tooltip does not reopen after hide invalidates its pending mount', () => {
    const tooltip = navigationTooltip('left', 'mini');
    const callbacks = [];
    tooltip.$nextTick = callback => callbacks.push(callback);

    tooltip.show();
    tooltip.hide();
    callbacks.forEach(callback => callback());

    assert.equal(tooltip.open, false);
});

// WCAG 1.4.13: a shown tooltip can be dismissed without moving the pointer
// or focus, and the Escape isn't also taken by the sidebar's shortcut.
test('Escape hides a shown tooltip and marks the key used', () => {
    const previousWindow = globalThis.window;
    const windowListeners = new Map();
    globalThis.window = {
        addEventListener: (type, handler) => windowListeners.set(type, handler),
        removeEventListener: (type, handler) => {
            if (windowListeners.get(type) === handler) windowListeners.delete(type);
        },
        setTimeout: globalThis.setTimeout,
        clearTimeout: globalThis.clearTimeout,
    };
    try {
        const tooltip = createTooltip();
        tooltip.$el = { dataset: { tooltipDelay: '0' }, addEventListener() {}, removeEventListener() {} };
        tooltip.init();
        tooltip.show();
        assert.equal(tooltip.open, true);

        let prevented = false;
        windowListeners.get('keydown')({ key: 'Escape', preventDefault: () => { prevented = true; } });

        assert.equal(tooltip.open, false);
        assert.equal(prevented, true);
        assert.equal(windowListeners.has('keydown'), false, 'the listener is only held while shown');
    } finally {
        globalThis.window = previousWindow;
    }
});

test('an info tooltip stays open while the pointer crosses onto it', () => {
    const previousSetTimeout = globalThis.setTimeout;
    const previousClearTimeout = globalThis.clearTimeout;
    const timers = [];
    globalThis.setTimeout = callback => timers.push(callback);
    globalThis.clearTimeout = id => { timers[id - 1] = null; };
    const runTimers = () => timers.splice(0).forEach(callback => callback?.());
    try {
        const tooltip = createTooltip();
        tooltip.$el = { dataset: { tooltipDelay: '0', tooltipInfo: 'true' }, addEventListener() {}, removeEventListener() {} };
        tooltip.init();
        tooltip.show();

        tooltip.leave();
        assert.equal(tooltip.open, true, 'it waits before closing');
        tooltip.keepOpen();
        runTimers();
        assert.equal(tooltip.open, true, 'the pointer reached it in time');

        tooltip.leave();
        runTimers();
        assert.equal(tooltip.open, false);
    } finally {
        globalThis.setTimeout = previousSetTimeout;
        globalThis.clearTimeout = previousClearTimeout;
    }
});
