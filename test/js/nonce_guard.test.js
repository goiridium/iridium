import test from 'node:test';
import assert from 'node:assert/strict';

import { createNonceGuard, scriptsIn } from '../../static/js/utils/nonce_guard.js';

const PAGE_NONCE = 'page-nonce';
const APPROVAL = 'approval';

// Enough of an element for the guard and hx-csp: attributes, children, and
// the selectors they use.
class FakeElement {
    constructor(tag, attributes = {}, children = []) {
        this.tagName = tag.toUpperCase();
        this.map = new Map(Object.entries(attributes));
        this.children = children;
        if (tag === 'template') {
            this.content = new FakeElement('#fragment', {}, children);
            this.children = [];
        }
    }
    get attributes() { return Array.from(this.map, ([name, value]) => ({ name, value })); }
    getAttribute(name) { return this.map.get(name) ?? null; }
    hasAttribute(name) { return this.map.has(name); }
    setAttribute(name, value) { this.map.set(name, value); }
    removeAttribute(name) { this.map.delete(name); }
    matches(selector) {
        return selector.split(', ').some(part => {
            const [, escaped, value] = part.match(/^\[([^=\]]+)(?:="(.*)")?\]$/) ?? [];
            const name = escaped?.replaceAll('\\:', ':');
            if (!name) return this.tagName === part.toUpperCase();
            return this.hasAttribute(name) && (value === undefined || this.getAttribute(name) === value);
        });
    }
    querySelectorAll(selector) {
        return this.children.flatMap(child => [
            ...(child.matches(selector) ? [child] : []),
            ...child.querySelectorAll(selector),
        ]);
    }
}

const element = (tag, attributes, children) => new FakeElement(tag, attributes, children);
const nonced = (attributes = {}) => element('button', { 'hx-nonce': PAGE_NONCE, ...attributes });

// htmx's parser, for the specs these tests use.
const parseTriggerSpecs = spec => {
    if (/\[[^\]]*$/.test(spec)) throw `unterminated:${spec}`;
    return spec.split(',').map(part => ({ name: part.trim().match(/^(\S+\[[^\]]*\]|\S+)/)[1] }));
};

// The real extension, which registers itself with the global htmx as it loads.
// Each test calls its init, where it reads the page's nonce.
let hxCsp;
globalThis.htmx = {
    config: { prefix: 'data-hx-' },
    registerExtension: (_name, extension) => { hxCsp = extension; },
};
await import('../../node_modules/htmx.org/dist/ext/hx-csp.js');

// hx-csp behind a guard, as iridium.csp.js sets them up.
function loadGate(t, { nonce = PAGE_NONCE } = {}) {
    t.mock.method(console, 'error', () => {});
    const events = [];
    const security = {};
    const api = {
        // htmx also finds a value on an element around this one.
        attributeValue: (target, name) => target.getAttribute(name) ?? target.inherited?.[name],
        parseTriggerSpecs,
        triggerHtmxEvent: (target, name, detail) => events.push([name, detail.reason]),
        initSecurity: (_policy, sync, async) => Object.assign(security, { sync, async }),
    };
    const script = element('script', { nonce: '' });
    script.nonce = nonce;
    const documentRef = { querySelector: () => script };
    const guard = createNonceGuard({ documentRef, approval: APPROVAL });
    guard.extension.init(api);

    globalThis.document = documentRef;
    globalThis.htmx.trigger = (_target, name, detail) => events.push([name, detail.reason]);
    hxCsp.init(api);

    return {
        guard,
        events,
        mayUseHtmx: target => hxCsp.htmx_before_init(target) !== false,
        run: (target, code, ...values) => {
            const compiled = new security.sync('value', code);
            return compiled.call(target, ...values);
        },
    };
}

test('an approved element keeps htmx and loses the nonce, in templates too', t => {
    const { guard, mayUseHtmx } = loadGate(t);
    const button = nonced({ 'hx-post': '/save' });
    const templated = nonced({ 'hx-get': '/row' });
    const prefixed = element('a', { 'data-hx-nonce': PAGE_NONCE, 'data-hx-get': '/next' });
    const page = element('main', {}, [button, element('template', {}, [element('template', {}, [templated])]), prefixed]);

    guard.adopt(page);

    for (const approved of [button, templated, prefixed]) {
        assert.equal(approved.getAttribute('hx-nonce'), APPROVAL);
        assert.equal(approved.attributes.some(({ value }) => value === PAGE_NONCE), false);
        assert.equal(mayUseHtmx(approved), true);
    }
    assert.equal(prefixed.hasAttribute('data-hx-nonce'), false);
});

test('an svg element named template is passed over', t => {
    const { guard } = loadGate(t);
    const button = nonced({ 'hx-post': '/save' });
    const svgTemplate = element('template');
    svgTemplate.content = undefined;
    guard.adopt(element('main', {}, [svgTemplate, button]));
    assert.equal(button.getAttribute('hx-nonce'), APPROVAL);
});

