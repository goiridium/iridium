import { createApexChartOptions, watchColourScheme } from './apex_chart_options.js';
import { motionIsDisabled } from '../utils/motion.js';

// charts.js
// CSP-safe: no function arguments in the x-data expression.
// Config is read from data-chart-* attributes on the element.
export const apex_chart = () => ({
    chart: null,
    chartId: null,
    _stopWatchingColourScheme: null,

    init() {
        this.chartId = this.$id('chart');
        this.initChart();

        // Reinitialize on theme change so colors (including grid borders) stay correct
        this.$watch('$store.theme', () => {
            if (this.chart) {
                this.initChart();
            }
        });
        // And when dark mode is toggled.
        this._stopWatchingColourScheme = watchColourScheme(() => {
            if (this.chart) this.initChart();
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
        const popoverColour = getComputedStyle(document.documentElement)
            .getPropertyValue('--color-popover').trim();

        // Keep oklch theme values intact rather than composing invalid alpha-suffixed colours.
        const isDark = document.documentElement.classList.contains('dark');
        const options = createApexChartOptions({
            categories,
            series,
            height,
            chartType,
            chartColour: chart1,
            mutedForeground,
            popoverColour,
            isDark,
            animate: !motionIsDisabled(),
            nonce: document.querySelector('script[nonce]')?.nonce || '',
        });

        this.chart = new ApexCharts(this.$el, options);
        this.chart.render();
    },

    destroy() {
        this._stopWatchingColourScheme?.();
        this._stopWatchingColourScheme = null;
        if (this.chart) {
            try {
                this.chart.destroy();
            } catch (e) {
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
document.body.addEventListener('htmx:after:swap', () => {
    // Small delay to ensure DOM is settled
    setTimeout(() => {
        initPendingCharts();
    }, 50);
});

// 5. Also handle after:settle for more complex swaps
document.body.addEventListener('htmx:after:settle', () => {
    setTimeout(() => {
        initPendingCharts();
    }, 50);
});

// 6. Dispatch event for any other listeners
document.dispatchEvent(new CustomEvent('apex-chart-loaded'));
