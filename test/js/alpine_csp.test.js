import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

import { generateRuntimeFunction } from '@alpinejs/csp/src/parser.js';
import { refuseNonceBindings, restrictExpressions } from '../../static/js/utils/alpine_csp.js';

// The evaluator checks values against these.
globalThis.HTMLIFrameElement ??= class {};
globalThis.HTMLScriptElement ??= class {};
globalThis.Node ??= class {};

// An element with the nonce, htmx's state on it and a request's event, as an
// expression could reach them.
function pageScope() {
    const calls = [];
    const attribute = { name: 'hx-nonce', value: 'secret' };
    const attributes = {
        getNamedItem: () => attribute,
        setNamedItem: item => calls.push(['setNamedItem', item]),
        setNamedItemNS: item => calls.push(['setNamedItemNS', item]),
    };
    const button = { nonce: 'secret', attributes, _htmx: { listeners: [], triggerSpecs: [] } };
    const ctx = { sourceElement: button, sourceEvent: {}, text: '<p>From the server</p>', request: { action: '/save' } };
    return {
        calls,
        ctx,
        scope: {
            $el: { ...button, appendHTMLUnsafe: html => calls.push(['appendHTMLUnsafe', html]) },
            $event: { type: 'htmx:after:request', detail: { ctx }, target: button },
            finished: event => event.detail.ctx.request.action,
            response: { status: 200 },
        },
    };
}

const refused = {
    'copying an attribute node': "$el.attributes.setNamedItem($event.target.attributes.getNamedItem('hx-nonce'))",
    'copying one by a computed name': "$el.attributes['setNamed' + 'Item']($event.target.attributes.getNamedItem('hx-nonce'))",
    'copying a namespaced one': '$el.attributes.setNamedItemNS($event.target)',
    'reading the nonce property': '$event.target.nonce',
    'parsing markup into an element': "$el.appendHTMLUnsafe('<b></b>')",
    'rewriting a response': "$event.detail.ctx.text = '<b></b>'",
    'reading a response': '$event.detail.ctx.text',
    'changing a request': "$event.detail.ctx.request.action = '/delete'",
    "changing htmx's state on an element": "$event.target._htmx.boosted = { confirm: 'js:run()' }",
};

test('expressions cannot copy or read the nonce, or reach a request', () => {
    restrictExpressions();
    for (const [name, expression] of Object.entries(refused)) {
        const { calls, ctx, scope } = pageScope();
        assert.throws(() => generateRuntimeFunction(expression)({ scope }), /prohibited in CSPMode/, name);
        assert.deepEqual(calls, [], name);
        assert.equal(ctx.text, '<p>From the server</p>', name);
        assert.equal(ctx.request.action, '/save', name);
    }
});

// x-for hands an object's values to a variable of any name.
test('a request and htmx\'s state are refused under any name', () => {
    const { ctx, scope } = pageScope();
    for (const value of [ctx, scope.$el._htmx]) {
        assert.throws(() => generateRuntimeFunction('value.text')({ scope: { value } }), /prohibited in CSPMode/);
    }
});

test('what views do with events and data still works', () => {
    const { scope } = pageScope();
    const run = expression => generateRuntimeFunction(expression)({ scope });
    assert.equal(run('finished($event)'), '/save');
    assert.equal(run("$event.type === 'htmx:after:request'"), true);
    assert.equal(run('response.status'), 200);
    assert.equal(run("{ nonce: 'a key' }").nonce, 'a key');
});

test('a changed evaluator is reported instead of left open', () => {
    assert.throws(() => restrictExpressions({}), /has changed/);
});

test('bindings to the nonce attribute are dropped in every form', t => {
    const errors = t.mock.method(console, 'error', () => {});
    let transform;
    refuseNonceBindings({
        prefixed: name => `x-${name}`,
        mapAttributes: callback => { transform = callback; },
    });
    const names = [
        'x-bind:hx-nonce',
        'x-bind:data-hx-nonce',
        'x-bind:HX-NONCE',
        'x-bind:hx-nonce:inherited',
        'x-bind:hx-nonce.camel',
        'x-bind.prop:hx-nonce',
        'x-bind:nonce',
    ];
    for (const name of names) {
        assert.deepEqual(transform({ name, value: 'token' }), { name: 'x-refused-binding', value: '' }, name);
    }
    assert.equal(errors.mock.callCount(), names.length);

    for (const name of ['x-bind:hx-post', 'x-bind:data-announcement', 'x-data', 'hx-nonce', '@click']) {
        const attribute = { name, value: 'kept' };
        assert.equal(transform(attribute), attribute, name);
    }
});

// The CSP entry builds both from source, one importing the other.
test("Alpine's CSP build and Alpine are the same version", () => {
    const version = name => JSON.parse(readFileSync(new URL(`../../node_modules/${name}/package.json`, import.meta.url), 'utf8')).version;
    assert.equal(version('@alpinejs/csp'), version('alpinejs'));
});
