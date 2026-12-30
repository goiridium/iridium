import { closeAllPopovers } from '../utils/popovers.js';
import { motionIsDisabled } from '../utils/motion.js';
import { onHtmxEvent } from '../utils/htmx_events.js';
import { createPressOrigin } from '../utils/press_origin.js';
import { afterShown, isShown } from '../utils/shown.js';
import { isHistoryRestore } from '../utils/history_return.js';
import {
    UNSAVED_CHANGES_REQUEST_EVENT,
    getDirtyForms,
} from './form.js';

const MODAL_LEAVE_DURATION = 150;

// The dialog, the field popovers and tooltips teleported from it to the
// document body, and the toasts, which lie over it.
const MODAL_OWNED = '.ir-modal-dialog, .ir-toast-container, .flatpickr-calendar, [data-popover], .ir-menu-popover, .ir-table-context-menu, [data-iridium-dialog], .ir-tooltip';

// What Tab stops at inside the dialog.
const TAB_STOPS = 'a[href], input:not([disabled]):not([type="hidden"]), select:not([disabled]), textarea:not([disabled]), button:not([disabled]), [tabindex]:not([tabindex="-1"])';

// Global modal Alpine component.
// Opens for requests targeting #modal-content while retaining the
// `open-modal` / `close-modal` events for client-driven modals.
export default () => ({
    open: false,
    sizeClass: '',
    _triggerElement: null,
    _keydownHandler: null,
    _modalCloseHandler: null,
    _afterSwapHandler: null,
    _removeAfterSwap: null,
    _pressOrigin: null,

    init() {
        this._pressOrigin = createPressOrigin();
        this._pressOrigin.start();

        this._keydownHandler = (e) => {
            if (e.key === 'Tab' && this.open) {
                this.keepTabInside(e);
                return;
            }
            if (e.key !== 'Escape') return;
            if (!this.open) return;
            // The key closed something open in the modal, such as a select.
            if (e.defaultPrevented) return;
            if (document.querySelector('[data-iridium-dialog][open]')) return;
            e.preventDefault();
            e.stopPropagation();
            this.close();
        };
        window.addEventListener('keydown', this._keydownHandler, true);

        this._modalCloseHandler = (event) => {
            if (!this.open) return;
            this.close({ skipUnsaved: event.detail?.skipUnsaved === true });
        };
        document.body.addEventListener('iridium:modal-close', this._modalCloseHandler);

        this._afterSwapHandler = (event) => {
            // Back or Forward replaced the page the modal was opened on, so
            // the modal goes with it. A form in it with unsaved changes was
            // asked about before the page was loaded.
            if (isHistoryRestore(event.detail?.ctx)) {
                if (this.open) this.close({ skipUnsaved: true });
                return;
            }
            const target = event.detail?.ctx?.target || event.detail?.target;
            if (target?.id !== 'modal-content') return;
            if (target.dataset) delete target.dataset.iridiumModalClosing;

            const modalForm = target.querySelector('[data-form-modal]');
            if (modalForm) {
                const size = modalForm.dataset.modalSize || '';
                this.sizeClass = size ? `ir-modal-size-${size}` : '';
                this._triggerElement = document.activeElement;
                this.show();
            } else if (!this.open) {
                return;
            }

            this.scrollToTop();
            // Nothing in the dialog can be focused before it shows.
            afterShown(() => this.focusFirstFormControl());
        };
        this._removeAfterSwap = onHtmxEvent('htmx:after:swap', this._afterSwapHandler);
    },

    destroy() {
        if (this._keydownHandler) {
            window.removeEventListener('keydown', this._keydownHandler, true);
            this._keydownHandler = null;
        }
        if (this._modalCloseHandler) {
            document.body.removeEventListener('iridium:modal-close', this._modalCloseHandler);
            this._modalCloseHandler = null;
        }
        if (this._afterSwapHandler) {
            this._removeAfterSwap?.();
            this._removeAfterSwap = null;
            this._afterSwapHandler = null;
        }
        this._pressOrigin?.stop();
        this._pressOrigin = null;
        this._triggerElement = null;
    },

    handleOpen(event) {
        const url = event?.detail?.url;
        const size = event?.detail?.size || '';
        this.sizeClass = size ? `ir-modal-size-${size}` : '';
        this._triggerElement = document.activeElement;

        if (url) {
            htmx.ajax('GET', url, {
                target: '#modal-content',
                swap: 'innerHTML',
            });
            this.show();
            this.$nextTick(() => this.scrollToTop());
        }
    },

    show() {
        this.open = true;
        window.dispatchEvent(new CustomEvent('iridium:modal-opened'));
    },

    handleClose() {
        closeAllPopovers('modal-close');
        this.open = false;

        const content = document.getElementById('modal-content');
        if (content?.dataset) content.dataset.iridiumModalClosing = 'true';
        const finishClose = () => {
            this.sizeClass = '';
            content?.replaceChildren();
            if (this._triggerElement) {
                this._triggerElement.focus?.();
                this._triggerElement = null;
            }
        };

        if (content && !motionIsDisabled()) {
            setTimeout(() => {
                if (!this.open) finishClose();
            }, MODAL_LEAVE_DURATION);
        } else {
            finishClose();
        }
    },

    close(options = {}) {
        const skipUnsaved = options.skipUnsaved === true || options.detail?.skipUnsaved === true;
        if (!skipUnsaved) {
            const form = getDirtyForms(document.getElementById('modal-content'))[0];
            if (form) {
                const detail = {
                    form,
                    source: 'modal',
                    handled: false,
                    proceed: () => this.handleClose(),
                };
                document.dispatchEvent(new CustomEvent(UNSAVED_CHANGES_REQUEST_EVENT, { detail }));
                return;
            }
        }
        this.handleClose();
    },

    focusFirstFormControl() {
        const content = document.getElementById('modal-content');
        if (!content) return;

        const fields = [
            'input:not([type="hidden"]):not([disabled])',
            'select:not([disabled])',
            'textarea:not([disabled])',
            '.ir-select-trigger:not([disabled]):not([aria-disabled="true"])',
        ].join(',');
        const firstOf = selector => Array.from(content.querySelectorAll(selector))
            .find(el => isShown(el) && !el.closest('[aria-hidden="true"]'));

        // A field comes before a tooltip or a wizard's marker. A modal with
        // nothing of the kind still takes the focus from the page behind it.
        const control = firstOf(fields)
            ?? firstOf('[tabindex]:not([tabindex="-1"])')
            ?? content.closest('.ir-modal-dialog')?.querySelector('.ir-modal-close-btn');
        control?.focus({ preventScroll: true });
    },

    // keepTabInside wraps Tab at either end of the dialog, and brings it back
    // from the page behind. Controls in a closed tab or wizard step are not
    // stops, so they are no end either.
    keepTabInside(event) {
        const dialog = this.$el.querySelector('.ir-modal-dialog');
        const stops = Array.from(dialog?.querySelectorAll(TAB_STOPS) || []).filter(isShown);
        if (stops.length === 0) return;
        const wrap = () => (event.shiftKey ? stops[stops.length - 1] : stops[0]).focus();
        const active = document.activeElement;
        const behind = active && active !== document.body && !this.ownsTarget(active);
        const end = event.shiftKey ? stops[0] : stops[stops.length - 1];
        if (behind || active === end) {
            event.preventDefault();
            wrap();
            return;
        }
        // Safari, unless its settings say otherwise, passes over buttons and
        // links, so Tab can leave the dialog before its last stop.
        setTimeout(() => {
            if (this.open && !this.ownsTarget(document.activeElement)) wrap();
        });
    },

    scrollToTop() {
        window.requestAnimationFrame(() => {
            const content = document.getElementById('modal-content');
            const dialog = content?.closest('.ir-modal-dialog');

            dialog?.scrollTo({ top: 0, left: 0 });
            content?.scrollTo?.({ top: 0, left: 0 });
        });
    },

    handleClickOutside(event) {
        // Only a press that began outside closes the modal: one that began
        // inside and was released past its edge was a drag, such as a text
        // selection.
        if (this.ownsTarget(event.target) || this.ownsTarget(this._pressOrigin?.target())) return;
        this.close();
    },

    ownsTarget(target) {
        return Boolean(target?.closest?.(MODAL_OWNED));
    },
});
