import test from 'node:test';
import assert from 'node:assert/strict';

import { registerWheelScrollDirective, scrollSidewaysOnWheel } from '../../static/js/utils/wheel_scroll.js';

const wheel = (deltaX, deltaY) => {
    const event = { deltaX, deltaY, prevented: false };
    event.preventDefault = () => { event.prevented = true; };
    return event;
};
const strip = scrollLeft => ({ scrollWidth: 600, clientWidth: 300, scrollLeft });

// Tab strips past the edge of the page could only be reached with a
// horizontal wheel or a trackpad.
test('a vertical wheel scrolls an overflowing strip sideways', () => {
    const el = strip(40);
    const down = wheel(0, 80);
    scrollSidewaysOnWheel(el, down);
    assert.equal(el.scrollLeft, 120);
    assert.equal(down.prevented, true);

    const up = wheel(0, -30);
    scrollSidewaysOnWheel(el, up);
    assert.equal(el.scrollLeft, 90);
    assert.equal(up.prevented, true);
});

test('sideways trackpad movement and strips that fit are left alone', () => {
    const el = strip(40);
    const sideways = wheel(90, 10);
    scrollSidewaysOnWheel(el, sideways);
    assert.equal(el.scrollLeft, 40);
    assert.equal(sideways.prevented, false);

    const fits = { scrollWidth: 300, clientWidth: 300, scrollLeft: 0 };
    const down = wheel(0, 80);
    scrollSidewaysOnWheel(fits, down);
    assert.equal(fits.scrollLeft, 0);
    assert.equal(down.prevented, false);
});

test('at either end the wheel scrolls the page again', () => {
    const start = strip(0);
    const up = wheel(0, -80);
    scrollSidewaysOnWheel(start, up);
    assert.equal(up.prevented, false);

    const end = strip(300);
    const down = wheel(0, 80);
    scrollSidewaysOnWheel(end, down);
    assert.equal(down.prevented, false);
});

test('x-wheel-scroll listens without passive and stops on cleanup', () => {
    let directive;
    const Alpine = { directive(name, callback) { if (name === 'wheel-scroll') directive = callback; } };
    registerWheelScrollDirective(Alpine);

    const listeners = [];
    const el = {
        ...strip(0),
        addEventListener(type, fn, options) { listeners.push({ type, fn, options }); },
        removeEventListener(type, fn) { listeners.splice(listeners.findIndex(l => l.type === type && l.fn === fn), 1); },
    };
    let stop;
    directive(el, {}, { cleanup: fn => { stop = fn; } });

    assert.equal(listeners.length, 1);
    assert.equal(listeners[0].type, 'wheel');
    assert.equal(listeners[0].options.passive, false);
    listeners[0].fn(wheel(0, 50));
    assert.equal(el.scrollLeft, 50);

    stop();
    assert.equal(listeners.length, 0);
});
