import test from 'node:test';
import assert from 'node:assert/strict';

import { ignoreCancelledTransitions, isCancelledTransition } from '../../static/js/utils/alpine_transitions.js';

// Alpine rejects a cancelled hide transition with this marker and attaches its
// own handler a frame later, so a hide and show within one frame left the
// rejection unhandled ("page error: Object" in the infinite-scroll flick).
test('only a cancelled Alpine transition is kept from being reported', () => {
    const listeners = new Map();
    const target = {
        addEventListener(name, handler) { listeners.set(name, handler); },
        removeEventListener(name) { listeners.delete(name); },
    };
    const remove = ignoreCancelledTransitions(target);
    const reject = reason => {
        let prevented = false;
        listeners.get('unhandledrejection')({ reason, preventDefault() { prevented = true; } });
        return prevented;
    };

    assert.equal(reject({ isFromCancelledTransition: true }), true);
    assert.equal(reject(new Error('real failure')), false);
    assert.equal(reject({ isFromCancelledTransition: 'yes' }), false);
    assert.equal(reject({ message: 'other object' }), false);
    assert.equal(reject(undefined), false);
    assert.equal(reject(null), false);
    assert.equal(reject('text'), false);

    remove();
    assert.equal(listeners.has('unhandledrejection'), false);
});

test('the marker check accepts only the marker', () => {
    assert.equal(isCancelledTransition({ isFromCancelledTransition: true }), true);
    assert.equal(isCancelledTransition({}), false);
    assert.equal(isCancelledTransition(Object.assign(new Error('x'), { isFromCancelledTransition: false })), false);
});

test('without an event target nothing is registered', () => {
    assert.equal(typeof ignoreCancelledTransitions(undefined), 'function');
});
