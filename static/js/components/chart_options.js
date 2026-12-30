import { onHtmxEvent } from '../utils/htmx_events.js';

// Chart types that plot one value per category as slices of a whole: they
// take labels and a single dataset instead of axes.
const circularChartTypes = new Set(['pie', 'doughnut', 'polarArea']);

// The types a chart widget accepts. "area" is a line filled down to the axis,
// and "donut" is Chart.js's "doughnut".
const chartTypeAliases = {
    '': 'area',
    area: 'area',
    line: 'line',
    bar: 'bar',
    pie: 'pie',
    donut: 'doughnut',
    doughnut: 'doughnut',
    polarArea: 'polarArea',
    radar: 'radar',
};

let warnedTypes = new Set();

// normaliseChartType returns the chart type to draw, and "area" (with a
// console warning, once per type) for one Iridium doesn't draw.
export function normaliseChartType(chartType, warn = (message) => console.warn(message)) {
    const type = chartTypeAliases[chartType ?? ''];
    if (type) return type;
    if (!warnedTypes.has(chartType)) {
        warnedTypes.add(chartType);
        warn(`Iridium: chart type "${chartType}" isn't supported; drawing an area chart. Use area, line, bar, pie, donut, polarArea or radar.`);
    }
    return 'area';
}

// readChartColours reads the theme's five chart colours from computed styles.
// Tailwind keeps a --color-chart-N variable only where a class uses it, so the
// shipped stylesheet has --color-chart-1 alone; the theme's own --chart-N fills
// in the rest. An app that sets --color-chart-N still wins.
export function readChartColours(styles) {
    return [1, 2, 3, 4, 5].map(n =>
        styles.getPropertyValue(`--color-chart-${n}`).trim() || styles.getPropertyValue(`--chart-${n}`).trim());
}

// canvasAlpha returns colour (any CSS colour the canvas understands, oklch
// included) at the given opacity, as rgba(). The theme's colours are oklch,
// which can't take an alpha suffix, so the canvas resolves them to sRGB.
let probe = null;
export function canvasAlpha(colour, alpha) {
    try {
        probe ??= document.createElement('canvas').getContext('2d', { willReadFrequently: true });
        probe.clearRect(0, 0, 1, 1);
        probe.fillStyle = '#000';
        probe.fillStyle = colour;
        probe.fillRect(0, 0, 1, 1);
        const [r, g, b, a] = probe.getImageData(0, 0, 1, 1).data;
        return `rgba(${r}, ${g}, ${b}, ${((a / 255) * alpha).toFixed(3)})`;
    } catch {
        return colour;
    }
}

// verticalGradient fills from the top of the chart area to its bottom, with
// colour at each [offset, opacity] stop; plain colour before the first layout.
const verticalGradient = (colour, stops, alpha) => (context) => {
    const { ctx, chartArea } = context.chart;
    if (!chartArea) return alpha(colour, stops[0][1]);
    const gradient = ctx.createLinearGradient(0, chartArea.top, 0, chartArea.bottom);
    for (const [offset, opacity] of stops) gradient.addColorStop(offset, alpha(colour, opacity));
    return gradient;
};

// holds reports whether an arc has room for a label of this width and height
// at its middle, where the label is written: within the slice's thickness and
// between its two edges, give or take the border between slices.
const holds = (arc, width, height) => {
    const { startAngle, endAngle, innerRadius, outerRadius } = arc.getProps(['startAngle', 'endAngle', 'innerRadius', 'outerRadius']);
    const border = 2;
    const middle = (startAngle + endAngle) / 2;
    const through = (width / 2) * Math.abs(Math.cos(middle)) + (height / 2) * Math.abs(Math.sin(middle));
    if (through > (outerRadius - innerRadius) / 2 + border) return false;
    const half = (endAngle - startAngle) / 2;
    if (half >= Math.PI / 2) return true;
    // How far the label reaches towards an edge, against the distance to it.
    const reach = (edge) => (width / 2) * Math.abs(Math.sin(edge)) + (height / 2) * Math.abs(Math.cos(edge));
    const room = ((innerRadius + outerRadius) / 2) * Math.sin(half) + border;
    return reach(startAngle) <= room && reach(endAngle) <= room;
};

