import test from 'node:test';
import assert from 'node:assert/strict';

import createSidebar, { parseNavigationSide } from '../../static/js/components/sidebar.js';

test('fresh browsers default missing navigation state to the left sidebar', () => {
    assert.equal(parseNavigationSide(undefined), 'left');
    assert.equal(parseNavigationSide(''), 'left');
    assert.equal(parseNavigationSide('""'), 'left');
    assert.equal(parseNavigationSide('"left"'), 'left');
    assert.equal(parseNavigationSide('"top"'), 'top');
});

test('invalid persisted desktop state falls back to full', () => {
    const previousAlpine = globalThis.Alpine;
    const previousStorage = globalThis.localStorage;
    globalThis.Alpine = {
        store(name) {
            if (name === 'navLayout') return null;
            return null;
        },
    };
    globalThis.localStorage = {
        getItem: () => JSON.stringify({ lastDesktopState: 'corrupt' }),
    };

    try {
        const sidebar = createSidebar();
        sidebar.loadPersisted();

        assert.equal(sidebar.lastDesktopState, 'full');
    } finally {
        globalThis.Alpine = previousAlpine;
        globalThis.localStorage = previousStorage;
    }
});

// One saved layout applied to every panel, and it overrode a panel's own
// navigation style even when the panel hid the switcher.
test('the saved layout belongs to its panel and needs the switcher', () => {
    const previousAlpine = globalThis.Alpine;
    const previousStorage = globalThis.localStorage;
    const previousDocument = globalThis.document;
    const values = new Map();
    let panelPath = '/admin';
    globalThis.Alpine = { store: () => null };
    globalThis.localStorage = {
        getItem: key => values.get(key) ?? null,
        setItem: (key, value) => values.set(key, value),
    };
    globalThis.document = {
        querySelector: selector => (selector === 'meta[name="iridium-panel-path"]' ? { getAttribute: () => panelPath } : null),
    };
    const sidebar = (dataset = {}) => {
        const component = createSidebar();
        component.$el = { dataset: { navStyle: '"left"', ...dataset } };
        component.sideBarInitSide = 'left';
        return component;
    };

    try {
        const admin = sidebar();
        admin.sideBarInitSide = 'top';
        admin.savePersisted();
        assert.deepEqual([...values.keys()], ['navLayout:/admin']);

        const adminAgain = sidebar();
        adminAgain.loadPersisted();
        assert.equal(adminAgain.sideBarInitSide, 'top');

        panelPath = '/portal';
        const portal = sidebar();
        portal.loadPersisted();
        assert.equal(portal.sideBarInitSide, 'left', 'another panel keeps its own style');

        panelPath = '/admin';
        const withoutSwitcher = sidebar({ navSwitcher: 'false' });
        withoutSwitcher.loadPersisted();
        assert.equal(withoutSwitcher.sideBarInitSide, 'left', 'a panel without the switcher keeps its style');
    } finally {
        globalThis.Alpine = previousAlpine;
        globalThis.localStorage = previousStorage;
        globalThis.document = previousDocument;
    }
});

test('toggling sidebar size closes active flyouts before changing layout', () => {
    const previousAlpine = globalThis.Alpine;
    let closeCount = 0;
    let layout = null;
    globalThis.Alpine = {
        store(name) {
            if (name === 'pageDim') return { isMobile: () => false };
            if (name === 'nav') return {
                closeFlyout: () => { closeCount++; },
                setLayout: (side, state) => { layout = { side, state }; },
            };
            return null;
        },
    };

    try {
        const sidebar = createSidebar();
        sidebar.sidebarSide = 'left';
        sidebar.sidebarState = 'mini';

        sidebar.toggleDesktopLeftSize();

        assert.equal(sidebar.sidebarState, 'full');
        assert.equal(closeCount, 1);
        assert.deepEqual(layout, { side: 'left', state: 'full' });
    } finally {
        globalThis.Alpine = previousAlpine;
    }
});

test('revealable top bar remains available when the pointer leaves the viewport', () => {
    const previousAlpine = globalThis.Alpine;
    globalThis.Alpine = {
        store(name) {
            if (name === 'pageDim') return { isMobile: () => false };
            return null;
        },
    };

    try {
        const sidebar = createSidebar();
        sidebar.sidebarSide = 'left';
        sidebar.topBarVisibility = 'revealable';
        sidebar.topBarRevealed = true;

        // Leaving the document produces no pointer position to reconcile.
        assert.equal(sidebar.topBarRevealed, true);

        sidebar.handleTopBarPointerMove({ clientY: 0 });
        assert.equal(sidebar.topBarRevealed, true);

        sidebar.handleTopBarPointerMove({ clientY: 100 });
        assert.equal(sidebar.topBarRevealed, false);
    } finally {
        globalThis.Alpine = previousAlpine;
    }
});

test('fast passes over the reveal edge cannot strand the top bar state', () => {
    const previousAlpine = globalThis.Alpine;
    globalThis.Alpine = {
        store(name) {
            if (name === 'pageDim') return { isMobile: () => false };
            return null;
        },
    };

    try {
        const sidebar = createSidebar();
        sidebar.sidebarSide = 'left';
        sidebar.topBarVisibility = 'revealable';

        sidebar.handleTopBarPointerMove({ clientY: 2 });
        assert.equal(sidebar.topBarRevealed, true);

        // The header may not have painted yet, but its logical area is stable.
        sidebar.handleTopBarPointerMove({ clientY: 30 });
        assert.equal(sidebar.topBarRevealed, true);

        sidebar.handleTopBarPointerMove({ clientY: 100 });
        assert.equal(sidebar.topBarRevealed, false);

        sidebar.handleTopBarPointerMove({ clientY: 2 });
        assert.equal(sidebar.topBarRevealed, true);
    } finally {
        globalThis.Alpine = previousAlpine;
    }
});

// A top bar on a desktop, with a fake header whose focus and menus the test sets.
function topBarHarness({ visibility = 'revealable', touch = false, mobile = false } = {}) {
    const previousAlpine = globalThis.Alpine;
    globalThis.Alpine = {
        store: name => (name === 'pageDim' ? { isMobile: () => mobile } : null),
        $data: element => element.data,
    };
    const bar = {
        focused: null,
        focusVisible: false,
        menus: [],
        blurred: 0,
        contains: element => Boolean(element?.inBar),
        matches() { return this.focusVisible; },
        querySelector(selector) { return selector === ':focus' ? this.focused : null; },
        querySelectorAll() { return this.menus; },
    };
    const sidebar = createSidebar();
    sidebar.sidebarSide = 'left';
    sidebar.topBarVisibility = visibility;
    sidebar.pointerHovers = !touch;
    sidebar._topBar = bar;
    return {
        sidebar,
        bar,
        focusOut: relatedTarget => sidebar.handleTopBarFocusOut({ relatedTarget }),
        move: clientY => sidebar.handleTopBarPointerMove({ clientY }),
        restore() { globalThis.Alpine = previousAlpine; },
    };
}

