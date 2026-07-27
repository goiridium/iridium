// LICENSE for morph extension: https://github.com/bigskysoftware/htmx-extensions/blob/main/src/alpine-morph/LICENSE
// Adapted for IridiumGo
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

export function RegisterHtmxAlpineMorph() {
    htmx.registerExtension('alpine-morph', {
        handle_swap(swapStyle, target, fragment) {
            if (swapStyle !== 'morph') return false;

            // Some components need a clean server copy while the remaining
            // form keeps its Alpine state across the morph.
            if (fragment.nodeType === Node.DOCUMENT_FRAGMENT_NODE) {
                Alpine.morph(target, fragment.firstElementChild, {
                    updating: (el, toEl, _childrenOnly, skip) => {
                        if (el.hasAttribute && el.hasAttribute('data-no-morph')) {
                            el.replaceWith(toEl.cloneNode(true));
                            skip();
                        }
                    },
                    updated: (el, toEl) => {
                        syncServerControlledFormValue(el, toEl);
                    }
                });
            } else {
                Alpine.morph(target, fragment.outerHTML, {
                    updated: (el, toEl) => {
                        syncServerControlledFormValue(el, toEl);
                    }
                });
            }

            return [target];
        }
    });
}