// sliceShares writes each slice's share of the whole on it, as the chart's
// labels. A slice too small to hold its label, thin or short (a polar area's
// slices differ in length), is left blank.
const sliceShares = (textColour) => ({
    id: 'iridiumSliceShares',
    afterDatasetsDraw(chart) {
        const { ctx } = chart;
        chart.data.datasets.forEach((dataset, datasetIndex) => {
            const meta = chart.getDatasetMeta(datasetIndex);
            if (meta.hidden) return;
            // Chart.js draws a negative value's slice at its size, so a share
            // is of the sizes.
            const values = dataset.data.map((value, index) => (chart.getDataVisibility(index) ? Math.abs(Number(value)) || 0 : 0));
            const total = values.reduce((sum, value) => sum + value, 0);
            if (total <= 0) return;
            ctx.save();
            ctx.fillStyle = textColour;
            ctx.textAlign = 'center';
            ctx.textBaseline = 'middle';
            ctx.font = `600 12px ${chart.options.font?.family ?? 'sans-serif'}`;
            meta.data.forEach((arc, index) => {
                const share = values[index] / total;
                if (share <= 0) return;
                const label = `${(share * 100).toFixed(1)}%`;
                if (!holds(arc, ctx.measureText(label).width, 12)) return;
                const { x, y } = arc.tooltipPosition();
                ctx.fillText(label, x, y);
            });
            ctx.restore();
        });
    },
});

// ownDirection marks a label so that a right-to-left page draws it in its own
// direction (a first strong isolate, as dir="auto" is in HTML): the canvas
// draws text in the page's, which turned "31 Jan 2020" into "Jan 2020 31".
const ownDirection = (text) => `\u2068${text}\u2069`;

// The browser's number format for a right-to-left page: its minus sign carries
// the mark that keeps it in front of the number.
const rtlNumberLocale = 'ar-u-nu-latn';

