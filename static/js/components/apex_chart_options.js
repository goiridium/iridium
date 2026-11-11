import { onHtmxEvent } from '../utils/htmx_events.js';

// Chart types that plot one value per category as slices of a whole: they
// take labels and a flat series instead of axes.
const circularChartTypes = new Set(['pie', 'donut', 'polarArea', 'radialBar']);

// gradientStops gives each series its own colour's stops (ApexCharts takes one
// list per series).
const gradientStops = (palette, count, stops) =>
    Array.from({ length: Math.max(count, 1) }, (_, index) => {
        const color = palette[index % palette.length];
        return stops.map(([offset, opacity]) => ({ offset, color, opacity }));
    });

// ApexCharts writes legend text and tooltip titles and labels with innerHTML,
// so the categories and series names reach them escaped.
const escapeHTML = (value) => String(value ?? '').replace(/[&<>"']/g, (char) => ({
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;',
    "'": '&#39;',
})[char]);

// readChartColours reads the theme's five chart colours from computed styles.
// Tailwind keeps a --color-chart-N variable only where a class uses it, so the
// shipped stylesheet has --color-chart-1 alone; the theme's own --chart-N fills
// in the rest. An app that sets --color-chart-N still wins.
export function readChartColours(styles) {
    return [1, 2, 3, 4, 5].map(n =>
        styles.getPropertyValue(`--color-chart-${n}`).trim() || styles.getPropertyValue(`--chart-${n}`).trim());
}

export const createApexChartOptions = ({
    categories,
    series,
    height,
    chartType,
    chartColour,
    chartColours = [],
    mutedForeground,
    popoverColour,
    isDark,
    animate = true,
    nonce = '',
}) => {
    const isBarChart = chartType === 'bar';
    const isCircular = circularChartTypes.has(chartType);
    // The theme's chart colours, one per series (or slice); the first chart
    // colour alone when the theme defines no others.
    const palette = chartColours.filter(Boolean).length > 0 ? chartColours.filter(Boolean) : [chartColour];
    const seriesCount = Array.isArray(series) ? series.length : 0;

    const options = {
        chart: {
            type: chartType,
            height,
            toolbar: { show: false },
            // Avoid the extra strip ApexCharts otherwise reserves above the plot.
            parentHeightOffset: 0,
            animations: {
                enabled: animate,
                easing: 'easeOutElastic',
                speed: 1000,
                animateGradually: { enabled: animate, delay: 100 },
                dynamicAnimation: { enabled: animate, speed: 700 }
            },
            foreColor: mutedForeground,
            // ApexCharts injects its own stylesheet; under CSPMode's policy a
            // <style> needs the page's nonce.
            ...(nonce ? { nonce } : {}),
        },
        // ApexCharts gives each series (or slice) the next colour.
        colors: palette,
        stroke: {
            show: true,
            curve: 'smooth',
            width: isBarChart ? 2 : 3,
            colors: palette
        },
        markers: {
            colors: palette,
            strokeColors: [popoverColour],
        },
        fill: isBarChart ? {
            type: 'gradient',
            gradient: {
                type: 'vertical',
                shadeIntensity: 0,
                colorStops: gradientStops(palette, seriesCount, [[0, 0.65], [55, 0.38], [100, 0.16]])
            }
        } : {
            type: 'gradient',
            gradient: {
                shadeIntensity: 1,
                opacityFrom: 0.45,
                opacityTo: 0.08,
                stops: [0, 80, 100],
                colorStops: gradientStops(palette, seriesCount, [[0, 0.45], [100, 0.08]])
            }
        },
        grid: {
            borderColor: isDark ? 'rgba(255,255,255,0.10)' : 'rgba(0,0,0,0.08)',
            strokeDashArray: 4,
            padding: { top: -10, right: 0, bottom: 0, left: 10 },
            yaxis: { lines: { show: false } },
            xaxis: { lines: { show: false } }
        },
        dataLabels: { enabled: false },
        legend: { formatter: (name) => escapeHTML(name) },
        tooltip: {
            theme: isDark ? 'dark' : 'light',
            followCursor: true,
            x: { formatter: (value) => escapeHTML(value) },
            y: { title: { formatter: (name) => (name ? `${escapeHTML(name)}: ` : '') } },
        },
        theme: { mode: isDark ? 'dark' : 'light' },
        xaxis: {
            categories,
            axisTicks: { show: false },
            axisBorder: { show: false },
            crosshairs: { show: !isBarChart },
        },
        series
    };

    // A line is drawn with its stroke alone; the area's fading fill made it faint.
    // A heatmap shades each cell from its series' colour.
    if (chartType === 'line' || chartType === 'heatmap') {
        options.fill = { type: 'solid', opacity: 1 };
    }

    if (isCircular) {
        // One value per category: a series given as [{ name, data }] gives its
        // data, and the categories label the slices.
        const first = Array.isArray(series) ? series[0] : null;
        options.series = first && typeof first === 'object' && Array.isArray(first.data) ? first.data : series;
        options.labels = categories;
        options.fill = { type: 'solid', opacity: 1 };
        // The slices' borders separate them in the card's colour.
        options.stroke = { show: true, width: 2, colors: [popoverColour] };
        options.dataLabels = { enabled: true };
        options.legend = { ...options.legend, show: true, position: 'bottom' };
        options.grid = { padding: { top: 0, right: 0, bottom: 0, left: 0 } };
        delete options.xaxis;
        delete options.markers;
    }

    return options;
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
