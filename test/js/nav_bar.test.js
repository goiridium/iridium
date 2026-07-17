import test from 'node:test';
import assert from 'node:assert/strict';

import createNavBar from '../../static/js/components/nav_bar.js';

test('vertical mouse wheel movement scrolls an overflowing topbar horizontally', () => {
    const nav = createNavBar();
    const section = { scrollWidth: 600, clientWidth: 300, scrollLeft: 40 };
    let prevented = false;

    nav.handleTopbarWheel({
        currentTarget: section,
        deltaX: 0,
        deltaY: 80,
        preventDefault() { prevented = true; },
    });

    assert.equal(section.scrollLeft, 120);
    assert.equal(prevented, true);
});

test('topbar wheel handling leaves trackpad horizontal movement alone', () => {
    const nav = createNavBar();
    const section = { scrollWidth: 600, clientWidth: 300, scrollLeft: 40 };
    let prevented = false;

    nav.handleTopbarWheel({
        currentTarget: section,
        deltaX: 90,
        deltaY: 10,
        preventDefault() { prevented = true; },
    });

    assert.equal(section.scrollLeft, 40);
    assert.equal(prevented, false);
});
