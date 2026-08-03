let activeTranslator = createTranslator();
let activeLocale = 'en';

// Exact dynamic imports keep inactive library locales out of the application entries.
const filePondLocaleLoaders = {
    ar: () => import('filepond/locale/ar-ar.js').then(module => module.default),
    de: () => import('filepond/locale/de-de.js').then(module => module.default),
    es: () => import('filepond/locale/es-es.js').then(module => module.default),
    fr: () => import('filepond/locale/fr-fr.js').then(module => module.default),
    ja: () => import('filepond/locale/ja-ja.js').then(module => module.default),
    ko: () => import('filepond/locale/ko-kr.js').then(module => module.default),
    pt: () => import('filepond/locale/pt-pt.js').then(module => module.default),
    'pt-br': () => import('filepond/locale/pt-br.js').then(module => module.default),
    zh: () => import('filepond/locale/zh-cn.js').then(module => module.default),
    'zh-tw': () => import('filepond/locale/zh-tw.js').then(module => module.default),
};

const flatpickrLocaleLoaders = {
    ar: () => import('flatpickr/dist/l10n/ar.js').then(module => module.Arabic),
    de: () => import('flatpickr/dist/l10n/de.js').then(module => module.German),
    es: () => import('flatpickr/dist/l10n/es.js').then(module => module.Spanish),
    fr: () => import('flatpickr/dist/l10n/fr.js').then(module => module.French),
    ja: () => import('flatpickr/dist/l10n/ja.js').then(module => module.Japanese),
    ko: () => import('flatpickr/dist/l10n/ko.js').then(module => module.Korean),
    pt: () => import('flatpickr/dist/l10n/pt.js').then(module => module.Portuguese),
    zh: () => import('flatpickr/dist/l10n/zh.js').then(module => module.Mandarin),
    'zh-tw': () => import('flatpickr/dist/l10n/zh-tw.js').then(module => module.MandarinTraditional),
};

function normaliseLocale(locale) {
    return typeof locale === 'string' && locale.trim() ? locale.trim() : 'en';
}

function localeKey(locale) {
    const normalised = normaliseLocale(locale).toLowerCase().replace(/_/g, '-');
    if (normalised === 'pt-br' || normalised === 'zh-tw') return normalised;
    return normalised.split('-')[0];
}

async function loadLocale(loaderMap, locale) {
    const loader = loaderMap[localeKey(locale)];
    if (!loader) return {};

    try {
        return (await loader()) || {};
    } catch {
        return {};
    }
}

export function createTranslator(messages = {}) {
    const catalog = messages && typeof messages === 'object' ? messages : {};

    return {
        t(key, ...values) {
            const template = Object.prototype.hasOwnProperty.call(catalog, key)
                ? catalog[key]
                : key;

            return String(template).replace(/\{(\d+)\}/g, (match, index) => {
                const value = values[Number(index)];
                return value === undefined || value === null ? match : String(value);
            });
        },
    };
}

export function registerI18n(documentRef = globalThis.document) {
    let messages = {};
    const node = documentRef?.getElementById?.('iridium-translations');
    activeLocale = normaliseLocale(documentRef?.documentElement?.lang);

    const payload = node?.getAttribute?.('data-messages') || node?.textContent;
    if (payload) {
        try {
            messages = JSON.parse(payload);
        } catch {
            messages = {};
        }
    }

    activeTranslator = createTranslator(messages);
    globalThis.iridiumI18n = activeTranslator;
    globalThis.iridiumT = activeTranslator.t;
    return activeTranslator;
}

export function getLocale() {
    return activeLocale;
}

export function loadFilePondLocale(locale = activeLocale) {
    return loadLocale(filePondLocaleLoaders, locale);
}

export function loadDatePickerLocale(locale = activeLocale) {
    return loadLocale(flatpickrLocaleLoaders, locale);
}

export function t(key, ...values) {
    return activeTranslator.t(key, ...values);
}
