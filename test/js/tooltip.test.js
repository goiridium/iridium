import test from 'node:test';
import assert from 'node:assert/strict';

import createTooltip from '../../static/js/components/tooltip.js';

function navigationTooltip(side, sidebarState, sidebarStyle = 'classic') {
    const tooltip = createTooltip();
    tooltip.$el = {
        dataset: {
            tooltipDelay: '0',
            tooltipMiniOnly: 'true',
        },
        closest: () => ({
            dataset: { side, sidebarState },
            closest: selector => selector === `[data-sidebar-style="${sidebarStyle}"]` ? {} : null,
        }),
    };
    return tooltip;
}

test('navigation tooltip opens in a mini side navigation', () => {
    const tooltip = navigationTooltip('left', 'mini');

    tooltip.show();

    assert.equal(tooltip.open, true);
});

test('navigation tooltip stays closed on the modern rail, which opens to show its labels', () => {
    const tooltip = navigationTooltip('left', 'mini', 'modern');

    tooltip.show();

    assert.equal(tooltip.open, false);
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

        const close = windowListeners.get('iridium:popover-close-all');
        close({ detail: { reason: 'popover-opened' } });
        assert.equal(tooltip.open, true, 'a popup that opens leaves it');

        let prevented = false;
        close({ detail: { reason: 'escape' }, preventDefault: () => { prevented = true; } });

        assert.equal(tooltip.open, false);
        assert.equal(prevented, true);
        assert.equal(windowListeners.size, 0, 'the listener is only held while shown');
    } finally {
        globalThis.window = previousWindow;
    }
});

function initializedTooltip(dataset = {}) {
    const listeners = new Map();
    const tooltip = createTooltip();
    tooltip.$el = {
        dataset: { tooltipDelay: '0', ...dataset },
        addEventListener: (type, handler) => listeners.set(type, handler),
        removeEventListener: type => listeners.delete(type),
        contains: target => target === tooltip.$el,
    };
    tooltip.init();
    return { tooltip, listeners };
}

// Touch has no hover: a tap only sends compatibility mouse events afterwards,
// which left a button's tooltip up until the next tap somewhere else.
test('a touch does not open a tooltip as hover; a mouse does', () => {
    const { tooltip, listeners } = initializedTooltip();

    listeners.get('pointerenter')({ pointerType: 'touch' });
    assert.equal(tooltip.open, false);

    listeners.get('pointerenter')({ pointerType: 'mouse' });
    assert.equal(tooltip.open, true);
});

test('only focus from the keyboard opens a tooltip', () => {
    const { tooltip, listeners } = initializedTooltip();

    listeners.get('focusin')({ target: { matches: () => false } });
    assert.equal(tooltip.open, false);

    listeners.get('focusin')({ target: { matches: selector => selector === ':focus-visible' } });
    assert.equal(tooltip.open, true);
});

// A tap on a field's info icon went through to the label, which focused the
// field instead of showing its help.
test('a tap opens and closes an info tooltip and never reaches the field label', () => {
    const previousDocument = globalThis.document;
    const documentListeners = new Map();
    globalThis.document = {
        addEventListener: (type, handler) => documentListeners.set(type, handler),
        removeEventListener: (type, handler) => {
            if (documentListeners.get(type) === handler) documentListeners.delete(type);
        },
    };
    try {
        const { tooltip, listeners } = initializedTooltip({ tooltipInfo: 'true' });
        const tap = () => {
            let prevented = false;
            listeners.get('pointerdown')({ pointerType: 'touch' });
            listeners.get('click')({ preventDefault: () => { prevented = true; } });
            return prevented;
        };

        assert.equal(tap(), true);
        assert.equal(tooltip.open, true);
        assert.equal(tap(), true);
        assert.equal(tooltip.open, false);

        tap();
        const onTooltip = { closest: selector => (selector === '.ir-tooltip' ? {} : null) };
        documentListeners.get('pointerdown')({ target: onTooltip });
        assert.equal(tooltip.open, true, 'a tap on the tooltip keeps it open');

        documentListeners.get('pointerdown')({ target: { closest: () => null } });
        assert.equal(tooltip.open, false, 'a tap elsewhere closes it');
        assert.equal(documentListeners.has('pointerdown'), false);
    } finally {
        globalThis.document = previousDocument;
    }
});

test('a click on an info icon keeps the tooltip its hover opened', () => {
    const { tooltip, listeners } = initializedTooltip({ tooltipInfo: 'true' });
    listeners.get('pointerenter')({ pointerType: 'mouse' });

    let prevented = false;
    listeners.get('pointerdown')({ pointerType: 'mouse' });
    listeners.get('click')({ preventDefault: () => { prevented = true; } });

    assert.equal(prevented, true);
    assert.equal(tooltip.open, true);
});

test('an info tooltip stays open while the pointer crosses onto it', () => {
    const previousSetTimeout = globalThis.setTimeout;
    const previousClearTimeout = globalThis.clearTimeout;
    const timers = [];
    globalThis.setTimeout = callback => timers.push(callback);
    globalThis.clearTimeout = id => { timers[id - 1] = null; };
    const runTimers = () => timers.splice(0).forEach(callback => callback?.());
    try {
        const { tooltip, listeners } = initializedTooltip({ tooltipInfo: 'true' });
        listeners.get('pointerenter')({ pointerType: 'mouse' });

        listeners.get('pointerleave')({ pointerType: 'mouse' });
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

test('a tooltip is no taller than the room above or below its trigger', () => {
    const previousWindow = globalThis.window;
    globalThis.window = { innerHeight: 600 };
    try {
        const tooltip = createTooltip();
        tooltip.$refs = { tooltipTrigger: { getBoundingClientRect: () => ({ top: 400, bottom: 412 }) } };

        assert.deepEqual(tooltip.tooltipStyle(), { maxHeight: '384px' });
    } finally {
        globalThis.window = previousWindow;
    }
});
