import test, { mock } from 'node:test';
import assert from 'node:assert/strict';

import { LONGEST_WAIT, alpineIsWaiting, startAlpine } from '../../static/js/utils/alpine_start.js';

// A page whose deferred scripts are still to run: DOMContentLoaded is
// dispatched to the window first, as it is while the event captures.
function pageWindow({ readyState = 'interactive', domContentLoadedEventStart = 0 } = {}) {
    const windowRef = new EventTarget();
    windowRef.performance = { timing: { domContentLoadedEventStart } };
    windowRef.document = { readyState, body: new EventTarget() };
    return windowRef;
}

function libraries() {
    const calls = [];
    return {
        calls,
        Alpine: {
            start() { calls.push(alpineIsWaiting() ? 'start, still waiting' : 'start'); },
            nextTick(callback) { calls.push('next tick'); callback(); },
        },
        htmx: { process() { calls.push('htmx'); } },
    };
}

test.beforeEach(() => mock.timers.enable({ apis: ['setTimeout'] }));
test.afterEach(() => mock.timers.reset());

test("Alpine starts once the page's scripts have run", () => {
    const { calls, Alpine, htmx } = libraries();
    const windowRef = pageWindow();

    startAlpine(Alpine, htmx, windowRef);
    assert.deepEqual(calls, []);
    assert.equal(alpineIsWaiting(), true);

    windowRef.dispatchEvent(new Event('DOMContentLoaded'));
    assert.deepEqual(calls, ['start']);
    assert.equal(alpineIsWaiting(), false);

    mock.timers.tick(LONGEST_WAIT);
    assert.deepEqual(calls, ['start']);
});

test('a script that never comes holds it up for only so long', () => {
    const { calls, Alpine, htmx } = libraries();
    const windowRef = pageWindow();

    startAlpine(Alpine, htmx, windowRef);
    mock.timers.tick(LONGEST_WAIT - 1);
    assert.deepEqual(calls, []);
    mock.timers.tick(1);
    assert.deepEqual(calls, ['start']);

    // The event comes once the script gives up, and changes nothing.
    windowRef.dispatchEvent(new Event('DOMContentLoaded'));
    assert.deepEqual(calls, ['start']);
});

// An app's own page may load the entry late. While its images load it is
// "interactive", as it is before the event.
test('Alpine starts at once on a page that has had the event', () => {
    for (const page of [{ readyState: 'complete' }, { domContentLoadedEventStart: 1766400000000 }]) {
        const { calls, Alpine, htmx } = libraries();
        startAlpine(Alpine, htmx, pageWindow(page));
        assert.deepEqual(calls, ['start']);
    }
});

test('htmx goes over the page again when it went before Alpine', () => {
    const { calls, Alpine, htmx } = libraries();
    const windowRef = pageWindow();
    const { body } = windowRef.document;

    startAlpine(Alpine, htmx, windowRef);
    body.dispatchEvent(new Event('htmx:after:process'));
    windowRef.dispatchEvent(new Event('DOMContentLoaded'));
    assert.deepEqual(calls, ['start', 'next tick', 'htmx']);

    body.dispatchEvent(new Event('htmx:after:process'));
    assert.deepEqual(calls, ['start', 'next tick', 'htmx']);
});
