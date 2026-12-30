import test from 'node:test';
import assert from 'node:assert/strict';

import { afterPress, registerPresses } from '../../static/js/utils/after_press.js';

test('what a press would move waits for its click, or for the press to end without one', t => {
    t.mock.timers.enable({ apis: ['setTimeout'] });
    const page = new EventTarget();
    registerPresses(page);
    const send = type => page.dispatchEvent(new Event(type));
    const shown = [];

    afterPress(() => shown.push('at once'));
    assert.deepEqual(shown.splice(0), ['at once'], 'nothing is pressed');

    // The press takes the focus from a field, which has something to say.
    send('pointerdown');
    afterPress(() => shown.push('first'));
    afterPress(() => shown.push('second'));
    send('pointerup');
    assert.deepEqual(shown, [], 'the click comes after the pointer is lifted');
    send('click');
    assert.deepEqual(shown, [], "the click's own listeners come first");
    t.mock.timers.tick(0);
    assert.deepEqual(shown.splice(0), ['first', 'second']);

    // A press that ends somewhere else has no click.
    send('pointerdown');
    afterPress(() => shown.push('released'));
    send('pointerup');
    t.mock.timers.tick(350);
    assert.deepEqual(shown.splice(0), ['released']);

    send('pointerdown');
    afterPress(() => shown.push('held'));
    t.mock.timers.tick(1000);
    assert.deepEqual(shown.splice(0), ['held']);
});
