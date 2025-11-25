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

// HTMX
window.htmx = htmx;

// Alpine
window.Alpine = Alpine;
Alpine.plugin(anchor)
Alpine.plugin(resize)
Alpine.plugin(collapse)
Alpine.plugin(focus)
Alpine.plugin(morph)

// LICENSE for morph extension: https://github.com/bigskysoftware/htmx-extensions/blob/main/src/alpine-morph/LICENSE
htmx.defineExtension('alpine-morph', {
    isInlineSwap: function(swapStyle) {
        return swapStyle === 'morph';
    },
    handleSwap: function(swapStyle, target, fragment) {
        if (swapStyle === 'morph') {
            // If we are swapping a fragment (HTMX specific), get the element inside
            if (fragment.nodeType === Node.DOCUMENT_FRAGMENT_NODE) {
                Alpine.morph(target, fragment.firstElementChild);
                return [target];
            } else {
                // Standard swap
                Alpine.morph(target, fragment.outerHTML);
                return [target];
            }
        }
    }
});

// Alpine Data Loaders
Alpine.data('global_table', table);
Alpine.data('global_notifications', notifications);
Alpine.data('global_sidebar', sidebar);
Alpine.data('global_confirm_dialog', confirmDialog);
Alpine.store('tableDrag', {
    active: false,
    start() { this.active = true; },
    stop() { this.active = false; }
});

// Config
// hx-history is unfortunately disabled. And we're forcing full page reloads on back and forward buttons...
// There is likely a more elegant way to do this, but it probably requires cleaning up all alpine.js components
// prior to saving them which seems like a lot of trouble. This is an improvement for the future.
// https://htmx.org/essays/the-fetchening/
htmx.config.historyCacheSize = 0;
window.addEventListener('popstate', function(evt) {
    window.location.reload();
});

Alpine.start();
