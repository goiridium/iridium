import test from 'node:test';
import assert from 'node:assert/strict';

import { createApexChartOptions, readChartColours, watchColourScheme } from '../../static/js/components/apex_chart_options.js';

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
    assert.deepEqual(options.fill.gradient.colorStops, [[
        { offset: 0, color: 'oklch(0.6 0.2 30)', opacity: 0.65 },
        { offset: 55, color: 'oklch(0.6 0.2 30)', opacity: 0.38 },
        { offset: 100, color: 'oklch(0.6 0.2 30)', opacity: 0.16 }
    ]]);
    assert.equal(options.stroke.show, true);
    assert.equal(options.stroke.width, 2);
    assert.equal(options.xaxis.crosshairs.show, false);
});

// Charts animated even when the user asked for reduced motion.
test('chart animations follow the motion setting', () => {
    const base = {
        categories: ['Monday'],
        series: [{ name: 'Audience', data: [42] }],
        height: 280,
        chartType: 'area',
        chartColour: 'red',
        mutedForeground: 'grey',
        popoverColour: 'white',
        isDark: false,
    };
    const still = createApexChartOptions({ ...base, animate: false }).chart.animations;
    assert.equal(still.enabled, false);
    assert.equal(still.animateGradually.enabled, false);
    assert.equal(still.dynamicAnimation.enabled, false);
    assert.equal(createApexChartOptions(base).chart.animations.enabled, true);
});

// Charts kept their light or dark colours after a dark-mode toggle.
test('a chart is told when the page switches between light and dark mode', () => {
    const classes = new Set();
    const root = { classList: { contains: name => classes.has(name) } };
    let notify;
    let observed;
    let disconnected = false;
    class Observer {
        constructor(callback) { notify = callback; }
        observe(target, options) { observed = { target, options }; }
        disconnect() { disconnected = true; }
    }
    const changes = [];
    const stop = watchColourScheme(dark => changes.push(dark), { documentRef: { documentElement: root }, Observer });

    assert.equal(observed.target, root);
    assert.deepEqual(observed.options.attributeFilter, ['class']);
    notify();
    assert.deepEqual(changes, [], 'a class change that keeps the scheme is ignored');
    classes.add('dark');
    notify();
    classes.delete('dark');
    notify();
    assert.deepEqual(changes, [true, false]);
    stop();
    assert.equal(disconnected, true);
});

// ApexCharts' injected stylesheet had no nonce, so CSPMode's policy blocked it.
test('the chart passes the page nonce to its injected stylesheet', () => {
    const base = {
        categories: [], series: [], height: 280, chartType: 'area',
        chartColour: 'red', mutedForeground: 'grey', popoverColour: 'white', isDark: false,
    };
    assert.equal(createApexChartOptions({ ...base, nonce: 'abc123' }).chart.nonce, 'abc123');
    assert.equal('nonce' in createApexChartOptions(base).chart, false);
});

const paletteChart = (chartType, series, categories = ['Mon', 'Tue']) => createApexChartOptions({
    categories,
    series,
    height: 280,
    chartType,
    chartColour: 'c1',
    chartColours: ['c1', 'c2', 'c3', '', ''],
    mutedForeground: 'grey',
    popoverColour: 'white',
    isDark: false,
});

// Every series used the first chart colour, so a chart with two series drew
// them in one colour; each series now takes the next of the theme's colours.
test('each series takes the next of the theme chart colours', () => {
    const options = paletteChart('area', [{ name: 'A', data: [1, 2] }, { name: 'B', data: [3, 4] }]);

    assert.deepEqual(options.colors, ['c1', 'c2', 'c3']);
    assert.deepEqual(options.stroke.colors, ['c1', 'c2', 'c3']);
    assert.deepEqual(options.fill.gradient.colorStops.map(stops => stops[0].color), ['c1', 'c2']);
});

// The area's fading gradient was applied to line charts too, which drew a
// faint line, and turned a heatmap's cells grey.
test('line charts and heatmaps use a solid fill', () => {
    for (const chartType of ['line', 'heatmap']) {
        const options = paletteChart(chartType, [{ name: 'A', data: [1, 2] }]);
        assert.deepEqual(options.fill, { type: 'solid', opacity: 1 }, chartType);
    }
});

// Pie and donut charts got the axis options: no labels for their slices, one
// colour, and a series ApexCharts can't plot as slices.
test('pie and donut charts label their slices in the theme colours', () => {
    for (const chartType of ['pie', 'donut']) {
        const options = paletteChart(chartType, [{ name: 'Share', data: [60, 40] }], ['Online', 'Store']);
        assert.deepEqual(options.series, [60, 40], chartType);
        assert.deepEqual(options.labels, ['Online', 'Store'], chartType);
        assert.deepEqual(options.colors, ['c1', 'c2', 'c3'], chartType);
        assert.equal(options.legend.show, true, chartType);
        assert.equal(options.dataLabels.enabled, true, chartType);
        assert.equal(options.xaxis, undefined, chartType);
    }
    // A flat series is kept as it is.
    assert.deepEqual(paletteChart('pie', [5, 7]).series, [5, 7]);
});

// ApexCharts writes legend text and tooltip titles and labels with innerHTML,
// and the categories and series names come from the server's data.
test('chart text that ApexCharts writes as HTML is escaped', () => {
    const markup = '<img src=x onerror=alert(1)>';
    const escaped = '&lt;img src=x onerror=alert(1)&gt;';
    for (const chartType of ['area', 'pie']) {
        const options = createApexChartOptions({
            categories: [markup],
            series: [{ name: markup, data: [1] }],
            height: 280,
            chartType,
            chartColour: 'oklch(0.6 0.2 30)',
            mutedForeground: 'oklch(0.5 0 0)',
            popoverColour: 'oklch(1 0 0)',
            isDark: false,
        });

        assert.equal(options.legend?.formatter?.(markup), escaped, `${chartType} legend`);
        assert.equal(options.tooltip?.x?.formatter?.(markup), escaped, `${chartType} tooltip title`);
        assert.equal(options.tooltip?.y?.title?.formatter?.(markup), `${escaped}: `, `${chartType} tooltip label`);
    }
});

// Charts read --color-chart-1 to 5, but Tailwind keeps a theme variable only
// where a class uses it, so the shipped stylesheet defines --color-chart-1
// alone and every series after the first had no colour.
test('chart colours fall back to the theme where Tailwind dropped --color-chart-N', () => {
    // As the shipped stylesheet defines them.
    const values = {
        '--color-chart-1': 'oklch(0.646 0.222 41.116)',
        '--chart-1': 'oklch(0.646 0.222 41.116)',
        '--chart-2': 'oklch(0.6 0.118 184.704)',
        '--chart-3': 'oklch(0.398 0.07 227.392)',
        '--chart-4': 'oklch(0.828 0.189 84.429)',
        '--chart-5': 'oklch(0.769 0.188 70.08)',
    };
    const styles = { getPropertyValue: (name) => values[name] ?? '' };
    assert.deepEqual(readChartColours(styles), [1, 2, 3, 4, 5].map(n => values[`--chart-${n}`]));

    // An app that sets --color-chart-N itself still wins. The name is built so
    // Tailwind's scan of this file doesn't add it to the shipped stylesheet.
    values[['--color', 'chart', '3'].join('-')] = ' rebeccapurple ';
    assert.equal(readChartColours(styles)[2], 'rebeccapurple');
});
