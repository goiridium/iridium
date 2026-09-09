import { INPUT_VALUE_SYNC_EVENT } from '../components/input.js';

function syncServerControlledFormValue(el, toEl) {
    if (el === document.activeElement) return;
    if (!(el instanceof HTMLElement) || !(toEl instanceof HTMLElement)) return;

    const tag = el.tagName;
    const type = (el.getAttribute('type') || '').toLowerCase();

    if (tag === 'TEXTAREA') {
        el.value = toEl.value;
        return;
    }

    if (tag === 'SELECT') {
        Array.from(el.options).forEach((option) => {
            const match = Array.from(toEl.options).find((toOption) => toOption.value === option.value);
            option.selected = Boolean(match && match.selected);
        });
        return;
    }

    if (tag === 'INPUT' && (type === 'checkbox' || type === 'radio')) {
        el.checked = toEl.checked;
        return;
    }

    if (tag === 'INPUT') {
        const previousValue = el.value;
        el.value = toEl.value;
        if (el.value !== previousValue) {
            el.dispatchEvent(new CustomEvent(INPUT_VALUE_SYNC_EVENT, { bubbles: true }));
        }
    }
}

// Alpine compatibility owns the morph lifecycle. This extension only keeps
// server-controlled form values in sync while leaving the active control in
// the user's hands.
export function RegisterHtmxFormMorph() {
    if (window.__iridiumHtmxFormMorphRegistered) return;
    window.__iridiumHtmxFormMorphRegistered = true;

    htmx.registerExtension('iridium-form-morph', {
        htmx_before_morph_node(_elt, detail) {
            syncServerControlledFormValue(detail?.oldNode, detail?.newNode);
        },
    });
}
