import test from 'node:test';
import assert from 'node:assert/strict';

import { carryTemplateRenders, registerAlpineMorphMatching, registerHtmxAlpineProcessing } from '../../static/js/utils/htmx_alpine.js';

test('reprocesses swapped content after Alpine has evaluated dynamic htmx attributes', () => {
    const listeners = new Map();
    const processed = [];
    let flushAlpine;
    const root = { isConnected: true, matches() { return true; } };
    const documentRef = {
        body: {
            addEventListener(name, handler) { listeners.set(name, handler); },
            removeEventListener(name, handler) { listeners.delete(name, handler); },
        },
    };
    const Alpine = {
        nextTick(callback) { flushAlpine = callback; },
        initTree(element) { processed.push(['alpine', element]); },
    };
    const htmx = {
        process(element) { processed.push(['htmx', element]); },
    };

    const unregister = registerHtmxAlpineProcessing(Alpine, htmx, documentRef);
    listeners.get('htmx:after:settle')({ detail: { newContent: [root] }, target: root });

    assert.deepEqual(processed, []);
    flushAlpine();
    assert.deepEqual(processed, [['htmx', root], ['alpine', root]]);

    unregister();
    assert.equal(listeners.has('htmx:before:swap'), false);
    assert.equal(listeners.has('htmx:before:settle'), false);
    assert.equal(listeners.has('htmx:after:settle'), false);
});

test('destroys the outgoing page tree before panel content navigation swaps', () => {
    const listeners = new Map();
    const destroyed = [];
    const content = {
        isConnected: true,
        matches(selector) { return selector === '[data-content]'; },
    };
    const form = {
        isConnected: true,
        matches() { return false; },
    };
    const documentRef = {
        body: {
            addEventListener(name, handler) { listeners.set(name, handler); },
            removeEventListener(name) { listeners.delete(name); },
        },
    };
    const Alpine = {
        nextTick() {},
        initTree() {},
        destroyTree(element) { destroyed.push(element); },
    };
    const htmx = { process() {} };

    const unregister = registerHtmxAlpineProcessing(Alpine, htmx, documentRef);
    const beforeSwap = listeners.get('htmx:before:swap');
    beforeSwap({ detail: { ctx: { target: content } }, target: content });
    beforeSwap({ detail: { ctx: { target: form } }, target: form });

    assert.deepEqual(destroyed, [content]);
    unregister();
});

test('keeps the Alpine tree alive when content is morphed in place', () => {
    const listeners = new Map();
    const destroyed = [];
    const textInput = { tagName: 'INPUT', type: 'text', value: 'kept' };
    const content = {
        id: 'content',
        isConnected: true,
        matches(selector) { return selector === '[data-content]'; },
        querySelectorAll() { return [textInput]; },
    };
    const documentRef = {
        body: {
            addEventListener(name, handler) { listeners.set(name, handler); },
            removeEventListener(name) { listeners.delete(name); },
        },
    };
    const Alpine = {
        nextTick() {},
        initTree() {},
        destroyTree(element) { destroyed.push(element); },
    };
    const htmx = { process() {} };

    const unregister = registerHtmxAlpineProcessing(Alpine, htmx, documentRef);
    const beforeSwap = listeners.get('htmx:before:swap');
    // ctx.Reload sends HX-Location with swap innerMorph onto #content.
    beforeSwap({
        detail: { ctx: { target: content, swap: 'innerMorph' }, tasks: [{ target: content, swapSpec: { style: 'innerMorph' } }] },
        target: content,
    });
    beforeSwap({ detail: { ctx: { target: content, swap: 'outerMorph swap:10ms' } }, target: content });

    assert.deepEqual(destroyed, []);
    assert.equal(textInput.value, 'kept');

    beforeSwap({
        detail: { ctx: { target: content, swap: 'innerHTML' }, tasks: [{ target: content, swapSpec: { style: 'innerHTML' } }] },
        target: content,
    });
    assert.deepEqual(destroyed, [content]);
    unregister();
});

