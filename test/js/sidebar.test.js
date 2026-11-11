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
