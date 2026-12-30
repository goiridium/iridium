import { createChartConfig, readChartColours, watchColourScheme, watchForPendingCharts } from './chart_options.js';
import { afterAlpineStarts } from '../utils/alpine_start.js';
import { motionIsDisabled } from '../utils/motion.js';

// The marker a chart widget renders with until its chart is started.
export const pendingChartSelector = '[data-chart-pending]';

// registerCharts makes Chart, the Chart.js class charts.js registered its
// parts on, draw every chart widget on the page: those there now and those
// htmx swaps in later.
export function registerCharts(Chart) {
    // CSP-safe: no function arguments in the x-data expression. Config is
    // read from data-chart-* attributes on the element.
    window.Alpine.data('iridium_chart', () => ({
        chart: null,
        _stopWatchingColourScheme: null,

        init() {
            this.initChart();
            // Rebuild on theme change so the colours stay correct.
            this.$watch('$store.theme', () => {
                if (this.chart) this.initChart();
            });
            // And when dark mode is toggled.
            this._stopWatchingColourScheme = watchColourScheme(() => {
                if (this.chart) this.initChart();
            });
        },

        initChart() {
            const categories = JSON.parse(this.$el.dataset.chartCategories || '[]');
            const series = JSON.parse(this.$el.dataset.chartSeries || '[]');
            const height = parseInt(this.$el.dataset.chartHeight, 10) || 280;
            const chartType = this.$el.dataset.chartType || 'area';

            this.destroyChart();

            // Chart.js sizes the canvas to its parent, which sets the height.
            this.$el.innerHTML = '';
            this.$el.style.position = 'relative';
            this.$el.style.height = `${height}px`;
            const canvas = document.createElement('canvas');
            canvas.setAttribute('role', 'img');
            canvas.setAttribute('aria-label', this.$el.closest('.ir-card')?.querySelector('h2')?.textContent?.trim() || 'Chart');
            this.$el.appendChild(canvas);

            const root = getComputedStyle(document.documentElement);
            const chartColours = readChartColours(root);
            this.chart = new Chart(canvas, createChartConfig({
                categories,
                series,
                chartType,
                chartColour: chartColours[0],
                chartColours,
                mutedForeground: root.getPropertyValue('--color-muted-foreground').trim(),
                foreground: root.getPropertyValue('--color-popover-foreground').trim() || root.getPropertyValue('--color-foreground').trim(),
                popoverColour: root.getPropertyValue('--color-popover').trim(),
                borderColour: root.getPropertyValue('--color-border').trim(),
                fontFamily: getComputedStyle(document.body).fontFamily,
                isDark: document.documentElement.classList.contains('dark'),
                animate: !motionIsDisabled() && !document.documentElement.hasAttribute('data-printing'),
                rtl: document.documentElement.dir === 'rtl',
            }));
        },

        // Chart.js knows a chart by the object it made, not by Alpine's proxy
        // of it: destroyed through the proxy, a chart went on drawing and was
        // never freed.
        destroyChart() {
            window.Alpine.raw(this.chart)?.destroy();
            this.chart = null;
        },

        destroy() {
            this._stopWatchingColourScheme?.();
            this._stopWatchingColourScheme = null;
            this.destroyChart();
        },
    }));

    const initPendingCharts = () => {
        document.querySelectorAll(pendingChartSelector).forEach(wrapper => {
            // Let Alpine process the element, as the registered component
            // (no arguments: CSP-safe). Alpine would start the component by
            // itself on seeing the attribute, a second time with initTree,
            // which also marks the element as started.
            window.Alpine.mutateDom(() => {
                wrapper.removeAttribute('x-ignore');
                wrapper.removeAttribute('data-chart-pending');
                wrapper.setAttribute('x-data', 'iridium_chart');
            });
            delete wrapper._x_ignore;
            window.Alpine.initTree(wrapper);
        });
    };

    // A chart started in a panel that is still hidden would have no size.
    afterAlpineStarts(() => {
        initPendingCharts();
        watchForPendingCharts(initPendingCharts);
        document.dispatchEvent(new CustomEvent('iridium:charts-loaded'));
    });
}