// An error page that config.noSwap keeps out of the content area still
// announced a swap, and the page left on screen lost its components.
test('keeps the Alpine tree of a page htmx does not replace', () => {
    const listeners = new Map();
    const destroyed = [];
    const content = {
        id: 'content',
        isConnected: true,
        matches(selector) { return selector === '[data-content]'; },
    };
    const documentRef = {
        body: {
            addEventListener(name, handler) { listeners.set(name, handler); },
            removeEventListener(name) { listeners.delete(name); },
        },
    };
    const Alpine = {
        nextTick() {},
        initTree() {},
        destroyTree(element) { destroyed.push(element); },
    };
    const htmx = { process() {} };

    const unregister = registerHtmxAlpineProcessing(Alpine, htmx, documentRef);
    const beforeSwap = listeners.get('htmx:before:swap');
    // htmx sets the swap of an answer it won't swap to none, and announces it.
    beforeSwap({
        detail: { ctx: { target: content, swap: 'none' }, tasks: [{ target: content, swapSpec: { style: 'none' } }] },
        target: content,
    });
    beforeSwap({ detail: { ctx: { target: content, swap: 'none' } }, target: content });

    assert.deepEqual(destroyed, []);
    unregister();
});

test('initialises Alpine before HTMX settles swapped component roots', () => {
    const listeners = new Map();
    const processed = [];
    const root = { isConnected: true, matches() { return true; } };
    const documentRef = {
        body: {
            addEventListener(name, handler) { listeners.set(name, handler); },
            removeEventListener(name) { listeners.delete(name); },
        },
    };
    const Alpine = {
        nextTick() {},
        initTree(element) { processed.push(['alpine', element]); },
    };
    const htmx = {
        process(element) { processed.push(['htmx', element]); },
    };

    const unregister = registerHtmxAlpineProcessing(Alpine, htmx, documentRef);
    listeners.get('htmx:before:settle')({ detail: { newContent: [root] }, target: root });

    assert.deepEqual(processed, [['htmx', root], ['alpine', root]]);
    unregister();
});

test('does not register when Alpine cannot initialise swapped trees', () => {
    const listeners = new Map();
    const documentRef = {
        body: {
            addEventListener(name, handler) { listeners.set(name, handler); },
            removeEventListener(name) { listeners.delete(name); },
        },
    };

    const unregister = registerHtmxAlpineProcessing(
        { nextTick() {} },
        { process() {} },
        documentRef,
    );

    assert.equal(listeners.has('htmx:after:settle'), false);
    unregister();
});

// A live refresh morphs a table body. The empty-state row (no x-data) was
// kept for the first row of results (x-data="tableRowActionMenu"), so Alpine
// never set up that row's data and its children (the selection box, the
// actions menu) evaluated in the table's scope: "rowSelected is not defined".
test('an element with x-data and one without are never morphed into each other', () => {
    const element = (tag, attributes = {}) => ({
        tagName: tag,
        hasAttribute: name => name in attributes,
    });
    const softMatches = [];
    const api = {
        isSoftMatch(oldNode, newNode) {
            softMatches.push([oldNode, newNode]);
            return oldNode.tagName === newNode.tagName;
        },
    };
    let extension;
    const htmx = { registerExtension(name, ext) { extension = { name, ext }; ext.init(api); } };

    assert.equal(registerAlpineMorphMatching(htmx), true);
    assert.equal(extension.name, 'iridium-alpine-morph');

    const emptyRow = element('TR');
    const dataRow = element('TR', { 'x-data': 'tableRowActionMenu' });
    const otherDataRow = element('TR', { 'x-data': 'tableRowActionMenu' });
    const plainRow = element('TR');

    assert.equal(api.isSoftMatch(emptyRow, dataRow), false);
    assert.equal(api.isSoftMatch(dataRow, emptyRow), false);
    assert.equal(softMatches.length, 0, 'decided before htmx compares the elements');

    assert.equal(api.isSoftMatch(dataRow, otherDataRow), true);
    assert.equal(api.isSoftMatch(emptyRow, plainRow), true);
    assert.equal(api.isSoftMatch(element('TD'), plainRow), false);
    assert.equal(softMatches.length, 3);

    // Text nodes still reach htmx's own rule.
    const text = { nodeType: 3 };
    api.isSoftMatch(text, text);
    assert.equal(softMatches.length, 4);
});