// Hidden outright until the pointer came near, the bar kept its controls from
// the keyboard.
test('a revealable top bar waits collapsed, opens for the keyboard and closes behind it', () => {
    const h = topBarHarness();
    try {
        assert.equal(h.sidebar.showSidebarHeader, true, 'its controls stay in the tab order');
        assert.equal(h.sidebar.topBarCollapsed, true);

        h.sidebar.revealTopBar();
        assert.equal(h.sidebar.topBarCollapsed, false);
        h.focusOut({ inBar: true });
        assert.equal(h.sidebar.topBarCollapsed, false, 'focus moves between its controls');

        h.focusOut(null);
        assert.equal(h.sidebar.topBarCollapsed, true);
    } finally {
        h.restore();
    }
});

test('a revealed top bar stays while the pointer, the keyboard or its menu needs it', () => {
    const h = topBarHarness();
    try {
        h.move(5);
        assert.equal(h.sidebar.topBarCollapsed, false);
        h.focusOut(null);
        assert.equal(h.sidebar.topBarCollapsed, false, 'the pointer is on it');

        h.bar.focusVisible = true;
        h.move(300);
        assert.equal(h.sidebar.topBarCollapsed, false, 'the keyboard is in it');

        h.bar.focusVisible = false;
        h.bar.menus = [{ data: { dropdownOpen: true } }];
        h.move(301);
        h.focusOut({ inMenu: true });
        assert.equal(h.sidebar.topBarCollapsed, false, 'its menu is open');

        h.bar.menus = [];
        h.bar.focused = { blur: () => { h.bar.blurred++; } };
        h.move(302);
        assert.equal(h.sidebar.topBarCollapsed, true);
        assert.equal(h.bar.blurred, 1, 'a control clicked in it takes no more keys');
    } finally {
        h.restore();
    }
});

// Markup an app puts above the panel (hooks.RootTop) moves the bar down. The
// pointer was measured from the top of the window, so the bar shut under it on
// its way to a control.
test('a revealable top bar below the top of the window stays out under the pointer', () => {
    const h = topBarHarness();
    h.bar.getBoundingClientRect = () => ({ top: 46 });
    try {
        h.move(57);
        assert.equal(h.sidebar.topBarCollapsed, false, 'the pointer is at its top');
        h.move(101);
        assert.equal(h.sidebar.topBarCollapsed, false, 'the pointer is on it');
        h.move(103);
        assert.equal(h.sidebar.topBarCollapsed, true, 'the pointer is below it');
        h.move(90);
        assert.equal(h.sidebar.topBarCollapsed, true, 'the pointer is not near its top');
    } finally {
        h.restore();
    }
});

test('a revealable top bar stays out where no pointer hovers, and other bars never collapse', () => {
    const cases = [
        [{ touch: true }, true],
        [{ mobile: true }, true],
        [{ visibility: 'visible' }, true],
        [{ visibility: 'hidden' }, false],
    ];
    for (const [options, shown] of cases) {
        const h = topBarHarness(options);
        try {
            assert.equal(h.sidebar.showSidebarHeader, shown, JSON.stringify(options));
            assert.equal(h.sidebar.topBarCollapsed, false, JSON.stringify(options));
        } finally {
            h.restore();
        }
    }
});

test('sidebar marks the rail as resizing during a size change', () => {
    const previousAlpine = globalThis.Alpine;
    const previousSetTimeout = globalThis.setTimeout;
    const previousClearTimeout = globalThis.clearTimeout;
    let fireEnd;
    globalThis.setTimeout = callback => {
        fireEnd = callback;
        return 1;
    };
    globalThis.clearTimeout = () => {};

    const attrs = new Set();
    const rail = {
        setAttribute: name => attrs.add(name),
        removeAttribute: name => attrs.delete(name),
    };
    globalThis.Alpine = {
        store(name) {
            if (name === 'pageDim') return { isMobile: () => false };
            if (name === 'nav') return { closeFlyout() {}, setLayout() {} };
            return null;
        },
    };

    try {
        const sidebar = createSidebar();
        sidebar.sidebarSide = 'left';
        sidebar.$el = { querySelector: () => rail };

        sidebar.toggleDesktopLeftSize();

        assert.equal(attrs.has('data-sidebar-resizing'), true);

        fireEnd();
        assert.equal(attrs.has('data-sidebar-resizing'), false);
    } finally {
        globalThis.Alpine = previousAlpine;
        globalThis.setTimeout = previousSetTimeout;
        globalThis.clearTimeout = previousClearTimeout;
    }
});

test('held escape key repeats do not retrigger the sidebar toggle', () => {
    const previousAlpine = globalThis.Alpine;
    globalThis.Alpine = {
        store(name) {
            if (name === 'pageDim') return { isMobile: () => false };
            if (name === 'nav') return { closeFlyout() {}, setLayout() {} };
            return null;
        },
    };

    try {
        const sidebar = createSidebar();
        sidebar.sidebarSide = 'left';
        sidebar.sidebarState = 'mini';

        sidebar.toggleDesktopLeftSize({ repeat: true });
        sidebar.toggleDesktopLeftSize({ repeat: true });
        assert.equal(sidebar.sidebarState, 'mini');

        sidebar.toggleDesktopLeftSize({ repeat: false });
        assert.equal(sidebar.sidebarState, 'full');
    } finally {
        globalThis.Alpine = previousAlpine;
    }
});

test('HTMX nav refresh holds the current page geometry until Alpine restores layout state', () => {
    const previousDocument = globalThis.document;
    const previousComputed = globalThis.getComputedStyle;
    const attributes = new Set(['data-side', 'data-sidebar-state']);
    const appAttributes = new Set();
    const fakeMain = { style: { marginLeft: '', paddingTop: '', transition: 'none' } };
    const fakeSidebar = {
        id: 'sidebar',
        matches: selector => selector === '[data-sidebar]',
        hasAttribute: name => attributes.has(name),
    };
    const fakeApp = {
        setAttribute: name => appAttributes.add(name),
        removeAttribute: name => appAttributes.delete(name),
    };
    globalThis.document = {
        querySelector: selector => {
            if (selector === '[data-main]') return fakeMain;
            if (selector === '[data-sidebar]') return fakeSidebar;
            return null;
        },
    };
    globalThis.getComputedStyle = () => ({ marginLeft: '288px', paddingTop: '0px' });

    try {
        const sidebar = createSidebar();
        sidebar.$el = fakeApp;

        assert.equal(sidebar.isNavRefreshTarget({ detail: { target: fakeSidebar } }), true);
        sidebar.holdNavRefresh();

        assert.equal(fakeMain.style.marginLeft, '288px');
        assert.equal(fakeMain.style.paddingTop, '0px');
        assert.equal(fakeMain.style.transition, 'none');
        assert.equal(appAttributes.has('data-nav-refreshing'), true);

        attributes.clear();
        let retry;
        const previousAnimationFrame = globalThis.requestAnimationFrame;
        globalThis.requestAnimationFrame = callback => { retry = callback; };
        sidebar.releaseNavRefresh();
        assert.equal(appAttributes.has('data-nav-refreshing'), true);
        attributes.add('data-side');
        attributes.add('data-sidebar-state');
        retry();

        assert.equal(fakeMain.style.marginLeft, '');
        assert.equal(fakeMain.style.paddingTop, '');
        assert.equal(fakeMain.style.transition, 'none');
        assert.equal(appAttributes.has('data-nav-refreshing'), false);
        globalThis.requestAnimationFrame = previousAnimationFrame;
    } finally {
        globalThis.document = previousDocument;
        globalThis.getComputedStyle = previousComputed;
    }
});

