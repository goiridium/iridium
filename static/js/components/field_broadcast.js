function valueFor(el) {
    if (el.type === 'checkbox') return el.checked ? (el.value || 'true') : '';
    if (el.type === 'radio') return el.checked ? el.value : '';
    return el.value ?? '';
}

function dispatchGlobalFieldBroadcast(el, extra = {}) {
    const name = el.name || el.dataset.name;
    if (!name) return;

    window.dispatchEvent(new CustomEvent('iridium:field-broadcast', {
        detail: {
            name,
            value: valueFor(el),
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
        dispatchGlobalFieldBroadcast(el);
    });
}

export { dispatchGlobalFieldBroadcast };
