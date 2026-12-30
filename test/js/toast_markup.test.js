import test from 'node:test';
import assert from 'node:assert/strict';

import { adoptPageNonce, isToastMarkup, renderToastMarkup, toastMarkup } from '../../static/js/utils/toast_markup.js';

function fakeElement(attributes = {}, { children = [], content } = {}) {
    const values = new Map(Object.entries(attributes));
    return {
        content,
        children,
        get attributes() { return Array.from(values, ([name, value]) => ({ name, value })); },
        getAttribute: name => values.get(name) ?? null,
        hasAttribute: name => values.has(name),
        setAttribute: (name, value) => values.set(name, String(value)),
        removeAttribute: name => values.delete(name),
        querySelectorAll: selector => (selector === '*' ? children : []),
    };
}

const fragment = (...children) => ({ querySelectorAll: () => children });

test('only a token counts as toast markup', () => {
    assert.equal(isToastMarkup(toastMarkup('<p>Saved</p>')), true);
    for (const value of ['<p>Saved</p>', { html: '<p>Saved</p>' }, null, undefined, 1]) {
        assert.equal(isToastMarkup(value), false, JSON.stringify(value));
    }
    // A toast without HTML shows its message instead.
    assert.equal(toastMarkup(''), undefined);
    assert.equal(toastMarkup(undefined), undefined);
});

// Alpine wraps plain objects in a toast's data in a proxy, which isn't the
// token any more.
test('a token is frozen, so Alpine keeps it as it is', () => {
    assert.equal(Object.isFrozen(toastMarkup('<p>Saved</p>')), true);
});

test('elements with the toast\'s nonce get the page\'s', () => {
    const button = fakeElement({ 'hx-post': '/mark', 'hx-nonce': 'toast' });
    const inherited = fakeElement({ 'data-hx-nonce:inherited': 'toast' });
    const style = fakeElement({ nonce: 'toast' });
    const lazy = fakeElement({ 'hx-get': '/more', 'hx-nonce': 'toast' });
    const template = fakeElement({ 'x-if': 'open' }, { content: fragment(lazy) });

    adoptPageNonce(fragment(button, inherited, style, template), 'toast', 'page');

    assert.equal(button.getAttribute('hx-nonce'), 'page');
    assert.equal(inherited.getAttribute('data-hx-nonce:inherited'), 'page');
    assert.equal(style.getAttribute('nonce'), 'page');
    assert.equal(lazy.getAttribute('hx-nonce'), 'page', 'an element Alpine renders later');
    assert.equal(button.getAttribute('hx-post'), '/mark');
});

test('any other nonce is removed', () => {
    const guessed = fakeElement({ 'hx-post': '/delete-all', 'hx-nonce': 'guess' });
    const stolen = fakeElement({ 'hx-post': '/delete-all', 'hx-nonce': 'page' });
    const empty = fakeElement({ 'hx-post': '/delete-all', 'hx-nonce': '' });
    adoptPageNonce(fragment(guessed, stolen, empty), 'toast', 'page');
    for (const element of [guessed, stolen, empty]) assert.equal(element.hasAttribute('hx-nonce'), false);

    // A toast sent without a nonce vouches for nothing, an empty one included.
    const unvouched = fakeElement({ 'hx-post': '/delete-all', 'hx-nonce': '' });
    adoptPageNonce(fragment(unvouched), '', 'page');
    assert.equal(unvouched.hasAttribute('hx-nonce'), false);
});

function renderInto(token, pageNonce = 'page') {
    const order = [];
    const button = fakeElement({ 'hx-post': '/mark', 'hx-nonce': 'toast' });
    const old = fakeElement();
    const template = { content: fragment(button), set innerHTML(html) { order.push(`parse ${html}`); } };
    const element = fakeElement({}, { children: [old] });
    element.replaceChildren = content => {
        order.push('replace');
        assert.equal(content, template.content);
        element.children = [button];
    };
    const Alpine = {
        mutateDom: callback => callback(),
        destroyTree: target => { order.push('destroy'); assert.equal(target, old); },
        initTree: target => { order.push('alpine'); assert.equal(target, button); },
        nextTick: callback => { order.push('tick'); callback(); },
    };
    const htmx = {
        process: target => {
            order.push('htmx');
            assert.equal(target, element);
            assert.equal(button.getAttribute('hx-nonce'), pageNonce || null);
        },
    };
    const documentRef = {
        createElement: name => { assert.equal(name, 'template'); return template; },
        querySelector: selector => (selector === 'script[nonce]' && pageNonce ? { nonce: pageNonce } : null),
    };
    renderToastMarkup(element, token, { Alpine, htmx, documentRef });
    return order;
}

test('a toast is given the page\'s nonce before htmx sees it, and htmx runs before Alpine', () => {
    assert.deepEqual(renderInto(toastMarkup('<button>Mark</button>', 'toast')),
        ['parse <button>Mark</button>', 'destroy', 'replace', 'htmx', 'alpine', 'tick', 'htmx']);
});

test('a value that is not a token renders nothing', () => {
    assert.equal(renderInto('<img src=x onerror=alert(1)>', '')[0], 'parse ');
});
