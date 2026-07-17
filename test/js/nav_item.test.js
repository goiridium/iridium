import test from 'node:test';
import assert from 'node:assert/strict';

import createNavItem, {
    FLYOUT_MAX_HEIGHT,
    applyFlyoutAvailableHeight,
    flyoutBoundaryPadding,
    flyoutPlacementForSide,
    recursiveFlyoutReference,
} from '../../static/js/components/nav_item.js';

test('top navigation toggle opens and closes its flyout', () => {
    const previousAlpine = globalThis.Alpine;
    const previousDocument = globalThis.document;
    let activePath = '';
    const nav = {
        isFlyoutOpen(path) { return activePath === path; },
        openFlyoutFor(path) { activePath = path; },
        closeFlyout() { activePath = ''; },
    };
    globalThis.Alpine = { store: () => nav };
    globalThis.document = { querySelector: () => ({ dataset: { side: 'top' } }) };

    try {
        const item = createNavItem();
        item.parentUrl = '/events';
        item.$nextTick = () => {};

        item.toggle();
        assert.equal(activePath, '/events');

        item.toggle();
        assert.equal(activePath, '');
    } finally {
        globalThis.Alpine = previousAlpine;
        globalThis.document = previousDocument;
    }
});

test('a recursive side flyout uses its parent panel edge and trigger row height', () => {
    const parent = { getBoundingClientRect: () => ({ left: 50, right: 250, width: 200 }) };
    const trigger = {
        closest: () => parent,
        getBoundingClientRect: () => ({ left: 60, right: 240, top: 80, bottom: 112, width: 180, height: 32 }),
    };

    assert.deepEqual(recursiveFlyoutReference(trigger, 'left').getBoundingClientRect(), {
        x: 50, y: 80, left: 50, right: 250, top: 80, bottom: 112, width: 200, height: 32,
    });
});

test('flyout placement follows the navigation edge', () => {
    assert.equal(flyoutPlacementForSide('top'), 'bottom-start');
    assert.equal(flyoutPlacementForSide('top', true), 'right-start');
    assert.equal(flyoutPlacementForSide('right'), 'left-start');
    assert.equal(flyoutPlacementForSide('left'), 'right-start');
});

test('full side navigation does not activate hover flyouts', () => {
    const previousAlpine = globalThis.Alpine;
    const previousDocument = globalThis.document;
    let closed = false;
    globalThis.Alpine = { store: () => ({ closeFlyout() { closed = true; } }) };
    globalThis.document = {
        querySelector: () => ({ dataset: { side: 'left', sidebarState: 'full' } }),
    };

    try {
        const item = createNavItem();
        item.openFlyout();
        assert.equal(closed, true);
    } finally {
        globalThis.Alpine = previousAlpine;
        globalThis.document = previousDocument;
    }
});

test('top navigation reserves the top bar and app footer boundaries', () => {
    const padding = flyoutBoundaryPadding(
        'top',
        800,
        { top: 40, bottom: 760 },
        { bottom: 88 },
    );

    assert.deepEqual(padding, { top: 96, right: 8, bottom: 48, left: 8 });
});

test('a tall recursive flyout uses the available height from Floating UI', () => {
    const flyout = { style: {} };

    applyFlyoutAvailableHeight(flyout, 487.9);

    assert.equal(flyout.style.maxHeight, FLYOUT_MAX_HEIGHT + 'px');
});

test('a flyout cannot exceed the usable application boundary', () => {
    const flyout = { style: {} };

    applyFlyoutAvailableHeight(flyout, 600, 172.8);

    assert.equal(flyout.style.maxHeight, '172px');
});
