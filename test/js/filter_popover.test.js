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

// Escape closed the popup along with the list or the calendar open in it.
test('Escape leaves the filter popover to what is open in it', () => {
    const popover = createFilterPopover();
    popover.popoverOpen = true;
    popover.isModalFilterOpen = true;
    let used = 0;
    const escape = { detail: { reason: 'escape' }, preventDefault: () => { used++; } };

    popover.closeFromGlobalEvent(escape);
    assert.equal(popover.popoverOpen, true);
    assert.equal(used, 0, 'what closes marks the key used');

    popover.closeFromGlobalEvent(escape);
    assert.equal(popover.popoverOpen, false);
    assert.equal(used, 1);
});
