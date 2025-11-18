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

// Expose globals
window.htmx = htmx;
window.Alpine = Alpine;

// Start Alpine
Alpine.plugin(anchor)
Alpine.plugin(resize)
Alpine.plugin(collapse)
Alpine.plugin(focus)
Alpine.plugin(morph)

// Alpine Data Loaders
Alpine.data('global_table', table);
Alpine.data('global_notifications', notifications);
Alpine.data('global_sidebar', sidebar);
Alpine.data('global_confirm_dialog', confirmDialog);

// Config
// hx-history is unfortunately disabled. There is no reliable way to cache hx-history in the user's session
// while alpine is manipulating things. We could probably handle each case individually, but it makes the
// html extra ugly and brittle. Maybe someone will come up with an elegant solution? https://htmx.org/essays/the-fetchening/
htmx.config.historyCacheSize = 0;

Alpine.start();
