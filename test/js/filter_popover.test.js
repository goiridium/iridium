import test from 'node:test';
import assert from 'node:assert/strict';

import createFilterPopover from '../../static/js/components/filter_popover.js';

// A filter's label tooltip opens in the document body, outside the popover.
test('a click on a tooltip leaves the filter popover open', () => {
    const popover = createFilterPopover();
    popover.popoverOpen = true;

    popover.handleClickAway({ target: { closest: selector => (selector.includes('.ir-tooltip') ? {} : null) } });
    assert.equal(popover.popoverOpen, true);

    popover.handleClickAway({ target: { closest: () => null } });
    assert.equal(popover.popoverOpen, false);
});
