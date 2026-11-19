import { onHtmxEvent } from './htmx_events.js';

// Lazy charts //
//
// ApexCharts is about half a megabyte, and most pages have no chart. The chart
// bundle (charts.js) is fetched the first time a chart is on the page: at load,
// or in content htmx swaps in later. Once loaded, charts.js starts every
// pending chart itself, now and after each later swap.
const pendingChartSelector = '[data-apex-chart-pending]';

export function registerLazyCharts(load = () => import('../charts.js'), documentRef = globalThis.document) {
    let loading = null;
    let removers = [];
    const stopWatching = () => {
        removers.forEach(remove => remove());
        removers = [];
    };

    const loadIfNeeded = () => {
        if (loading || !documentRef?.querySelector?.(pendingChartSelector)) return;
        loading = Promise.resolve()
            .then(load)
            .then(stopWatching, error => {
                // A failed fetch (a dropped connection) is tried again on the
                // next swap that brings a chart.
                loading = null;
                console.error('Iridium: the chart bundle failed to load.', error);
            });
    };

    removers = [
        onHtmxEvent('htmx:after:swap', loadIfNeeded, documentRef),
        onHtmxEvent('htmx:after:settle', loadIfNeeded, documentRef),
    ];
    loadIfNeeded();
    return stopWatching;
}
