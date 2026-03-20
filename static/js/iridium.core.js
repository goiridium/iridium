import 'htmx-ext-preload';
import resize from '@alpinejs/resize'
import anchor from '@alpinejs/anchor'
import collapse from '@alpinejs/collapse'
import focus from '@alpinejs/focus'
import morph from '@alpinejs/morph'
import persist from '@alpinejs/persist'
import sort from '@alpinejs/sort'
import "./utils/general.js"
import { registerMobileStore } from "./utils/mobile.js";
import { registerDarkMode } from "./utils/dark_mode.js";
import filePond from "./components/file_upload"
import {registerSecurity} from "./components/security.js";
import form from "./components/form"
import {RegisterHtmxAlpineMorph} from "./htmx/htmx_alpine_morph.js"
import sse from "./components/sse.js"
import flatpickr from "flatpickr";
import {date_picker} from "./components/date_picker"

import table from "./components/table.js"
import notifications from "./components/notifications.js"
import sidebar from "./components/sidebar.js"
import confirmDialog from "./components/confirm_dialog.js"
import {select} from "./components/select.js"
import {repeater} from "./components/layouts/repeater.js";
import tableFilterPopover from "./components/filter_popover.js"

import { registerNavStore } from './utils/nav.js';
import  navItem  from './components/nav_item.js';
import  navBar  from './components/nav_bar.js';


export function init(Alpine, htmx) {
    // HTMX
    window.htmx = htmx;
    window.flatpickr = flatpickr;

    // Alpine
    window.Alpine = Alpine;
    Alpine.plugin(anchor)
    Alpine.plugin(resize)
    Alpine.plugin(collapse)
    Alpine.plugin(focus)
    Alpine.plugin(morph)
    Alpine.plugin(persist)
    Alpine.plugin(sort)
    RegisterHtmxAlpineMorph();

    // Alpine Stores
    registerMobileStore(Alpine);
    registerDarkMode(Alpine);
    registerNavStore(Alpine);
    registerSecurity(Alpine);

    // Alpine Data Loaders
    Alpine.data('global_table', table);
    Alpine.data('global_date_picker', date_picker);
    Alpine.data('global_notifications', notifications);
    Alpine.data('global_sidebar', sidebar);
    Alpine.data('global_confirm_dialog', confirmDialog);
    Alpine.data('global_sse', sse);
    Alpine.data('global_form', form);
    Alpine.data('global_select', select);
    Alpine.data('global_repeater', repeater)
    Alpine.data('global_filter_popover', tableFilterPopover);
    Alpine.data('global_file_upload', filePond);
    Alpine.data('global_nav_item', navItem)
    Alpine.data('global_nav_bar', navBar)

    // Config
    // hx-history is unfortunately disabled. And we're forcing full ctxPage reloads on back and forward buttons...
    // There is likely a more elegant way to do this, but it probably requires cleaning up all alpine.js components
    // prior to saving them which seems like a lot of trouble. This is an improvement for the future.
    // https://htmx.org/essays/the-fetchening/
    htmx.config.historyCacheSize = 0;
    window.addEventListener('popstate', function (evt) {
        window.location.reload();
    });

    // HTMX Errors
    document.body.addEventListener('htmx:responseError', function (evt) {
        let errorMessage = "An error occurred while processing your request.";

        if (evt.detail.xhr.responseText) {
            errorMessage = evt.detail.xhr.responseText;
        }

        // Dispatch event notification window
        window.dispatchEvent(new CustomEvent('notify', {
            detail: {
                type: 'error',
                description: errorMessage,
                message: "Request Error",
            }
        }));
    });

    document.body.addEventListener('htmx:sendError', function (evt) {
        window.dispatchEvent(new CustomEvent('notify', {
            detail: {
                type: 'error',
                description: "Network error. Please check your connection.",
                message: "Request Failed",
            }
        }));
    });
}