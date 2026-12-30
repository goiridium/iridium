import 'htmx.org/dist/ext/hx-preload';
import 'htmx.org/dist/ext/hx-alpine-compat';
import 'htmx.org/dist/ext/hx-download';
import focus from '@alpinejs/focus'
import sort from '@alpinejs/sort'
import "./utils/general.js"
import { registerAnchorDirective } from './utils/anchor.js';
import { registerMobileStore } from "./utils/mobile.js";
import { registerShortcutDirective } from "./utils/shortcut.js";
import { registerLocalTimeDirective } from './utils/local_time.js';
import { registerWheelScrollDirective } from './utils/wheel_scroll.js';
import { registerTabKeysDirective } from './utils/tab_keys.js';
import { registerRevealFocusDirective } from './utils/reveal_focus.js';
import { registerDarkMode } from "./utils/dark_mode.js";
import { registerThemeSwitcher } from "./utils/theme.js";
import { registerGlobalPopoverCloseEvents } from "./utils/popovers.js";
import filePond from "./components/file_upload"
import { registerSecurity } from "./components/security.js";
import form from "./components/form"
import { hasPendingLocalEdit, registerFormStateCoordinator } from "./components/form_state.js";
import sse from "./components/sse.js"
import modal from "./components/modal.js"
import menu from "./components/menu.js"
import menuSubmenu from "./components/menu_submenu.js"

import table from "./components/table.js"
import inputComponent from "./components/input.js"
import displayCopyComponent from "./components/display_copy.js"
import tableSort from "./components/table_sort.js"
import tableRowCheck from "./components/table_row_check.js"
import tableRowActionMenu from "./components/table_row_action_menu.js"
import notifications from "./components/notifications.js"
import toastItem from "./components/toast_item.js"
import persistedNotifications, { persistedNotificationItem } from "./components/persisted_notifications.js"
import sidebar from "./components/sidebar.js"
import sidebarControls from "./components/sidebar_controls.js"
import headerMore from "./components/header_more.js"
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
import widget from './components/widget.js';
import wizard from './components/wizard.js';
import tooltip from './components/tooltip.js';
import formCard from './components/form_card.js';
import { focusFirstInvalidControl, registerNativeValidationReveal, revealValidationMessages, validationMessage, validationPopover } from './components/validation_message.js';
import { registerFieldBroadcasts } from './components/field_broadcast.js';
import { registerI18n, t } from './utils/i18n.js';
import { motionIsDisabled } from './utils/motion.js';
import { registerLoadingBar } from './utils/loading_bar.js';
import { shakeElement } from './utils/shake.js';
import { afterShown } from './utils/shown.js';
import { registerBadgePulse } from './utils/badge_pulse.js';
import { registerAlpineMorphMatching, registerHtmxAlpineProcessing } from './utils/htmx_alpine.js';
import { prepareDragCopies } from './utils/drag_copy.js';
import { ignoreCancelledTransitions } from './utils/alpine_transitions.js';
import { registerCollapse } from './utils/alpine_collapse.js';
import { registerStableRefs } from './utils/alpine_refs.js';
import { registerPresses } from './utils/after_press.js';
import { registerLiveRequestCoordinator } from './utils/live_request.js';
import { configureHtmx } from './utils/htmx_config.js';
import { registerEarlyHistoryRestore } from './utils/history_restore.js';
import { registerBuildCheck } from './utils/build.js';
import { renderToastMarkup } from './utils/toast_markup.js';
import { errorResponseDescription, isRefusedForItsUser, NETWORK_ERROR_TOAST_ID, requestErrorToastID } from './utils/request_errors.js';
import { onHtmxEvent } from './utils/htmx_events.js';
import { registerResponseToasts } from './utils/server_toasts.js';
import { registerTabStrips } from './utils/tab_strips.js';
import { registerLazyCharts } from './utils/lazy_charts.js';
import { statCount } from './components/stat_count.js';
import { range } from './components/range.js';
import { color } from './components/color.js';


