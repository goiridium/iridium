import test from 'node:test';
import assert from 'node:assert/strict';

import createTableRowContextMenu from '../../static/js/components/table_row_context_menu.js';

test('HTMX actions remain mounted while a confirmation is pending', () => {
    const menu = createTableRowContextMenu();
    menu.contextMenuOpen = true;
    let pointerWatcherStopped = false;
    menu.stopWatchingPointerForContextMenuClose = () => { pointerWatcherStopped = true; };
    const action = {
        closest: () => action,
    };

    menu.handleActionClick({ target: { closest: () => action } });

    assert.equal(menu.contextMenuOpen, true);
    assert.equal(pointerWatcherStopped, true);
});

test('context menu closes after its HTMX request finishes', () => {
    const menu = createTableRowContextMenu();
    const action = {};
    menu.contextMenuOpen = true;
    menu.$refs = { contextMenu: { contains: element => element === action } };
    menu.stopWatchingPointerForContextMenuClose = () => {};

    menu.handleActionRequestFinished({ detail: { elt: action } });

    assert.equal(menu.contextMenuOpen, false);
});

test('an unrelated HTMX request does not close the context menu', () => {
    const menu = createTableRowContextMenu();
    menu.contextMenuOpen = true;
    menu.$refs = { contextMenu: { contains: () => false } };

    menu.handleActionRequestFinished({ detail: { elt: {} } });

    assert.equal(menu.contextMenuOpen, true);
});

test('cancelling a confirmation closes its originating context menu', () => {
    const menu = createTableRowContextMenu();
    const action = {};
    menu.contextMenuOpen = true;
    menu.$refs = { contextMenu: { contains: element => element === action } };
    menu.stopWatchingPointerForContextMenuClose = () => {};

    menu.handleConfirmationCancelled({ detail: { elt: action } });

    assert.equal(menu.contextMenuOpen, false);
});

test('cancelling another confirmation leaves the context menu open', () => {
    const menu = createTableRowContextMenu();
    menu.contextMenuOpen = true;
    menu.$refs = { contextMenu: { contains: () => false } };

    menu.handleConfirmationCancelled({ detail: { elt: {} } });

    assert.equal(menu.contextMenuOpen, true);
});
