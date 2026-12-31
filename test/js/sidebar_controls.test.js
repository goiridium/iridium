import test from 'node:test';
import assert from 'node:assert/strict';

import createControls, { fitsOnOneLine, linesHeight } from '../../static/js/components/sidebar_controls.js';

test('controls fit on one line only when their widths and gaps fit', () => {
    assert.equal(fitsOnOneLine([], 4, 0), true);
    assert.equal(fitsOnOneLine([32, 32, 32], 4, 104), true);
    assert.equal(fitsOnOneLine([32, 32, 32], 4, 103), false);
});

test('the row is as tall as its lines, gaps and padding', () => {
    assert.equal(linesHeight(1, 36, 4, 4), 44);
    assert.equal(linesHeight(2, 36, 4, 4), 84);
});

// controlsHarness builds the row with one control per width, laid out by the
// test: tops gives each control's line position. collapse leaves the first
// control, the pin button, alone in the collapsed sidebar, and open brings the
// others back.
function controlsHarness({ widths = [36, 36, 36], tops = null, heights = null, rowWidth = 240, nav = null } = {}) {
    const previous = { getComputedStyle: globalThis.getComputedStyle };
    const properties = new Map();
    let width = rowWidth;
    let actionsDisplay = 'contents';
    const control = (width, index) => ({
        offsetTop: tops ? tops[index] : 4,
        offsetHeight: heights ? heights[index] : 36,
        getClientRects: () => (index > 0 && actionsDisplay === 'none' ? [] : [{}]),
        getBoundingClientRect: () => ({ width, height: 36 }),
    });
    const pin = control(widths[0], 0);
    const actions = { hasAttribute: name => name === 'data-sidebar-actions', children: widths.slice(1).map((width, i) => control(width, i + 1)) };
    globalThis.getComputedStyle = element => ({
        columnGap: '4px',
        paddingTop: '4px',
        display: element === actions ? actionsDisplay : 'flex',
    });
    const items = {
        children: [pin, actions],
        style: { setProperty: (name, value) => properties.set(name, value) },
    };
    const inside = { inRow: true };
    const controls = createControls();
    controls.$refs = { items };
    controls.$el = {
        getBoundingClientRect: () => ({ width }),
        closest: () => nav,
        contains: element => Boolean(element?.inRow),
    };
    return {
        controls,
        properties,
        inside,
        collapse() {
            width = 31;
            actionsDisplay = 'none';
        },
        open() {
            width = rowWidth;
            actionsDisplay = 'contents';
        },
        restore() {
            controls.cancelCollapse();
            globalThis.getComputedStyle = previous.getComputedStyle;
        },
    };
}

test('the row overflows when its controls need more than one line', () => {
    const fits = controlsHarness({ widths: [36, 36, 36] });
    try {
        fits.controls.measure();
        assert.equal(fits.controls.overflowing, false);
        assert.equal(fits.properties.get('--ir-controls-line'), '44px');
    } finally {
        fits.restore();
    }

    const crowded = controlsHarness({ widths: [36, 36, 36, 36, 36, 36, 36] });
    try {
        crowded.controls.measure();
        assert.equal(crowded.controls.overflowing, true);
    } finally {
        crowded.restore();
    }
});

test('the row decides with the width the opening sidebar will reach', () => {
    const nav = {
        getBoundingClientRect: () => ({ width: 100 }),
        getAnimations: () => [{ transitionProperty: 'width', effect: { getKeyframes: () => [{ width: '48px' }, { width: '256px' }] } }],
    };
    const h = controlsHarness({ widths: [36, 36, 36, 36, 36, 36], rowWidth: 84, nav });
    try {
        h.controls.measure();
        assert.equal(h.controls.overflowing, false, 'six controls fit once the sidebar is 156px wider');
    } finally {
        h.restore();
    }
});

test('hovering a crowded row opens it to its full height, and leaving closes it', t => {
    t.mock.timers.enable({ apis: ['setTimeout'] });
    const h = controlsHarness({ widths: [36, 36, 36, 36, 36, 36, 36], tops: [44, 44, 44, 44, 44, 44, 4] });
    try {
        h.controls.measure();
        h.controls.pointerEnter({ pointerType: 'mouse' });
        assert.equal(h.controls.expanded, true);
        assert.equal(h.controls.expandedAttr, 'true');
        assert.equal(h.properties.get('--ir-controls-full'), '84px', 'two lines');

        h.controls.pointerLeave({ pointerType: 'mouse' });
        t.mock.timers.tick(149);
        assert.equal(h.controls.expanded, true, 'a brief exit does not close it');
        h.controls.pointerEnter({ pointerType: 'mouse' });
        t.mock.timers.tick(500);
        assert.equal(h.controls.expanded, true, 'coming back keeps it open');

        h.controls.pointerLeave({ pointerType: 'mouse' });
        t.mock.timers.tick(150);
        assert.equal(h.controls.expanded, false);
    } finally {
        h.restore();
    }
});

