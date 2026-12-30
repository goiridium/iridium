import test from 'node:test';
import assert from 'node:assert/strict';

import { repeater } from '../../static/js/components/layouts/repeater.js';

test('repeater sends its update event to its own structural trigger', () => {
    const events = [];
    const trigger = {
        isConnected: true,
        dispatchEvent(event) {
            events.push(event);
        },
    };
    const host = {
        querySelector(selector) {
            assert.equal(selector, '[data-iridium-structural-trigger="repeater"]');
            return trigger;
        },
        querySelectorAll() {
            return [];
        },
        addEventListener() {},
    };
    const component = repeater();
    component.$el = host;
    component.$nextTick = callback => callback();
    component.init();
    component.dispatchUpdate();

    assert.equal(events.length, 1);
    assert.equal(events[0].type, 'iridium-repeater-update');
    assert.equal(events[0].bubbles, true);
});

test('repeater does not dispatch after its structural trigger is replaced', () => {
    const events = [];
    const trigger = {
        isConnected: false,
        dispatchEvent(event) {
            events.push(event);
        },
    };
    const host = {
        querySelector: () => trigger,
        querySelectorAll: () => [],
        addEventListener() {},
    };
    const component = repeater();
    component.$el = host;
    component.$nextTick = callback => callback();
    component.init();
    component.dispatchUpdate();

    assert.deepEqual(events, []);
});

// The order asked for before a row was added has fewer rows than the page has
// once the answer to the add is there. It was ignored then, so a second press
// of an arrow key started from the order before the first.
test('a row moves on from the order last asked for, though the page has other rows by now', () => {
    const rowsOnPage = (...ids) => ids.map(id => ({ dataset: { repeaterItemId: id } }));
    const orderFrom = (rows, order) => {
        const component = repeater();
        component.host = {
            dataset: { repeaterName: 'Lines' },
            closest: () => ({ __iridiumFormStateCommands: order ? [{ type: 'reorder', path: 'Lines', order }] : [] }),
            querySelectorAll: () => rows,
        };
        return component.rowsAsOrdered().map(row => row.dataset.repeaterItemId);
    };

    assert.deepEqual(orderFrom(rowsOnPage('a', 'b', 'c'), null), ['a', 'b', 'c']);
    assert.deepEqual(orderFrom(rowsOnPage('a', 'b', 'c'), ['b', 'a', 'c']), ['b', 'a', 'c']);
    assert.deepEqual(orderFrom(rowsOnPage('a', 'b', 'c', 'added'), ['b', 'a', 'c']), ['b', 'a', 'c', 'added']);
    assert.deepEqual(orderFrom(rowsOnPage('b', 'c'), ['a', 'c', 'b']), ['c', 'b']);
});