test('failed HTMX nav refresh releases the held page geometry', () => {
    const previousDocument = globalThis.document;
    const previousComputed = globalThis.getComputedStyle;
    const attributes = new Set(['data-side', 'data-sidebar-state']);
    const appAttributes = new Set();
    const fakeMain = { style: { marginLeft: '', paddingTop: '', transition: 'none' } };
    const fakeSidebar = {
        id: 'sidebar',
        matches: selector => selector === '[data-sidebar]',
        hasAttribute: name => attributes.has(name),
    };
    const fakeApp = {
        setAttribute: name => appAttributes.add(name),
        removeAttribute: name => appAttributes.delete(name),
    };
    globalThis.document = {
        querySelector: selector => {
            if (selector === '[data-main]') return fakeMain;
            if (selector === '[data-sidebar]') return fakeSidebar;
            return null;
        },
    };
    globalThis.getComputedStyle = () => ({ marginLeft: '288px', paddingTop: '0px' });

    try {
        const sidebar = createSidebar();
        sidebar.$el = fakeApp;
        const ctx = { request: {} };
        sidebar.holdNavRefresh({ detail: { ctx } });
        assert.equal(appAttributes.has('data-nav-refreshing'), true);

        sidebar.handleNavRefreshFailure({ detail: { ctx } });

        assert.equal(sidebar._navRefreshHold, null);
        assert.equal(appAttributes.has('data-nav-refreshing'), false);
        assert.equal(fakeMain.style.marginLeft, '');
        assert.equal(fakeMain.style.paddingTop, '');
        assert.equal(fakeMain.style.transition, 'none');
    } finally {
        globalThis.document = previousDocument;
        globalThis.getComputedStyle = previousComputed;
    }
});

test('switching nav orientation flips the layout without reloading the page', async () => {
    const previousAlpine = globalThis.Alpine;
    const previousDocument = globalThis.document;
    const previousLocation = globalThis.location;
    let reloads = 0;
    let layouts = [];
    globalThis.location = { reload: () => { reloads++; } };
    globalThis.document = { querySelector: () => null };
    globalThis.Alpine = {
        store(name) {
            if (name === 'pageDim') return { isMobile: () => false };
            if (name === 'nav') return {
                closeFlyout() {},
                setLayout(side, state) { layouts.push({ side, state }); },
            };
            return null;
        },
    };

    try {
        const sidebar = createSidebar();
        sidebar.sideBarInitSide = 'left';
        sidebar.sidebarSide = 'left';
        sidebar.sidebarState = 'full';

        await sidebar.toggleNavOrientation();
        assert.equal(sidebar.sideBarInitSide, 'top');
        assert.equal(sidebar.sidebarSide, 'top');

        await sidebar.toggleNavOrientation();
        assert.equal(sidebar.sideBarInitSide, 'left');
        assert.equal(sidebar.sidebarSide, 'left');

        assert.equal(reloads, 0);
        assert.equal(layouts.length, 2);
    } finally {
        globalThis.Alpine = previousAlpine;
        globalThis.document = previousDocument;
        globalThis.location = previousLocation;
    }
});

test('animated nav orientation swap slides out, flips, then slides in', async () => {
    const previousAlpine = globalThis.Alpine;
    const previousDocument = globalThis.document;
    const previousComputed = globalThis.getComputedStyle;
    const animations = [];
    const orientingFlags = [];
    const fakeNav = {
        style: {},
        animate(keyframes) {
            animations.push({ el: 'nav', keyframes });
            return { finished: Promise.resolve(), cancel() {} };
        },
    };
    const fakeMain = {
        offsetWidth: 0,
        style: {},
        querySelector: () => null,
        animate(keyframes) {
            animations.push({ el: 'main', keyframes });
            return { finished: Promise.resolve(), cancel() {} };
        },
    };
    const fakeSidebar = {
        setAttribute(name) { orientingFlags.push(`set:${name}`); },
        removeAttribute(name) { orientingFlags.push(`remove:${name}`); },
        querySelector: () => fakeNav,
    };
    globalThis.document = {
        querySelector: (selector) => {
            if (selector === '[data-sidebar]') return fakeSidebar;
            if (selector === '[data-main]') return fakeMain;
            return null;
        },
    };
    globalThis.getComputedStyle = () => ({ marginLeft: '0px', paddingTop: '0px' });
    globalThis.Alpine = {
        store(name) {
            if (name === 'pageDim') return { isMobile: () => false };
            if (name === 'nav') return { closeFlyout() {}, setLayout() {} };
            return null;
        },
    };

    try {
        const sidebar = createSidebar();
        sidebar.sideBarInitSide = 'left';
        sidebar.sidebarSide = 'left';
        sidebar.sidebarState = 'full';

        await sidebar.toggleNavOrientation();

        assert.equal(sidebar.sideBarInitSide, 'top');
        // Part 2: rail slides left off-screen; part 3: top bar drops in.
        const railExit = animations.find((animation) =>
            animation.el === 'nav' && animation.keyframes[0].transform === 'translateX(0)');
        const topbarEntry = animations.find((animation) =>
            animation.el === 'nav' && animation.keyframes[0].transform === 'translateY(-101%)');
        assert.match(railExit.keyframes[1].transform, /translateX/);
        assert.match(topbarEntry.keyframes[1].transform, /translateY/);
        assert.deepEqual(orientingFlags, ['set:data-nav-orienting', 'remove:data-nav-orienting']);
        assert.equal(animations.length, 4);
    } finally {
        globalThis.Alpine = previousAlpine;
        globalThis.document = previousDocument;
        globalThis.getComputedStyle = previousComputed;
    }
});