test('a row whose controls fit never opens', () => {
    const h = controlsHarness({ widths: [36, 36] });
    try {
        h.controls.measure();
        h.controls.pointerEnter({ pointerType: 'mouse' });
        h.controls.focusIn();
        assert.equal(h.controls.expanded, false);
    } finally {
        h.restore();
    }
});

test('touch and the keyboard open the row with its chevron, and a mouse only by hovering', t => {
    t.mock.timers.enable({ apis: ['setTimeout'] });
    const h = controlsHarness({ widths: [36, 36, 36, 36, 36, 36, 36] });
    try {
        h.controls.measure();
        h.controls.pointerEnter({ pointerType: 'touch' });
        assert.equal(h.controls.expanded, false, 'a tap entering the row does not open it');

        h.controls.notePointer({ pointerType: 'touch' });
        h.controls.toggle();
        assert.equal(h.controls.expanded, true, 'the chevron opens it');
        h.controls.notePointer({ pointerType: 'touch' });
        h.controls.toggle();
        assert.equal(h.controls.expanded, false, 'and closes it');

        h.controls.pointerEnter({ pointerType: 'mouse' });
        h.controls.notePointer({ pointerType: 'mouse' });
        h.controls.toggle();
        assert.equal(h.controls.expanded, true, 'a mouse click on the chevron leaves the hovered row open');

        h.controls.collapse();
        h.controls.focusIn();
        assert.equal(h.controls.expanded, true, 'focus opens it');
        h.controls.focusOut({ relatedTarget: h.inside });
        t.mock.timers.tick(500);
        assert.equal(h.controls.expanded, true, 'focus moving within the row keeps it open');
        h.controls.focusOut({ relatedTarget: null });
        t.mock.timers.tick(150);
        assert.equal(h.controls.expanded, false, 'focus leaving the row closes it');
    } finally {
        h.restore();
    }
});

// The pin button is wider than the row it has in the collapsed sidebar, so the
// row decided its controls didn't fit, and the chevron for more slid in beside
// it as the sidebar opened, until the controls were back.
test('the pin button alone in the collapsed sidebar decides nothing about the controls', () => {
    const fits = controlsHarness({ widths: [32, 32, 32] });
    try {
        fits.collapse();
        fits.controls.measure();
        assert.equal(fits.controls.overflowing, false, 'on a page that loads with the sidebar collapsed');
        fits.open();
        fits.controls.measure();
        fits.collapse();
        fits.controls.measure();
        assert.equal(fits.controls.overflowing, false, 'once it has closed again');
    } finally {
        fits.restore();
    }

    const crowded = controlsHarness({ widths: [32, 32, 32, 32, 32, 32, 32, 32] });
    try {
        crowded.controls.measure();
        crowded.controls.expand();
        assert.equal(crowded.controls.expanded, true);
        crowded.collapse();
        crowded.controls.measure();
        assert.equal(crowded.controls.expanded, false, 'the row closes with the sidebar');
        assert.equal(crowded.controls.overflowing, true, 'a crowded row stays one for the next opening');
    } finally {
        crowded.restore();
    }
});

test('a row without any control stays closed', () => {
    const h = controlsHarness({ widths: [36, 36, 36, 36, 36, 36, 36] });
    try {
        h.controls.measure();
        h.controls.expand();
        assert.equal(h.controls.expanded, true);
        h.controls.$refs.items.children = [];
        h.controls.measure();
        assert.equal(h.controls.expanded, false);
    } finally {
        h.restore();
    }
});

// Controls of different heights sit at different tops within one line, so
// counting tops made a two-line row open to four lines' height.
test('a line of controls of different heights counts as one line', () => {
    const h = controlsHarness({
        widths: [36, 36, 36, 36, 36, 36, 36],
        tops: [46, 44, 46, 44, 46, 6, 4],
        heights: [32, 36, 32, 36, 32, 32, 36],
    });
    try {
        h.controls.measure();
        h.controls.expand();
        assert.equal(h.properties.get('--ir-controls-full'), '84px');
    } finally {
        h.restore();
    }
});

// The row's first measured height eased in from the stylesheet's default,
// which slid the user button above it as the page loaded.
test('the row takes its first measured height at once, and eases after that', () => {
    const row = controlsHarness({ widths: [32, 32] });
    const order = [];
    row.controls.$el.setAttribute = name => order.push(name);
    const setProperty = row.controls.$refs.items.style.setProperty;
    row.controls.$refs.items.style.setProperty = (name, value) => {
        order.push(name);
        setProperty(name, value);
    };
    try {
        row.controls.measure();
        assert.deepEqual(order, ['--ir-controls-line', 'data-measured']);
        row.controls.measure();
        assert.equal(order.filter(name => name === 'data-measured').length, 1);
    } finally {
        row.restore();
    }
});
