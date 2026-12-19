import test from 'node:test';
import assert from 'node:assert/strict';

import { createChartConfig, normaliseChartType, readChartColours, watchColourScheme } from '../../static/js/components/chart_options.js';

// alpha stands in for the canvas, which node doesn't have.
const alpha = (colour, opacity) => `${colour}@${opacity}`;
const theme = {
    chartColour: 'c1',
    chartColours: ['c1', 'c2', 'c3', '', ''],
    mutedForeground: 'grey',
    foreground: 'black',
    popoverColour: 'white',
    borderColour: 'silver',
    fontFamily: 'Inter',
    isDark: false,
    alpha,
};
const chart = (chartType, series, categories = ['Mon', 'Tue'], extra = {}) =>
    createChartConfig({ ...theme, categories, series, chartType, ...extra });

// A stand-in for Chart.js's scriptable context, recording the gradient stops.
const gradientStops = (fill) => {
    const stops = [];
    fill({ chart: { chartArea: { top: 0, bottom: 100 }, ctx: { createLinearGradient: () => ({ addColorStop: (offset, colour) => stops.push([offset, colour]) }) } } });
    return stops;
};

test('an area chart is a smooth line filled with a fading gradient in the theme colour', () => {
    const config = chart('area', [{ name: 'Audience', data: [42, 40] }]);
    assert.equal(config.type, 'line');
    assert.deepEqual(config.data.labels, ['Mon', 'Tue']);
    const [dataset] = config.data.datasets;
    assert.equal(dataset.label, 'Audience');
    assert.deepEqual(dataset.data, [42, 40]);
    assert.equal(dataset.fill, 'origin');
    assert.equal(dataset.borderColor, 'c1');
    assert.equal(dataset.pointBorderColor, 'white');
    assert.deepEqual(gradientStops(dataset.backgroundColor), [[0, 'c1@0.45'], [1, 'c1@0.08']]);
    assert.equal(config.options.interaction.mode, 'index');
    assert.equal(config.options.plugins.tooltip.backgroundColor, 'white');
    assert.equal(config.options.plugins.legend.display, false, 'one series needs no legend');
});

test('the default type is an area chart', () => {
    assert.equal(chart('', [{ name: 'A', data: [1] }]).data.datasets[0].fill, 'origin');
    assert.equal(chart(undefined, [{ name: 'A', data: [1] }]).data.datasets[0].fill, 'origin');
});

test('bar charts use a bordered internal gradient', () => {
    const config = chart('bar', [{ name: 'Events', data: [5, 6] }]);
    assert.equal(config.type, 'bar');
    const [dataset] = config.data.datasets;
    assert.equal(dataset.borderWidth, 2);
    assert.equal(dataset.borderColor, 'c1');
    assert.deepEqual(gradientStops(dataset.backgroundColor), [[0, 'c1@0.65'], [0.55, 'c1@0.38'], [1, 'c1@0.16']]);
    assert.equal(config.options.scales.y.beginAtZero, true);
});

// The area's fading gradient on a line chart drew a faint line.
test('line charts draw their line alone', () => {
    const [dataset] = chart('line', [{ name: 'A', data: [1, 2] }]).data.datasets;
    assert.equal(dataset.fill, false);
    assert.equal(dataset.borderWidth, 3);
});