function registerPageNavigationFeedback() {
    // Events whose element has left the page arrive on document.
    onHtmxEvent('htmx:after:swap', event => {
        const target = event.detail?.ctx?.target || event.detail?.target;
        if (!target?.matches?.('[data-content]')) return;

        // [data-main] scrolls, except on an iOS phone, where the document does.
        const scrollTop = { top: 0, left: 0, behavior: motionIsDisabled() ? 'auto' : 'smooth' };
        document.querySelector('[data-main]')?.scrollTo?.(scrollTop);
        if (window.scrollY > 0) window.scrollTo?.(scrollTop);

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
// only morph swaps need this pass. A component the user changed while the
// request was in flight keeps its state; the next request sends that edit.
const serverStateReconcilers = {
    global_select: (el, data) => data.applyServerConfig?.(el.dataset.selectConfig, { suppressLiveSearch: true }),
    global_date_picker: (el, data) => data.applyServerState?.(el.dataset.pickerConfig, el.dataset.pickerDefault, el.dataset.pickerReadonly),
    global_file_upload: (el, data) => data.syncFromServer?.(),
    global_range: (el, data) => data.syncFromDOM?.(),
    global_color: (el, data) => data.syncFromDOM?.(),
    global_input: (el, data) => data.syncValue?.(),
};
const serverStateSelector = Object.keys(serverStateReconcilers).map(name => `[x-data="${name}"]`).join(', ');

function registerServerStateReconciliation() {
    onHtmxEvent('htmx:after:swap', (event) => {
        const ctx = event.detail?.ctx;
        const target = ctx?.target || event.detail?.target;
        if (!target) return;
        if (!String(ctx?.swap || '').toLowerCase().includes('morph')) return;

        const components = [
            ...(target.matches?.(serverStateSelector) ? [target] : []),
            ...(target.querySelectorAll?.(serverStateSelector) || []),
        ];
        components.forEach((el) => {
            const data = el._x_dataStack?.[0];
            if (!data) return;
            if (hasPendingLocalEdit(el)) {
                // A morph can replace select inputs while Alpine keeps its
                // keys, and rename them when their repeater row moved.
                if (el.getAttribute('x-data') === 'global_select') {
                    data.applyServerName?.(JSON.parse(el.dataset.selectConfig || '{}'));
                    data.syncHiddenInputs?.();
                }
                if (el.getAttribute('x-data') === 'global_date_picker') {
                    data.applyServerState?.(el.dataset.pickerConfig, null, el.dataset.pickerReadonly, { edited: true });
                }
                return;
            }
            serverStateReconcilers[el.getAttribute('x-data')](el, data);
        });
    });
}

export function init(Alpine, htmx) {
    registerEarlyHistoryRestore();
    const translator = registerI18n();

    // HTMX
    window.htmx = htmx;

    // Alpine
    window.Alpine = Alpine;
    registerCollapse(Alpine)
    Alpine.plugin(focus)
    Alpine.plugin(sort)
    prepareDragCopies();
    registerStableRefs(Alpine);
    // On the Alpine the entry starts: the CSP entry's is not alpinejs's.
    registerAnchorDirective(Alpine);
    registerShortcutDirective(Alpine);
    registerLocalTimeDirective(Alpine);
    registerWheelScrollDirective(Alpine);
    registerTabKeysDirective(Alpine);
    registerRevealFocusDirective(Alpine);
    Alpine.magic('iridiumT', () => translator.t);

    // x-toast-html: shows the HTML the server rendered for a toast.
    Alpine.directive('toast-html', (el, { expression }, { evaluateLater, effect }) => {
        const getMarkup = evaluateLater(expression);
        effect(() => {
            getMarkup(markup => renderToastMarkup(el, markup, { Alpine, htmx }));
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
    registerResponseToasts(htmx);
    registerGlobalPopoverCloseEvents();
    registerPresses();
    registerLoadingBar();
    registerBadgePulse();
    registerTabStrips();
    registerPageNavigationFeedback();
    registerBuildCheck();
    registerServerStateReconciliation();
    registerHtmxAlpineProcessing(Alpine, htmx);
    registerAlpineMorphMatching(htmx);
    registerLazyCharts();
    ignoreCancelledTransitions(window);

    // Alpine Data Loaders
    Alpine.data('global_table', table);
    Alpine.data('global_input', inputComponent);
    Alpine.data('global_display_copy', displayCopyComponent);
    Alpine.data('global_menu', menu);
    Alpine.data('global_menu_submenu', menuSubmenu);
    Alpine.data('global_table_sort', tableSort);
    Alpine.data('global_table_row_check', tableRowCheck);
    Alpine.data('tableRowActionMenu', tableRowActionMenu);
    Alpine.data('global_date_picker', date_picker);
    Alpine.data('global_notifications', notifications);
    Alpine.data('global_toast_item', toastItem);
    Alpine.data('persisted_notification_centre', persistedNotifications);
    Alpine.data('persisted_notification_item', persistedNotificationItem);
    Alpine.data('global_sidebar', sidebar);
    Alpine.data('global_sidebar_controls', sidebarControls);
    Alpine.data('global_header_more', headerMore);
    Alpine.data('global_confirm_dialog', confirmDialog);
    Alpine.data('global_sse', sse);
    Alpine.data('global_form', form);
    Alpine.data('global_select', select);
    Alpine.data('global_select_option', selectOption);
    Alpine.data('global_repeater', repeater)
    Alpine.data('global_filter_popover', tableFilterPopover);
    Alpine.data('global_file_upload', filePond);
    Alpine.data('global_range', range);
    Alpine.data('global_color', color);
    Alpine.data('global_nav_item', navItem)
    Alpine.data('global_nav_link', navLink)
    Alpine.data('global_nav_bar', navBar)
    Alpine.data('global_modal', modal);
    Alpine.data('global_tab_container', tabContainer);
    Alpine.data('global_tab_button', tabButton);
    Alpine.data('global_tab_filter', tabFilter);
    Alpine.data('global_widget', widget);
    Alpine.data('global_wizard', wizard);
    Alpine.data('global_tooltip', tooltip);
    Alpine.data('global_form_card', formCard);
    Alpine.data('global_validation_message', validationMessage);
    Alpine.data('global_validation_popover', validationPopover);
    Alpine.data('ir_stat_count', statCount);
    Alpine.data('global_body', () => ({ loaded: false, init() { this.loaded = true; } }));

    configureHtmx(htmx, document.body);

    // A request whose source left the page (htmx held it in its queue while
    // an earlier response replaced it) is reported on document.
    onHtmxEvent('htmx:after:request', function(evt) {
        const ctx = evt.detail?.ctx;
        if (ctx?.response?.status !== 422) return;
        if (ctx.response.headers.get('X-Iridium-Validation') === 'true') return;

        // Only Iridium validation responses may use 422 as a swap response.
        ctx.swap = 'none';
    });

    onHtmxEvent('htmx:after:swap', function(evt) {
        const ctx = evt.detail?.ctx;
        if (ctx?.response?.status !== 422) return;
        if (ctx.response.headers.get('X-Iridium-Validation') !== 'true') return;

        const target = ctx.target;
        const form = target?.closest?.('form') ?? target;
        // Only a refused save shakes the submit button and moves focus: live
        // and refresh responses report errors the same way while the user is
        // typing in another field.
        if (ctx.sourceEvent?.type !== 'submit') return;
        const submit = form?.querySelector?.('button[type="submit"]');
        if (submit) shakeElement(submit);
        // Tabs, cards and wizard steps open for their errors: look for the
        // first invalid control once they have.
        Alpine.nextTick(() => {
            revealValidationMessages(form);
            afterShown(() => focusFirstInvalidControl(form));
        });
    });

    // HTMX Errors
    onHtmxEvent('htmx:response:error', function(evt) {
        const ctx = evt.detail?.ctx;
        if (ctx?.response?.headers.get('X-Iridium-Validation') === 'true') return;
        if (isRefusedForItsUser(ctx)) return;

        const errorMessage = errorResponseDescription(ctx, t('ui.request.processing'));

        // Dispatch event notification window
        window.dispatchEvent(new CustomEvent('notify', {
            detail: {
                id: requestErrorToastID(ctx?.response?.status, errorMessage),
                type: 'error',
                description: errorMessage,
                message: t('ui.request.error'),
            }
        }));
    });

    onHtmxEvent('htmx:error', function() {
        window.dispatchEvent(new CustomEvent('notify', {
            detail: {
                id: NETWORK_ERROR_TOAST_ID,
                type: 'error',
                description: t('ui.request.network_error'),
                message: t('ui.request.failed'),
            }
        }));
    });
}
