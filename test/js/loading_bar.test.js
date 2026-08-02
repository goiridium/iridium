import test from 'node:test';
import assert from 'node:assert/strict';

import { createLoadingBarController } from '../../static/js/utils/loading_bar.js';

test('loading bar tracks concurrent requests', () => {
    const classes = new Set();
    const bar = {
        classList: {
            add: c => classes.add(c),
            remove: c => classes.delete(c),
            toggle: (c, on) => (on ? classes.add(c) : classes.delete(c)),
        },
    };

    const controller = createLoadingBarController(bar);

    controller.requestStart();
    assert.equal(controller.activeCount, 1);
    assert.equal(classes.has('ir-loading-bar-active'), true);

    controller.requestStart();
    assert.equal(controller.activeCount, 2);
    assert.equal(classes.has('ir-loading-bar-active'), true);

    controller.requestEnd();
    assert.equal(controller.activeCount, 1);
    assert.equal(classes.has('ir-loading-bar-active'), true);

    controller.requestEnd();
    assert.equal(controller.activeCount, 0);
    assert.equal(classes.has('ir-loading-bar-active'), false);
});

test('loading bar never goes below zero on unmatched request ends', () => {
    const bar = { classList: { add() {}, remove() {}, toggle() {} } };
    const controller = createLoadingBarController(bar);

    controller.requestEnd();

    assert.equal(controller.activeCount, 0);
});
