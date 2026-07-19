import test from 'node:test';
import assert from 'node:assert/strict';

import createTableRowActionMenu from '../../static/js/components/table_row_action_menu.js';

test('HTMX actions remain mounted while a confirmation is pending', () => {
    const menu = createTableRowActionMenu();
    menu.menuOpen = true;
    let pointerWatcherStopped = false;
    menu.stopWatchingPointerForMenuClose = () => { pointerWatcherStopped = true; };
    const action = {
        closest: () => action,
    };

    menu.handleActionClick({ target: { closest: () => action } });

    assert.equal(menu.menuOpen, true);
    assert.equal(pointerWatcherStopped, true);
});

test('context menu closes after its HTMX request finishes', () => {
    const menu = createTableRowActionMenu();
    const action = {};
    menu.menuOpen = true;
    menu.$refs = { rowActionMenu: { contains: element => element === action } };
    menu.stopWatchingPointerForMenuClose = () => {};

    menu.handleActionRequestFinished({ detail: { elt: action } });

    assert.equal(menu.menuOpen, false);
});

test('an unrelated HTMX request does not close the context menu', () => {
    const menu = createTableRowActionMenu();
    menu.menuOpen = true;
    menu.$refs = { rowActionMenu: { contains: () => false } };

    menu.handleActionRequestFinished({ detail: { elt: {} } });

    assert.equal(menu.menuOpen, true);
});

test('cancelling a confirmation closes its originating context menu', () => {
    const menu = createTableRowActionMenu();
    const action = {};
    menu.menuOpen = true;
    menu.$refs = { rowActionMenu: { contains: element => element === action } };
    menu.stopWatchingPointerForMenuClose = () => {};

    menu.handleConfirmationCancelled({ detail: { elt: action } });

    assert.equal(menu.menuOpen, false);
});

test('cancelling another confirmation leaves the context menu open', () => {
    const menu = createTableRowActionMenu();
    menu.menuOpen = true;
    menu.$refs = { rowActionMenu: { contains: () => false } };

    menu.handleConfirmationCancelled({ detail: { elt: {} } });

    assert.equal(menu.menuOpen, true);
});

test('three-dot trigger opens the same row action menu in anchored mode', () => {
    const menu = createTableRowActionMenu();
    const anchor = { dataset: { menuPosition: 'bottom-end', menuOffset: '6' } };
    let openedMode = '';
    menu.openRowActionMenu = mode => { openedMode = mode; };

    menu.toggleAnchoredRowMenu({ currentTarget: anchor });

    assert.equal(openedMode, 'anchored');
    assert.equal(menu.menuAnchor, anchor);
    assert.equal(menu.menuPlacement, 'bottom-end');
    assert.equal(menu.menuOffset, 6);
});
