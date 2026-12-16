export const validationMessage = () => ({
    init() {
        this.$nextTick(() => {
            this.$dispatch('iridium:validation-error-visible');
        });
    },
});

export const validationPopover = () => ({
    open: false,

    show() {
        this.open = true;
    },

    hide() {
        this.open = false;
    },
});

function isShown(element) {
    if (typeof element.checkVisibility === 'function') return element.checkVisibility();
    return (element.getClientRects?.().length ?? 0) > 0;
}

// Opens the tabs, cards and wizard steps around every message in root. A new
// message does that for itself, but one that was already there, when a save is
// refused again for the same reason, stays in place and would stay hidden.
export function revealValidationMessages(root) {
    for (const message of root?.querySelectorAll?.('.ir-validation-message') || []) {
        message.dispatchEvent(new CustomEvent('iridium:validation-error-visible', { bubbles: true }));
    }
}

// Moves focus to the first control the server marked invalid, so keyboard and
// screen reader users land on the problem after a refused save. A radio group
// is marked on its fieldset, so focus its first enabled input.
export function focusFirstInvalidControl(root, documentRef = globalThis.document) {
    // Already on a problem (Enter pressed in an invalid field): stay there,
    // unless its tab has just closed for an earlier one.
    const active = documentRef?.activeElement;
    if (active?.closest?.('[aria-invalid="true"]') && isShown(active)) return active;
    const controls = Array.from(root?.querySelectorAll?.('[aria-invalid="true"]') || []);
    for (const control of controls) {
        const target = control.matches?.('fieldset')
            ? control.querySelector('input:not([disabled])')
            : control;
        if (!target || !isShown(target)) continue;
        target.focus();
        return target;
    }
    return null;
}

export function registerNativeValidationReveal() {
    if (window.__iridiumNativeValidationRevealRegistered) return;
    window.__iridiumNativeValidationRevealRegistered = true;

    document.addEventListener('invalid', (event) => {
        if (!(event.target instanceof Element)) return;
        event.target.dispatchEvent(new CustomEvent('iridium:validation-error-visible', {
            bubbles: true,
            composed: true,
            detail: { nativeValidation: true },
        }));
    }, true);
}
