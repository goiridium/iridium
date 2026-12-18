import test from 'node:test';
import assert from 'node:assert/strict';
import { createTranslator, getLocale, loadDatePickerLocale, loadFilePondLocale, registerI18n, setLocale } from '../../static/js/utils/i18n.js';

// The page's translations meta: its catalogue and, when given, its locales.
function translationsMeta(messages, locales) {
    return {
        getElementById() {
            return {
                getAttribute: name => {
                    if (name === 'data-messages') return JSON.stringify(messages);
                    if (name === 'data-locales') return locales ?? null;
                    return null;
                },
            };
        },
    };
}

test('translator resolves indexed placeholders and falls back to keys', () => {
    const translator = createTranslator({
        selected: '{0} selected',
    });

    assert.equal(translator.t('selected', 3), '3 selected');
    assert.equal(translator.t('missing'), 'missing');
});

test('translator reads the compact catalogue from the page metadata', () => {
    const translator = registerI18n({
        documentElement: { lang: 'fr' },
        ...translationsMeta({ 'ui.actions.cancel': 'Annuler' }),
    });

    assert.equal(translator.t('ui.actions.cancel'), 'Annuler');
});

test('locale changes update document metadata and persist an allowlisted cookie', () => {
    const events = [];
    const documentRef = {
        documentElement: {},
        cookie: '',
        defaultView: { location: { reload: () => events.push('reload') } },
        dispatchEvent: event => events.push(event.detail),
    };

    assert.equal(setLocale('ar-SA', { documentRef }), 'ar');
    assert.equal(documentRef.documentElement.lang, 'ar');
    assert.equal(documentRef.documentElement.dir, 'rtl');
    assert.match(documentRef.cookie, /^iridium-locale=ar;/);
    assert.deepEqual(events, [{ locale: 'ar' }, 'reload']);
});

test('locale changes can update metadata without reloading', () => {
    const documentRef = {
        documentElement: {},
        cookie: '',
        defaultView: { location: { reload: () => { throw new Error('should not reload'); } } },
    };

    assert.equal(setLocale('not-a-locale', { documentRef, reload: false }), 'en');
    assert.equal(documentRef.documentElement.lang, 'en');
    assert.equal(documentRef.documentElement.dir, 'ltr');
});

test('date picker uses the installed Flatpickr locale', async () => {
    const locale = await loadDatePickerLocale('fr');

    assert.equal(locale.rangeSeparator, ' au ');
    assert.equal(locale.scrollTitle, 'Défiler pour augmenter la valeur');
    assert.equal(locale.months.longhand[0], 'janvier');
    assert.equal(locale.weekdays.longhand[0], 'dimanche');
});

test('Arabic date picker uses the installed Flatpickr locale', async () => {
    registerI18n({
        documentElement: { lang: 'ar-SA' },
        ...translationsMeta({}),
    });

    const locale = await loadDatePickerLocale();

    assert.equal(locale.rangeSeparator, ' إلى ');
    assert.equal(locale.yearAriaLabel, 'سنة');
    assert.equal(locale.months.longhand[0], 'يناير');
});

// Japanese, Korean, Spanish, Portuguese and Arabic flatpickr locales leave
// the week-number column headed "Wk", in English.
test('the date picker heads its week numbers in the panel language', async () => {
    registerI18n({ documentElement: { lang: 'ja' }, ...translationsMeta({ 'ui.select.date_week': '週' }) });
    assert.equal((await loadDatePickerLocale('ja')).weekAbbreviation, '週');

    registerI18n({ documentElement: { lang: 'ar' }, ...translationsMeta({ 'ui.select.date_week': 'أسبوع' }) });
    assert.equal((await loadDatePickerLocale('ar')).weekAbbreviation, 'أسبوع');

    // A locale with a heading of its own keeps it.
    registerI18n({ documentElement: { lang: 'zh-tw' }, ...translationsMeta({ 'ui.select.date_week': '周' }) });
    assert.equal((await loadDatePickerLocale('zh-tw')).weekAbbreviation, '週');

    // A catalogue without the key leaves flatpickr's.
    registerI18n({ documentElement: { lang: 'ja' }, ...translationsMeta({}) });
    assert.equal((await loadDatePickerLocale('ja')).weekAbbreviation, undefined);
});

test('FilePond loads only the requested locale preset', async () => {
    const locale = await loadFilePondLocale('ar-SA');

    assert.match(locale.labelIdle, /اسحب/);
    assert.equal(locale.labelFileProcessing, 'يتم الرفع');
    assert.equal(locale.labelFileTypeNotAllowed, 'ملف من نوع غير صالح');
});

test('a language the page lists can be chosen, and its library strings load', async () => {
    registerI18n({
        documentElement: { lang: 'it' },
        ...translationsMeta({}, 'en it'),
    });
    assert.equal(getLocale(), 'it');

    const documentRef = { documentElement: {}, cookie: '' };
    assert.equal(setLocale('it-CH', { documentRef, reload: false }), 'it');
    assert.match(documentRef.cookie, /^iridium-locale=it;/);
    assert.equal(setLocale('fr', { documentRef, reload: false }), 'en', 'fr is not in this page\'s list');

    const datePicker = await loadDatePickerLocale('it');
    assert.equal(datePicker.rangeSeparator, ' al ');
    assert.equal(datePicker.months.longhand[0], 'Gennaio');

    const upload = await loadFilePondLocale('it');
    assert.match(upload.labelIdle, /Trascina/);

    registerI18n({ documentElement: { lang: 'en' }, ...translationsMeta({}) });
});

test('a page without a locale list keeps the built-in locales', () => {
    registerI18n({ documentElement: { lang: 'pt-BR' }, ...translationsMeta({}) });
    assert.equal(getLocale(), 'pt-br');
});

test('every library locale loader resolves to a locale', async () => {
    for (const tag of ['ca', 'el', 'kk', 'nb', 'sr-cyrl', 'uz-latn', 'vi', 'zh-hk']) {
        registerI18n({ documentElement: { lang: tag }, ...translationsMeta({}, tag) });
        const datePicker = await loadDatePickerLocale();
        assert.ok(Array.isArray(datePicker.months?.longhand), `${tag} date picker locale`);
    }
    for (const tag of ['ca', 'el', 'nb', 'sv', 'uk', 'zh-hk']) {
        registerI18n({ documentElement: { lang: tag }, ...translationsMeta({}, tag) });
        const upload = await loadFilePondLocale();
        assert.equal(typeof upload.labelIdle, 'string', `${tag} upload locale`);
    }
    registerI18n({ documentElement: { lang: 'en' }, ...translationsMeta({}) });
});