test('morph matching is left alone without an extension API', () => {
    assert.equal(registerAlpineMorphMatching({}), false);
    assert.equal(registerAlpineMorphMatching(undefined), false);
});

// htmx keeps an old element that has the new one's id without asking
// isSoftMatch, so one gaining or losing x-data was still morphed in place.
test('an element htmx keeps by its id is replaced when it gains or loses x-data', () => {
    let extension;
    const htmx = { registerExtension(name, definition) { extension = definition; } };
    const scheduled = [];
    assert.equal(registerAlpineMorphMatching(htmx, callback => scheduled.push(callback)), true);

    const inserted = [];
    const parent = { insertBefore(node, before) { inserted.push([node, before]); } };
    const withData = name => name === 'x-data';
    let removed = false;
    const oldNode = { parentNode: parent, hasAttribute: () => false, remove() { removed = true; } };
    const copy = { hasAttribute: withData };
    const newNode = { hasAttribute: withData, cloneNode: deep => (deep ? copy : null) };

    assert.equal(extension.htmx_before_morph_node?.(oldNode, { oldNode, newNode }), false);
    assert.deepEqual(inserted, [[copy, oldNode]]);
    // htmx carries on from the old element's next sibling, so it stays until
    // the morph is done.
    assert.equal(removed, false);
    scheduled.forEach(run => run());
    assert.equal(removed, true);

    // Two elements that both have x-data morph as before.
    const component = { parentNode: parent, hasAttribute: withData };
    assert.notEqual(extension.htmx_before_morph_node(component, { oldNode: component, newNode }), false);
    assert.equal(inserted.length, 1);
});

// A small stand-in for the DOM: elements with ordered children and siblings.
function fakeElement(tagName, attributes = {}) {
    const element = {
        nodeType: 1,
        tagName,
        attributes,
        parentNode: null,
        childNodes: [],
        get children() { return this.childNodes.filter(node => node.nodeType === 1); },
        get nextSibling() {
            const siblings = this.parentNode?.childNodes || [];
            return siblings[siblings.indexOf(this) + 1] || null;
        },
        getAttribute(name) { return name in this.attributes ? this.attributes[name] : null; },
        append(...nodes) { nodes.forEach(node => { node.parentNode = this; this.childNodes.push(node); }); return this; },
        insertBefore(node, reference) {
            node.parentNode = this;
            const index = reference ? this.childNodes.indexOf(reference) : this.childNodes.length;
            this.childNodes.splice(index, 0, node);
            return node;
        },
        cloneNode() { return fakeElement(this.tagName, { ...this.attributes }); },
    };
    return element;
}

function fakeTemplate(attributes, markup) {
    const template = fakeElement('TEMPLATE', attributes);
    template.content = { firstElementChild: markup };
    return template;
}

const tags = node => node.childNodes.map(child => `${child.tagName}${child.getAttribute('data-version') ? ':' + child.getAttribute('data-version') : ''}`);

// Alpine 3.16 stopped rendering x-for and x-if while it clones a node for a
// morph, so htmx removed a select's chosen labels on every live request.
test('a morph gets one copy of the new template markup per element a template rendered', () => {
    const oldTemplate = fakeTemplate({ 'x-for': 'value in values', ':key': 'value' }, fakeElement('SPAN'));
    const first = fakeElement('SPAN', { 'data-version': '1' });
    const second = fakeElement('SPAN', { 'data-version': '1' });
    const oldIf = fakeTemplate({ 'x-if': 'open' }, fakeElement('P'));
    const shown = fakeElement('P', { 'data-version': '1' });
    const oldNode = fakeElement('DIV').append(oldTemplate, first, second, oldIf, shown);
    oldTemplate._x_lastRenderedEl = second;
    oldIf._x_lastRenderedEl = shown;

    const newNode = fakeElement('DIV').append(
        fakeTemplate({ 'x-for': 'value in values', ':key': 'value' }, fakeElement('SPAN', { 'data-version': '2' })),
        fakeTemplate({ 'x-if': 'open' }, fakeElement('P', { 'data-version': '2' })),
    );
    carryTemplateRenders(oldNode, newNode);

    assert.deepEqual(tags(newNode), ['TEMPLATE', 'SPAN:2', 'SPAN:2', 'TEMPLATE', 'P:2']);
});

