import test from 'node:test';
import assert from 'node:assert/strict';

import { select } from '../../static/js/components/select.js';

test('remote search triggers its HTMX relay through the current event API', async () => {
    const relay = {};
    const calls = [];
    const previousDocument = globalThis.document;
    const previousHtmx = globalThis.htmx;
    globalThis.document = {
        getElementById(id) {
            return id === 'PersonID-search-relay' ? relay : null;
        },
        dispatchEvent(event) {
            calls.push({ type: 'document', name: event.type });
        },
    };
    globalThis.htmx = {
        trigger(element, name) {
            calls.push({ type: 'htmx', element, name });
        },
    };

    try {
        const component = select();
        component.id = 'PersonID';
        component.scheduleRemoteSearch();
        await new Promise(resolve => setTimeout(resolve, 350));

        assert.deepEqual(calls, [{ type: 'htmx', element: relay, name: 'iridium-search-PersonID' }]);
    } finally {
        if (previousDocument === undefined) delete globalThis.document;
        else globalThis.document = previousDocument;
        if (previousHtmx === undefined) delete globalThis.htmx;
        else globalThis.htmx = previousHtmx;
    }
});

test('remote search waits the debounce the server configured', async () => {
    const calls = [];
    const previousDocument = globalThis.document;
    const previousHtmx = globalThis.htmx;
    globalThis.document = {
        getElementById() { return null; },
        dispatchEvent(event) { calls.push(event.type); },
    };
    delete globalThis.htmx;

    try {
        const component = select();
        component.$refs = {};
        component.applyServerConfig({ id: 'PersonID', remoteSearchDebounceMs: 20 });
        component.scheduleRemoteSearch();
        await new Promise(resolve => setTimeout(resolve, 80));
        assert.deepEqual(calls, ['iridium-search-PersonID']);

        calls.length = 0;
        component.applyServerConfig({ id: 'PersonID', remoteSearchDebounceMs: 1000 });
        component.scheduleRemoteSearch();
        await new Promise(resolve => setTimeout(resolve, 80));
        clearTimeout(component._remoteTimer);
        assert.deepEqual(calls, []);
    } finally {
        if (previousDocument === undefined) delete globalThis.document;
        else globalThis.document = previousDocument;
        if (previousHtmx !== undefined) globalThis.htmx = previousHtmx;
    }
});
