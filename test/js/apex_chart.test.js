import test from 'node:test';
import assert from 'node:assert/strict';

import { createApexChartOptions } from '../../static/js/components/apex_chart_options.js';

test('chart runtime state is excluded from HTMX Alpine history snapshots', async () => {
    const previousWindow = globalThis.window;
    const previousDocument = globalThis.document;
    const previousCustomEvent = globalThis.CustomEvent;

    globalThis.window = {
        Alpine: {
            data() {},
            initTree() {},
        },
    };
    globalThis.document = {
        querySelectorAll: () => [],
        body: { addEventListener() {} },
        dispatchEvent() {},
    };
    globalThis.CustomEvent = class CustomEvent {};

    try {
        const { apex_chart } = await import('../../static/js/components/apex_chart.js');
        const state = apex_chart();
        const runtime = { globals: { tooltip: {} } };
        runtime.globals.tooltip.w = runtime;
        state.chart = runtime;

        assert.equal(JSON.stringify(state), '{}');
        assert.equal(state.chart, runtime);
    } finally {
        globalThis.window = previousWindow;
        globalThis.document = previousDocument;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

test('chart preview uses the theme palette and data-point positioning', () => {
    const options = createApexChartOptions({
        categories: ['Monday'],
        series: [{ name: 'Audience', data: [42] }],
        height: 280,
        chartType: 'area',
        chartColour: 'oklch(0.6 0.2 30)',
        mutedForeground: 'oklch(0.5 0 0)',
        popoverColour: 'oklch(0.2 0 0)',
        isDark: true,
    });

    assert.deepEqual(options.colors, ['oklch(0.6 0.2 30)']);
    assert.deepEqual(options.markers.colors, options.colors);
    assert.deepEqual(options.markers.strokeColors, ['oklch(0.2 0 0)']);
    assert.equal(options.tooltip.followCursor, true);
    assert.equal(options.tooltip.theme, 'dark');
    assert.equal(options.theme.mode, 'dark');
});

test('bar charts use a bordered internal gradient without the category crosshair', () => {
    const options = createApexChartOptions({
        categories: ['Ready'],
        series: [{ name: 'Events', data: [5] }],
        height: 280,
        chartType: 'bar',
        chartColour: 'oklch(0.6 0.2 30)',
        mutedForeground: 'oklch(0.5 0 0)',
        popoverColour: 'oklch(1 0 0)',
        isDark: false,
    });

    assert.equal(options.fill.type, 'gradient');
    assert.equal(options.fill.gradient.type, 'vertical');
    assert.deepEqual(options.fill.gradient.colorStops, [
        { offset: 0, color: 'oklch(0.6 0.2 30)', opacity: 0.65 },
        { offset: 55, color: 'oklch(0.6 0.2 30)', opacity: 0.38 },
        { offset: 100, color: 'oklch(0.6 0.2 30)', opacity: 0.16 }
    ]);
    assert.equal(options.stroke.show, true);
    assert.equal(options.stroke.width, 2);
    assert.equal(options.xaxis.crosshairs.show, false);
});
