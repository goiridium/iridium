import test from 'node:test';
import assert from 'node:assert/strict';

import createNavLink from '../../static/js/components/nav_link.js';

test('hovering a sidebar rail link closes the active flyout cascade', () => {
    const previousAlpine = globalThis.Alpine;
    let closeCount = 0;
    globalThis.Alpine = { store: () => ({ closeFlyout() { closeCount++; } }) };

    try {
        const link = createNavLink();
        link.$el = { closest: () => null };
        link.handlePointerEnter();
        assert.equal(closeCount, 1);

        link.$el = { closest: () => ({}) };
        link.handlePointerEnter();
        assert.equal(closeCount, 1);
    } finally {
        globalThis.Alpine = previousAlpine;
    }
});
