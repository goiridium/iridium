import test from 'node:test';
import assert from 'node:assert/strict';
import flatpickr from 'flatpickr';

import { date_picker, pickerLimits } from '../../static/js/components/date_picker.js';

const YEAR = new Date().getFullYear();
const MESSAGES = {
    like: 'Type a date like %s',
    min: 'Must be after or equal to %s',
    max: 'Must be before or equal to %s',
    unavailable: 'Not on offer',
};

// typedInto returns what a picker with the given settings reads in some text:
// its dates as the server is sent them, or what is wrong with it.
function typedInto(settings, { now = [] } = {}) {
    const picker = date_picker();
    picker._config = { mode: 'single', dateFormat: 'd/m/Y', ...settings };
    picker.readMode();
    const { l10ns: { default: l10n } } = flatpickr;
    const config = { conjunction: ', ', ...pickerLimits(picker._config) };
    for (const limit of ['minTime', 'maxTime']) {
        if (config[limit]) config[limit] = flatpickr.parseDate(config[limit], 'H:i');
    }
    picker.fp = {
        config,
        l10n: { ...l10n, amPM: ['AM', 'PM'] },
        _input: {},
        selectedDates: now,
        // It knows the names of months once a picker has set its language.
        parseDate: (text, format) => flatpickr.parseDate(
            text.replace(/^[A-Z][a-z]+/, name => l10n.months.longhand.indexOf(name) + 1), format.replace('F', 'n')),
        formatDate: flatpickr.formatDate,
        // Of flatpickr's own check, the allowed days: it compares days.
        isEnabled: date => !config.enable || config.enable.some(day => day.toDateString() === date.toDateString()),
    };
    picker._clockLimits = {
        minDateHasTime: Boolean(settings.minDate?.includes(' ')),
        maxDateHasTime: Boolean(settings.maxDate?.includes(' ')),
        minTime: config.minTime,
        maxTime: config.maxTime,
    };
    picker.$el = { dataset: { pickerMessages: JSON.stringify(MESSAGES) } };
    return text => {
        const { dates, problem } = picker.readTyped(text);
        return problem ?? dates.map(date => picker.dateText(date).slice(0, 16));
    };
}

test('typed text is a date the field takes, or a message about it', () => {
    const like = (example = `15/12/${YEAR}`) => `Type a date like ${example}`;
    const time = { enableTime: true, noCalendar: true, dateFormat: 'h:i K' };
    for (const [what, settings, cases] of [
        ['a date', {}, {
            '15/06/2026': ['2026-06-15T00:00'],
            '5/6/2026': ['2026-06-05T00:00'],
            '': [],
            '06/15/2026': like(),
            '31/02/2026': like(),
            '2026-06-15': like(),
            '15': like(),
            'next week': like(),
        }],
        ['a date in words', { dateFormat: 'F j, Y' }, {
            'June 15, 2026': ['2026-06-15T00:00'],
            'Juni 15, 2026': like(`December 15, ${YEAR}`),
        }],
        // A limit is a day, or an instant.
        ['a date between days', { minDate: '2026-06-10', maxDate: '2026-06-20' }, {
            '10/06/2026': ['2026-06-10T00:00'],
            '20/06/2026': ['2026-06-20T00:00'],
            '09/06/2026': 'Must be after or equal to 10/06/2026',
            '21/06/2026': 'Must be before or equal to 20/06/2026',
        }],
        ['a time between instants', { enableTime: true, dateFormat: 'd/m/Y H:i', minDate: '2026-06-10 09:30', maxDate: '2026-06-10 17:00' }, {
            '10/06/2026 09:30': ['2026-06-10T09:30'],
            '10/06/2026 09:29': 'Must be after or equal to 10/06/2026 09:30',
            '10/06/2026 17:01': 'Must be before or equal to 10/06/2026 17:00',
        }],
        ['a time on a last day', { enableTime: true, dateFormat: 'd/m/Y H:i', maxDate: '2026-06-10' }, {
            '10/06/2026 23:30': ['2026-06-10T23:30'],
        }],
        ['an allowed day', { enable: ['2026-06-10', '2026-06-12'] }, {
            '12/06/2026': ['2026-06-12T00:00'],
            '11/06/2026': 'Not on offer',
        }],
        ['a time of day', { ...time, minTime: '09:00', maxTime: '17:30' }, {
            '9:00 AM': ['0001-01-01T09:00'],
            '17:30': ['0001-01-01T17:30'],
            '5:31 pm': 'Must be before or equal to 5:30 PM',
            '8:59 AM': 'Must be after or equal to 9:00 AM',
            '25:00': like('2:30 PM'),
            '14:30 AM': like('2:30 PM'),
        }],
        ['a range', { mode: 'range' }, {
            '15/06/2026 to 18/06/2026': ['2026-06-15T00:00', '2026-06-18T00:00'],
            '15/06/2026': ['2026-06-15T00:00'],
            '15/06/2026 to 31/06/2026': like(`15/12/${YEAR} to 18/12/${YEAR}`),
            '15/06/2026 - 18/06/2026': like(`15/12/${YEAR} to 18/12/${YEAR}`),
            '1/6/2026 to 2/6/2026 to 3/6/2026': like(`15/12/${YEAR} to 18/12/${YEAR}`),
        }],
        // What joins the dates can be in each of them.
        ['several dates', { mode: 'multiple', dateFormat: 'F j, Y' }, {
            'June 15, 2026, June 18, 2026': ['2026-06-15T00:00', '2026-06-18T00:00'],
            'June 15, 2026': ['2026-06-15T00:00'],
            'June 15, 2026, soon': like(`December 15, ${YEAR}, December 18, ${YEAR}`),
        }],
        ['several dates between days', { mode: 'multiple', maxDate: '2026-06-20' }, {
            '15/06/2026, 21/06/2026': 'Must be before or equal to 20/06/2026',
        }],
    ]) {
        const read = typedInto(settings);
        for (const [text, want] of Object.entries(cases)) {
            assert.deepEqual(read(text), want, `${what}: ${JSON.stringify(text)}`);
        }
    }
});
