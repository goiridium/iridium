import test from 'node:test';
import assert from 'node:assert/strict';

import { followArrivals, RESYNC_EVENT } from '../../static/js/utils/live_components.js';

// A page of live components, as far as followArrivals sees it: htmx's events
// on its body, and a clock the test moves.
function livePage() {
    const body = new EventTarget();
    const documentRef = Object.assign(new EventTarget(), { body });
    const told = [];
    const waiting = [];
    let time = 1000;
    body.dispatchEvent = (dispatch => event => {
        if (!event.type.startsWith('htmx:')) told.push(event);
        return dispatch.call(body, event);
    })(body.dispatchEvent);
    const send = (name, detail) => body.dispatchEvent(new CustomEvent(name, { detail }));
    const arrivals = followArrivals(callback => waiting.push(callback), documentRef, () => time);
    return {
        arrivals,
        told: () => told.splice(0).map(event => event.type),
        details: () => told.splice(0).map(event => event.detail),
        wait: ms => { time += ms; },
        // htmx sends a request, and later swaps what came back for it.
        request({ fetchedAhead = false } = {}) {
            const ctx = {};
            body._htmx = fetchedAhead ? { preload: {} } : {};
            send('htmx:config:request', { ctx });
            body._htmx = {};
            send('htmx:before:request', { ctx });
            return {
                swap: (...nodes) => this.swapInto({}, ctx, ...nodes),
                // The answer to a component's own request updates it in place.
                refresh: kept => this.swapInto({ target: kept }, ctx, kept),
            };
        },
        swapInto(task, ctx, ...nodes) {
            send('htmx:before:swap', { ctx, tasks: [task] });
            send('htmx:after:settle', { task, newContent: nodes });
            send('htmx:finally:request', { ctx });
        },
        // Alpine has set the new components up, and they listen.
        listening: () => waiting.splice(0).forEach(callback => callback()),
    };
}

const component = (id, isConnected = true) => ({ id, isConnected, matches: () => true, querySelectorAll: () => [] });
const page = (...components) => ({ matches: () => false, querySelectorAll: () => components });

const sync = id => ({ type: 'sync-' + id, payload: null });

// Another user's change, saved after the server had read a table's rows and
// before those were in the page, told a page without that table. It then
// showed the old row until the next change.
test('a table hears what the stream said while it was on its way', () => {
    const live = livePage();
    live.arrivals.note(sync('cities'));
    live.wait(10);
    const request = live.request();
    live.wait(10);
    live.arrivals.note(sync('orders'));
    live.arrivals.note(sync('unrelated'));
    request.swap(page(component('cities'), component('orders')));
    assert.deepEqual(live.told(), [], 'nothing before the table listens');
    live.listening();
    assert.deepEqual(live.told(), ['sync-orders'], 'only what was said after its request, and about it');

    live.wait(10);
    live.request().swap(component('orders'));
    live.listening();
    assert.deepEqual(live.told(), [], 'a later request has read that change');
});

test('it hears what the stream says until it listens, each thing once', () => {
    const live = livePage();
    const request = live.request();
    live.arrivals.note(sync('cities'));
    live.wait(60_000);
    live.arrivals.note(sync('orders'));
    request.swap(component('cities'));
    live.arrivals.note(sync('cities'));
    live.listening();
    assert.deepEqual(live.told(), ['sync-cities']);

    const slow = live.request();
    live.arrivals.note(sync('cities'));
    live.wait(60_000);
    live.arrivals.note(sync('orders'));
    slow.swap(component('cities'));
    live.listening();
    assert.deepEqual(live.told(), ['sync-cities'], 'however long the answer takes');
});

test('a page fetched before the click hears what was said since it was fetched', () => {
    for (const fetchedAhead of [true, false]) {
        const live = livePage();
        live.wait(10_000);
        live.arrivals.note(sync('cities'));
        live.wait(4000);
        live.request({ fetchedAhead }).swap(component('cities'));
        live.listening();
        assert.deepEqual(live.told(), fetchedAhead ? ['sync-cities'] : [], `fetched ahead: ${fetchedAhead}`);
    }
});

test('a message to several components, or to all, reaches the one that arrives', () => {
    const record = { record_id: '7', changedAt: 5 };
    const cases = [
        [{ type: RESYNC_EVENT }, 'sync-event-list', { resync: true }],
        [{ type: 'fe-sync-prefix', payload: { prefix: 'event-' } }, 'sync-event-list', { prefix: 'event-' }],
        [{ type: 'record-changed-event-list', payload: record }, 'record-changed-event-list', record],
        [
            { type: 'fe-event-prefix', payload: { prefix: 'event-', eventName: 'record-deleted', detail: record } },
            'record-deleted-event-list', { ...record, prefix: 'event-' },
        ],
        [{ type: 'fe-sync-prefix', payload: { prefix: 'city-' } }, null],
        [{ type: 'sync-past-event-list', payload: null }, null],
        [{ type: 'notify', payload: { message: 'Saved' } }, null],
    ];
    for (const [message, name, detail] of cases) {
        const live = livePage();
        const request = live.request();
        live.arrivals.note(message);
        request.swap(component('event-list'));
        live.listening();
        assert.deepEqual(live.details(), name ? [{ ...detail, sse: true }] : [], JSON.stringify(message));
    }
});

// It listens the whole time, and asks again itself for what came meanwhile.
test('a component refreshed in place is not told again', () => {
    const live = livePage();
    const form = component('report');
    const request = live.request();
    live.arrivals.note(sync('report'));
    request.refresh(form);
    live.listening();
    assert.deepEqual(live.told(), []);

    const reload = live.request();
    live.arrivals.note(sync('report'));
    reload.swap(page(form));
    live.listening();
    assert.deepEqual(live.told(), ['sync-report'], 'unless the page around it was reloaded, over what it had');
});

test('a component that has gone again, and a page that has stopped, hear nothing', () => {
    const live = livePage();
    const request = live.request();
    live.arrivals.note(sync('cities'));
    request.swap(component('cities', false));
    live.listening();
    assert.deepEqual(live.told(), []);

    const last = live.request();
    live.arrivals.note(sync('cities'));
    live.arrivals.stop();
    last.swap(component('cities'));
    live.listening();
    assert.deepEqual(live.told(), []);
});