// createChartConfig builds the Chart.js configuration for a chart widget from
// its categories, series and type, in the theme's colours. alpha turns a
// colour into one with opacity (canvasAlpha in the browser); rtl says the page
// is laid out right to left.
export const createChartConfig = ({
    categories,
    series,
    chartType,
    chartColour,
    chartColours = [],
    mutedForeground,
    foreground,
    popoverColour,
    borderColour,
    fontFamily,
    isDark,
    animate = true,
    alpha = canvasAlpha,
    rtl = false,
}) => {
    const type = normaliseChartType(chartType);
    const isCircular = circularChartTypes.has(type);
    const isArea = type === 'area';
    // The theme's chart colours, one per series (or slice); the first chart
    // colour alone when the theme defines no others.
    const palette = chartColours.filter(Boolean).length > 0 ? chartColours.filter(Boolean) : [chartColour];
    const colourAt = (index) => palette[index % palette.length];
    const list = Array.isArray(series) ? series : [];
    const label = rtl ? ownDirection : String;
    const labels = Array.isArray(categories) ? categories.map(label) : [];
    const seriesName = (entry) => (entry?.name ? label(entry.name) : '');

    const tooltip = {
        backgroundColor: popoverColour,
        titleColor: foreground,
        bodyColor: foreground,
        borderColor: borderColour || (isDark ? 'rgba(255,255,255,0.10)' : 'rgba(0,0,0,0.08)'),
        borderWidth: 1,
        padding: 10,
        boxPadding: 4,
        usePointStyle: true,
    };
    const base = {
        responsive: true,
        maintainAspectRatio: false,
        animation: animate ? { duration: 1000, easing: 'easeOutQuart' } : false,
        font: { family: fontFamily },
        color: mutedForeground,
        ...(rtl ? { locale: rtlNumberLocale } : {}),
    };

    if (isCircular) {
        // One value per category: a series given as [{ name, data }] gives its
        // data, and the categories label the slices.
        const first = list[0];
        const values = first && typeof first === 'object' && Array.isArray(first.data) ? first.data : list;
        return {
            type,
            data: {
                labels,
                datasets: [{
                    label: seriesName(first),
                    data: values,
                    backgroundColor: values.map((_, index) => colourAt(index)),
                    // The slices' borders separate them in the card's colour.
                    borderColor: popoverColour,
                    borderWidth: 2,
                    hoverOffset: 4,
                }],
            },
            options: {
                ...base,
                plugins: {
                    legend: { display: true, position: 'bottom', labels: { color: mutedForeground, usePointStyle: true, font: { family: fontFamily } } },
                    tooltip,
                },
                ...(type === 'polarArea' ? { scales: { r: { ticks: { display: false }, grid: { color: borderColour } } } } : {}),
            },
            plugins: [sliceShares('#fff')],
        };
    }

    const datasets = list.map((entry, index) => {
        const colour = colourAt(index);
        const dataset = {
            label: seriesName(entry),
            data: Array.isArray(entry?.data) ? entry.data : [],
            borderColor: colour,
            pointBackgroundColor: colour,
            pointBorderColor: popoverColour,
        };
        if (type === 'bar') {
            return {
                ...dataset,
                type: 'bar',
                backgroundColor: verticalGradient(colour, [[0, 0.65], [0.55, 0.38], [1, 0.16]], alpha),
                borderWidth: 2,
                borderRadius: 4,
                borderSkipped: false,
            };
        }
        if (type === 'radar') {
            return { ...dataset, backgroundColor: alpha(colour, 0.2), borderWidth: 2, pointRadius: 3 };
        }
        // area and line: a smooth line; the area fades from under it.
        return {
            ...dataset,
            type: 'line',
            backgroundColor: isArea ? verticalGradient(colour, [[0, 0.45], [1, 0.08]], alpha) : colour,
            fill: isArea ? 'origin' : false,
            tension: 0.4,
            borderWidth: 3,
            pointRadius: 0,
            pointHoverRadius: 4,
        };
    });

    const axisTicks = { color: mutedForeground, font: { family: fontFamily } };
    return {
        type: type === 'area' ? 'line' : type,
        data: { labels, datasets },
        options: {
            ...base,
            interaction: { mode: 'index', intersect: false },
            plugins: {
                // A single series needs no legend; several are told apart by it.
                legend: { display: datasets.length > 1, labels: { color: mutedForeground, usePointStyle: true, font: { family: fontFamily } } },
                tooltip,
            },
            scales: type === 'radar'
                ? { r: { ticks: { display: false }, grid: { color: borderColour }, angleLines: { color: borderColour }, pointLabels: axisTicks } }
                : {
                    x: { grid: { display: false }, border: { display: false }, ticks: axisTicks },
                    y: { grid: { display: false }, border: { display: false }, ticks: axisTicks, beginAtZero: type === 'bar' || isArea },
                },
        },
    };
};

// watchColourScheme calls onChange when the page switches between light and
// dark mode. The chart's colours come from CSS variables that change with the
// html element's "dark" class, so it rebuilds once the class has changed.
export function watchColourScheme(onChange, {
    documentRef = globalThis.document,
    Observer = globalThis.MutationObserver,
} = {}) {
    const root = documentRef?.documentElement;
    if (!root || typeof Observer !== 'function') return () => {};
    let dark = root.classList.contains('dark');
    const observer = new Observer(() => {
        const now = root.classList.contains('dark');
        if (now === dark) return;
        dark = now;
        onChange(now);
    });
    observer.observe(root, { attributes: true, attributeFilter: ['class'] });
    return () => observer.disconnect();
}

// watchForPendingCharts starts the charts htmx swapped in, shortly after each
// swap and settle, including those htmx reports on document (an outer swap
// that replaced its target).
export function watchForPendingCharts(initPendingCharts, documentRef = globalThis.document) {
    const later = () => setTimeout(initPendingCharts, 50);
    const removers = [
        onHtmxEvent('htmx:after:swap', later, documentRef),
        onHtmxEvent('htmx:after:settle', later, documentRef),
    ];
    return () => removers.forEach(remove => remove());
}
