import test from 'node:test';
import assert from 'node:assert/strict';

import { registerLazyCharts } from '../../static/js/utils/lazy_charts.js';

// A document stand-in whose body is a separate event target, and whose
// querySelector reports a pending chart while `hasChart` is set.
function pageDocument(hasChart) {
    const documentRef = new EventTarget();
    documentRef.body = new EventTarget();
    documentRef.hasChart = hasChart;
    documentRef.querySelector = selector => (selector === '[data-chart-pending]' && documentRef.hasChart ? {} : null);
    return documentRef;
}

const swapped = (target, type = 'htmx:after:swap') => target.dispatchEvent(Object.assign(new Event(type), { detail: {} }));
const flush = () => new Promise(resolve => setTimeout(resolve, 0));

// charts.js was a script on every page, so every page fetched and parsed
// its chart library.
test('a page without a chart does not load the chart bundle', async () => {
    const documentRef = pageDocument(false);
    let loads = 0;
    const stop = registerLazyCharts(() => { loads++; }, documentRef);
    swapped(documentRef.body);
    await flush();
    assert.equal(loads, 0);
    stop();
});

test('a chart on the page at load loads the chart bundle once', async () => {
    const documentRef = pageDocument(true);
    let loads = 0;
    registerLazyCharts(() => { loads++; }, documentRef);
    swapped(documentRef.body);
    swapped(documentRef.body, 'htmx:after:settle');
    await flush();
    swapped(documentRef.body);
    await flush();
    assert.equal(loads, 1);
});

test('a chart swapped in later loads the chart bundle, including a swap reported on document', async () => {
    const documentRef = pageDocument(false);
    let loads = 0;
    registerLazyCharts(() => { loads++; }, documentRef);
    documentRef.hasChart = true;
    swapped(documentRef);
    await flush();
    assert.equal(loads, 1);
});

test('a failed load is tried again on the next swap', async () => {
    const documentRef = pageDocument(true);
    const previousError = console.error;
    console.error = () => {};
    try {
        let loads = 0;
        registerLazyCharts(() => {
            loads++;
            if (loads === 1) throw new Error('offline');
        }, documentRef);
        await flush();
        swapped(documentRef.body);
        await flush();
        assert.equal(loads, 2);
    } finally {
        console.error = previousError;
    }
});