test('an element without the nonce, or with another, is refused', t => {
    const { guard, mayUseHtmx } = loadGate(t);
    const plain = element('button', { 'hx-post': '/delete' });
    const guessed = element('button', { 'hx-post': '/delete', 'hx-nonce': 'guess' });
    // Read from the page and sent back in a response.
    const echoed = element('button', { 'hx-post': '/delete', 'hx-nonce': APPROVAL });

    guard.extension.htmx_before_swap(null, { tasks: [{ fragment: element('#fragment', {}, [plain, guessed, echoed]) }, {}] });

    for (const refused of [plain, guessed, echoed]) {
        assert.equal(mayUseHtmx(refused), false);
        assert.deepEqual(refused.attributes, []);
    }
});

test('a nonce inherited from an element around it approves nothing', t => {
    const { mayUseHtmx } = loadGate(t);
    const inside = element('button', { 'hx-post': '/delete' });
    inside.inherited = { 'hx-nonce': APPROVAL };
    assert.equal(mayUseHtmx(inside), false);
});

test('an element a script in the page gave the nonce is approved when htmx processes it', t => {
    const { guard, mayUseHtmx, run } = loadGate(t);
    const button = nonced({ 'hx-post': '/undo', 'hx-vals': 'js:{n: value}' });
    const around = element('div', { 'hx-nonce:inherited': PAGE_NONCE });
    const style = element('style', { nonce: PAGE_NONCE });
    const approved = element('button', { 'hx-nonce': APPROVAL });
    guard.extension.htmx_before_process(element('div', {}, [button, around, element('template', {}, [style]), approved]));

    assert.equal(button.getAttribute('hx-nonce'), APPROVAL);
    assert.equal(approved.getAttribute('hx-nonce'), APPROVAL);
    // Where an expression could read it.
    assert.deepEqual(around.attributes, []);
    assert.equal(style.getAttribute('nonce'), '');
    assert.equal(style.nonce, PAGE_NONCE);
    assert.equal(mayUseHtmx(button), true);
    assert.deepEqual(run(button, 'return ({n: value})', 3), { n: 3 });
});

// An element with the nonce is trusted to use htmx, not to run script that
// reached its attributes later or that it inherits from an injected element.
test('htmx runs only the script the server sent', t => {
    const { guard, events, run } = loadGate(t);
    const button = nonced({ 'hx-vals': 'js:{n: value}' });
    const injected = element('div', { 'hx-vals:inherited': 'js:{n: value + 1}' });
    guard.adopt(element('main', {}, [button, injected]));

    assert.deepEqual(run(button, 'return ({n: value})', 3), { n: 3 });
    assert.equal(run(button, 'return ({n: value + 1})', 3), undefined);
    // Part of the server's script, such as text in one of its strings.
    assert.equal(run(button, 'return (value)', 3), undefined);
    assert.deepEqual(events, [
        ['htmx:security:violation', 'script-not-from-server'],
        ['htmx:security:violation', 'script-not-from-server'],
    ]);
});

test('script the server sent does not run on an element without the nonce', t => {
    const { guard, events, run } = loadGate(t);
    guard.adopt(nonced({ 'hx-vals': 'js:{n: value}' }));
    assert.equal(run(element('button'), 'return ({n: value})', 3), undefined);
    assert.deepEqual(events, [['htmx:security:violation', 'nonce-mismatch-at-eval']]);
});

test('nonce attributes of scripts and styles are hidden but kept as properties', t => {
    const { guard } = loadGate(t);
    const style = element('style', { nonce: PAGE_NONCE });
    guard.adopt(element('#fragment', {}, [style]));
    assert.equal(style.getAttribute('nonce'), '');
    assert.equal(style.nonce, PAGE_NONCE);
});

// hx-csp then refuses everything and says why.
test('a page without a nonce is left as it is', t => {
    const { guard, mayUseHtmx } = loadGate(t, { nonce: '' });
    const button = nonced({ 'hx-post': '/save' });
    guard.adopt(element('main', {}, [button]));
    assert.equal(button.getAttribute('hx-nonce'), PAGE_NONCE);
    assert.equal(mayUseHtmx(button), false);
});

test('script is found in every attribute htmx runs it from', () => {
    const scripts = (name, value) => scriptsIn(name, value, parseTriggerSpecs);
    const handler = code => `with(event?.detail||{}){${code}}`;

    assert.deepEqual(scripts('hx-vals', 'js:{a: 1}'), ['return ({a: 1})', 'return ({{a: 1}})']);
    assert.deepEqual(scripts('data-hx-headers:inherited', 'javascript:a: 1'), ['return (a: 1)', 'return ({a: 1})']);
    assert.deepEqual(scripts('hx-trigger', "keyup[key=='a'], click"), ["return (key=='a')"]);
    assert.deepEqual(scripts('hx-trigger', 'keyup[key'), []);
    assert.deepEqual(scripts('hx-on:click', 'save()'), [handler('save()')]);
    assert.deepEqual(scripts('hx-on:click[ctrlkey]', 'save()'), [handler('save()'), 'return (ctrlkey)']);
    assert.deepEqual(scripts('hx-on', 'click -> save(); blur -> check()'), [handler('save()'), handler('check()')]);

    for (const [name, value] of [['hx-vals', '{"a": "alert(1)"}'], ['hx-post', '/save'], ['x-on:click', 'save()'], ['title', 'js:no']]) {
        assert.deepEqual(scripts(name, value), [], name);
    }
});
