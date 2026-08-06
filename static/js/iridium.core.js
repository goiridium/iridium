import 'htmx-ext-preload';
import DOMPurify from 'dompurify';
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
import { registerThemeSwitcher } from "./utils/theme.js";
import { registerGlobalPopoverCloseEvents } from "./utils/popovers.js";
import filePond from "./components/file_upload"
import { registerSecurity } from "./components/security.js";
import form, { registerDisabledFormSubmission } from "./components/form"
import { RegisterHtmxAlpineMorph } from "./htmx/htmx_alpine_morph.js"
import sse from "./components/sse.js"
import flatpickr from "flatpickr";
import modal from "./components/modal.js"
import menu from "./components/menu.js"

import table from "./components/table.js"
import inputComponent from "./components/input.js"
import tableSort from "./components/table_sort.js"
import tableRowCheck from "./components/table_row_check.js"
import tableRowActionMenu from "./components/table_row_action_menu.js"
import notifications from "./components/notifications.js"
import toastItem from "./components/toast_item.js"
import persistedNotifications, { persistedNotificationItem } from "./components/persisted_notifications.js"
import { bindPanelRelativeActions } from "./components/panel_routes.js"
import sidebar from "./components/sidebar.js"
import confirmDialog from "./components/confirm_dialog.js"
import { select } from "./components/select.js"
import selectOption from "./components/select_option.js"
import { date_picker } from "./components/date_picker.js"
import { repeater } from "./components/layouts/repeater.js";
import tableFilterPopover from "./components/filter_popover.js"

import { registerNavStore } from './utils/nav.js';
import navItem from './components/nav_item.js';
import navLink from './components/nav_link.js';
import navBar from './components/nav_bar.js';
import tabContainer from './components/tab_container.js';
import tabButton from './components/tab_button.js';
import tabFilter from './components/tab_filter.js';
import wizard from './components/wizard.js';
import tooltip from './components/tooltip.js';
import formCard from './components/form_card.js';
import { registerNativeValidationReveal, validationMessage, validationPopover } from './components/validation_message.js';
import { registerFieldBroadcasts } from './components/field_broadcast.js';
import { registerI18n, t } from './utils/i18n.js';
import { motionIsDisabled } from './utils/motion.js';
import { registerLoadingBar } from './utils/loading_bar.js';
import { shakeElement } from './utils/shake.js';
import { registerBadgePulse } from './utils/badge_pulse.js';
import { statCount } from './components/stat_count.js';


function registerPageNavigationFeedback() {
    document.body.addEventListener('htmx:afterSwap', event => {
        const target = event.detail?.target;
        if (!target?.matches?.('[data-content]')) return;

        document.querySelector('[data-main]')?.scrollTo?.({
            top: 0,
            left: 0,
            behavior: motionIsDisabled() ? 'auto' : 'smooth',
        });

        target.classList.remove('ir-content-load');
        void target.offsetWidth;
        target.classList.add('ir-content-load');

        const title = target.querySelector('h1, .ir-panel-page-title');
        if (title) {
            title.setAttribute('tabindex', '-1');
            title.focus({ preventScroll: true });
        }
    });
}

