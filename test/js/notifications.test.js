import test from 'node:test';
import assert from 'node:assert/strict';

import notifications from '../../static/js/components/notifications.js';

test('dismissed notification stops intercepting clicks immediately', () => {
    const previousDocument = globalThis.document;
    const previousRequestAnimationFrame = globalThis.requestAnimationFrame;
    const previousSetTimeout = globalThis.setTimeout;
    const toastContent = { classList: { add() {} } };
    const toastElement = { style: {}, firstElementChild: toastContent };

    globalThis.document = {
        getElementById(id) {
            return id === 'toast-1' ? toastElement : null;
        },
    };
    globalThis.requestAnimationFrame = callback => callback();
    globalThis.setTimeout = () => 0;

    try {
        const centre = notifications();
        centre.toasts = [{ id: 'toast-1' }];
        centre.$el = { style: {} };
        centre.burnToast('toast-1');

        assert.equal(toastElement.style.pointerEvents, 'none');
        assert.equal(centre.toasts[0].isRemoving, true);
    } finally {
        globalThis.document = previousDocument;
        globalThis.requestAnimationFrame = previousRequestAnimationFrame;
        globalThis.setTimeout = previousSetTimeout;
    }
});