// Charts animated even when the user asked for reduced motion.
test('chart animations follow the motion setting', () => {
    assert.equal(chart('area', [], [], { animate: false }).options.animation, false);
    assert.equal(chart('area', [], []).options.animation.duration > 0, true);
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

// Every series used the first chart colour, so a chart with two series drew
// them in one colour; each series takes the next of the theme's colours.
test('each series takes the next of the theme chart colours', () => {
    const config = chart('area', [{ name: 'A', data: [1, 2] }, { name: 'B', data: [3, 4] }, { name: 'C', data: [5, 6] }, { name: 'D', data: [7, 8] }]);
    assert.deepEqual(config.data.datasets.map(d => d.borderColor), ['c1', 'c2', 'c3', 'c1']);
    assert.equal(config.options.plugins.legend.display, true, 'several series are told apart by the legend');
});

// Pie and donut charts take one value per category: the categories label the
// slices, which take the theme's colours and show their share.
test('pie and donut charts label their slices in the theme colours', () => {
    for (const [chartType, drawn] of [['pie', 'pie'], ['donut', 'doughnut']]) {
        const config = chart(chartType, [{ name: 'Share', data: [60, 40] }], ['Online', 'Store']);
        assert.equal(config.type, drawn);
        assert.deepEqual(config.data.labels, ['Online', 'Store']);
        assert.deepEqual(config.data.datasets[0].data, [60, 40]);
        assert.deepEqual(config.data.datasets[0].backgroundColor, ['c1', 'c2']);
        assert.equal(config.data.datasets[0].borderColor, 'white');
        assert.equal(config.options.plugins.legend.display, true);
        assert.equal(config.options.scales, undefined, 'no axes');
        assert.equal(config.plugins[0].id, 'iridiumSliceShares');
    }
    // A flat series is kept as it is.
    assert.deepEqual(chart('pie', [5, 7]).data.datasets[0].data, [5, 7]);
});

// drawShares runs the slice label plugin over arcs, as Chart.js does once it
// has drawn them, and returns the labels it wrote.
const drawShares = (config, arcs) => {
    const written = [];
    const ctx = {
        save() {},
        restore() {},
        measureText: (text) => ({ width: 6 * text.length }),
        fillText: (text) => written.push(text),
    };
    config.plugins[0].afterDatasetsDraw({
        ctx,
        data: config.data,
        options: config.options,
        getDatasetMeta: () => ({ hidden: false, data: arcs }),
        getDataVisibility: () => true,
    });
    return written;
};

// arc stands in for a Chart.js arc: a slice from one angle to another, in
// radians, of a pie of radius 120 unless another is given.
const arc = (startAngle, endAngle, outerRadius = 120, innerRadius = 0) => ({
    getProps: () => ({ startAngle, endAngle, innerRadius, outerRadius }),
    tooltipPosition: () => ({ x: 0, y: 0 }),
});

const turn = (share) => share * 2 * Math.PI;

// Chart.js draws a negative value's slice at its size, but the labels were
// shares of the signed total: 120% on one slice, none on the negative one.
test('a slice for a negative value is labelled with its share of the slices drawn', () => {
    const config = chart('pie', [{ name: 'Change', data: [30, -10, 5] }], ['Up', 'Down', 'Flat']);
    const labels = drawShares(config, [arc(0, turn(30 / 45)), arc(turn(30 / 45), turn(40 / 45)), arc(turn(40 / 45), turn(1))]);
    assert.deepEqual(labels, ['66.7%', '22.2%', '11.1%']);
});

// A polar area's slices span the same angle and differ in length: a small
// value's slice is short, and its label spilled out of it onto the card,
// white on white. A pie's thin slice spilled its label onto its neighbours.
test('a slice too small for its label is left blank', () => {
    const third = turn(1 / 3);
    const polar = chart('polarArea', [{ name: 'Devices', data: [55, 35, 10] }], ['Mobile', 'Desktop', 'Tablet']);
    assert.deepEqual(drawShares(polar, [arc(0, third, 105), arc(third, 2 * third, 67), arc(2 * third, 3 * third, 19)]), ['55.0%', '35.0%']);
    // Chart.js starts a pie at the top, where a thin slice's label lies across it.
    const top = -Math.PI / 2;
    const pie = chart('pie', [{ name: 'Visits', data: [95, 5] }], ['Direct', 'Email']);
    assert.deepEqual(drawShares(pie, [arc(top, top + turn(0.95)), arc(top + turn(0.95), top + turn(1))]), ['95.0%']);
    // A tenth of a small pie holds its label, as it did.
    const small = chart('pie', [{ name: 'Devices', data: [55, 35, 10] }], ['Mobile', 'Desktop', 'Tablet']);
    assert.deepEqual(drawShares(small, [arc(top, top + turn(0.55), 100), arc(top + turn(0.55), top + turn(0.9), 100), arc(top + turn(0.9), top + turn(1), 100)]), ['55.0%', '35.0%', '10.0%']);
    // A donut's ring holds a wide slice's label.
    const donut = chart('donut', [{ name: 'Visits', data: [60, 40] }], ['Direct', 'Email']);
    assert.deepEqual(drawShares(donut, [arc(0, turn(0.6), 120, 60), arc(turn(0.6), turn(1), 120, 60)]), ['60.0%', '40.0%']);
});

// Types Iridium doesn't draw (ApexCharts drew any of its own) become an area
// chart with a warning, once per type, rather than a blank card.
test('an unsupported chart type draws an area chart and warns once', () => {
    const warnings = [];
    const warn = message => warnings.push(message);
    assert.equal(normaliseChartType('heatmap', warn), 'area');
    assert.equal(normaliseChartType('heatmap', warn), 'area');
    assert.equal(warnings.length, 1);
    assert.match(warnings[0], /heatmap/);
    for (const [given, drawn] of [['area', 'area'], ['line', 'line'], ['bar', 'bar'], ['pie', 'pie'], ['donut', 'doughnut'], ['polarArea', 'polarArea'], ['radar', 'radar']]) {
        assert.equal(normaliseChartType(given, warn), drawn, given);
    }
    assert.equal(warnings.length, 1);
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

// The canvas drew labels in the page's direction: in an Arabic panel "31 Jan
// 2020" read "Jan 2020 31", and minus ten on the axis "10-".
test('in a right-to-left page labels keep their own direction and numbers their minus sign', () => {
    const series = [{ name: 'Q1 (net)', data: [-10, 5] }, { data: [1, 2] }];
    const categories = ['31 Jan 2020', 2021];
    const isolated = text => `⁨${text}⁩`;

    const rtl = chart('line', series, categories, { rtl: true });
    assert.deepEqual(rtl.data.labels, [isolated('31 Jan 2020'), isolated('2021')]);
    assert.deepEqual(rtl.data.datasets.map(dataset => dataset.label), [isolated('Q1 (net)'), '']);
    // The mark before the sign keeps it before the number.
    assert.equal(new Intl.NumberFormat(rtl.options.locale).format(-1234.5), '‎-1,234.5');
    assert.equal(chart('pie', series, categories, { rtl: true }).data.datasets[0].label, isolated('Q1 (net)'));

    const ltr = chart('line', series, categories);
    assert.deepEqual(ltr.data.labels, ['31 Jan 2020', '2021']);
    assert.equal(ltr.data.datasets[0].label, 'Q1 (net)');
    assert.equal('locale' in ltr.options, false, 'the browser\'s own format');
});
