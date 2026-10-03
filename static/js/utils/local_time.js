// x-local-time shows a <time datetime="…"> in the viewer's time zone and
// the page's language. The server renders the time in UTC, which is what
// stays when scripts don't run.

const DEFAULT_FORMAT = { dateStyle: 'medium', timeStyle: 'short' };

export function formatLocalTime(value, locale, options = DEFAULT_FORMAT) {
    const date = new Date(value ?? '');
    if (!value || Number.isNaN(date.getTime())) return null;
    try {
        return new Intl.DateTimeFormat(locale || undefined, options).format(date);
    } catch {
        return null;
    }
}

export function registerLocalTimeDirective(Alpine, documentRef = globalThis.document) {
    Alpine.directive('local-time', el => {
        const text = formatLocalTime(el.getAttribute('datetime'), documentRef?.documentElement?.lang);
        if (text) el.textContent = text;
    });
}
