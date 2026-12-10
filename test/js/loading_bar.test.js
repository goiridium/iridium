import test from 'node:test';
import assert from 'node:assert/strict';

import { createLoadingBarController, registerLoadingBar, trackHtmxRequests } from '../../static/js/utils/loading_bar.js';

test('loading bar tracks concurrent requests', () => {
    const classes = new Set();
    const bar = {
        classList: {
            add: c => classes.add(c),
            remove: c => classes.delete(c),
            toggle: (c, on) => (on ? classes.add(c) : classes.delete(c)),
        },
    };

    const controller = createLoadingBarController(bar);

    controller.requestStart();
    assert.equal(controller.activeCount, 1);
    assert.equal(classes.has('ir-loading-bar-active'), true);

    controller.requestStart();
    assert.equal(controller.activeCount, 2);
    assert.equal(classes.has('ir-loading-bar-active'), true);

    controller.requestEnd();
    assert.equal(controller.activeCount, 1);
    assert.equal(classes.has('ir-loading-bar-active'), true);

    controller.requestEnd();
    assert.equal(controller.activeCount, 0);
    assert.equal(classes.has('ir-loading-bar-active'), false);
});

test('loading bar never goes below zero on unmatched request ends', () => {
    const bar = { classList: { add() {}, remove() {}, toggle() {} } };
    const controller = createLoadingBarController(bar);

    controller.requestEnd();

    assert.equal(controller.activeCount, 0);
});

// htmx 4 dispatches on `document` once the source element is detached, so the
// end of a request that swapped out its own trigger never bubbles through body.
test('loading bar ends a request whose source element was swapped out', () => {
    const documentRoot = new EventTarget();
    const controller = createLoadingBarController({ classList: { add() {}, remove() {}, toggle() {} } });
    trackHtmxRequests(documentRoot, controller);

    const ctx = {};
    const event = (type, detail) => Object.assign(new Event(type), { detail });
    documentRoot.dispatchEvent(event('htmx:before:request', { ctx }));
    assert.equal(controller.activeCount, 1);

    documentRoot.dispatchEvent(event('htmx:finally:request', { ctx: {} }));
    assert.equal(controller.activeCount, 1, 'another request ending must not end this one');

    documentRoot.dispatchEvent(event('htmx:finally:request', { ctx }));
    documentRoot.dispatchEvent(event('htmx:finally:request', { ctx }));
    assert.equal(controller.activeCount, 0);
});

// A fake document: enough for registerLoadingBar to add its bar and listen.
function fakeDocument(dataset = {}) {
    const appended = [];
    return {
        appended,
        documentElement: { dataset },
        querySelector: () => null,
        createElement: () => ({ setAttribute() {}, classList: { add() {}, remove() {}, toggle() {} } }),
        body: { appendChild: el => appended.push(el) },
        addEventListener() {},
    };
}

test('loading bar adds itself to the page by default', () => {
    const doc = fakeDocument();
    registerLoadingBar(doc);
    assert.equal(doc.appended.length, 1);
});

// HideLoadingBar marks <html> with data-iridium-loading-bar="off".
test('loading bar stays off the page when the app hides it', () => {
    const doc = fakeDocument({ iridiumLoadingBar: 'off' });
    registerLoadingBar(doc);
    assert.equal(doc.appended.length, 0);
});
