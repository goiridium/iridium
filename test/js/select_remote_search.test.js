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
