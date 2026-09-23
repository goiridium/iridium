import test from 'node:test';
import assert from 'node:assert/strict';

import { registerSecurity } from '../../static/js/components/security.js';

test('htmx 4 requests receive current CSRF and live-field headers', () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const bodyListeners = new Map();
    const documentListeners = new Map();
    const stores = new Map();

    globalThis.document = {
        querySelector() {
            return { getAttribute: () => 'csrf-initial' };
        },
        addEventListener(name, callback) {
            documentListeners.set(name, callback);
        },
        body: {
            addEventListener(name, callback) {
                bodyListeners.set(name, callback);
            },
        },
    };
    globalThis.window = { addEventListener() {} };

    const Alpine = {
        store(name, value) {
            if (value !== undefined) stores.set(name, value);
            return stores.get(name);
        },
    };

    try {
        registerSecurity(Alpine);
        const headers = {};
        bodyListeners.get('htmx:before:request')({
            detail: {
                ctx: {
                    sourceElement: { dataset: { iridiumLiveField: 'Schedule.Start' } },
                    request: { headers },
                },
            },
        });

        assert.equal(headers['X-CSRF-Token'], 'csrf-initial');
        assert.equal(headers['X-Iridium-Field'], 'Schedule.Start');

        bodyListeners.get('htmx:after:request')({
            detail: {
                ctx: {
                    response: { headers: new Headers({ 'X-CSRF-Token': 'csrf-rotated' }) },
                },
            },
        });
        assert.equal(stores.get('security').csrf, 'csrf-rotated');
        assert.equal(documentListeners.has('htmx:before:history:restore'), false);
        assert.equal(bodyListeners.has('htmx:before:history:restore'), false);
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
    }
});
