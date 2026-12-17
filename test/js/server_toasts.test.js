import test from 'node:test';
import assert from 'node:assert/strict';

import sse from '../../static/js/components/sse.js';
import { registerResponseToasts, takeResponseToasts } from '../../static/js/utils/server_toasts.js';
import { isToastMarkup } from '../../static/js/utils/toast_markup.js';

const tail = (toasts, nonce) =>
    `<!--iridium-toasts:${nonce ? `nonce="${nonce}" ` : ''}${Buffer.from(JSON.stringify(toasts)).toString('base64')}-->`;

// Runs check with a window that records the toasts shown, in a page with this
// nonce (CSPMode). answer is htmx receiving a response.
function withPage(check, { nonce } = {}) {
    const previous = { window: globalThis.window, CustomEvent: globalThis.CustomEvent };
    const shown = [];
    const extensions = {};
    globalThis.CustomEvent = class {
        constructor(type, options) { this.type = type; this.detail = options.detail; }
    };
    globalThis.window = { dispatchEvent(event) { shown.push(event); } };
    const htmx = { registerExtension(name, extension) { extensions[name] = extension; } };
    const documentRef = { querySelector: selector => (nonce && selector === 'script[nonce]' ? { nonce } : null) };
    try {
        registerResponseToasts(htmx, documentRef);
        check({ shown, answer: ctx => extensions['iridium-response-toasts'].htmx_after_request({}, { ctx }) });
    } finally {
        Object.assign(globalThis, previous);
    }
}

// A refused sign-in's toast went over the notification stream alone: with the
// stream not open yet, or down, the person saw nothing.
test('a response shows the toasts it ends with, and htmx swaps the rest', () => {
    withPage(({ shown, answer }) => {
        const text = '<form></form>' + tail([{ id: 'toast-a', html: '<p>Échec --> ログイン</p>', type: 'danger', timeoutMs: 3000 }]);
        assert.equal(takeResponseToasts({ text })[0].html, '<p>Échec --> ログイン</p>');

        const ctx = { text };
        answer(ctx);
        assert.equal(ctx.text, '<form></form>');
        assert.equal(shown.length, 1);
        assert.equal(shown[0].type, 'toast-show');
        assert.equal(isToastMarkup(shown[0].detail.html), true);
        assert.equal(shown[0].detail.type, 'danger');
        assert.equal(shown[0].detail.timeout, 3000);
    });
});

// A toast's HTML is put on the page as it is, with the page's nonce on its
// buttons. A comment at the end of what a response shows, such as a note
// someone wrote, doesn't know the response's nonce.
test('in CSPMode only a response\'s own nonce lets its toasts in', () => {
    withPage(({ shown, answer }) => {
        const toast = id => [{ id, html: '<button hx-post="/delete-all">OK</button>' }];
        for (const forged of [tail(toast('toast-f')), tail(toast('toast-g'), 'guess')]) {
            const ctx = { text: '<p>A note</p>' + forged };
            answer(ctx);
            assert.equal(ctx.text, '<p>A note</p>' + forged);
        }
        assert.equal(shown.length, 0);

        answer({ text: '<p>Saved</p>' + tail(toast('toast-h'), 'page') });
        assert.equal(shown.length, 1);
    }, { nonce: 'page' });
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
