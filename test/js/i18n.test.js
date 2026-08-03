import test from 'node:test';
import assert from 'node:assert/strict';
import { createTranslator, loadDatePickerLocale, loadFilePondLocale, registerI18n } from '../../static/js/utils/i18n.js';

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
        getElementById() {
            return {
                getAttribute: () => JSON.stringify({
                    'ui.actions.cancel': 'Annuler',
                }),
            };
        },
    });

    assert.equal(translator.t('ui.actions.cancel'), 'Annuler');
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
        getElementById() {
            return {
                getAttribute: () => JSON.stringify({}),
            };
        },
    });

    const locale = await loadDatePickerLocale();

    assert.equal(locale.rangeSeparator, ' إلى ');
    assert.equal(locale.yearAriaLabel, 'سنة');
    assert.equal(locale.months.longhand[0], 'يناير');
});

test('FilePond loads only the requested locale preset', async () => {
    const locale = await loadFilePondLocale('ar-SA');

    assert.match(locale.labelIdle, /اسحب/);
    assert.equal(locale.labelFileProcessing, 'يتم الرفع');
    assert.equal(locale.labelFileTypeNotAllowed, 'ملف من نوع غير صالح');
});
