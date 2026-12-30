import test from 'node:test';
import assert from 'node:assert/strict';

import { registerTabKeysDirective, tabForKey } from '../../static/js/utils/tab_keys.js';

// A strip of tabs told people with a screen reader to use the arrows, which
// did nothing, and each of its tabs was a stop for Tab.

function tab(name, { selected = false, disabled = false, link = false } = {}) {
    const attributes = new Map([['aria-selected', String(selected)]]);
    return {
        name,
        clicks: 0,
        focused: 0,
        shown: 0,
        closest() { return this; },
        matches: selector => (selector === ':disabled' ? disabled : selector === 'a' && link),
        getAttribute: attribute => attributes.get(attribute) ?? null,
        setAttribute: (attribute, value) => attributes.set(attribute, value),
        click() { this.clicks++; },
        focus() { this.focused++; },
        scrollIntoView() { this.shown++; },
    };
}

function strip(tabs, { orientation = 'horizontal' } = {}) {
    const listeners = new Map();
    return {
        tabs,
        listeners,
        contains: element => tabs.includes(element),
        querySelectorAll: () => tabs,
        getAttribute: attribute => (attribute === 'aria-orientation' ? orientation : null),
        addEventListener: (type, listener) => listeners.set(type, listener),
        removeEventListener: type => listeners.delete(type),
        fire: (type, event) => listeners.get(type)(event),
        stops: () => tabs.filter(tab => tab.getAttribute('tabindex') === '0').map(tab => tab.name),
    };
}

function press(key, target, extra = {}) {
    const event = { key, target, prevented: false, stopped: false, ...extra };
    event.preventDefault = () => { event.prevented = true; };
    event.stopPropagation = () => { event.stopped = true; };
    return event;
}

const row = { flexDirection: 'row', direction: 'ltr' };

test('the arrows, Home and End move between the tabs that can be chosen', () => {
    const [a, closed, b, c] = [tab('a'), tab('closed', { disabled: true }), tab('b'), tab('c')];
    const list = strip([a, closed, b, c]);
    const to = (key, from, style = row) => tabForKey(list, press(key, from), style)?.name ?? null;

    assert.equal(to('ArrowRight', a), 'b', 'past the disabled one');
    assert.equal(to('ArrowLeft', b), 'a');
    assert.equal(to('ArrowRight', c), 'a', 'round from the end');
    assert.equal(to('ArrowLeft', a), 'c');
    assert.equal(to('Home', c), 'a');
    assert.equal(to('End', a), 'c');
    assert.equal(to('ArrowDown', a), null, 'the page scrolls');
    assert.equal(to('x', a), null);

    const rtl = { ...row, direction: 'rtl' };
    assert.equal(to('ArrowLeft', a, rtl), 'b');
    assert.equal(to('ArrowRight', b, rtl), 'a');
});

test('a vertical strip uses up and down, and left and right too while it is laid out as a row', () => {
    const [a, b] = [tab('a'), tab('b')];
    const list = strip([a, b], { orientation: 'vertical' });
    const to = (key, from, style) => tabForKey(list, press(key, from), style)?.name ?? null;
    const column = { flexDirection: 'column', direction: 'ltr' };

    assert.equal(to('ArrowDown', a, column), 'b');
    assert.equal(to('ArrowUp', b, column), 'a');
    assert.equal(to('ArrowRight', a, column), null);
    assert.equal(to('ArrowRight', a, row), 'b');
    assert.equal(to('ArrowDown', a, row), 'b');
});

// Runs the directive on a strip, with its styles and a hand-cranked observer.
function start(list, modifiers = []) {
    const previous = { getComputedStyle: globalThis.getComputedStyle, MutationObserver: globalThis.MutationObserver };
    let changed;
    let stop;
    globalThis.getComputedStyle = () => row;
    globalThis.MutationObserver = class {
        constructor(callback) { changed = callback; }
        observe() {}
        disconnect() { changed = null; }
    };
    let directive;
    registerTabKeysDirective({ directive: (name, callback) => { if (name === 'tab-keys') directive = callback; } });
    directive(list, { modifiers }, { cleanup: callback => { stop = callback; } });
    return {
        changed: () => changed(),
        restore() {
            stop();
            assert.equal(list.listeners.size, 0);
            assert.equal(changed, null);
            Object.assign(globalThis, previous);
        },
    };
}

test('the strip is one stop for Tab, on the selected tab or the one with focus', () => {
    const [a, b, c] = [tab('a'), tab('b'), tab('c')];
    const list = strip([a, b, c]);
    const h = start(list);
    try {
        assert.deepEqual(list.stops(), ['a'], 'the first while none is selected');
        b.setAttribute('aria-selected', 'true');
        h.changed();
        assert.deepEqual(list.stops(), ['b']);

        list.fire('focusin', { target: c });
        assert.deepEqual(list.stops(), ['c'], 'so that Tab leaves the strip');
        list.fire('focusout', { relatedTarget: a });
        assert.deepEqual(list.stops(), ['c']);
        list.fire('focusout', { relatedTarget: null });
        assert.deepEqual(list.stops(), ['b'], 'and comes back to the selected tab');

        [a, b, c].forEach(item => item.setAttribute('tabindex', null));
        h.changed();
        assert.deepEqual(list.stops(), ['b'], 'after a morph took the attributes off');
    } finally {
        h.restore();
    }
});

test('moving to a tab chooses it, except where that waits for Enter or Space', () => {
    for (const modifiers of [[], ['manual']]) {
        const [a, b] = [tab('a', { selected: true, link: true }), tab('b', { link: true })];
        const list = strip([a, b]);
        const h = start(list, modifiers);
        try {
            const right = press('ArrowRight', a);
            list.fire('keydown', right);
            assert.equal(b.focused, 1);
            assert.equal(b.shown, 1, 'and is brought whole into view');
            assert.equal(b.clicks, modifiers.length ? 0 : 1);
            assert.equal(right.prevented && right.stopped, true, 'a table does not page as well');

            const space = press(' ', b);
            list.fire('keydown', space);
            assert.equal(b.clicks, modifiers.length ? 1 : 2, 'Space presses a tab that is a link');
            assert.equal(space.prevented, true);

            const back = press('ArrowLeft', b, { altKey: true });
            list.fire('keydown', back);
            assert.equal(a.focused, 0);
            assert.equal(back.prevented, false, "the browser's own keys are left alone");
        } finally {
            h.restore();
        }
    }
});
