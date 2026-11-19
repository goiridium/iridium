import test from 'node:test';
import assert from 'node:assert/strict';

import { loadFlatpickr } from '../../static/js/components/date_picker.js';

function withWindow(windowRef, run) {
    const previous = globalThis.window;
    globalThis.window = windowRef;
    return Promise.resolve(run()).finally(() => { globalThis.window = previous; });
}

// flatpickr was in the bundle every page loads. It is fetched once, by the
// first date picker, and kept on window.flatpickr as before.
test('flatpickr is loaded once, kept on window, and loaded again after a failed load', () => withWindow({}, async () => {
    let loads = 0;
    const flatpickr = () => {};
    await assert.rejects(loadFlatpickr(() => { loads++; return Promise.reject(new Error('offline')); }), /offline/);
    assert.equal(await loadFlatpickr(() => { loads++; return Promise.resolve(flatpickr); }), flatpickr);
    assert.equal(window.flatpickr, flatpickr);
    assert.equal(await loadFlatpickr(() => { loads++; return Promise.resolve(() => {}); }), flatpickr);
    assert.equal(loads, 2);
}));

test("an app's own window.flatpickr is used without loading Iridium's", () => withWindow({ flatpickr: 'app copy' }, async () => {
    let loads = 0;
    assert.equal(await loadFlatpickr(() => { loads++; }), 'app copy');
    assert.equal(loads, 0);
}));
