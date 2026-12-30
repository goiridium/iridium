import test from 'node:test';
import assert from 'node:assert/strict';

import { onHtmxEvent } from '../../static/js/utils/htmx_events.js';
import { registerSecurity } from '../../static/js/components/security.js';
import { registerNavStore } from '../../static/js/utils/nav.js';
import { registerHtmxAlpineProcessing } from '../../static/js/utils/htmx_alpine.js';
import { watchForPendingCharts } from '../../static/js/components/chart_options.js';
import createModal from '../../static/js/components/modal.js';

// htmx dispatches a request's events on `document` once its source element
// has left the page, and the settle events of an outer swap on `document`
// too (the element they name was removed). Listeners on the body never saw
// them. A document stand-in whose body is a separate event target, as in the
// browser once the event is dispatched on the document itself.
function pageDocument() {
    const documentTarget = new EventTarget();
    documentTarget.body = new EventTarget();
    return documentTarget;
}

const htmxEvent = (type, detail = {}) => Object.assign(new Event(type), { detail });

function withDocument(documentRef, run) {
    const previous = globalThis.document;
    globalThis.document = documentRef;
    try {
        return run();
    } finally {
        globalThis.document = previous;
    }
}

test('onHtmxEvent hears an event on the body or on the document, once each', () => {
    const documentRef = pageDocument();
    const seen = [];
    const remove = onHtmxEvent('htmx:after:swap', event => seen.push(event.detail.from), documentRef);

    documentRef.body.dispatchEvent(htmxEvent('htmx:after:swap', { from: 'body' }));
    documentRef.dispatchEvent(htmxEvent('htmx:after:swap', { from: 'document' }));
    assert.deepEqual(seen, ['body', 'document']);

    remove();
    documentRef.body.dispatchEvent(htmxEvent('htmx:after:swap', { from: 'body' }));
    documentRef.dispatchEvent(htmxEvent('htmx:after:swap', { from: 'document' }));
    assert.deepEqual(seen, ['body', 'document']);
});

// A request htmx held in its queue while an earlier response replaced its
// source went out without the CSRF token, and was refused.
test('a request whose source left the page still carries the CSRF token', () => {
    const documentRef = pageDocument();
    documentRef.querySelector = () => ({ getAttribute: () => 'csrf-1' });
    const stores = new Map();
    const Alpine = {
        store(name, value) {
            if (value !== undefined) stores.set(name, value);
            return stores.get(name);
        },
    };
    const previousWindow = globalThis.window;
    globalThis.window = { addEventListener() {} };
    try {
        withDocument(documentRef, () => {
            registerSecurity(Alpine);
            const headers = {};
            documentRef.dispatchEvent(htmxEvent('htmx:before:request', { ctx: { request: { headers, action: '/admin/x' } } }));
            assert.equal(headers['X-CSRF-Token'], 'csrf-1');

            documentRef.dispatchEvent(htmxEvent('htmx:after:request', {
                ctx: { response: { headers: new Headers({ 'X-CSRF-Token': 'csrf-2' }) } },
            }));
            assert.equal(stores.get('security').csrf, 'csrf-2');
        });
    } finally {
        globalThis.window = previousWindow;
    }
});

// A navigation swap reported on document (an outer swap that replaced its
// target) left the sidebar marking the old page.
test('the sidebar follows a navigation reported on document', () => {
    const documentRef = pageDocument();
    let store;
    const Alpine = { store(name, value) { if (name === 'nav' && value) store = value; } };
    const previousLocation = globalThis.location;
    const previousWindow = globalThis.window;
    globalThis.window = { addEventListener() {} };
    globalThis.location = { pathname: '/admin/cities' };
    try {
        withDocument(documentRef, () => {
            registerNavStore(Alpine);
            store.scrollActiveIntoView = () => {};
            store.init();
            globalThis.location = { pathname: '/admin/cities/create' };
            documentRef.dispatchEvent(htmxEvent('htmx:after:swap', { ctx: {} }));
            assert.equal(store.path, '/admin/cities/create');
        });
    } finally {
        globalThis.location = previousLocation;
        globalThis.window = previousWindow;
    }
});

// An outer swap settles on the element it removed: the new content was not
// processed before Alpine initialised it.
test('content from an outer swap is processed when htmx reports it on document', () => {
    const documentRef = pageDocument();
    const processed = [];
    const Alpine = { nextTick: callback => callback(), initTree: root => processed.push(['alpine', root.id]) };
    const htmx = { process: root => processed.push(['htmx', root.id]) };
    const unregister = registerHtmxAlpineProcessing(Alpine, htmx, documentRef);
    const fresh = { id: 'fresh', isConnected: true, matches: () => false };

    documentRef.dispatchEvent(htmxEvent('htmx:before:settle', { newContent: [fresh] }));
    assert.deepEqual(processed, [['htmx', 'fresh'], ['alpine', 'fresh']]);
    unregister();
});

test('charts in content reported on document are started', async () => {
    const documentRef = pageDocument();
    let started = 0;
    const stop = watchForPendingCharts(() => started++, documentRef);
    documentRef.dispatchEvent(htmxEvent('htmx:after:swap', { ctx: {} }));
    await new Promise(resolve => setTimeout(resolve, 80));
    assert.equal(started, 1);
    stop();
});

// Modal content arriving in a swap reported on document never opened the
// modal.
test('a modal opens for content reported on document', () => {
    const documentRef = pageDocument();
    documentRef.activeElement = null;
    const content = {
        id: 'modal-content',
        dataset: {},
        querySelector: selector => (selector === '[data-form-modal]' ? { dataset: {} } : null),
        querySelectorAll: () => [],
        scrollTo() {},
        closest: () => null,
    };
    documentRef.getElementById = id => (id === 'modal-content' ? content : null);
    const previousWindow = globalThis.window;
    globalThis.window = { addEventListener() {}, removeEventListener() {}, dispatchEvent() {}, requestAnimationFrame: callback => callback() };
    try {
        withDocument(documentRef, () => {
            const modal = createModal();
            modal.$nextTick = callback => callback();
            modal.init();
            documentRef.dispatchEvent(htmxEvent('htmx:after:swap', { ctx: { target: content } }));
            assert.equal(modal.open, true);
            modal.destroy();
        });
    } finally {
        globalThis.window = previousWindow;
    }
});