export function init(Alpine, htmx) {
    registerI18n();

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

    // safe-html: a DOMPurify-sanitized replacement for x-html.
    // This is in use for notifications only currently.
    Alpine.directive('safe-html', (el, { expression }, { evaluateLater, effect }) => {
        const getHtml = evaluateLater(expression);
        effect(() => {
            getHtml(html => {
                el.innerHTML = DOMPurify.sanitize(html, {
                    ADD_ATTR: attributeName => attributeName.startsWith('hx-'),
                });
                bindPanelRelativeActions(el);
                if (window.htmx) {
                    window.htmx.process(el);
                }
            });
        });
    });

    // Alpine Stores
    registerMobileStore(Alpine);
    registerDarkMode(Alpine);
    registerThemeSwitcher(Alpine);
    registerNavStore(Alpine);
    registerSecurity(Alpine);
    registerNativeValidationReveal();
    registerFieldBroadcasts();
    registerDisabledFormSubmission();
    registerGlobalPopoverCloseEvents();
    registerLoadingBar();
    registerBadgePulse();
    registerPageNavigationFeedback();

    // Alpine Data Loaders
    Alpine.data('global_table', table);
    Alpine.data('global_input', inputComponent);
    Alpine.data('global_menu', menu);
    Alpine.data('global_table_sort', tableSort);
    Alpine.data('global_table_row_check', tableRowCheck);
    Alpine.data('tableRowActionMenu', tableRowActionMenu);
    Alpine.data('global_date_picker', date_picker);
    Alpine.data('global_notifications', notifications);
    Alpine.data('global_toast_item', toastItem);
    Alpine.data('persisted_notification_centre', persistedNotifications);
    Alpine.data('persisted_notification_item', persistedNotificationItem);
    Alpine.data('global_sidebar', sidebar);
    Alpine.data('global_confirm_dialog', confirmDialog);
    Alpine.data('global_sse', sse);
    Alpine.data('global_form', form);
    Alpine.data('global_select', select);
    Alpine.data('global_select_option', selectOption);
    Alpine.data('global_repeater', repeater)
    Alpine.data('global_filter_popover', tableFilterPopover);
    Alpine.data('global_file_upload', filePond);
    Alpine.data('global_nav_item', navItem)
    Alpine.data('global_nav_link', navLink)
    Alpine.data('global_nav_bar', navBar)
    Alpine.data('global_modal', modal);
    Alpine.data('global_tab_container', tabContainer);
    Alpine.data('global_tab_button', tabButton);
    Alpine.data('global_tab_filter', tabFilter);
    Alpine.data('global_wizard', wizard);
    Alpine.data('global_tooltip', tooltip);
    Alpine.data('global_form_card', formCard);
    Alpine.data('global_validation_message', validationMessage);
    Alpine.data('global_validation_popover', validationPopover);
    Alpine.data('ir_stat_count', statCount);
    Alpine.data('global_body', () => ({ loaded: false, init() { this.loaded = true; } }));

    // Config
    // hx-history is unfortunately disabled. And we're forcing full ctxPage reloads on back and forward buttons...
    // There is likely a more elegant way to do this, but it probably requires cleaning up all alpine.js components
    // prior to saving them which seems like a lot of trouble. This is an improvement for the future.
    // https://htmx.org/essays/the-fetchening/
    htmx.config.historyCacheSize = 0;
    window.addEventListener('popstate', function(evt) {
        window.location.reload();
    });

    document.body.addEventListener('htmx:beforeSwap', function(evt) {
        if (evt.detail.xhr.status !== 422) return;
        if (evt.detail.xhr.getResponseHeader('X-Iridium-Validation') !== 'true') return;

        evt.detail.shouldSwap = true;
        evt.detail.isError = false;
    });

    document.body.addEventListener('htmx:afterSwap', function(evt) {
        if (evt.detail.xhr?.status !== 422) return;
        if (evt.detail.xhr.getResponseHeader?.('X-Iridium-Validation') !== 'true') return;

        const target = evt.detail.target;
        const form = target?.closest?.('form') ?? target;
        const submit = form?.querySelector?.('button[type="submit"]');
        if (submit) shakeElement(submit);
    });

    // HTMX Errors
    document.body.addEventListener('htmx:responseError', function(evt) {
        if (evt.detail.xhr.getResponseHeader('X-Iridium-Validation') === 'true') return;

        let errorMessage = t('ui.request.processing');

        if (evt.detail.xhr.responseText) {
            errorMessage = evt.detail.xhr.responseText;
        }

        // Dispatch event notification window
        window.dispatchEvent(new CustomEvent('notify', {
            detail: {
                type: 'error',
                description: errorMessage,
                message: t('ui.request.error'),
            }
        }));
    });

    document.body.addEventListener('htmx:sendError', function(evt) {
        window.dispatchEvent(new CustomEvent('notify', {
            detail: {
                type: 'error',
                description: t('ui.request.network_error'),
                message: t('ui.request.failed'),
            }
        }));
    });
}
