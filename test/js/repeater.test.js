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
