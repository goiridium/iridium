import test from 'node:test';
import assert from 'node:assert/strict';

import createSidebar from '../../static/js/components/sidebar.js';

test('toggling sidebar size closes active flyouts before changing layout', () => {
    const previousAlpine = globalThis.Alpine;
    let closeCount = 0;
    globalThis.Alpine = {
        store(name) {
            if (name === 'pageDim') return { isMobile: () => false };
            if (name === 'nav') return { closeFlyout: () => { closeCount++; } };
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
    } finally {
        globalThis.Alpine = previousAlpine;
    }
});
