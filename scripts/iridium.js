import htmx from 'htmx.org';
import 'htmx.org/dist/ext/alpine-morph.js';
import Alpine from "alpinejs";
import resize from '@alpinejs/resize'
import anchor from '@alpinejs/anchor'
import collapse from '@alpinejs/collapse'
import focus from '@alpinejs/focus'
import morph from '@alpinejs/morph'
import ApexCharts from 'apexcharts';
import flatpickr from "flatpickr";
import "./utils"
import "./date_picker"
import "./file_upload"
import "./security"
import table from "./components/table.js"

// Expose globals
window.htmx = htmx;
window.Alpine = Alpine;
window.ApexCharts = ApexCharts;
window.flatpickr = flatpickr;

// Start Alpine
Alpine.plugin(anchor)
Alpine.plugin(resize)
Alpine.plugin(collapse)
Alpine.plugin(focus)
Alpine.plugin(morph)

// Alpine Date Loaders
Alpine.data('global_table', table);


Alpine.start();
