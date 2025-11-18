import htmx from 'htmx.org';
import Alpine from "alpinejs";
import resize from '@alpinejs/resize'
import anchor from '@alpinejs/anchor'
import collapse from '@alpinejs/collapse'
import focus from '@alpinejs/focus'
import morph from '@alpinejs/morph'
import "./components/utils"
import "./components/file_upload"
import "./components/security"
import table from "./components/table.js"
import notifications from "./components/notifications.js"
import sidebar from "./components/sidebar.js"
import confirmDialog from "./components/confirm_dialog.js"
import globalDatePicker from "./components/date_picker"

// Expose globals
window.htmx = htmx;
window.Alpine = Alpine;

// Start Alpine
Alpine.plugin(anchor)
Alpine.plugin(resize)
Alpine.plugin(collapse)
Alpine.plugin(focus)
Alpine.plugin(morph)

// Alpine Date Loaders
Alpine.data('global_table', table);
Alpine.data('global_notifications', notifications);
Alpine.data('global_sidebar', sidebar);
Alpine.data('global_confirm_dialog', confirmDialog);
Alpine.data('global_date_picker', globalDatePicker);


Alpine.start();
