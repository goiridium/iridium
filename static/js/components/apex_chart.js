// charts.js
// CSP-safe: no function arguments in the x-data expression.
// Config is read from data-chart-* attributes on the element.
export const apex_chart = () => ({
    chart: null,
    chartId: null,

    init() {
        this.chartId = this.$id('chart');
        this.initChart();

        // Reinitialize on theme change so colors (including grid borders) stay correct
        this.$watch('$store.theme', () => {
            if (this.chart) {
                this.initChart();
            }
        });
    },

    initChart() {
        // Read config from data attributes (CSP-safe - no inline expression args)
        const categories = JSON.parse(this.$el.dataset.chartCategories || '[]');
        const series = JSON.parse(this.$el.dataset.chartSeries || '[]');
        const height = parseInt(this.$el.dataset.chartHeight) || 280;
        const chartType = this.$el.dataset.chartType || 'area';

        // Destroy any existing chart on this element
        if (this.chart) {
            try {
                this.chart.destroy();
            } catch (e) {
                console.warn('Error destroying chart:', e);
            }
            this.chart = null;
        }

        // Clear the element completely
        this.$el.innerHTML = '';

        // Get CSS variables for theming
        const chart1 = getComputedStyle(document.documentElement)
            .getPropertyValue('--color-chart-1').trim();
        const mutedForeground = getComputedStyle(document.documentElement)
            .getPropertyValue('--color-muted-foreground').trim();

        // CSS variables can be oklch() values - appending a hex alpha suffix produces an invalid
        // color. Use theme-aware rgba values for borders/text instead.
        const isDark = document.documentElement.classList.contains('dark');
        const gridBorderColor = isDark ? 'rgba(255,255,255,0.10)' : 'rgba(0,0,0,0.08)';

        const options = {
            chart: {
                type: chartType,
                height: height,
                toolbar: { show: false },
                // Removes the extra space ApexCharts reserves above the chart area, which
                // otherwise renders as a visible white/background-colored strip.
                parentHeightOffset: 0,
                animations: {
                    enabled: true,
                    easing: 'easeOutElastic',
                    speed: 1000,
                    animateGradually: { enabled: true, delay: 100 },
                    dynamicAnimation: { enabled: true, speed: 700 }
                },
                foreColor: mutedForeground,
            },
            stroke: {
                curve: 'smooth',
                width: 3,
                colors: [chart1]
            },
            fill: {
                type: 'gradient',
                gradient: {
                    shadeIntensity: 1,
                    opacityFrom: 0.45,
                    opacityTo: 0.08,
                    stops: [0, 80, 100],
                    colorStops: [
                        { offset: 0, color: chart1, opacity: 0.45 },
                        { offset: 100, color: chart1, opacity: 0.08 }
                    ]
                }
            },
            grid: {
                borderColor: gridBorderColor,
                strokeDashArray: 4,
                padding: { top: -10, right: 0, bottom: 0, left: 10 },
                yaxis: { lines: { show: false } },
                xaxis: { lines: { show: false } }
            },
            dataLabels: { enabled: false },
            tooltip: {
                theme: isDark ? 'dark' : 'light',
                followCursor: true
            },
            xaxis: {
                categories: categories,
                axisTicks: { show: false },
                axisBorder: { show: false }
            },
            series: series
        };

        this.chart = new ApexCharts(this.$el, options);
        this.chart.render();
    },

    destroy() {
        if (this.chart) {
            try {
                this.chart.destroy();
            } catch (e) {
                console.warn('Error destroying chart:', e);
            }
            this.chart = null;
        }
    }
});

// 1. Register the component globally
window.Alpine.data('global_apex_charts', apex_chart);

// 2. Function to initialize pending charts
const initPendingCharts = () => {
    document.querySelectorAll('[data-apex-chart-pending]').forEach(wrapper => {
        // Remove x-ignore so Alpine will process this element
        wrapper.removeAttribute('x-ignore');
        wrapper.removeAttribute('data-apex-chart-pending');

        // Set x-data to the registered component name (no args - CSP-safe)
        wrapper.setAttribute('x-data', 'global_apex_charts');

        // Use nextTick to ensure DOM updates are processed
        queueMicrotask(() => {
            window.Alpine.initTree(wrapper);
        });
    });
};

// 3. Initialize charts on ctxPage load
initPendingCharts();

// 4. Reinitialize charts after HTMX content swaps
document.body.addEventListener('htmx:afterSwap', (event) => {
    // Small delay to ensure DOM is settled
    setTimeout(() => {
        initPendingCharts();
    }, 50);
});

// 5. Also handle afterSettle for more complex swaps
document.body.addEventListener('htmx:afterSettle', (event) => {
    setTimeout(() => {
        initPendingCharts();
    }, 50);
});

// 6. Dispatch event for any other listeners
document.dispatchEvent(new CustomEvent('apex-chart-loaded'));