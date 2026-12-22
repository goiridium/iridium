import test from 'node:test';
import assert from 'node:assert/strict';

import { removeUnsafeHtmxAttributes, renderSafeHtml, sanitizeToastHtml, stampPageNonce } from '../../static/js/utils/safe_html.js';

// Records the configuration DOMPurify is called with.
function recordingPurifier() {
    const calls = [];
    return {
        calls,
        sanitize(html, config) {
            calls.push({ html, config });
            return html;
        },
    };
}

test('the sanitizer adds only the htmx attributes toast actions use', () => {
    const purifier = recordingPurifier();
    sanitizeToastHtml('<button hx-post="/a">A</button>', purifier);
    const allowed = purifier.calls[0].config.ADD_ATTR;

    for (const name of ['hx-post', 'hx-swap', 'hx-push-url', 'hx-target', 'hx-confirm', 'hx-confirm-title', 'hx-confirm-button', 'hx-nonce']) {
        assert.equal(allowed(name), true, name);
    }
    // Script, requests without a click, evaluated values.
    for (const name of ['hx-on:click', 'hx-on::before-request', 'hx-get', 'hx-trigger', 'hx-vals', 'hx-headers', 'hx-ext', 'hx-config']) {
        assert.equal(allowed(name), false, name);
    }

    // Confirmation text skips DOMPurify's URL value check; hx-post keeps it,
    // which refuses js: and javascript: actions.
    assert.deepEqual(purifier.calls[0].config.ADD_URI_SAFE_ATTR, ['hx-confirm', 'hx-confirm-title', 'hx-confirm-button']);
});

function fakeElement(attributes = {}, children = []) {
    const values = new Map(Object.entries(attributes));
    return {
        get attributes() { return Array.from(values, ([name, value]) => ({ name, value })); },
        getAttribute: name => values.get(name) ?? null,
        hasAttribute: name => values.has(name),
        setAttribute: (name, value) => values.set(name, String(value)),
        removeAttribute: name => values.delete(name),
        querySelectorAll: selector => (selector === '*' ? children : []),
        children,
    };
}

test('htmx attributes written as data- attributes are removed', () => {
    const button = fakeElement({ 'data-hx-post': '/delete-all', 'data-hx-trigger': 'load', 'data-toast-type': 'info', 'hx-post': '/ok' });
    const root = fakeElement({ 'data-hx-get': '/x' }, [button]);

    removeUnsafeHtmxAttributes(root);

    assert.deepEqual(root.attributes, []);
    assert.deepEqual(button.attributes.map(attribute => attribute.name), ['data-toast-type', 'hx-post']);
});

// htmx evaluates a js: confirmation when no dialog handles the confirm event,
// and toast buttons carry the page nonce.
test('confirmation text written as script is removed', () => {
    const scripted = ['js:(window.x = 1, false)', 'JavaScript:alert(1)', ' \t js:alert(1)', '\x01js:alert(1)'];
    for (const value of scripted) {
        const button = fakeElement({ 'hx-post': '/ok', 'hx-confirm': value, 'hx-confirm-title': value, 'hx-confirm-button': value });
        removeUnsafeHtmxAttributes(fakeElement({}, [button]));
        assert.deepEqual(button.attributes.map(attribute => attribute.name), ['hx-post'], JSON.stringify(value));
    }

    const kept = fakeElement({ 'hx-confirm': 'Warning: this cannot be undone', 'hx-confirm-title': 'Delete: records' });
    removeUnsafeHtmxAttributes(fakeElement({}, [kept]));
    assert.deepEqual(kept.attributes.map(attribute => attribute.name), ['hx-confirm', 'hx-confirm-title']);
});

function pageWithNonce(nonce) {
    return {
        querySelector: selector => (selector === 'script[nonce]' && nonce ? { nonce } : null),
    };
}

test('elements using toast htmx attributes get the page nonce', () => {
    const button = fakeElement({ 'hx-post': '/actions/mark', 'hx-nonce': 'other-request' });
    const plain = fakeElement({ class: 'ir-toast-description' });
    const root = fakeElement({}, [button, plain]);

    stampPageNonce(root, pageWithNonce('page-nonce'));

    assert.equal(button.getAttribute('hx-nonce'), 'page-nonce');
    assert.equal(plain.hasAttribute('hx-nonce'), false);
    assert.equal(root.hasAttribute('hx-nonce'), false);

    // Without CSP there is no page nonce and nothing to stamp.
    const unstamped = fakeElement({ 'hx-post': '/actions/mark' });
    stampPageNonce(fakeElement({}, [unstamped]), pageWithNonce(''));
    assert.equal(unstamped.hasAttribute('hx-nonce'), false);
});

test('the toast markup is sanitized, cleaned and stamped before htmx sees it', () => {
    const order = [];
    const button = fakeElement({ 'data-hx-get': '/x', 'hx-post': '/ok' });
    const element = fakeElement({}, [button]);
    const purifier = { sanitize: html => { order.push('sanitize'); return html; } };
    const htmx = {
        process: target => {
            order.push('process');
            assert.equal(target, element);
            assert.equal(button.hasAttribute('data-hx-get'), false);
            assert.equal(button.getAttribute('hx-nonce'), 'page-nonce');
        },
    };

    renderSafeHtml(element, '<button>Mark</button>', { purifier, htmx, documentRef: pageWithNonce('page-nonce') });

    assert.equal(element.innerHTML, '<button>Mark</button>');
    assert.deepEqual(order, ['sanitize', 'process']);
});
