import test from 'node:test';
import assert from 'node:assert/strict';

import createMenu from '../../static/js/components/menu.js';

test('panel menu HTMX actions remain mounted while confirmation is pending', () => {
    const menu = createMenu();
    menu.dropdownOpen = true;
    let pointerWatcherStopped = false;
    menu.pointerDistanceCloser = {
        stop() { pointerWatcherStopped = true; },
    };
    const action = {
        closest: () => action,
    };

    menu.handleActionClick({ target: { closest: () => action } });

    assert.equal(menu.dropdownOpen, true);
    assert.equal(pointerWatcherStopped, true);
});

test('panel menu closes after its HTMX action request finishes', () => {
    const menu = createMenu();
    const action = {};
    menu.dropdownOpen = true;
    menu.$refs = { menuPopover: { contains: element => element === action } };
    menu.pointerDistanceCloser = { stop() {} };

    menu.handleActionRequestFinished({ detail: { elt: action } });

    assert.equal(menu.dropdownOpen, false);
});

test('panel menu closes when its action confirmation is cancelled', () => {
    const menu = createMenu();
    const action = {};
    menu.dropdownOpen = true;
    menu.$refs = { menuPopover: { contains: element => element === action } };
    menu.pointerDistanceCloser = { stop() {} };

    menu.handleConfirmationCancelled({ detail: { elt: action } });

    assert.equal(menu.dropdownOpen, false);
});
