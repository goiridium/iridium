import htmx from 'htmx.org';
import Alpine from "alpinejs";
import ApexCharts from 'apexcharts';
import { createIcons, icons } from 'lucide';
import flatpickr from "flatpickr";
import "./utils"

// Expose globals
window.htmx = htmx;
window.Alpine = Alpine;
window.ApexCharts = ApexCharts;
window.lucide = { createIcons, icons }; // Use the imported values
window.flatpickr = flatpickr;

// Start Alpine
Alpine.start();
createIcons({ icons });
//