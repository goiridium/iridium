import test from 'node:test';
import assert from 'node:assert/strict';

import createTooltip from '../../static/js/components/tooltip.js';

function expandedSidebarTooltip(side, sidebarState) {
    const tooltip = createTooltip();
    tooltip.$el = {
        dataset: {
            tooltipDelay: '0',
            tooltipExpandedSidebarOnly: 'true',
        },
        closest: () => ({ dataset: { side, sidebarState } }),
    };
    return tooltip;
}

test('navigation group tooltip opens in an expanded side navigation', () => {
    const tooltip = expandedSidebarTooltip('left', 'full');

    tooltip.show();

    assert.equal(tooltip.open, true);
});

test('navigation group tooltip stays closed when its flyout owns mini or top navigation', () => {
    for (const [side, state] of [['left', 'mini'], ['top', 'full']]) {
        const tooltip = expandedSidebarTooltip(side, state);

        tooltip.show();

        assert.equal(tooltip.open, false);
    }
});
