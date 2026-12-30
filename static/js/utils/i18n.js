let activeTranslator = createTranslator();
let activeLocale = 'en';

// The locales Iridium ships. A page names the ones its catalogue has
// (registerI18n), which replace these.
const builtInLocales = ['en', 'fr', 'es', 'de', 'pt', 'pt-br', 'ja', 'ko', 'zh', 'zh-tw', 'ar'];
let supportedLocales = new Set(builtInLocales);

const rtlLocales = new Set(['ar', 'ckb', 'dv', 'fa', 'he', 'ku', 'ps', 'ur']);
const localeCookieName = 'iridium-locale';

// Every locale FilePond and Flatpickr ship, by language tag, so a language an
// app adds gets their strings too. Exact dynamic imports keep inactive library
// locales out of the application entries.
const filePondLocaleLoaders = {
    am: () => import('filepond/locale/am-et.js').then(module => module.default),
    ar: () => import('filepond/locale/ar-ar.js').then(module => module.default),
    az: () => import('filepond/locale/az-az.js').then(module => module.default),
    ca: () => import('filepond/locale/ca-ca.js').then(module => module.default),
    ckb: () => import('filepond/locale/ku-ckb.js').then(module => module.default),
    cs: () => import('filepond/locale/cs-cz.js').then(module => module.default),
    cy: () => import('filepond/locale/cy-cy.js').then(module => module.default),
    da: () => import('filepond/locale/da-dk.js').then(module => module.default),
    de: () => import('filepond/locale/de-de.js').then(module => module.default),
    el: () => import('filepond/locale/el-el.js').then(module => module.default),
    es: () => import('filepond/locale/es-es.js').then(module => module.default),
    et: () => import('filepond/locale/et-ee.js').then(module => module.default),
    fa: () => import('filepond/locale/fa_ir.js').then(module => module.default),
    fi: () => import('filepond/locale/fi-fi.js').then(module => module.default),
    fr: () => import('filepond/locale/fr-fr.js').then(module => module.default),
    he: () => import('filepond/locale/he-he.js').then(module => module.default),
    hr: () => import('filepond/locale/hr-hr.js').then(module => module.default),
    hu: () => import('filepond/locale/hu-hu.js').then(module => module.default),
    id: () => import('filepond/locale/id-id.js').then(module => module.default),
    it: () => import('filepond/locale/it-it.js').then(module => module.default),
    ja: () => import('filepond/locale/ja-ja.js').then(module => module.default),
    km: () => import('filepond/locale/km-km.js').then(module => module.default),
    ko: () => import('filepond/locale/ko-kr.js').then(module => module.default),
    lt: () => import('filepond/locale/lt-lt.js').then(module => module.default),
    lus: () => import('filepond/locale/lus-lus.js').then(module => module.default),
    lv: () => import('filepond/locale/lv-lv.js').then(module => module.default),
    nb: () => import('filepond/locale/no_nb.js').then(module => module.default),
    nl: () => import('filepond/locale/nl-nl.js').then(module => module.default),
    no: () => import('filepond/locale/no_nb.js').then(module => module.default),
    pl: () => import('filepond/locale/pl-pl.js').then(module => module.default),
    // Brazilian, as Iridium's own Portuguese is.
    pt: () => import('filepond/locale/pt-br.js').then(module => module.default),
    'pt-pt': () => import('filepond/locale/pt-pt.js').then(module => module.default),
    ro: () => import('filepond/locale/ro-ro.js').then(module => module.default),
    ru: () => import('filepond/locale/ru-ru.js').then(module => module.default),
    sk: () => import('filepond/locale/sk-sk.js').then(module => module.default),
    sl: () => import('filepond/locale/sl-si.js').then(module => module.default),
    sr: () => import('filepond/locale/sr-rs.js').then(module => module.default),
    sv: () => import('filepond/locale/sv_se.js').then(module => module.default),
    tr: () => import('filepond/locale/tr-tr.js').then(module => module.default),
    uk: () => import('filepond/locale/uk-ua.js').then(module => module.default),
    ur: () => import('filepond/locale/ur-ur.js').then(module => module.default),
    vi: () => import('filepond/locale/vi-vi.js').then(module => module.default),
    zh: () => import('filepond/locale/zh-cn.js').then(module => module.default),
    'zh-hk': () => import('filepond/locale/zh-hk.js').then(module => module.default),
    'zh-tw': () => import('filepond/locale/zh-tw.js').then(module => module.default),
};

