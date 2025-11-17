import htmx from 'htmx.org';
import 'htmx.org/dist/ext/alpine-morph.js';
import Alpine from "alpinejs";
import resize from '@alpinejs/resize'
import anchor from '@alpinejs/anchor'
import collapse from '@alpinejs/collapse'
import focus from '@alpinejs/focus'
import morph from '@alpinejs/morph'

// Expose globals
window.htmx = htmx;
window.Alpine = Alpine;

// Start Alpine
Alpine.plugin(anchor)
Alpine.plugin(resize)
Alpine.plugin(collapse)
Alpine.plugin(focus)
Alpine.plugin(morph)


import "./components/utils"
import "./components/file_upload"
import "./components/security"
import table from "./components/table.js"

// Alpine Date Loaders
Alpine.data('global_table', table);

Alpine.start();
