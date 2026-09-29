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

test('the CSRF token is sent only to this site', () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const previousLocation = globalThis.location;
    const bodyListeners = new Map();
    const stores = new Map();

    globalThis.document = {
        querySelector() {
            return { getAttribute: () => 'csrf-initial' };
        },
        addEventListener() {},
        body: {
            addEventListener(name, callback) {
                bodyListeners.set(name, callback);
            },
        },
    };
    globalThis.window = { addEventListener() {} };
    globalThis.location = { href: 'https://admin.example.test/admin/customers', origin: 'https://admin.example.test' };
    const Alpine = {
        store(name, value) {
            if (value !== undefined) stores.set(name, value);
            return stores.get(name);
        },
    };

    const tokenFor = action => {
        const headers = {};
        bodyListeners.get('htmx:before:request')({ detail: { ctx: { request: { headers, action } } } });
        return headers['X-CSRF-Token'];
    };

    try {
        registerSecurity(Alpine);
        assert.equal(tokenFor('/admin/customers/form/action'), 'csrf-initial');
        assert.equal(tokenFor('https://admin.example.test/admin/x'), 'csrf-initial');
        assert.equal(tokenFor('https://other.example/collect'), undefined);
        assert.equal(tokenFor('//other.example/collect'), undefined);
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
        globalThis.location = previousLocation;
    }
});