test('switching to the top bar runs three sequential parts', async () => {
    const previousAlpine = globalThis.Alpine;
    const previousDocument = globalThis.document;
    const previousComputed = globalThis.getComputedStyle;
    const animations = [];
    let layoutTransformAtSwitch;
    let mainPaddingAtSwitch;
    let headerHeightAtSwitch;
    const fakeHeader = {
        hidden: false,
        style: {},
        getBoundingClientRect: () => ({ height: 57 }),
        animate(keyframes) {
            animations.push({ el: 'header', keyframes });
            return { finished: Promise.resolve(), cancel() {} };
        },
    };
    const fakeNav = {
        style: {},
        animate(keyframes) {
            animations.push({ el: 'nav', keyframes });
            return { finished: Promise.resolve(), cancel() {} };
        },
    };
    const fakeMain = {
        offsetWidth: 0,
        style: {},
        querySelector: (selector) => (selector === '.ir-nav-header' ? fakeHeader : null),
        animate(keyframes) {
            animations.push({ el: 'main', keyframes });
            return { finished: Promise.resolve(), cancel() {} };
        },
    };
    const fakeSidebar = {
        setAttribute() {},
        removeAttribute() {},
        querySelector: () => fakeNav,
    };
    globalThis.document = {
        body: { appendChild() {} },
        querySelector: (selector) => {
            if (selector === '[data-sidebar]') return fakeSidebar;
            if (selector === '[data-main]') return fakeMain;
            return null;
        },
    };
    globalThis.getComputedStyle = () => ({ marginLeft: '0px', paddingTop: '0px' });
    globalThis.Alpine = {
        store(name) {
            if (name === 'pageDim') return { isMobile: () => false };
            if (name === 'nav') return {
                closeFlyout() {},
                setLayout(side) {
                    if (side !== 'top') return;
                    layoutTransformAtSwitch = fakeNav.style.transform;
                    mainPaddingAtSwitch = fakeMain.style.paddingTop;
                    headerHeightAtSwitch = fakeHeader.style.height;
                },
            };
            return null;
        },
    };

    try {
        const sidebar = createSidebar();
        sidebar.sideBarInitSide = 'left';
        sidebar.sidebarSide = 'left';
        sidebar.sidebarState = 'full';

        await sidebar.toggleNavOrientation();

        assert.equal(sidebar.sideBarInitSide, 'top');
        // 1. header slides up (part 1)  2. rail out (nav + main, part 2)
        // 3. top bar in (nav + main padding + header shrink, part 3)
        assert.equal(animations.length, 6);
        assert.deepEqual(animations[0], {
            el: 'header',
            keyframes: [{ transform: 'translateY(0)' }, { transform: 'translateY(-57px)' }],
        });
        assert.deepEqual(animations[5], {
            el: 'header',
            keyframes: [{ height: '57px' }, { height: '0px' }],
        });
        assert.equal(fakeHeader.style.height, '0px');
        assert.equal(fakeHeader.hidden, true);
        assert.equal(layoutTransformAtSwitch, 'translateY(-101%)');
        // The top-mode padding must not paint on top of the old header
        // footprint while Alpine's $nextTick is pending.
        assert.equal(mainPaddingAtSwitch, '0px');
        assert.equal(headerHeightAtSwitch, '57px');
        assert.equal(fakeNav.style.transform, '');
        assert.equal(sidebar._headerSwapHold, null);
        assert.equal(sidebar._headerHeight, 57);
    } finally {
        globalThis.Alpine = previousAlpine;
        globalThis.document = previousDocument;
        globalThis.getComputedStyle = previousComputed;
    }
});

test('switching back to the rail runs three sequential parts', async () => {
    const previousAlpine = globalThis.Alpine;
    const previousDocument = globalThis.document;
    const previousComputed = globalThis.getComputedStyle;
    const animations = [];
    let layoutTransformAtSwitch;
    let layoutSide = 'top';
    let mainMarginAtSwitch;
    let mainPaddingAtSwitch;
    let headerTransformAtSwitch;
    let navTransformAtUnlock;
    const fakeHeader = {
        style: {},
        cloneNode: () => ({
            style: {},
            getBoundingClientRect: () => ({ height: 57 }),
            remove() {},
        }),
        animate(keyframes) {
            animations.push({ el: 'header', keyframes });
            return { finished: Promise.resolve(), cancel() {} };
        },
    };
    const fakeNav = {
        style: {},
        animate(keyframes) {
            animations.push({ el: 'nav', keyframes });
            return { finished: Promise.resolve(), cancel() {} };
        },
    };
    const fakeMain = {
        offsetWidth: 0,
        style: {},
        querySelector: (selector) => (selector === '.ir-nav-header' ? fakeHeader : null),
        animate(keyframes) {
            animations.push({ el: 'main', keyframes });
            return { finished: Promise.resolve(), cancel() {} };
        },
    };
    const fakeSidebar = {
        setAttribute() {},
        removeAttribute(name) {
            if (name === 'data-nav-orienting') navTransformAtUnlock = fakeNav.style.transform;
        },
        querySelector: () => fakeNav,
    };
    globalThis.document = {
        body: { appendChild() {} },
        querySelector: (selector) => {
            if (selector === '[data-sidebar]') return fakeSidebar;
            if (selector === '[data-main]') return fakeMain;
            return null;
        },
    };
    globalThis.getComputedStyle = () => ({
        marginLeft: layoutSide === 'left' ? '288px' : '0px',
        paddingTop: '64px',
    });
    globalThis.Alpine = {
        store(name) {
            if (name === 'pageDim') return { isMobile: () => false };
            if (name === 'nav') return {
                closeFlyout() {},
                setLayout(side) {
                    layoutSide = side;
                    if (side === 'left') {
                        layoutTransformAtSwitch = fakeNav.style.transform;
                        mainMarginAtSwitch = fakeMain.style.marginLeft;
                        mainPaddingAtSwitch = fakeMain.style.paddingTop;
                        headerTransformAtSwitch = fakeHeader.style.transform;
                    }
                },
            };
            return null;
        },
    };

    try {
        const sidebar = createSidebar();
        sidebar.sideBarInitSide = 'top';
        sidebar.sidebarSide = 'top';
        sidebar.sidebarState = 'full';

        await sidebar.toggleNavOrientation();

        assert.equal(sidebar.sideBarInitSide, 'left');
        // 1. top bar slides up  2. header drops in  3. rail slides in.
        // The header takes its 57px at once, so the padding gives that up
        // front and only the 7px difference animates.
        assert.equal(animations.length, 5);
        assert.match(animations[0].keyframes[1].transform, /translateY/);
        assert.deepEqual(animations[1], {
            el: 'header',
            keyframes: [{ transform: 'translateY(-64px)' }, { transform: 'translateY(0)' }],
        });
        assert.deepEqual(animations[2], {
            el: 'main',
            keyframes: [{ paddingTop: '7px' }, { paddingTop: '0px' }],
        });
        assert.match(animations[3].keyframes[1].transform, /translateX/);
        assert.deepEqual(animations[4], {
            el: 'main',
            keyframes: [{ marginLeft: '0px' }, { marginLeft: '288px' }],
        });
        assert.equal(layoutTransformAtSwitch, 'translateX(-101%)');
        // Alpine's $nextTick resolves on a timer, so every hold has to be in
        // place before the layout changes, not after the await.
        assert.equal(mainMarginAtSwitch, '0px');
        assert.equal(mainPaddingAtSwitch, '7px');
        assert.equal(headerTransformAtSwitch, 'translateY(-64px)');
        assert.equal(fakeNav.style.transform, '');
        assert.equal(navTransformAtUnlock, '');
        assert.equal(sidebar._headerSwapHold, null);
    } finally {
        globalThis.Alpine = previousAlpine;
        globalThis.document = previousDocument;
        globalThis.getComputedStyle = previousComputed;
    }
});

const afterDispatch = () => new Promise(resolve => setTimeout(resolve, 5));

function escapeDocument({ dialogOpen = false, focused = null } = {}) {
    const body = { id: 'body' };
    const documentRef = {
        body,
        documentElement: { id: 'html' },
        activeElement: focused ?? body,
        querySelector: selector => (selector === 'dialog[open]' && dialogOpen ? {} : null),
    };
    return documentRef;
}

function escapeSidebar(sidebarElement = { contains: () => false }) {
    const sidebar = createSidebar();
    sidebar.$el = { querySelector: selector => (selector === '[data-sidebar]' ? sidebarElement : null) };
    sidebar.toggles = 0;
    sidebar.toggleDesktopLeftSize = () => { sidebar.toggles++; };
    return sidebar;
}