const flatpickrLocaleLoaders = {
    ar: () => import('flatpickr/dist/l10n/ar.js').then(flatpickrLocale),
    'ar-dz': () => import('flatpickr/dist/l10n/ar-dz.js').then(flatpickrLocale),
    az: () => import('flatpickr/dist/l10n/az.js').then(flatpickrLocale),
    be: () => import('flatpickr/dist/l10n/be.js').then(flatpickrLocale),
    bg: () => import('flatpickr/dist/l10n/bg.js').then(flatpickrLocale),
    bn: () => import('flatpickr/dist/l10n/bn.js').then(flatpickrLocale),
    bs: () => import('flatpickr/dist/l10n/bs.js').then(flatpickrLocale),
    ca: () => import('flatpickr/dist/l10n/cat.js').then(flatpickrLocale),
    ckb: () => import('flatpickr/dist/l10n/ckb.js').then(flatpickrLocale),
    cs: () => import('flatpickr/dist/l10n/cs.js').then(flatpickrLocale),
    cy: () => import('flatpickr/dist/l10n/cy.js').then(flatpickrLocale),
    da: () => import('flatpickr/dist/l10n/da.js').then(flatpickrLocale),
    de: () => import('flatpickr/dist/l10n/de.js').then(flatpickrLocale),
    'de-at': () => import('flatpickr/dist/l10n/at.js').then(flatpickrLocale),
    el: () => import('flatpickr/dist/l10n/gr.js').then(flatpickrLocale),
    eo: () => import('flatpickr/dist/l10n/eo.js').then(flatpickrLocale),
    es: () => import('flatpickr/dist/l10n/es.js').then(flatpickrLocale),
    et: () => import('flatpickr/dist/l10n/et.js').then(flatpickrLocale),
    fa: () => import('flatpickr/dist/l10n/fa.js').then(flatpickrLocale),
    fi: () => import('flatpickr/dist/l10n/fi.js').then(flatpickrLocale),
    fo: () => import('flatpickr/dist/l10n/fo.js').then(flatpickrLocale),
    fr: () => import('flatpickr/dist/l10n/fr.js').then(flatpickrLocale),
    ga: () => import('flatpickr/dist/l10n/ga.js').then(flatpickrLocale),
    he: () => import('flatpickr/dist/l10n/he.js').then(flatpickrLocale),
    hi: () => import('flatpickr/dist/l10n/hi.js').then(flatpickrLocale),
    hr: () => import('flatpickr/dist/l10n/hr.js').then(flatpickrLocale),
    hu: () => import('flatpickr/dist/l10n/hu.js').then(flatpickrLocale),
    hy: () => import('flatpickr/dist/l10n/hy.js').then(flatpickrLocale),
    id: () => import('flatpickr/dist/l10n/id.js').then(flatpickrLocale),
    is: () => import('flatpickr/dist/l10n/is.js').then(flatpickrLocale),
    it: () => import('flatpickr/dist/l10n/it.js').then(flatpickrLocale),
    ja: () => import('flatpickr/dist/l10n/ja.js').then(flatpickrLocale),
    ka: () => import('flatpickr/dist/l10n/ka.js').then(flatpickrLocale),
    kk: () => import('flatpickr/dist/l10n/kz.js').then(flatpickrLocale),
    km: () => import('flatpickr/dist/l10n/km.js').then(flatpickrLocale),
    ko: () => import('flatpickr/dist/l10n/ko.js').then(flatpickrLocale),
    lt: () => import('flatpickr/dist/l10n/lt.js').then(flatpickrLocale),
    lv: () => import('flatpickr/dist/l10n/lv.js').then(flatpickrLocale),
    mk: () => import('flatpickr/dist/l10n/mk.js').then(flatpickrLocale),
    mn: () => import('flatpickr/dist/l10n/mn.js').then(flatpickrLocale),
    ms: () => import('flatpickr/dist/l10n/ms.js').then(flatpickrLocale),
    my: () => import('flatpickr/dist/l10n/my.js').then(flatpickrLocale),
    nb: () => import('flatpickr/dist/l10n/no.js').then(flatpickrLocale),
    nl: () => import('flatpickr/dist/l10n/nl.js').then(flatpickrLocale),
    nn: () => import('flatpickr/dist/l10n/nn.js').then(flatpickrLocale),
    no: () => import('flatpickr/dist/l10n/no.js').then(flatpickrLocale),
    pa: () => import('flatpickr/dist/l10n/pa.js').then(flatpickrLocale),
    pl: () => import('flatpickr/dist/l10n/pl.js').then(flatpickrLocale),
    pt: () => import('flatpickr/dist/l10n/pt.js').then(flatpickrLocale),
    ro: () => import('flatpickr/dist/l10n/ro.js').then(flatpickrLocale),
    ru: () => import('flatpickr/dist/l10n/ru.js').then(flatpickrLocale),
    si: () => import('flatpickr/dist/l10n/si.js').then(flatpickrLocale),
    sk: () => import('flatpickr/dist/l10n/sk.js').then(flatpickrLocale),
    sl: () => import('flatpickr/dist/l10n/sl.js').then(flatpickrLocale),
    sq: () => import('flatpickr/dist/l10n/sq.js').then(flatpickrLocale),
    sr: () => import('flatpickr/dist/l10n/sr.js').then(flatpickrLocale),
    'sr-cyrl': () => import('flatpickr/dist/l10n/sr-cyr.js').then(flatpickrLocale),
    sv: () => import('flatpickr/dist/l10n/sv.js').then(flatpickrLocale),
    th: () => import('flatpickr/dist/l10n/th.js').then(flatpickrLocale),
    tr: () => import('flatpickr/dist/l10n/tr.js').then(flatpickrLocale),
    uk: () => import('flatpickr/dist/l10n/uk.js').then(flatpickrLocale),
    uz: () => import('flatpickr/dist/l10n/uz.js').then(flatpickrLocale),
    'uz-latn': () => import('flatpickr/dist/l10n/uz_latn.js').then(flatpickrLocale),
    vi: () => import('flatpickr/dist/l10n/vn.js').then(flatpickrLocale),
    zh: () => import('flatpickr/dist/l10n/zh.js').then(flatpickrLocale),
    'zh-hk': () => import('flatpickr/dist/l10n/zh-tw.js').then(flatpickrLocale),
    'zh-tw': () => import('flatpickr/dist/l10n/zh-tw.js').then(flatpickrLocale),
};

