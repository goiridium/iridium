import test from 'node:test';
import assert from 'node:assert/strict';

import { createLiveRequestCoordinator } from '../../static/js/utils/live_request.js';

function createDocument() {
    const listeners = new Map();
    return {
        addEventListener(name, listener) {
            listeners.set(name, listener);
        },
        removeEventListener(name) {
            listeners.delete(name);
        },
        listener(name) {
            return listeners.get(name);
        },
    };
}

function createRoot() {
    const attributes = new Map();
    return {
        dataset: {},
        setAttribute(name, value) {
            attributes.set(name, String(value));
        },
        getAttribute(name) {
            return attributes.get(name) || null;
        },
        removeAttribute(name) {
            attributes.delete(name);
        },
    };
}

function createForm(sources) {
    return {
        id: 'customer-form',
        isConnected: true,
        querySelectorAll() {
            return sources.current;
        },
    };
}

function createSource(form, root, field = 'Tags', policy = 'lock') {
    return {
        dataset: {
            iridiumLiveField: field,
            iridiumLivePolicy: policy,
        },
        isConnected: true,
        closest(selector) {
            if (selector === 'form') return form;
            if (selector.includes('data-iridium-live-root')) return root;
            if (selector.includes('data-iridium-live-field')) return this;
            return null;
        },
    };
}

test('locked live controls reject edits until the request finally settles', () => {
    const documentRef = createDocument();
    const sources = { current: [] };
    const form = createForm(sources);
    const root = createRoot();
    const source = createSource(form, root);
    sources.current = [source];
    const coordinator = createLiveRequestCoordinator(documentRef);
    coordinator.init();

    const request = {};
    const beforeRequest = {
        detail: { ctx: { sourceElement: source, request } },
        prevented: false,
        preventDefault() { this.prevented = true; },
    };
    documentRef.listener('htmx:before:request')(beforeRequest);

    assert.equal(beforeRequest.prevented, false);
    assert.equal(coordinator.isPending(source), true);
    assert.equal(root.dataset.iridiumLivePending, 'true');
    assert.equal(root.getAttribute('aria-busy'), 'true');

    const interaction = {
        target: source,
        prevented: false,
        propagationStopped: false,
        preventDefault() { this.prevented = true; },
        stopPropagation() { this.propagationStopped = true; },
    };
    documentRef.listener('click')(interaction);
    assert.equal(interaction.prevented, true);
    assert.equal(interaction.propagationStopped, true);

    const duplicateRequest = {
        detail: { ctx: { sourceElement: source, request: {} } },
        prevented: false,
        preventDefault() { this.prevented = true; },
    };
    documentRef.listener('htmx:config:request')(duplicateRequest);
    assert.equal(duplicateRequest.prevented, true);

    const replacementRoot = createRoot();
    const replacementSource = createSource(form, replacementRoot);
    sources.current = [replacementSource];
    documentRef.listener('htmx:after:swap')({});
    assert.equal(replacementRoot.dataset.iridiumLivePending, 'true');

    documentRef.listener('htmx:finally:request')({
        detail: { ctx: { sourceElement: replacementSource, request } },
    });

    assert.equal(coordinator.isPending(replacementSource), false);
    assert.equal(root.dataset.iridiumLivePending, undefined);
    assert.equal(replacementRoot.dataset.iridiumLivePending, undefined);
    assert.equal(replacementRoot.getAttribute('aria-busy'), null);

    coordinator.destroy();
});

// A live upload field is locked while its request is under way, but its file
// dialog can have opened before that. Files chosen in it were refused, and
// FilePond never saw them: they were lost without a word.
test('a locked upload field still takes the files chosen in its dialog', () => {
    const documentRef = createDocument();
    const sources = { current: [] };
    const form = createForm(sources);
    const root = createRoot();
    const source = createSource(form, root, 'Logo');
    sources.current = [source];
    const coordinator = createLiveRequestCoordinator(documentRef);
    coordinator.init();
    documentRef.listener('htmx:before:request')({
        detail: { ctx: { sourceElement: source, request: {} } },
        preventDefault() {},
    });
    assert.equal(coordinator.isPending(source), true);

    const fileInput = { type: 'file', closest: selector => source.closest(selector) };
    const event = type => ({
        type,
        target: fileInput,
        prevented: false,
        propagationStopped: false,
        preventDefault() { this.prevented = true; },
        stopPropagation() { this.propagationStopped = true; },
    });
    for (const type of ['input', 'change']) {
        const chosen = event(type);
        documentRef.listener(type)(chosen);
        assert.equal(chosen.prevented, false, `${type} is refused`);
        assert.equal(chosen.propagationStopped, false, `${type} is stopped`);
    }

    // The dialog itself still can't be opened until the request settles.
    const click = event('click');
    documentRef.listener('click')(click);
    assert.equal(click.prevented, true);
    assert.equal(click.propagationStopped, true);

    coordinator.destroy();
});

test('replace-policy live fields are not interaction locked', () => {
    const documentRef = createDocument();
    const sources = { current: [] };
    const form = createForm(sources);
    const root = createRoot();
    const source = createSource(form, root, 'Name', 'replace');
    sources.current = [source];
    const coordinator = createLiveRequestCoordinator(documentRef);
    coordinator.init();

    const beforeRequest = {
        detail: { ctx: { sourceElement: source, request: {} } },
        preventDefault() { this.prevented = true; },
    };
    documentRef.listener('htmx:before:request')(beforeRequest);

    assert.equal(coordinator.isPending(source), false);
    assert.equal(root.dataset.iridiumLivePending, undefined);

    coordinator.destroy();
});
