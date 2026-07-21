import test from 'node:test';
import assert from 'node:assert/strict';

import persistedNotifications from '../../static/js/components/persisted_notifications.js';

test('opening the persisted notification centre requests the lazy inbox', () => {
    const previousDocument = globalThis.document;
    const dispatched = [];
    globalThis.document = {
        body: {
            dispatchEvent(event) {
                dispatched.push(event.type);
            },
        },
    };

    try {
        const centre = persistedNotifications();
        centre.$nextTick = callback => callback();
        centre.openPanel();

        assert.equal(centre.slideOverOpen, true);
        assert.deepEqual(dispatched, ['persisted-notifications-opened']);
        centre.openPanel();
        assert.deepEqual(dispatched, ['persisted-notifications-opened']);
        centre.closePanel();
        assert.equal(centre.slideOverOpen, false);
    } finally {
        globalThis.document = previousDocument;
    }
});

test('escape closes an open notification centre and owns the event', () => {
    const centre = persistedNotifications();
    centre.slideOverOpen = true;
    const calls = [];
    centre.handleEscape({
        preventDefault() { calls.push('preventDefault'); },
        stopImmediatePropagation() { calls.push('stopImmediatePropagation'); },
    });

    assert.equal(centre.slideOverOpen, false);
    assert.deepEqual(calls, ['preventDefault', 'stopImmediatePropagation']);
});

test('escape is ignored while the notification centre is closed', () => {
    const centre = persistedNotifications();
    centre.handleEscape({
        preventDefault() { assert.fail('closed centre should not prevent escape'); },
        stopImmediatePropagation() { assert.fail('closed centre should not stop escape'); },
    });
});
