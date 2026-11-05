import test from 'node:test';
import assert from 'node:assert/strict';

import displayCopy from '../../static/js/components/display_copy.js';

// A copyable display field copies the value it names in data-copy-value,
// not its shown text, and says whether it worked.
test('a display field copies its data-copy-value and confirms it', async () => {
    const written = [];
    const notices = [];
    Object.defineProperty(globalThis, 'navigator', { configurable: true, value: { clipboard: { writeText: async value => { written.push(value); } } } });
    globalThis.window = { dispatchEvent: event => notices.push(event.detail.type) };
    globalThis.CustomEvent = class { constructor(type, init) { this.type = type; this.detail = init.detail; } };

    await displayCopy().copy({ currentTarget: { dataset: { copyValue: '#1e3a8a' } } });

    assert.deepEqual(written, ['#1e3a8a']);
    assert.deepEqual(notices, ['success']);
});

test('a display field reports a copy the browser refused', async () => {
    const notices = [];
    Object.defineProperty(globalThis, 'navigator', { configurable: true, value: { clipboard: { writeText: async () => { throw new Error('denied'); } } } });
    globalThis.window = { dispatchEvent: event => notices.push(event.detail.type) };

    await displayCopy().copy({ currentTarget: { dataset: { copyValue: 'x' } } });

    assert.deepEqual(notices, ['error']);
});
