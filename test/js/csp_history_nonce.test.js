import test from 'node:test';
import assert from 'node:assert/strict';

import {
    refreshCachedHistoryNonces,
    registerCSPHistoryNonceRefresh,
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
