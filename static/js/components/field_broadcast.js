import { createFieldValuePayload } from '../utils/field_values.js';

function valueFor(el) {
    // A radio group or a checkbox list broadcasts from its fieldset, which has
    // no value of its own: its value is the checked option, or every checked box.
    if (el.type === 'fieldset') {
        const options = [...el.querySelectorAll('input')].filter(input => input.name === el.name);
        const checked = options.filter(input => input.checked).map(input => input.value);
        return options.some(input => input.type === 'checkbox') ? checked : (checked[0] ?? '');
    }
    if (el.type === 'checkbox') return el.checked ? (el.value || 'true') : '';
    if (el.type === 'radio') return el.checked ? el.value : '';

    const select = el.closest?.('[data-select-config]');
    if (select) {
        try {
            const config = JSON.parse(select.dataset.selectConfig || '{}');
            if (config.multiple) {
                return [...select.querySelectorAll('input')]
                    .filter(input => input.name === el.name && input.value)
                    .map(input => input.value);
            }
        } catch { /* Fall back to the changed input's value. */ }
    }
    return el.value ?? '';
}

function dispatchGlobalFieldBroadcast(el, extra = {}) {
    const name = el.name || el.dataset.name;
    if (!name) return;

    const value = valueFor(el);

    window.dispatchEvent(new CustomEvent('iridium:field-broadcast', {
        detail: {
            ...createFieldValuePayload(name, value, Array.isArray(value)),
            global: true,
            ...extra,
        }
    }));
}

export function registerFieldBroadcasts() {
    if (window.__iridiumFieldBroadcastsRegistered) return;
    window.__iridiumFieldBroadcastsRegistered = true;

    document.addEventListener('change', (event) => {
        const el = event.target?.closest?.('[data-broadcast="true"]');
        if (!el) return;
        // A date picker broadcasts on its own once the dates are chosen. Its
        // input's change events come mid-choice (a range's first day) and
        // carry the text the box shows, which no date filter reads.
        if (el._flatpickr) return;
        dispatchGlobalFieldBroadcast(el);
    });
}

export { dispatchGlobalFieldBroadcast };