test('templates that rendered nothing, or that the server changed, get no copies', () => {
    const rendered = fakeElement('LI');
    const oldFor = fakeTemplate({ 'x-for': 'item in items' }, fakeElement('LI'));
    const oldIf = fakeTemplate({ 'x-if': 'open' }, fakeElement('P'));
    const oldNode = fakeElement('UL').append(oldFor, rendered, oldIf);
    oldFor._x_lastRenderedEl = rendered;

    // Before Alpine 3.16 no template is marked, and Alpine's clone renders them.
    const unmarked = fakeElement('UL').append(fakeTemplate({ 'x-for': 'item in items' }, fakeElement('LI')), fakeElement('LI'));
    const before = fakeElement('UL').append(fakeTemplate({ 'x-for': 'item in items' }, fakeElement('LI')));
    carryTemplateRenders(unmarked, before);
    assert.deepEqual(tags(before), ['TEMPLATE']);

    const changed = fakeElement('UL').append(
        fakeTemplate({ 'x-for': 'item in others' }, fakeElement('LI')),
        fakeTemplate({ 'x-if': 'open' }, fakeElement('P')),
    );
    carryTemplateRenders(oldNode, changed);
    assert.deepEqual(tags(changed), ['TEMPLATE', 'TEMPLATE']);
});

// A disabled select is rendered without its placeholder's template. The
// value's template was then the first of one instead of the second of two, so
// the label it had rendered was removed.
test('a template the server adds or leaves out does not cost the others what they rendered', () => {
    const value = () => fakeTemplate({ 'x-if': 'values.length > 0' }, fakeElement('SPAN'));
    const placeholder = () => fakeTemplate({ 'x-if': 'values.length === 0' }, fakeElement('EM'));
    const showing = (...templates) => {
        const label = fakeElement('SPAN');
        const node = fakeElement('DIV').append(...templates, label);
        templates[templates.length - 1]._x_lastRenderedEl = label;
        return node;
    };

    const disabled = fakeElement('DIV').append(value());
    carryTemplateRenders(showing(placeholder(), value()), disabled);
    assert.deepEqual(tags(disabled), ['TEMPLATE', 'SPAN']);

    const enabled = fakeElement('DIV').append(placeholder(), value());
    carryTemplateRenders(showing(value()), enabled);
    assert.deepEqual(tags(enabled), ['TEMPLATE', 'TEMPLATE', 'SPAN']);
});

// htmx would turn the one into the other, while Alpine goes on rendering the
// expression the kept template came with.
test('templates with another x-if or x-for are never morphed into each other', () => {
    const api = { isSoftMatch: (oldNode, newNode) => oldNode.tagName === newNode.tagName };
    registerAlpineMorphMatching({ registerExtension: (_name, extension) => extension.init(api) });
    const template = attributes => Object.assign(fakeTemplate(attributes, fakeElement('SPAN')), { hasAttribute: name => name in attributes });

    assert.equal(api.isSoftMatch(template({ 'x-if': 'open' }), template({ 'x-if': 'open' })), true);
    assert.equal(api.isSoftMatch(template({ 'x-if': 'open' }), template({ 'x-if': '!open' })), false);
    assert.equal(api.isSoftMatch(template({ 'x-if': 'open' }), template({ 'x-for': 'item in items' })), false);
    assert.equal(api.isSoftMatch(template({ 'x-for': 'a in b', ':key': 'a' }), template({ 'x-for': 'a in b', ':key': 'a.id' })), false);
});