test('Escape leaves the sidebar unchanged while a confirmation dialog is open', async () => {
    const previousDocument = globalThis.document;
    try {
        globalThis.document = escapeDocument({ dialogOpen: true });
        const sidebar = escapeSidebar();
        sidebar.handleEscape({});
        await afterDispatch();
        assert.equal(sidebar.toggles, 0);

        globalThis.document = escapeDocument();
        sidebar.handleEscape({});
        await afterDispatch();
        assert.equal(sidebar.toggles, 1);
    } finally {
        globalThis.document = previousDocument;
    }
});

// Escape also closes selects and popovers, leaves fields and ends table row
// navigation; each of those used to resize (and save) the sidebar as well.
test('Escape resizes the sidebar only when nothing else used it', async () => {
    const previousDocument = globalThis.document;
    try {
        // Focus in a text field, a select trigger or a menu button.
        globalThis.document = escapeDocument({ focused: { id: 'Region' } });
        const inField = escapeSidebar();
        inField.handleEscape({});
        await afterDispatch();
        assert.equal(inField.toggles, 0);

        // A select or picker that closed on the key marks it used.
        globalThis.document = escapeDocument();
        const used = escapeSidebar();
        used.handleEscape({ defaultPrevented: true });
        await afterDispatch();
        assert.equal(used.toggles, 0);

        // A handler after this one (the table leaving row navigation).
        const claimedLater = escapeSidebar();
        const event = { defaultPrevented: false };
        claimedLater.handleEscape(event);
        event.defaultPrevented = true;
        await afterDispatch();
        assert.equal(claimedLater.toggles, 0);

        // Focus on the page, or in the sidebar itself, keeps the shortcut.
        const onPage = escapeSidebar();
        onPage.handleEscape({});
        await afterDispatch();
        assert.equal(onPage.toggles, 1);

        const link = { id: 'nav-link' };
        globalThis.document = escapeDocument({ focused: link });
        const inSidebar = escapeSidebar({ contains: element => element === link });
        inSidebar.handleEscape({});
        await afterDispatch();
        assert.equal(inSidebar.toggles, 1);
    } finally {
        globalThis.document = previousDocument;
    }
});

// The key's handler is on the sidebar's own element (the aside), so $el is
// the sidebar itself, which querySelector can't find: Escape with focus on
// one of its links did nothing.
test('Escape resizes the sidebar from a link in it, the sidebar handling the key', async () => {
    const previousDocument = globalThis.document;
    try {
        const link = { id: 'nav-link' };
        globalThis.document = escapeDocument({ focused: link });
        const sidebar = createSidebar();
        const aside = {
            closest: selector => (selector === '[data-sidebar]' ? aside : null),
            querySelector: () => null,
            contains: element => element === link,
        };
        sidebar.$el = aside;
        sidebar.toggles = 0;
        sidebar.toggleDesktopLeftSize = () => { sidebar.toggles++; };
        sidebar.handleEscape({});
        await afterDispatch();
        assert.equal(sidebar.toggles, 1);
    } finally {
        globalThis.document = previousDocument;
    }
});

// Every htmx swap saved the current layout, so a user who never touched the
// switcher had the panel's navigation style saved and kept it after the app
// changed NavStyle. Only an explicit choice is saved.
test('an htmx swap does not save a layout the user never chose', () => {
    const saved = ['window', 'document', 'Alpine', 'localStorage', 'requestAnimationFrame'].map(name => [name, globalThis[name]]);
    const writes = [];
    const listeners = {};
    const target = { addEventListener: (name, handler) => { (listeners[name] ||= []).push(handler); }, removeEventListener() {} };
    globalThis.window = { addEventListener() {}, removeEventListener() {} };
    globalThis.document = { ...target, body: target, querySelector: () => null };
    globalThis.localStorage = { getItem: () => null, setItem: (key, value) => writes.push([key, value]) };
    globalThis.requestAnimationFrame = () => {};
    const stores = {
        pageDim: { isMobile: () => false },
        nav: { setLayout() {}, closeFlyout() {}, scrollActiveIntoView() {} },
    };
    globalThis.Alpine = { store: (name, value) => (value === undefined ? stores[name] ?? null : (stores[name] = value)) };

    try {
        const sidebar = createSidebar();
        sidebar.$el = { dataset: { navStyle: '"left"' } };
        sidebar.init();
        listeners['htmx:before:swap'].forEach(handler => handler({ detail: {} }));
        assert.deepEqual(writes, [], 'a swap saved the layout');

        sidebar.switchTo('top');
        assert.equal(writes.length, 1, 'an explicit switch is saved');
    } finally {
        for (const [name, value] of saved) globalThis[name] = value;
    }
});

// On a phone the sidebar is a drawer, and every htmx swap (a live table
// refresh, a poll, an SSE update) and every resize (iOS Safari's toolbar
// collapsing as you scroll) recomputed the layout and closed it. The drawer
// starts closed and closes when the layout becomes mobile; otherwise it stays
// as the user left it.
test('a swap or resize on a phone leaves the open drawer open', () => {
    const saved = ['window', 'document', 'Alpine', 'localStorage', 'requestAnimationFrame'].map(name => [name, globalThis[name]]);
    const listeners = {};
    const windowListeners = {};
    const target = { addEventListener: (name, handler) => { (listeners[name] ||= []).push(handler); }, removeEventListener() {} };
    globalThis.window = { addEventListener: (name, handler) => { (windowListeners[name] ||= []).push(handler); }, removeEventListener() {} };
    globalThis.document = { ...target, body: target, querySelector: () => null };
    globalThis.localStorage = { getItem: () => null, setItem() {} };
    globalThis.requestAnimationFrame = () => {};
    let mobile = true;
    const stores = {
        pageDim: { isMobile: () => mobile },
        nav: { setLayout() {}, closeFlyout() {}, scrollActiveIntoView() {} },
    };
    globalThis.Alpine = { store: (name, value) => (value === undefined ? stores[name] ?? null : (stores[name] = value)) };
    const swap = () => listeners['htmx:after:swap'].forEach(handler => handler({ detail: {} }));
    const resize = () => windowListeners.resize.forEach(handler => handler());

    try {
        const sidebar = createSidebar();
        sidebar.$el = { dataset: { navStyle: '"left"' }, querySelector: () => null };
        sidebar.init();
        assert.equal(sidebar.sidebarState, 'hidden', 'the drawer starts closed');

        sidebar.setHidden(false);
        swap();
        assert.equal(sidebar.sidebarState, 'full', 'a swap closed the drawer');
        resize();
        assert.equal(sidebar.sidebarState, 'full', 'a resize closed the drawer');

        mobile = false;
        resize();
        assert.equal(sidebar.sidebarState, 'full', 'desktop shows the full rail');
        mobile = true;
        resize();
        assert.equal(sidebar.sidebarState, 'hidden', 'becoming mobile closes the drawer');
    } finally {
        for (const [name, value] of saved) globalThis[name] = value;
    }
});

// Modern sidebar //

