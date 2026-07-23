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
