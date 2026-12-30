import test from 'node:test';
import assert from 'node:assert/strict';

// nav.js reads location.pathname at module-evaluation time, so the global must
// be in place before the module is first imported.
globalThis.location = globalThis.location || { pathname: '/admin/users' };

let SIDEBAR_SCROLL_PADDING = 16;

async function createNavStore() {
    const nav = await import('../../static/js/utils/nav.js');
    SIDEBAR_SCROLL_PADDING = nav.SIDEBAR_SCROLL_PADDING;
    let store;
    nav.registerNavStore({ store: (_name, value) => { store = value; } });
    return store;
}

function runFramesImmediately() {
    globalThis.requestAnimationFrame = (callback) => { callback(); return 0; };
}

function mockSidebar(section, { active = null } = {}) {
    const sectionElement = {
        scrollTop: 0,
        getBoundingClientRect: () => section.rect,
        querySelector: () => active,
    };
    globalThis.document = {
        querySelector: (selector) => (selector === '[data-sidebar]' ? { querySelector: () => sectionElement } : null),
    };
    return sectionElement;
}

function activeLink(rect) {
    const row = { getBoundingClientRect: () => rect };
    return {
        closest: () => row,
        getBoundingClientRect: () => rect,
    };
}

test('scrolling nudges the sidebar up when the active link sits above the visible section', async () => {
    runFramesImmediately();
    const active = activeLink({ top: 40, bottom: 72 });
    const section = mockSidebar({ rect: { top: 100, bottom: 400 } }, { active });

    const store = await createNavStore();
    store.scrollActiveIntoView();

    assert.equal(section.scrollTop, 40 - 100 - SIDEBAR_SCROLL_PADDING);
});

test('scrolling nudges the sidebar down when the active link sits below the visible section', async () => {
    runFramesImmediately();
    const active = activeLink({ top: 480, bottom: 512 });
    const section = mockSidebar({ rect: { top: 100, bottom: 400 } }, { active });

    const store = await createNavStore();
    store.scrollActiveIntoView();

    assert.equal(section.scrollTop, 512 - 400 + SIDEBAR_SCROLL_PADDING);
});

test('scrolling leaves the sidebar untouched when the active link is already visible', async () => {
    runFramesImmediately();
    const active = activeLink({ top: 150, bottom: 182 });
    const section = mockSidebar({ rect: { top: 100, bottom: 400 } }, { active });

    const store = await createNavStore();
    store.scrollActiveIntoView();

    assert.equal(section.scrollTop, 0);
});

test('scrolling is a no-op when there is no active link', async () => {
    runFramesImmediately();
    const section = mockSidebar({ rect: { top: 100, bottom: 400 } });

    const store = await createNavStore();
    store.scrollActiveIntoView();

    assert.equal(section.scrollTop, 0);
});

test('setPath schedules a scroll for the new active link', async () => {
    runFramesImmediately();
    const active = activeLink({ top: 600, bottom: 632 });
    const section = mockSidebar({ rect: { top: 100, bottom: 400 } }, { active });

    const store = await createNavStore();
    store.setPath('/admin/users/42');

    assert.equal(store.path, '/admin/users/42');
    assert.equal(section.scrollTop, 632 - 400 + SIDEBAR_SCROLL_PADDING);
});

test('unrelated HTMX requests leave the sidebar scroll position alone', async () => {
    runFramesImmediately();
    const active = activeLink({ top: 40, bottom: 72 });
    const section = mockSidebar({ rect: { top: 100, bottom: 400 } }, { active });
    section.scrollTop = 220;

    const store = await createNavStore();
    store.syncPathAfterSwap();

    assert.equal(section.scrollTop, 220);
});

function captureTimers() {
    const previousSetTimeout = globalThis.setTimeout;
    const previousClearTimeout = globalThis.clearTimeout;
    const timers = [];
    globalThis.setTimeout = callback => {
        timers.push(callback);
        return timers.length;
    };
    globalThis.clearTimeout = () => {};
    return {
        timers,
        restore() {
            globalThis.setTimeout = previousSetTimeout;
            globalThis.clearTimeout = previousClearTimeout;
        },
    };
}

function hoverDocument(selectors) {
    const previousDocument = globalThis.document;
    globalThis.document = {
        querySelector(selector) {
            const value = selectors[selector];
            return value === undefined ? null : value;
        },
    };
    return () => { globalThis.document = previousDocument; };
}

