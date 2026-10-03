import { onHtmxEvent } from '../utils/htmx_events.js';

export const createApexChartOptions = ({
    categories,
    series,
    height,
    chartType,
    chartColour,
    mutedForeground,
    popoverColour,
    isDark,
    animate = true,
    nonce = '',
}) => {
    const isBarChart = chartType === 'bar';

    return {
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
        // ApexCharts uses this palette for transient markers and tooltip markers.
        colors: [chartColour],
        stroke: {
            show: true,
            curve: 'smooth',
            width: isBarChart ? 2 : 3,
            colors: [chartColour]
        },
        markers: {
            colors: [chartColour],
            strokeColors: [popoverColour],
        },
        fill: isBarChart ? {
            type: 'gradient',
            gradient: {
                type: 'vertical',
                shadeIntensity: 0,
                colorStops: [
                    { offset: 0, color: chartColour, opacity: 0.65 },
                    { offset: 55, color: chartColour, opacity: 0.38 },
                    { offset: 100, color: chartColour, opacity: 0.16 }
                ]
            }
        } : {
            type: 'gradient',
            gradient: {
                shadeIntensity: 1,
                opacityFrom: 0.45,
                opacityTo: 0.08,
                stops: [0, 80, 100],
                colorStops: [
                    { offset: 0, color: chartColour, opacity: 0.45 },
                    { offset: 100, color: chartColour, opacity: 0.08 }
                ]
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
        tooltip: {
            theme: isDark ? 'dark' : 'light',
            followCursor: true,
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
