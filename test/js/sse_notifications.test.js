import test from 'node:test';
import assert from 'node:assert/strict';

import sse from '../../static/js/components/sse.js';

test('SSE notifications preserve the server-generated toast id', () => {
    const previousWindow = globalThis.window;
    const previousCustomEvent = globalThis.CustomEvent;
    const dispatched = [];

    globalThis.CustomEvent = class {
        constructor(type, options) {
            this.type = type;
            this.detail = options.detail;
        }
    };
    globalThis.window = {
        dispatchEvent(event) {
            dispatched.push(event);
        },
    };

    try {
        sse().handleSseMessage({
            type: 'notify',
            payload: {
                id: 'toast-server-id',
                html: '<p>Ready</p>',
                type: 'success',
            },
        });

        assert.equal(dispatched.length, 1);
        assert.equal(dispatched[0].type, 'toast-show');
        assert.equal(dispatched[0].detail.id, 'toast-server-id');
    } finally {
        globalThis.window = previousWindow;
        globalThis.CustomEvent = previousCustomEvent;
    }
});
