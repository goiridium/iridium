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