function revealHarness({ mobile = false, saved = null, menus = [] } = {}) {
    const previous = { Alpine: globalThis.Alpine, localStorage: globalThis.localStorage, document: globalThis.document };
    const stored = new Map(saved ? [['navLayout', JSON.stringify(saved)]] : []);
    const layouts = [];
    globalThis.Alpine = {
        store(name) {
            if (name === 'pageDim') return { isMobile: () => mobile };
            if (name === 'nav') return { setLayout: (side, state) => layouts.push([side, state]), closeFlyout() {} };
            return null;
        },
        $data: element => element.data,
    };
    globalThis.localStorage = {
        getItem: key => stored.get(key) ?? null,
        setItem: (key, value) => stored.set(key, value),
    };
    globalThis.document = { querySelector: () => null };

    const nav = { getBoundingClientRect: () => ({ top: 0, bottom: 800 }) };
    const attributes = new Set();
    const aside = {
        attributes,
        contains: element => Boolean(element?.inSidebar),
        matches: () => false,
        querySelectorAll: selector => (selector.split(', ').includes('.ir-menu') ? menus : []),
        setAttribute: name => attributes.add(name),
        removeAttribute: name => attributes.delete(name),
    };
    const sidebar = createSidebar();
    sidebar.$el = {
        dataset: { navStyle: '"left"', sidebarStyle: 'modern' },
        querySelector: selector => {
            if (selector === '[data-sidebar] nav') return nav;
            if (selector === '[data-sidebar]') return aside;
            return null;
        },
    };
    sidebar.sidebarReveal = true;
    sidebar.loadPersisted();
    sidebar.recomputeLayout();
    sidebar.loaded = true;

    return {
        sidebar,
        aside,
        stored,
        move: (x, extra = {}) => sidebar.handleSidebarRevealPointerMove({ clientX: x, clientY: 300, pointerType: 'mouse', ...extra }),
        tap: (target, pointerType = 'touch') => sidebar.handleSidebarRevealPointerDown({ pointerType, target }),
        click() {
            const event = { prevented: false, stopped: false };
            event.preventDefault = () => { event.prevented = true; };
            event.stopPropagation = () => { event.stopped = true; };
            sidebar.handleSidebarRevealClick(event);
            return event;
        },
        restore() {
            sidebar.cancelSidebarPeekOpen();
            sidebar.cancelSidebarPeekClose();
            if (sidebar._edgeHoldTimer) clearTimeout(sidebar._edgeHoldTimer);
            globalThis.Alpine = previous.Alpine;
            globalThis.localStorage = previous.localStorage;
            globalThis.document = previous.document;
        },
    };
}

test('the modern sidebar starts collapsed, even after a full sidebar was saved', () => {
    const h = revealHarness({ saved: { lastDesktopState: 'full' } });
    try {
        assert.equal(h.sidebar.sidebarState, 'mini');
        assert.equal(h.sidebar.sidebarOverlay, false);
    } finally {
        h.restore();
    }
});

test('the pointer near the modern sidebar opens it over the content, and leaving closes it', t => {
    t.mock.timers.enable({ apis: ['setTimeout'] });
    const h = revealHarness();
    try {
        h.move(400);
        assert.equal(h.sidebar.sidebarState, 'mini', 'far away it stays collapsed');

        h.move(50);
        assert.equal(h.sidebar.sidebarState, 'mini', 'it waits a moment first');
        t.mock.timers.tick(100);
        assert.equal(h.sidebar.sidebarState, 'full');
        assert.equal(h.sidebar.sidebarOverlay, 'true', 'it lies over the content');

        h.move(200);
        t.mock.timers.tick(1000);
        assert.equal(h.sidebar.sidebarState, 'full', 'over the open sidebar it stays open');

        h.move(400);
        t.mock.timers.tick(100);
        assert.equal(h.sidebar.sidebarState, 'full', 'a brief overshoot does not close it');
        h.move(220);
        t.mock.timers.tick(1000);
        assert.equal(h.sidebar.sidebarState, 'full', 'coming back cancels the close');

        h.move(400);
        t.mock.timers.tick(250);
        assert.equal(h.sidebar.sidebarState, 'mini');
        assert.equal(h.sidebar.sidebarOverlay, false);
    } finally {
        h.restore();
    }
});

test('an open user menu keeps the modern sidebar open', t => {
    t.mock.timers.enable({ apis: ['setTimeout'] });
    const menu = { data: { dropdownOpen: true } };
    const h = revealHarness({ menus: [menu] });
    try {
        h.move(50);
        t.mock.timers.tick(100);
        h.move(500);
        t.mock.timers.tick(250);
        assert.equal(h.sidebar.sidebarState, 'full');

        menu.data.dropdownOpen = false;
        h.move(510);
        t.mock.timers.tick(250);
        assert.equal(h.sidebar.sidebarState, 'mini');
    } finally {
        h.restore();
    }
});

test('the collapse control pins the modern sidebar open and unpins it', () => {
    const h = revealHarness();
    try {
        h.sidebar.toggleDesktopLeftSize();
        assert.equal(h.sidebar.sidebarState, 'full');
        assert.equal(h.sidebar.sidebarOverlay, false, 'pinned, it moves the content as usual');
        assert.equal(JSON.parse(h.stored.get('navLayout')).revealPinned, true);

        h.move(50);
        h.move(500);
        assert.equal(h.sidebar.sidebarState, 'full', 'the pointer leaves a pinned sidebar alone');

        h.sidebar.toggleDesktopLeftSize();
        assert.equal(h.sidebar.sidebarState, 'mini');
        assert.equal(JSON.parse(h.stored.get('navLayout')).revealPinned, false);
    } finally {
        h.restore();
    }
});

test('the modern sidebar ignores touch and leaves the phone drawer alone', () => {
    const touch = revealHarness();
    try {
        touch.move(20, { pointerType: 'touch' });
        assert.equal(touch.sidebar.sidebarState, 'mini');
    } finally {
        touch.restore();
    }

    const phone = revealHarness({ mobile: true });
    try {
        assert.equal(phone.sidebar.sidebarState, 'hidden');
        phone.move(20);
        assert.equal(phone.sidebar.sidebarState, 'hidden');
    } finally {
        phone.restore();
    }
});

test('a traditional sidebar keeps its saved size and ignores the pointer', () => {
    const h = revealHarness({ saved: { lastDesktopState: 'mini' } });
    try {
        h.sidebar.sidebarReveal = false;
        h.sidebar.recomputeLayout();
        h.move(20);
        assert.equal(h.sidebar.sidebarState, 'mini');
        assert.equal(h.sidebar.sidebarOverlay, false);
    } finally {
        h.restore();
    }
});

test('unpinning under the pointer leaves the sidebar open over the content until the pointer leaves', t => {
    t.mock.timers.enable({ apis: ['setTimeout'] });
    const h = revealHarness();
    try {
        h.sidebar.toggleDesktopLeftSize();
        h.move(120);
        assert.equal(h.sidebar.sidebarPinPressed, 'true');

        h.sidebar.toggleDesktopLeftSize();
        assert.equal(h.sidebar.sidebarPinPressed, 'false');
        assert.equal(h.sidebar.sidebarState, 'full');
        assert.equal(h.sidebar.sidebarOverlay, 'true', 'the content moves back behind it');

        h.move(500);
        t.mock.timers.tick(250);
        assert.equal(h.sidebar.sidebarState, 'mini');
    } finally {
        h.restore();
    }
});

test('the modern sidebar replaces the top bar on a desktop, not on a phone', () => {
    const desktop = revealHarness();
    try {
        assert.equal(desktop.sidebar.showSidebarHeader, false);
    } finally {
        desktop.restore();
    }
    const phone = revealHarness({ mobile: true });
    try {
        assert.equal(phone.sidebar.showSidebarHeader, true, 'the phone keeps its top bar and drawer button');
    } finally {
        phone.restore();
    }
});

