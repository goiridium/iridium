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
