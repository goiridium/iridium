import test from 'node:test';
import assert from 'node:assert/strict';

import createHeaderMore, { foldedItems } from '../../static/js/components/header_more.js';

const ACTION = 1;
const CONTROL = 2;
const PRIORITY = 3;
const BELL = 0;

// Four actions, the switcher, the bell; 8px between them, a 36px "More".
const bar = () => [
    { name: 'new', width: 100, rank: PRIORITY },
    { name: 'invite', width: 80, rank: ACTION },
    { name: 'export', width: 140, rank: ACTION },
    { name: 'help', width: 36, rank: ACTION },
    { name: 'theme', width: 32, rank: CONTROL },
    { name: 'bell', width: 36, rank: BELL },
];
const fold = (items, available) => {
    const { folded, fits } = foldedItems(items, { gap: 8, available, moreWidth: 36 });
    return { names: items.filter(item => folded.has(item)).map(item => item.name), fits };
};

test('controls that fit stay in the bar, with no menu', () => {
    assert.deepEqual(fold(bar(), 464), { names: [], fits: true });
});

test('the last actions give way first, and one that needn\'t have comes back', () => {
    assert.deepEqual(fold(bar(), 316), { names: ['export', 'help'], fits: true });
    // One pixel short: "help" is as wide as the menu's button, so it alone
    // makes no room, and "export" makes enough for both.
    assert.deepEqual(fold(bar(), 463), { names: ['export'], fits: true });
    assert.deepEqual(fold(bar(), 300), { names: ['invite', 'export'], fits: true });
});

test('actions give way before the bar\'s other controls, and Priority ones last', () => {
    assert.deepEqual(fold(bar(), 228), { names: ['invite', 'export', 'help'], fits: true });
    assert.deepEqual(fold(bar(), 200), { names: ['invite', 'export', 'help', 'theme'], fits: true });
    assert.deepEqual(fold(bar(), 100), { names: ['new', 'invite', 'export', 'help', 'theme'], fits: true });
});

test('the bell stays even where nothing fits', () => {
    assert.deepEqual(fold(bar(), 40), { names: ['new', 'invite', 'export', 'help', 'theme'], fits: false });
});

test('a control that shows nothing takes no room and stays where it is', () => {
    const items = bar();
    items[2].width = 0;
    assert.deepEqual(fold(items, 316), { names: [], fits: true });
    assert.deepEqual(fold(items, 280), { names: ['invite'], fits: true });
});

// clickHarness calls handleActionClick with a click on a control.
function closesFor(attributes) {
    const previous = globalThis.setTimeout;
    let scheduled = 0;
    globalThis.setTimeout = () => { scheduled += 1; return 1; };
    try {
        const more = createHeaderMore();
        const control = {
            matches: selector => attributes.some(name => selector.includes(`[${name}]`)),
            closest: selector => (selector.includes('hx-get]') && !selector.includes('a, button') ? null : control),
        };
        more.handleActionClick({ target: control });
        return scheduled > 0;
    } finally {
        globalThis.setTimeout = previous;
    }
}

test('a used control closes the menu, one that opens something of its own does not', () => {
    assert.equal(closesFor([]), true);
    assert.equal(closesFor(['aria-haspopup']), false);
    assert.equal(closesFor(['aria-expanded']), false);
});

test('the menu closes when the focus or a click goes elsewhere', () => {
    const more = createHeaderMore();
    const inside = { closest: () => null };
    const within = name => ({ closest: selector => (selector.split(', ').includes(name) ? {} : null) });
    const outside = { closest: () => null };
    more.$refs = { end: { contains: element => element === inside }, menuPopover: { contains: () => false } };
    const after = target => {
        more.dropdownOpen = true;
        more.closeWhenLeftFor(target);
        return more.dropdownOpen;
    };
    assert.equal(after(null), true);
    assert.equal(after(inside), true);
    assert.equal(after(within('.ir-menu-popover')), true);
    assert.equal(after(within('dialog')), true);
    assert.equal(after(outside), false);
});

test('a menu that opens from an item leaves this one open', () => {
    const more = createHeaderMore();
    const item = {};
    more.menuId = 'more';
    more.$refs = { menuPopover: { contains: element => element === item } };
    more.dropdownOpen = true;
    more.closeWhenAnotherPopoverOpens(new CustomEvent('opened', { detail: { id: 'other', origin: item } }));
    assert.equal(more.dropdownOpen, true);
    more.closeWhenAnotherPopoverOpens(new CustomEvent('opened', { detail: { id: 'other', origin: {} } }));
    assert.equal(more.dropdownOpen, false);
});
