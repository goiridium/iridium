import htmx from 'htmx.org';
import Alpine from "alpinejs";
import Chart from "chart.js/auto";
import { createIcons, icons } from 'lucide';
import flatpickr from "flatpickr";
import "./utils"

// Expose globals
window.htmx = htmx;
window.Alpine = Alpine;
window.Chart = Chart;
window.lucide = { createIcons, icons }; // Use the imported values
window.flatpickr = flatpickr;

// Start Alpine
Alpine.start();
createIcons({ icons });
//