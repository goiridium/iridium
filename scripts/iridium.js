import htmx from 'htmx.org';
import Alpine from "alpinejs";
import ApexCharts from 'apexcharts';
import flatpickr from "flatpickr";
import "./utils"

// Expose globals
window.htmx = htmx;
window.Alpine = Alpine;
window.ApexCharts = ApexCharts;
window.flatpickr = flatpickr;

// Start Alpine
Alpine.start();
