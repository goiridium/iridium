import test from 'node:test';
import assert from 'node:assert/strict';

import { registerAlpineMorphMatching, registerHtmxAlpineProcessing } from '../../static/js/utils/htmx_alpine.js';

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
    const preserveRemovals = [];
    const preservedRuntime = {
        removeAttribute(name) { preserveRemovals.push(name); },
    };
    const content = {
        isConnected: true,
        matches(selector) { return selector === '[data-content]'; },
        querySelectorAll(selector) {
            return selector === '[hx-preserve]' ? [preservedRuntime] : [];
        },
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
    assert.deepEqual(preserveRemovals, ['hx-preserve']);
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
        querySelectorAll(selector) { return selector === '[hx-preserve]' ? [] : [textInput]; },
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
