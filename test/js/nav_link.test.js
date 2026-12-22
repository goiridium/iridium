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

// A resource whose list is its only entry in the sidebar had nothing marked
// on its create and record pages.
test("a resource's only entry is current on the resource's other pages", () => {
    const previousAlpine = globalThis.Alpine;
    let path = '/admin/posts';
    globalThis.Alpine = { store: () => ({ isCurrentPath: url => url === path }) };

    try {
        const link = createNavLink();
        link.url = '/admin/posts';
        // nav_item's, which is around every link of the sidebar.
        link.isActiveBranch = () => path.startsWith('/admin/posts');
        assert.equal(link.currentPage, 'page');
        path = '/admin/posts/7/edit';
        assert.equal(link.currentPage, 'true');
        path = '/admin/people';
        assert.equal(link.currentPage, null);

        delete link.isActiveBranch;
        assert.equal(link.currentPage, null, 'a link outside a nav item');
    } finally {
        globalThis.Alpine = previousAlpine;
    }
});