// The labels of the modern sidebar waited out the full 260ms resize hold, so
// it looked slow to open even after its width had settled.
test('the modern sidebar shows its labels sooner as it opens', t => {
    t.mock.timers.enable({ apis: ['setTimeout'] });
    const h = revealHarness();
    try {
        h.move(50);
        t.mock.timers.tick(100);
        assert.equal(h.aside.attributes.has('data-sidebar-resizing'), true);
        t.mock.timers.tick(89);
        assert.equal(h.aside.attributes.has('data-sidebar-resizing'), true);
        t.mock.timers.tick(1);
        assert.equal(h.aside.attributes.has('data-sidebar-resizing'), false);
    } finally {
        h.restore();
    }

    const plain = revealHarness({ saved: { lastDesktopState: 'full' } });
    try {
        plain.sidebar.sidebarReveal = false;
        plain.sidebar.recomputeLayout();
        plain.sidebar.toggleDesktopLeftSize();
        t.mock.timers.tick(259);
        assert.equal(plain.aside.attributes.has('data-sidebar-resizing'), true, 'other sidebars keep their timing');
        t.mock.timers.tick(1);
        assert.equal(plain.aside.attributes.has('data-sidebar-resizing'), false);
    } finally {
        plain.restore();
    }
});

// The sidebar opened as soon as the pointer came within 64px of the edge, so
// reaching for the content's left edge opened it over what you were aiming at.
test('a pointer passing the modern sidebar on its way to the content does not open it', t => {
    t.mock.timers.enable({ apis: ['setTimeout'] });
    const h = revealHarness();
    try {
        h.move(30);
        t.mock.timers.tick(60);
        h.move(300);
        t.mock.timers.tick(500);
        assert.equal(h.sidebar.sidebarState, 'mini', 'a quick pass does not open it');

        h.move(60);
        t.mock.timers.tick(500);
        assert.equal(h.sidebar.sidebarState, 'mini', 'the zone ends just past the collapsed sidebar');

        h.move(55);
        t.mock.timers.tick(100);
        assert.equal(h.sidebar.sidebarState, 'full', 'resting beside it opens it');
    } finally {
        h.restore();
    }
});

// Escape toggled the sidebar's size, so in this mode it pinned the sidebar
// open and pushed the content aside instead of dismissing it.
test('Escape closes the modern sidebar and never pins it', t => {
    t.mock.timers.enable({ apis: ['setTimeout'] });
    const h = revealHarness();
    try {
        h.sidebar.handleEscape({});
        t.mock.timers.tick(0);
        assert.equal(h.sidebar.sidebarPinned, false, 'Escape on the collapsed sidebar does not pin it');
        assert.equal(h.sidebar.sidebarState, 'mini');

        h.move(30);
        t.mock.timers.tick(100);
        assert.equal(h.sidebar.sidebarState, 'full');
        h.sidebar.handleEscape({});
        t.mock.timers.tick(0);
        assert.equal(h.sidebar.sidebarState, 'mini', 'Escape closes it when it is open over the content');
        assert.equal(h.sidebar.sidebarPinned, false);

        h.sidebar.toggleDesktopLeftSize();
        h.move(120);
        assert.equal(h.sidebar.sidebarPinned, true);
        h.sidebar.handleEscape({});
        t.mock.timers.tick(0);
        assert.equal(h.sidebar.sidebarPinned, false, 'Escape unpins it');
        assert.equal(h.sidebar.sidebarState, 'mini', 'and closes it, even under the pointer');
    } finally {
        h.restore();
    }
});

// The open sidebar's rounded edge vanished the moment it started to close or
// the content started to slide out, so a square corner showed on the way.
test('the open sidebar keeps its edge while it narrows and while the content slides out', t => {
    t.mock.timers.enable({ apis: ['setTimeout'] });
    const h = revealHarness();
    try {
        assert.equal(h.sidebar.sidebarEdge, false);
        h.move(30);
        t.mock.timers.tick(100);
        assert.equal(h.sidebar.sidebarEdge, 'true');

        h.move(400);
        t.mock.timers.tick(200);
        assert.equal(h.sidebar.sidebarState, 'mini');
        assert.equal(h.sidebar.sidebarEdge, 'true', 'the edge stays while the sidebar narrows');
        t.mock.timers.tick(239);
        assert.equal(h.sidebar.sidebarEdge, 'true');
        t.mock.timers.tick(1);
        assert.equal(h.sidebar.sidebarEdge, false);

        h.move(30);
        t.mock.timers.tick(100);
        h.sidebar.toggleDesktopLeftSize();
        assert.equal(h.sidebar.sidebarOverlay, false, 'pinned, the content slides out');
        assert.equal(h.sidebar.sidebarEdge, 'true', 'the edge stays while it slides');
        t.mock.timers.tick(240);
        assert.equal(h.sidebar.sidebarEdge, false);
        assert.equal(h.sidebar.sidebarState, 'full');
    } finally {
        h.restore();
    }
});

// Touch screens at desktop widths have no hover, so the sidebar could only be
// pinned, never opened over the content.
test('a tap opens the modern sidebar on a touch screen, and a chosen link or a tap outside closes it', t => {
    t.mock.timers.enable({ apis: ['setTimeout'] });
    const h = revealHarness();
    const rail = { inSidebar: true, closest: () => null };
    const link = { inSidebar: true, closest: selector => (selector === 'a[href]' ? {} : null) };
    const content = { inSidebar: false, closest: () => null };
    try {
        h.tap(rail, 'mouse');
        assert.equal(h.sidebar.sidebarState, 'mini', 'a mouse press is left to hovering');

        h.tap(link);
        assert.equal(h.sidebar.sidebarState, 'full', 'a tap on the collapsed sidebar opens it');
        const swallowed = h.click();
        assert.equal(swallowed.prevented && swallowed.stopped, true, 'that tap does not also follow the link');

        h.tap(link);
        const followed = h.click();
        assert.equal(followed.prevented, false, 'a link in the open sidebar is followed');
        t.mock.timers.tick(0);
        assert.equal(h.sidebar.sidebarState, 'mini', 'and the sidebar closes');

        h.tap(rail);
        h.click();
        assert.equal(h.sidebar.sidebarState, 'full');
        h.tap(content);
        assert.equal(h.sidebar.sidebarState, 'mini', 'a tap outside closes it');
    } finally {
        h.restore();
    }
});