// A Flatpickr locale module exports the locale under its language's name and,
// as its default, Flatpickr's whole table of locales.
function flatpickrLocale(module) {
    for (const [name, value] of Object.entries(module || {})) {
        if (name !== 'default' && value && typeof value === 'object') return value;
    }
    return {};
}

function normaliseLocale(locale) {
    if (typeof locale !== 'string' || !locale.trim()) return 'en';

    const normalised = locale.trim().toLowerCase().replace(/_/g, '-');
    if (supportedLocales.has(normalised)) return normalised;

    const baseLocale = normalised.split('-')[0];
    return supportedLocales.has(baseLocale) ? baseLocale : 'en';
}

// The locale's tag, then its language alone.
function localeCandidates(locale) {
    const normalised = normaliseLocale(locale);
    const baseLocale = normalised.split('-')[0];
    return baseLocale === normalised ? [normalised] : [normalised, baseLocale];
}

async function loadLocale(loaderMap, locale) {
    const candidate = localeCandidates(locale).find(tag => Object.prototype.hasOwnProperty.call(loaderMap, tag));
    const loader = candidate && loaderMap[candidate];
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
    const locales = String(node?.getAttribute?.('data-locales') || '').split(/\s+/).filter(Boolean);
    supportedLocales = new Set(locales.length ? locales : builtInLocales);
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

// The server owns the catalogue, so a language change reloads the current page
// after saving the selected locale for the next request.
export function setLocale(locale, { documentRef = globalThis.document, reload = true } = {}) {
    activeLocale = normaliseLocale(locale);

    const root = documentRef?.documentElement;
    if (root) {
        root.lang = activeLocale;
        root.dir = localeCandidates(activeLocale).some(tag => rtlLocales.has(tag)) ? 'rtl' : 'ltr';
    }

    if (documentRef && 'cookie' in documentRef) {
        documentRef.cookie = `${localeCookieName}=${encodeURIComponent(activeLocale)}; Max-Age=31536000; Path=/; SameSite=Lax`;
    }

    documentRef?.dispatchEvent?.(new CustomEvent('iridium:locale-changed', {
        detail: { locale: activeLocale },
    }));

    if (reload) documentRef?.defaultView?.location?.reload?.();
    return activeLocale;
}

export function loadFilePondLocale(locale = activeLocale) {
    return loadLocale(filePondLocaleLoaders, locale);
}

export async function loadDatePickerLocale(locale = activeLocale) {
    return withWeekHeading(await loadLocale(flatpickrLocaleLoaders, locale));
}

// Several of flatpickr's locales leave the week-number column's heading as
// its English "Wk"; the catalogue names it for those. A locale's own heading
// stays, so traditional Chinese keeps 週.
function withWeekHeading(locale) {
    if (locale.weekAbbreviation && locale.weekAbbreviation !== 'Wk') return locale;
    const heading = t('ui.select.date_week');
    return heading === 'ui.select.date_week' ? locale : { ...locale, weekAbbreviation: heading };
}

export function t(key, ...values) {
    return activeTranslator.t(key, ...values);
}

// Writes a count as the server writes the page's: always grouped ("1.234" in
// Spanish too), and in Arabic with Arabic digits, which not every browser
// uses for it.
export function formatCount(count, locale = activeLocale) {
    try {
        return new Intl.NumberFormat(locale === 'ar' ? 'ar-u-nu-arab' : locale, { useGrouping: true }).format(count);
    } catch {
        return String(count);
    }
}
