import { closeAllPopovers } from '../utils/popovers.js';
import { motionIsDisabled } from '../utils/motion.js';
import { onHtmxEvent } from '../utils/htmx_events.js';
import { createPressOrigin } from '../utils/press_origin.js';
import {
    UNSAVED_CHANGES_REQUEST_EVENT,
    getDirtyForms,
} from './form.js';

const MODAL_LEAVE_DURATION = 150;

// The dialog, and the field popovers and tooltips teleported from it to the
// document body.
const MODAL_OWNED = '.ir-modal-dialog, .flatpickr-calendar, [data-popover], .ir-menu-popover, .ir-table-context-menu, [data-iridium-dialog], .ir-tooltip';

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
                const dialog = this.$el.querySelector('.ir-modal-dialog');
                if (!dialog) return;
                const focusable = dialog.querySelectorAll(
                    'input:not([disabled]):not([type="hidden"]), select:not([disabled]), textarea:not([disabled]), button:not([disabled]), [tabindex]:not([tabindex="-1"])'
                );
                if (focusable.length === 0) return;
                const first = focusable[0];
                const last = focusable[focusable.length - 1];
                if (e.shiftKey && document.activeElement === first) {
                    e.preventDefault();
                    last.focus();
                } else if (!e.shiftKey && document.activeElement === last) {
                    e.preventDefault();
                    first.focus();
                }
                return;
            }
            if (e.key !== 'Escape') return;
            if (!this.open) return;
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
            const target = event.detail?.ctx?.target || event.detail?.target;
            if (target?.id !== 'modal-content') return;
            if (target.dataset) delete target.dataset.iridiumModalClosing;

            const modalForm = target.querySelector('[data-form-modal]');
            if (modalForm) {
                const size = modalForm.dataset.modalSize || '';
                this.sizeClass = size ? `ir-modal-size-${size}` : '';
                this._triggerElement = document.activeElement;
                this.open = true;
            } else if (!this.open) {
                return;
            }

            this.scrollToTop();
            this.focusFirstFormControl();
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
            this.open = true;
            this.$nextTick(() => this.scrollToTop());
        }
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

        const selector = [
            'input:not([type="hidden"]):not([disabled])',
            'select:not([disabled])',
            'textarea:not([disabled])',
            '.ir-select-trigger:not([disabled]):not([aria-disabled="true"])',
            '[tabindex]:not([tabindex="-1"])',
        ].join(',');

        window.requestAnimationFrame(() => {
            const firstControl = Array.from(content.querySelectorAll(selector))
                .find(el => el.offsetParent !== null && !el.closest('[aria-hidden="true"]'));
            firstControl?.focus({ preventScroll: true });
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