test('flyout close timer closes the cascade once nothing is hovered', async () => {
    const timers = captureTimers();
    const restoreDocument = hoverDocument({});

    try {
        const store = await createNavStore();
        store.activeFlyoutPath = '/events';
        store.activeFlyoutIds = ['nav-flyout-1'];

        store.scheduleFlyoutClose();
        timers.timers.shift()();

        assert.equal(store.activeFlyoutPath, '');
        assert.equal(store.activeFlyoutIds.length, 0);
    } finally {
        timers.restore();
        restoreDocument();
    }
});

test('flyout close timer re-arms while the open flyout is hovered and closes after it is left', async () => {
    const timers = captureTimers();
    const restoreDocument = hoverDocument({
        '[data-flyout]:hover': { closest: () => ({ dataset: { flyoutInstance: 'nav-flyout-1' } }) },
    });

    try {
        const store = await createNavStore();
        store.activeFlyoutPath = '/events';
        store.activeFlyoutIds = ['nav-flyout-1'];

        store.scheduleFlyoutClose();
        timers.timers.shift()();

        assert.equal(store.activeFlyoutPath, '/events');
        assert.equal(timers.timers.length, 1);

        const restoreClear = hoverDocument({});
        timers.timers.shift()();

        assert.equal(store.activeFlyoutPath, '');
        restoreClear();
    } finally {
        timers.restore();
        restoreDocument();
    }
});

test('hovering an unrelated flyout or rail item closes the stale cascade', async () => {
    const timers = captureTimers();
    const restoreDocument = hoverDocument({
        '[data-flyout]:hover': { closest: () => ({ dataset: { flyoutInstance: 'nav-flyout-other' } }) },
    });

    try {
        const store = await createNavStore();
        store.activeFlyoutPath = '/events';
        store.activeFlyoutIds = ['nav-flyout-1'];

        store.scheduleFlyoutClose();
        timers.timers.shift()();

        assert.equal(store.activeFlyoutPath, '');
    } finally {
        timers.restore();
        restoreDocument();
    }
});

test('hovering the rail trigger of the open cascade keeps it open', async () => {
    const timers = captureTimers();
    const restoreDocument = hoverDocument({
        '[data-sidebar-item]:hover': { closest: () => ({ dataset: { menuUrl: '/events' } }) },
    });

    try {
        const store = await createNavStore();
        store.activeFlyoutPath = '/events';
        store.activeFlyoutIds = ['nav-flyout-1'];

        store.scheduleFlyoutClose();
        timers.timers.shift()();

        assert.equal(store.activeFlyoutPath, '/events');
    } finally {
        timers.restore();
        restoreDocument();
    }
});

test('clicking outside the sidebar closes the flyout cascade', async () => {
    const previousWindow = globalThis.window;
    const previousDocument = globalThis.document;
    const listeners = {};
    globalThis.window = { addEventListener() {} };
    globalThis.document = {
        addEventListener(name, callback) { listeners[name] = callback; },
        body: { addEventListener() {} },
    };

    try {
        const store = await createNavStore();
        store.init();
        store.activeFlyoutPath = '/events';
        store.activeFlyoutIds = ['nav-flyout-1'];

        listeners.click({ target: { closest: () => null } });
        assert.equal(store.activeFlyoutPath, '');

        store.activeFlyoutPath = '/events';
        store.activeFlyoutIds = ['nav-flyout-1'];
        listeners.click({ target: { closest: selector => selector === '[data-sidebar], [data-flyout]' ? {} : null } });
        assert.equal(store.activeFlyoutPath, '/events');
    } finally {
        globalThis.window = previousWindow;
        globalThis.document = previousDocument;
    }
});

// A sidebar token is "<base64url JSON>.<signature>"; only the server checks
// the signature.
function routeToken(values) {
    return `${Buffer.from(JSON.stringify({ p: '/admin', v: values, e: 1 })).toString('base64url')}.signature`;
}

function mockRouteSidebar(attributes) {
    const previousDocument = globalThis.document;
    const element = {
        attributes: { ...attributes },
        getAttribute(name) { return name in this.attributes ? this.attributes[name] : null; },
        setAttribute(name, value) { this.attributes[name] = String(value); },
    };
    const refreshes = [];
    globalThis.document = {
        querySelector: selector => (selector === '[data-nav-refresh][data-nav-route]' && attributes ? element : null),
        body: { dispatchEvent: event => refreshes.push(event.type) },
    };
    return { element, refreshes, restore: () => { globalThis.document = previousDocument; } };
}

