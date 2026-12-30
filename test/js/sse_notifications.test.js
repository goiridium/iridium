import test from 'node:test';
import assert from 'node:assert/strict';

import sse, { streamMarkup } from '../../static/js/components/sse.js';
import { isToastMarkup } from '../../static/js/utils/toast_markup.js';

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

// A user who changed where they want toasts kept seeing the browser's own
// toasts at the old position until they reloaded every open page.
test('SSE moves the default toast position', () => {
    const previousWindow = globalThis.window;
    const previousCustomEvent = globalThis.CustomEvent;
    const dispatched = [];

    globalThis.CustomEvent = class {
        constructor(type, options) {
            this.type = type;
            this.detail = options.detail;
        }
    };
    globalThis.window = { dispatchEvent(event) { dispatched.push(event); } };

    try {
        sse().handleSseMessage({ type: 'notify-default-position', payload: { position: 'bottom-left' } });

        assert.equal(dispatched.length, 1);
        assert.equal(dispatched[0].type, 'toast-default-position');
        assert.deepEqual(dispatched[0].detail, { position: 'bottom-left' });
    } finally {
        globalThis.window = previousWindow;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

// An event as the browser dispatches it on the stream: Node's own can't be
// marked trusted.
function streamEvent(source, fields = {}) {
    return Object.create(MessageEvent.prototype, {
        isTrusted: { value: fields.isTrusted ?? true },
        target: { value: fields.target ?? source },
    });
}

const notifyMessage = { type: 'notify', payload: { id: 'toast-1', html: '<b>Saved</b>', nonce: 'n' } };

test('HTML the stream delivered becomes toast markup', () => {
    const source = {};
    assert.equal(isToastMarkup(streamMarkup(streamEvent(source), source, notifyMessage)), true);
    assert.equal(streamMarkup(streamEvent(source), source, { type: 'notify', payload: { id: 'toast-1' } }), undefined);
    assert.equal(streamMarkup(streamEvent(source), source, { type: 'iridium-resync', payload: null }), undefined);
});

// The page's content is inside the stream's component, so injected Alpine
// markup could hand it a message of its own, with a nonce of its own.
test('a message that did not come from the stream makes no markup', () => {
    const source = {};
    const data = JSON.stringify(notifyMessage);
    for (const event of [
        { data },
        { data, isTrusted: true, target: source },
        new MessageEvent('message', { data }),
        streamEvent(source, { isTrusted: false }),
        streamEvent(source, { target: {} }),
    ]) {
        assert.equal(streamMarkup(event, source, notifyMessage), undefined);
    }
});
