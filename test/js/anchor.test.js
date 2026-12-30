import test from 'node:test';
import assert from 'node:assert/strict';
// What @floating-ui/dom places popups with, once it has measured the page.
import { computePosition } from '@floating-ui/core';

import { anchorMiddleware, anchorOptions } from '../../static/js/utils/anchor.js';

// Where a popup lands in a window, or a scrolling box, of this size.
async function placed(modifiers, { trigger, popup, box, top }) {
    const options = anchorOptions(modifiers.split('.'));
    const { x, y, placement } = await computePosition(trigger, popup, {
        placement: options.placement,
        middleware: anchorMiddleware({ ...options, top }),
        platform: {
            getElementRects: () => ({ reference: trigger, floating: { x: 0, y: 0, ...popup } }),
            getDimensions: () => popup,
            getClippingRect: () => ({ x: 0, y: 0, ...box }),
        },
    });
    return { x, y, placement };
}

const select = { width: 200, height: 40, x: 60 };

test('x-anchor takes the plugin\'s modifiers', () => {
    assert.deepEqual(anchorOptions(['fixed', 'top-start', 'flip', 'shift', 'offset', '8']), {
        placement: 'top-start', distance: 8, strategy: 'fixed', flips: true, styled: true,
    });
    assert.deepEqual(anchorOptions(['noflip', 'no-style']), {
        placement: undefined, distance: 0, strategy: 'absolute', flips: false, styled: false,
    });
    // A menu names its position in a modifier of its own.
    assert.equal(anchorOptions(['fixed', 'offset', '4', 'position', 'bottom-end']).placement, 'bottom-end');
});

test('a popup with room beside its trigger opens there, its offset away', async () => {
    const box = { width: 1280, height: 900 };
    const popup = { width: 200, height: 240 };
    assert.deepEqual(await placed('top-start.offset.8', { trigger: { ...select, y: 400 }, popup, box }), { x: 60, y: 152, placement: 'top-start' });
    assert.deepEqual(await placed('bottom-start', { trigger: { ...select, y: 400 }, popup, box }), { x: 60, y: 440, placement: 'bottom-start' });
});

test('a popup with no room on its side opens on the other', async () => {
    const popup = { width: 200, height: 240 };
    assert.deepEqual(await placed('top-start', { trigger: { ...select, y: 20 }, popup, box: { width: 1280, height: 900 } }), { x: 60, y: 60, placement: 'bottom-start' });
    // The offset counts: 248 px of popup and gap don't fit in 250 with room
    // to spare at the edge.
    assert.equal((await placed('top.offset.8', { trigger: { ...select, y: 250 }, popup, box: { width: 1280, height: 900 } })).placement, 'bottom');
});

test('a popup that fits on neither side moves over its trigger to show whole', async () => {
    const box = { width: 667, height: 320 };
    const popup = { width: 200, height: 240 };
    const { y } = await placed('top-start', { trigger: { ...select, y: 140 }, popup, box });
    assert.ok(y >= 5 && y + popup.height <= box.height - 5, `it shows from ${y} to ${y + popup.height} of ${box.height}`);

    const beside = await placed('right', { trigger: { x: 150, y: 100, width: 40, height: 40 }, popup: { width: 240, height: 60 }, box: { width: 320, height: 256 } });
    assert.ok(beside.x >= 5 && beside.x + 240 <= 315, `it shows from ${beside.x} to ${beside.x + 240} of 320`);
});

// The top bar covers the first 57 px of the box here.
test('a popup keeps clear of what covers the top, where it fits', async () => {
    const at = { trigger: { x: 37, y: 245, width: 36, height: 36 }, box: { width: 1024, height: 471 }, top: 62 };
    const fits = await placed('bottom.offset.8', { ...at, popup: { width: 300, height: 223 } });
    assert.ok(fits.y >= 62 && fits.y + 223 <= 466, `it shows from ${fits.y} to ${fits.y + 223}`);

    const tall = await placed('bottom.offset.8', { ...at, popup: { width: 300, height: 430 } });
    assert.ok(tall.y >= 5 && tall.y + 430 <= 466, `it shows from ${tall.y} to ${tall.y + 430}`);
});

test('a popup too tall to show whole stays beside its trigger', async () => {
    const { y, placement } = await placed('top-start', { trigger: { ...select, y: 20 }, popup: { width: 200, height: 240 }, box: { width: 400, height: 150 } });
    assert.deepEqual([y, placement], [60, 'bottom-start']);
});

test('a popup leaves the window with its trigger', async () => {
    const box = { width: 667, height: 320 };
    const popup = { width: 200, height: 240 };
    // Scrolled 60 px past the top, then 60 px past the bottom.
    const above = await placed('bottom-start', { trigger: { ...select, y: -100 }, popup, box });
    assert.equal(above.y, -60);
    const below = await placed('top-start', { trigger: { ...select, y: 380 }, popup, box });
    assert.equal(below.y + popup.height, 380);
});

test('a popup told not to flip never covers its trigger', async () => {
    const { y, placement } = await placed('bottom-start.noflip', { trigger: { ...select, y: 140 }, popup: { width: 200, height: 240 }, box: { width: 667, height: 320 } });
    assert.deepEqual([y, placement], [180, 'bottom-start']);
});
