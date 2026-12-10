import test from 'node:test';
import assert from 'node:assert/strict';

import createTable from '../../static/js/components/table.js';

globalThis.window ??= globalThis;

test('a live refresh flashes the live indicator by default', () => {
    const table = createTable();
    table.$nextTick = callback => callback();
    table.flashLiveUpdateIndicator();
    assert.equal(table.liveUpdatePulse, true);
    clearTimeout(table.liveUpdatePulseTimer);
});

// LivePulse(false) sends hideLivePulse in the table's config.
test('a live refresh leaves the indicator still when the table hides the pulse', () => {
    const table = createTable();
    table.$nextTick = callback => callback();
    table.livePulse = false;
    table.flashLiveUpdateIndicator();
    assert.equal(table.liveUpdatePulse, false);
    assert.equal(table.liveUpdatePulseTimer, null);
});
