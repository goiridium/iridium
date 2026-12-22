import test from 'node:test';
import assert from 'node:assert/strict';

import sse from '../../static/js/components/sse.js';
import { registerResponseToasts, takeResponseToasts } from '../../static/js/utils/server_toasts.js';

const tail = toasts => `<!--iridium-toasts:${Buffer.from(JSON.stringify(toasts)).toString('base64')}-->`;

// Runs check with a window that records the toasts shown, and the document's
// listeners by name.
function withPage(check) {
    const previous = { window: globalThis.window, CustomEvent: globalThis.CustomEvent };
    const shown = [];
    const listeners = {};
    globalThis.CustomEvent = class {
        constructor(type, options) { this.type = type; this.detail = options.detail; }
    };
    globalThis.window = { dispatchEvent(event) { shown.push(event); } };
    const documentRef = { addEventListener(name, handler, capture) { listeners[name] = { handler, capture }; } };
    try {
        registerResponseToasts(documentRef);
        check({ shown, listeners, answer: ctx => listeners['htmx:after:request'].handler({ detail: { ctx } }) });
    } finally {
        Object.assign(globalThis, previous);
    }
}

// A refused sign-in's toast went over the notification stream alone: with the
// stream not open yet, or down, the person saw nothing.
test('a response shows the toasts it ends with, and htmx swaps the rest', () => {
    withPage(({ shown, listeners, answer }) => {
        const ctx = { text: '<form></form>' + tail([{ id: 'toast-a', html: '<p>Échec --> ログイン</p>', type: 'danger', timeoutMs: 3000 }]) };
        answer(ctx);

        assert.equal(ctx.text, '<form></form>');
        assert.equal(shown.length, 1);
        assert.equal(shown[0].type, 'toast-show');
        assert.equal(shown[0].detail.html, '<p>Échec --> ログイン</p>');
        assert.equal(shown[0].detail.type, 'danger');
        assert.equal(shown[0].detail.timeout, 3000);
        // Ahead of the code that reads the response.
        assert.equal(listeners['htmx:after:request'].capture, true);
    });
});

test('a toast that comes in the response and over the stream shows once', () => {
    withPage(({ shown, answer }) => {
        const toast = id => ({ id, html: '<p>Saved</p>', type: 'success' });
        answer({ text: tail([toast('toast-b')]) });
        sse().handleSseMessage({ type: 'notify', payload: toast('toast-b') });
        assert.equal(shown.length, 1);

        sse().handleSseMessage({ type: 'notify', payload: toast('toast-c') });
        answer({ text: tail([toast('toast-c')]) });
        assert.equal(shown.length, 2);

        // The same words again are another toast.
        answer({ text: tail([toast('toast-d'), toast('toast-e')]) });
        assert.equal(shown.length, 4);
    });
});

test('a response without toasts is left as it is', () => {
    withPage(({ shown, answer }) => {
        for (const text of ['', '<p>Hello</p>', '<p>Hello</p><!-- end -->', '<!--iridium-toasts:%%%-->', '<!--iridium-toasts:bm90IGpzb24=-->']) {
            const ctx = { text };
            answer(ctx);
            assert.equal(ctx.text, text);
        }
        answer(undefined);
        assert.deepEqual(takeResponseToasts({ text: undefined }), []);
        assert.equal(shown.length, 0);
    });
});
