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
    store.syncPathAfterRequest();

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
