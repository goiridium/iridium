import 'htmx.org/dist/ext/hx-preload';
import 'htmx.org/dist/ext/hx-alpine-compat';
import 'htmx.org/dist/ext/hx-download';
import DOMPurify from 'dompurify';
import resize from '@alpinejs/resize'
import anchor from '@alpinejs/anchor'
import collapse from '@alpinejs/collapse'
import focus from '@alpinejs/focus'
import persist from '@alpinejs/persist'
import sort from '@alpinejs/sort'
import "./utils/general.js"
import { registerMobileStore } from "./utils/mobile.js";
import { registerDarkMode } from "./utils/dark_mode.js";
import { registerThemeSwitcher } from "./utils/theme.js";
import { registerGlobalPopoverCloseEvents } from "./utils/popovers.js";
import filePond from "./components/file_upload"
import { registerSecurity } from "./components/security.js";
import form from "./components/form"
import { registerFormStateCoordinator } from "./components/form_state.js";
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
import { registerHtmxAlpineProcessing } from './utils/htmx_alpine.js';
import { registerLiveRequestCoordinator } from './utils/live_request.js';
import { statCount } from './components/stat_count.js';
import { range } from './components/range.js';


function registerPageNavigationFeedback() {
    document.body.addEventListener('htmx:after:swap', event => {
        const target = event.detail?.ctx?.target || event.detail?.target;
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

// hx-alpine-compat preserves Alpine component state across morphs, so a live
// request that changes a *different* field (e.g. clearing a dependent select)
// would otherwise leave stale state behind. After each morph swap, re-read the
// server-rendered config and reconcile the affected components in place. Plain
// innerHTML swaps re-initialize components from the server config already, so
// only morph swaps need this pass.
function registerServerStateReconciliation() {
    document.body.addEventListener('htmx:after:swap', (event) => {
        const ctx = event.detail?.ctx;
        const target = ctx?.target || event.detail?.target;
        if (!target) return;
        if (!String(ctx?.swap || '').toLowerCase().includes('morph')) return;

        const selects = [];
        if (target.matches?.('[x-data="global_select"]')) selects.push(target);
        selects.push(...(target.querySelectorAll?.('[x-data="global_select"]') || []));
        selects.forEach((el) => {
            el._x_dataStack?.[0]?.applyServerConfig?.(el.dataset.selectConfig, { suppressLiveSearch: true });
        });

        const pickers = [];
        if (target.matches?.('[x-data="global_date_picker"]')) pickers.push(target);
        pickers.push(...(target.querySelectorAll?.('[x-data="global_date_picker"]') || []));
        pickers.forEach((el) => {
            el._x_dataStack?.[0]?.applyServerState?.(el.dataset.pickerConfig, el.dataset.pickerDefault);
        });

        const uploads = [];
        if (target.matches?.('[x-data="global_file_upload"]')) uploads.push(target);
        uploads.push(...(target.querySelectorAll?.('[x-data="global_file_upload"]') || []));
        uploads.forEach((el) => {
            el._x_dataStack?.[0]?.syncFromServer?.();
        });

        const ranges = [];
        if (target.matches?.('[x-data="global_range"]')) ranges.push(target);
        ranges.push(...(target.querySelectorAll?.('[x-data="global_range"]') || []));
        ranges.forEach((el) => {
            el._x_dataStack?.[0]?.syncFromDOM?.();
        });
    });
}

export function init(Alpine, htmx) {
    const translator = registerI18n();

    // HTMX
    window.htmx = htmx;
    window.flatpickr = flatpickr;

    // Alpine
    window.Alpine = Alpine;
    Alpine.plugin(anchor)
    Alpine.plugin(resize)
    Alpine.plugin(collapse)
    Alpine.plugin(focus)
    Alpine.plugin(persist)
    Alpine.plugin(sort)
    Alpine.magic('iridiumT', () => translator.t);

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
    registerLiveRequestCoordinator();
    registerFormStateCoordinator();
    registerGlobalPopoverCloseEvents();
    registerLoadingBar();
    registerBadgePulse();
    registerPageNavigationFeedback();
    registerServerStateReconciliation();
    registerHtmxAlpineProcessing(Alpine, htmx);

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
    Alpine.data('global_range', range);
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

    const clientErrorsWithoutValidation = Array.from(
        { length: 100 },
        (_, offset) => 400 + offset,
    ).filter((status) => status !== 422);
    htmx.config.noSwap = [204, 304, ...clientErrorsWithoutValidation, '5xx'];
    htmx.config.preload ??= {};
    htmx.config.preload.autoBoost = document.body.dataset.htmxPreload === 'true';

    document.body.addEventListener('htmx:after:request', function(evt) {
        const ctx = evt.detail?.ctx;
        if (ctx?.response?.status !== 422) return;
        if (ctx.response.headers.get('X-Iridium-Validation') === 'true') return;

        // Only Iridium validation responses may use 422 as a swap response.
        ctx.swap = 'none';
    });

    document.body.addEventListener('htmx:after:swap', function(evt) {
        const ctx = evt.detail?.ctx;
        if (ctx?.response?.status !== 422) return;
        if (ctx.response.headers.get('X-Iridium-Validation') !== 'true') return;

        const target = ctx.target;
        const form = target?.closest?.('form') ?? target;
        const submit = form?.querySelector?.('button[type="submit"]');
        if (submit) shakeElement(submit);
    });

    // HTMX Errors
    document.body.addEventListener('htmx:response:error', function(evt) {
        const ctx = evt.detail?.ctx;
        if (ctx?.response?.headers.get('X-Iridium-Validation') === 'true') return;

        const errorMessage = ctx?.text || t('ui.request.processing');

        // Dispatch event notification window
        window.dispatchEvent(new CustomEvent('notify', {
            detail: {
                type: 'error',
                description: errorMessage,
                message: t('ui.request.error'),
            }
        }));
    });

    document.body.addEventListener('htmx:error', function() {
        window.dispatchEvent(new CustomEvent('notify', {
            detail: {
                type: 'error',
                description: t('ui.request.network_error'),
                message: t('ui.request.failed'),
            }
        }));
    });
}
