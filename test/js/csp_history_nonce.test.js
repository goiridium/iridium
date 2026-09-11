import test from 'node:test';
import assert from 'node:assert/strict';

import {
    refreshCachedHistoryNonces,
    refreshResponseNonces,
    registerCSPHistoryNonceRefresh,
    registerCSPResponseNonceRefresh,
    rewriteCachedNonceAttributes,
} from '../../static/js/htmx/csp_history_nonce.js';

test('history restoration replaces only the cached page nonce', () => {
    const item = {
        head: '<head><script nonce="old.nonce"></script><link nonce=old.nonce></head>',
        content: '<main><button hx-post="/save" hx-nonce="old.nonce">Save</button>'
            + '<button hx-post="/unsafe" hx-nonce="untrusted-nonce">Unsafe</button></main>',
    };

    assert.equal(refreshCachedHistoryNonces(item, 'current-nonce'), true);
    assert.match(item.head, /nonce="current-nonce"/);
    assert.match(item.head, /nonce=current-nonce/);
    assert.match(item.content, /hx-nonce="current-nonce"/);
    assert.match(item.content, /hx-nonce="untrusted-nonce"/);
    assert.doesNotMatch(item.content, /old\.nonce/);
});

test('history restoration fails closed without a cached page nonce', () => {
    const item = {
        head: '<head></head>',
        content: '<button hx-post="/save" hx-nonce="attacker-value">Save</button>',
    };

    assert.equal(refreshCachedHistoryNonces(item, 'current-nonce'), false);
    assert.match(item.content, /hx-nonce="attacker-value"/);
});

test('history restoration ignores nonce-like data attributes in the cached head', () => {
    const item = {
        head: '<head><meta data-nonce="attacker-value"><script nonce="cached-nonce"></script></head>',
        content: '<button hx-post="/save" hx-nonce="cached-nonce">Save</button>',
    };

    assert.equal(refreshCachedHistoryNonces(item, 'current-nonce'), true);
    assert.match(item.content, /hx-nonce="current-nonce"/);
    assert.doesNotMatch(item.content, /attacker-value/);
});

test('nonce rewriting leaves unrelated attributes and partial matches unchanged', () => {
    const markup = '<div data-nonce="old" hx-nonce="old-suffix" nonce="old"></div>';
    const rewritten = rewriteCachedNonceAttributes(markup, 'old', 'current');

    assert.equal(rewritten, '<div data-nonce="old" hx-nonce="old-suffix" nonce="current"></div>');
});

test('CSP history refresh subscribes once on document and uses the script nonce property', () => {
    const listeners = new Map();
    const doc = {
        addEventListener(name, callback) {
            listeners.set(name, callback);
        },
        querySelector() {
            return { nonce: 'current-nonce', getAttribute: () => '' };
        },
    };

    registerCSPHistoryNonceRefresh(doc);
    registerCSPHistoryNonceRefresh(doc);
    assert.equal(listeners.size, 1);

    const item = {
        head: '<head><script nonce="cached-nonce"></script></head>',
        content: '<button hx-get="/records" hx-nonce="cached-nonce"></button>',
    };
    listeners.get('htmx:history:cache:hit')({ detail: { item } });
    assert.match(item.content, /hx-nonce="current-nonce"/);
});

test('same-origin fragment response replaces only its authenticated nonce', () => {
    const ctx = {
        text: '<form hx-post="/save" hx-nonce="response-nonce" nonce="response-nonce">'
            + '<button hx-nonce="unrelated-nonce"></button></form>',
        response: {
            raw: { url: 'https://example.test/records' },
            headers: { get: name => name === 'X-Iridium-CSP-Nonce' ? 'response-nonce' : null },
        },
    };

    assert.equal(refreshResponseNonces(ctx, 'page-nonce', 'https://example.test'), true);
    assert.match(ctx.text, /hx-nonce="page-nonce"/);
    assert.match(ctx.text, /nonce="page-nonce"/);
    assert.match(ctx.text, /hx-nonce="unrelated-nonce"/);
    assert.doesNotMatch(ctx.text, /response-nonce/);
});

test('fragment response nonce is rejected for another origin', () => {
    const text = '<button hx-nonce="response-nonce"></button>';
    const ctx = {
        text,
        response: {
            raw: { url: 'https://attacker.test/records' },
            headers: { get: () => 'response-nonce' },
        },
    };

    assert.equal(refreshResponseNonces(ctx, 'page-nonce', 'https://example.test'), false);
    assert.equal(ctx.text, text);
});

test('fragment response nonce fails closed without the trusted header', () => {
    const text = '<button hx-nonce="untrusted-nonce"></button>';
    const ctx = {
        text,
        response: {
            raw: { url: 'https://example.test/records' },
            headers: { get: () => null },
        },
    };

    assert.equal(refreshResponseNonces(ctx, 'page-nonce', 'https://example.test'), false);
    assert.equal(ctx.text, text);
});

test('CSP response refresh subscribes once and uses the current script nonce', () => {
    const extensions = new Map();
    const htmx = {
        registerExtension(name, extension) {
            if (extensions.has(name)) return false;
            extensions.set(name, extension);
            return true;
        },
    };
    const doc = {
        querySelector() {
            return { nonce: 'page-nonce', getAttribute: () => '' };
        },
    };

    registerCSPResponseNonceRefresh(htmx, doc, 'https://example.test');
    registerCSPResponseNonceRefresh(htmx, doc, 'https://example.test');
    assert.equal(extensions.size, 1);

    const ctx = {
        text: '<button hx-nonce="response-nonce"></button>',
        response: {
            raw: { url: 'https://example.test/records' },
            headers: { get: () => 'response-nonce' },
        },
    };
    extensions.get('iridium-csp-nonce-refresh').htmx_after_request(null, { ctx });
    assert.match(ctx.text, /hx-nonce="page-nonce"/);
});
