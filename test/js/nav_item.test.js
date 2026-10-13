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
        sidebarSide: 'top',
        usesFlyouts() { return true; },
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
    globalThis.Alpine = { store: () => ({
        closeFlyout() { closed = true; },
        usesFlyouts() { return false; },
    }) };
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

test('flyout eligibility follows live navigation state before DOM attributes update', () => {
    const previousAlpine = globalThis.Alpine;
    const previousDocument = globalThis.document;
    const nav = {
        sidebarSide: 'left',
        sidebarState: 'mini',
        usesFlyouts() { return this.sidebarSide === 'top' || this.sidebarState === 'mini'; },
    };
    globalThis.Alpine = { store: () => nav };
    globalThis.document = {
        querySelector: () => ({ dataset: { side: 'left', sidebarState: 'full' } }),
    };

    try {
        const item = createNavItem();
        assert.equal(item.usesFlyouts(), true);
        assert.equal(item.sidebarState, 'mini');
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

test('applying the same available height does not rewrite the flyout size', () => {
    let writes = 0;
    const style = new Proxy({ maxHeight: '172px' }, {
        set(target, property, value) {
            writes++;
            target[property] = value;
            return true;
        },
    });

    applyFlyoutAvailableHeight({ style }, 600, 172.8);

    assert.equal(writes, 0);
});

test('closing a flyout invalidates pending positioning and releases auto update', () => {
    let stopped = 0;
    const item = createNavItem();
    item.positionRequestId = 4;
    item.stopFlyoutAutoUpdate = () => { stopped++; };

    item.stopFlyoutPositioning();

    assert.equal(item.positionRequestId, 5);
    assert.equal(stopped, 1);
    assert.equal(item.stopFlyoutAutoUpdate, null);
});

test('the flyout watcher releases positioning after a store-driven close', () => {
    const previousAlpine = globalThis.Alpine;
    let watchedProperty = '';
    let watchCallback = null;
    let stopped = 0;
    globalThis.Alpine = {
        store: () => ({
            path: '/events',
            normalize: value => value,
        }),
    };

    try {
        const item = createNavItem();
        item.$el = { dataset: { menuUrl: '/events', subUrls: '[]' } };
        item.$watch = (property, callback) => {
            watchedProperty = property;
            watchCallback = callback;
            return () => {};
        };
        item.stopFlyoutAutoUpdate = () => { stopped++; };

        item.init();
        watchCallback(false);

        assert.equal(watchedProperty, 'flyoutOpen');
        assert.equal(stopped, 1);
        assert.equal(item.stopFlyoutAutoUpdate, null);
    } finally {
        globalThis.Alpine = previousAlpine;
    }
});

// On a resource's record page (/admin/cities/1/view), which isn't in the
// sidebar, the resource's group matched neither its link nor its sub-links
// and rendered collapsed. A group with a branch prefix is the current branch
// on every page under it.
test('a resource group opens on its record pages', () => {
    const previousAlpine = globalThis.Alpine;
    const nav = { path: '/admin/cities/1/view', normalize: s => (s || '').replace(/\/+$/, '') };
    globalThis.Alpine = { store: () => nav };

    try {
        const item = createNavItem();
        item.$el = { dataset: { menuUrl: '/admin/cities', subUrls: '["/admin/cities","/admin/cities/create"]', branchPrefix: '/admin/cities' } };
        item.$watch = () => () => {};
        item.init();
        assert.equal(item.expanded, true, 'the group is collapsed on its record page');

        nav.path = '/admin/citizens';
        assert.equal(item.isActiveBranch(), false, 'a path that merely starts with the same letters is not the branch');
    } finally {
        globalThis.Alpine = previousAlpine;
    }
});