// modernOrientationHarness fakes the modern layout's CSS: the content framed
// 8px from the window, beside a 48px rail or below a 48px top bar.
function modernOrientationHarness(startSide) {
    const saved = { Alpine: globalThis.Alpine, document: globalThis.document, getComputedStyle: globalThis.getComputedStyle };
    const animations = [];
    const header = {
        hidden: true,
        style: {},
        getBoundingClientRect: () => ({ height: 57 }),
        animate(keyframes) {
            animations.push({ el: 'header', keyframes });
            return { finished: Promise.resolve(), cancel() {} };
        },
    };
    const nav = {
        style: {},
        animate(keyframes) {
            animations.push({ el: 'nav', keyframes });
            return { finished: Promise.resolve(), cancel() {} };
        },
    };
    let sidebar;
    const side = () => sidebar.sidebarSide;
    const main = {
        offsetWidth: 0,
        style: {},
        querySelector: selector => (selector === '.ir-nav-header' ? header : null),
        getBoundingClientRect: () => ({
            height: main.style.height ? parseFloat(main.style.height) : (side() === 'top' ? 744 : 784),
        }),
        animate(keyframes) {
            animations.push({ el: 'main', keyframes });
            return { finished: Promise.resolve(), cancel() {} };
        },
    };
    const aside = { setAttribute() {}, removeAttribute() {}, querySelector: () => nav };
    const headerHolds = [];
    globalThis.document = {
        body: { appendChild() {} },
        querySelector: selector => {
            if (selector === '[data-sidebar]') return aside;
            if (selector === '[data-main]') return main;
            return null;
        },
    };
    globalThis.getComputedStyle = () => ({
        marginTop: main.style.marginTop || (side() === 'top' ? '48px' : '8px'),
        marginLeft: main.style.marginLeft || (side() === 'top' ? '8px' : '48px'),
        marginRight: '8px',
    });
    globalThis.Alpine = {
        store(name) {
            if (name === 'pageDim') return { isMobile: () => false };
            if (name === 'nav') return { closeFlyout() {}, setLayout() { headerHolds.push(sidebar._headerSwapHold); } };
            if (name === 'navLayout') return null;
            return null;
        },
    };
    globalThis.localStorage = globalThis.localStorage || { setItem() {}, getItem: () => null };
    sidebar = createSidebar();
    sidebar.sidebarReveal = true;
    sidebar.sideBarInitSide = startSide;
    sidebar.sidebarSide = startSide;
    sidebar.sidebarState = startSide === 'top' ? 'full' : 'mini';
    return {
        sidebar, animations, header, nav, main, headerHolds,
        restore() {
            globalThis.Alpine = saved.Alpine;
            globalThis.document = saved.document;
            globalThis.getComputedStyle = saved.getComputedStyle;
        },
    };
}

test('the modern sidebar moves to the top bar keeping its frame, without the old top bar', async () => {
    const h = modernOrientationHarness('left');
    try {
        await h.sidebar.toggleNavOrientation();
        assert.equal(h.sidebar.sideBarInitSide, 'top');
        assert.equal(h.animations.some(a => a.el === 'header'), false, 'the in-page top bar never moves');
        assert.deepEqual(h.animations.map(a => a.el), ['nav', 'main', 'nav', 'main']);
        assert.deepEqual(h.animations[0].keyframes, [{ transform: 'translateX(0)' }, { transform: 'translateX(-101%)' }]);
        assert.deepEqual(h.animations[1].keyframes, [{ marginLeft: '48px' }, { marginLeft: '8px' }], 'the content follows the rail out to the frame');
        assert.deepEqual(h.animations[2].keyframes, [{ transform: 'translateY(-101%)' }, { transform: 'translateY(0)' }]);
        assert.deepEqual(h.animations[3].keyframes, [
            { marginTop: '8px', marginLeft: '8px', height: '784px' },
            { marginTop: '48px', marginLeft: '8px', height: '744px' },
        ], 'the content makes room below the top bar');
        assert.equal(h.main.style.marginTop, '');
        assert.equal(h.main.style.height, '');
        assert.equal(h.nav.style.transform, '');
    } finally {
        h.restore();
    }
});

// Moving back to the rail showed the traditional in-page top bar for the
// length of the swap, as the traditional sequence brings it in.
test('the modern sidebar moves back to the rail keeping its frame, without flashing the old top bar', async () => {
    const h = modernOrientationHarness('top');
    try {
        await h.sidebar.toggleNavOrientation();
        assert.equal(h.sidebar.sideBarInitSide, 'left');
        assert.equal(h.animations.some(a => a.el === 'header'), false, 'the in-page top bar never moves');
        assert.deepEqual(h.headerHolds.filter(hold => hold === 'shown'), [], 'and is never held on screen');
        assert.equal(h.header.hidden, true);
        assert.deepEqual(h.animations[1].keyframes, [
            { marginTop: '48px', height: '744px' },
            { marginTop: '8px', height: '784px' },
        ], 'the content grows up into the top bar\'s space');
        assert.deepEqual(h.animations[3].keyframes, [
            { marginTop: '8px', marginLeft: '8px', height: '784px' },
            { marginTop: '8px', marginLeft: '48px', height: '784px' },
        ], 'then makes room for the rail');
    } finally {
        h.restore();
    }
});

// A full swipe from the screen's edge on iOS is also Safari's back gesture:
// the page it went back to opened its drawer.
test('a swipe that changes the page does not leave the drawer open', () => {
    const previous = {
        Alpine: globalThis.Alpine,
        document: globalThis.document,
        location: globalThis.location,
        rAF: globalThis.requestAnimationFrame,
    };
    globalThis.Alpine = { store: name => (name === 'pageDim' ? { isMobile: () => true } : { closeFlyout() {}, setLayout() {} }) };
    globalThis.document = { querySelector: () => null };
    globalThis.location = { href: 'https://app.test/admin/orders' };
    globalThis.requestAnimationFrame = callback => callback();
    const nav = { style: { transition: '' } };
    const sidebar = () => {
        const component = createSidebar();
        component.$el = { querySelector: () => nav };
        component.sidebarSide = 'left';
        component.sidebarState = 'hidden';
        return component;
    };
    const touch = (x, timeStamp) => ({ touches: [{ clientX: x, clientY: 300 }], changedTouches: [{ clientX: x, clientY: 300 }], target: null, timeStamp });

    try {
        // The address changed before the touch ended.
        const early = sidebar();
        early.handleDrawerSwipeStart(touch(2, 0));
        globalThis.location.href = 'https://app.test/admin';
        early.handleDrawerSwipeEnd(touch(300, 200));
        assert.equal(early.sidebarState, 'hidden');

        // popstate arrived before the touch ended.
        const popped = sidebar();
        popped.handleDrawerSwipeStart(touch(2, 0));
        popped.handleHistoryNavigation();
        popped.handleDrawerSwipeEnd(touch(300, 200));
        assert.equal(popped.sidebarState, 'hidden');

        // popstate arrived just after: the drawer closes again, without its slide.
        const late = sidebar();
        late.handleDrawerSwipeStart(touch(2, 0));
        late.handleDrawerSwipeEnd(touch(300, 200));
        assert.equal(late.sidebarState, 'full');
        late.handleHistoryNavigation();
        assert.equal(late.sidebarState, 'hidden');
        assert.equal(nav.style.transition, '');

        // An ordinary swipe still opens it, and a much later Back leaves it be.
        const plain = sidebar();
        plain.handleDrawerSwipeStart(touch(40, 0));
        plain.handleDrawerSwipeEnd(touch(300, 200));
        assert.equal(plain.sidebarState, 'full');
        plain._swipeOpenedAt -= 5000;
        plain.handleHistoryNavigation();
        assert.equal(plain.sidebarState, 'full');
    } finally {
        globalThis.Alpine = previous.Alpine;
        globalThis.document = previous.document;
        globalThis.location = previous.location;
        globalThis.requestAnimationFrame = previous.rAF;
    }
});
