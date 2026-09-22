import test from 'node:test';
import assert from 'node:assert/strict';

import { registerHtmxAlpineProcessing } from '../../static/js/utils/htmx_alpine.js';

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
    const textInput = { tagName: 'INPUT', type: 'text', value: 'stale slug' };
    const checkbox = { tagName: 'INPUT', type: 'checkbox', checked: true };
    const option = { selected: true };
    const select = { tagName: 'SELECT', options: [option], selectedIndex: 0 };
    const textarea = { tagName: 'TEXTAREA', value: 'stale copy' };
    const preservedRuntime = {
        removeAttribute(name) { preserveRemovals.push(name); },
    };
    const content = {
        isConnected: true,
        matches(selector) { return selector === '[data-content]'; },
        querySelectorAll(selector) {
            if (selector === '[hx-preserve]') return [preservedRuntime];
            return [textInput, checkbox, select, textarea];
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
    assert.equal(textInput.value, '');
    assert.equal(checkbox.checked, false);
    assert.equal(option.selected, false);
    assert.equal(select.selectedIndex, -1);
    assert.equal(textarea.value, '');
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

test('resets matching page controls after navigation content is inserted', () => {
    const listeners = new Map();
    const textInput = { tagName: 'INPUT', type: 'text', value: 'record slug', defaultValue: '' };
    const checkbox = { tagName: 'INPUT', type: 'checkbox', checked: true, defaultChecked: false };
    const option = { selected: true, defaultSelected: false };
    const select = { tagName: 'SELECT', options: [option], selectedIndex: 0 };
    const newContent = {
        isConnected: true,
        matches() { return false; },
        querySelectorAll() { return [textInput, checkbox, select]; },
    };
    const content = {
        isConnected: true,
        matches(selector) { return selector === '[data-content]'; },
    };
    const documentRef = {
        body: {
            addEventListener(name, handler) { listeners.set(name, handler); },
            removeEventListener(name) { listeners.delete(name); },
        },
    };
    const Alpine = { nextTick() {}, initTree() {}, destroyTree() {} };
    const htmx = { process() {} };

    const unregister = registerHtmxAlpineProcessing(Alpine, htmx, documentRef);
    listeners.get('htmx:before:settle')({
        detail: { ctx: { target: content }, newContent: [newContent] },
        target: content,
    });

    assert.equal(textInput.value, '');
    assert.equal(checkbox.checked, false);
    assert.equal(option.selected, false);
    unregister();
});

test('resets page controls after the final navigation settle pass', async () => {
    const listeners = new Map();
    const textInput = { tagName: 'INPUT', type: 'text', value: 'record slug', defaultValue: '' };
    const newContent = {
        isConnected: true,
        matches() { return false; },
        querySelectorAll() { return [textInput]; },
    };
    const content = {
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
        nextTick(callback) { callback(); },
        initTree() {},
        destroyTree() {},
    };
    const htmx = { process() {} };

    const unregister = registerHtmxAlpineProcessing(Alpine, htmx, documentRef);
    listeners.get('htmx:after:settle')({
        detail: { newContent: [newContent] },
        target: content,
    });
    await new Promise(resolve => setTimeout(resolve, 0));

    assert.equal(textInput.value, '');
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
