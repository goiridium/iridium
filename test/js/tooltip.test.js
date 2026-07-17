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