function navigationResponse(token) {
    return { detail: { ctx: { response: { headers: { get: name => (name === 'Iridium-Nav-Route' ? token : null) } } } } };
}

// Navigating swapped only the content, so a sidebar built from one page's
// route values ({team}) kept linking to that page's team on the next.
test('a navigation to other route values rebuilds the sidebar for them', async () => {
    const sidebar = mockRouteSidebar({ 'data-nav-route': routeToken({ team: '5' }), 'data-nav-route-params': 'team' });
    try {
        const store = await createNavStore();
        const next = routeToken({ team: '7' });
        store.syncRouteValues(navigationResponse(next));

        assert.deepEqual(sidebar.refreshes, ['iridium-nav-refresh']);
        assert.equal(sidebar.element.getAttribute('data-nav-route'), next);
        assert.deepEqual(JSON.parse(sidebar.element.getAttribute('hx-headers')), { 'Iridium-Nav-Route': next });
    } finally {
        sidebar.restore();
    }
});

test('a navigation that keeps the values the links use only takes the new token', async () => {
    const sidebar = mockRouteSidebar({ 'data-nav-route': routeToken({ team: '5', id: '1' }), 'data-nav-route-params': 'team' });
    try {
        const store = await createNavStore();
        const next = routeToken({ team: '5', id: '2' });
        store.syncRouteValues(navigationResponse(next));

        assert.deepEqual(sidebar.refreshes, []);
        assert.equal(sidebar.element.getAttribute('data-nav-route'), next);
    } finally {
        sidebar.restore();
    }
});

test('leaving a page with route values rebuilds the sidebar without them', async () => {
    const sidebar = mockRouteSidebar({ 'data-nav-route': routeToken({ team: '5' }), 'data-nav-route-params': 'team' });
    try {
        const store = await createNavStore();
        store.syncRouteValues(navigationResponse(routeToken({})));
        assert.deepEqual(sidebar.refreshes, ['iridium-nav-refresh']);
    } finally {
        sidebar.restore();
    }
});

test('a sidebar without route values, or a response without a token, is left alone', async () => {
    const plain = mockRouteSidebar(null);
    try {
        const store = await createNavStore();
        store.syncRouteValues(navigationResponse(routeToken({ team: '7' })));
        assert.deepEqual(plain.refreshes, []);
    } finally {
        plain.restore();
    }

    const routed = mockRouteSidebar({ 'data-nav-route': routeToken({ team: '5' }), 'data-nav-route-params': 'team' });
    try {
        const store = await createNavStore();
        store.syncRouteValues(navigationResponse(null));
        store.syncRouteValues({});
        assert.deepEqual(routed.refreshes, []);
    } finally {
        routed.restore();
    }
});

test('a token that cannot be read has no route values', async () => {
    const { routeValuesOf } = await import('../../static/js/utils/nav.js');
    assert.deepEqual(routeValuesOf('not a token'), {});
    assert.deepEqual(routeValuesOf(''), {});
    assert.deepEqual(routeValuesOf(routeToken({ region: 'north' })), { region: 'north' });
});

// The modern sidebar's rail opens when the pointer rests on it, so a flyout
// opened on the way in flashed over the content until the sidebar opened.
test('a rail that opens on hover has no flyouts', async () => {
    const store = await createNavStore();
    store.setLayout('left', 'mini', true);
    assert.equal(store.usesFlyouts(), false);
    store.setLayout('left', 'mini');
    assert.equal(store.usesFlyouts(), true);
    store.setLayout('top', 'full', true);
    assert.equal(store.usesFlyouts(), true);
});

// The browser escapes its address (/%C3%BCbersicht) where a link has the
// letters of the page's name, so no entry was current on such a page.
test('a page whose name has letters the address escapes is the current one', async () => {
    const store = await createNavStore();
    store.path = '/admin/%C3%BCbersicht';
    assert.equal(store.isCurrentPath('/admin/übersicht'), true);
    assert.equal(store.isCurrentPath('/admin/%c3%bcbersicht/'), true);
    assert.equal(store.isCurrentPath('/admin/ubersicht'), false);
});

test('an escaped slash is not a segment\'s end, and a stray percent sign is compared as written', async () => {
    const store = await createNavStore();
    store.path = '/admin/a%2Fb';
    assert.equal(store.isCurrentPath('/admin/a%2Fb'), true);
    assert.equal(store.isCurrentPath('/admin/a/b'), false);
    store.path = '/admin/50%';
    assert.equal(store.isCurrentPath('/admin/50%'), true);
});
