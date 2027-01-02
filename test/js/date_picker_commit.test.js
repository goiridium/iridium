import test from 'node:test';
import assert from 'node:assert/strict';

import { date_picker, pickerLimits, typedAsShown, typedIn24Hours } from '../../static/js/components/date_picker.js';

const day = number => new Date(2026, 5, number);
const clock = (hours, minutes) => new Date(2026, 5, 15, hours, minutes);

// setupPicker runs setup() against a stand-in flatpickr. The test changes the
// dates and the calendar as flatpickr would; `sent` lists what each live
// request carried, and `box` is the input.
async function setupPicker(t, config, { dates = [], fp: given = {} } = {}) {
    const previousWindow = globalThis.window;
    t.after(() => { globalThis.window = previousWindow; });
    let fp;
    globalThis.window = {
        flatpickr: (_input, options) => {
            fp = {
                config: options,
                isOpen: false,
                selectedDates: [].concat(options.defaultDate ?? []),
                setDate(list) { this.selectedDates = [].concat(list); },
                clear(triggerChange = true) {
                    this.selectedDates = [];
                    if (triggerChange) options.onChange([]);
                },
                close() {
                    this.isOpen = false;
                    options.onClose(this.selectedDates);
                },
                formatDate: date => `${date.getHours()}:${date.getMinutes()}`,
                destroy() {},
                ...given,
            };
            options.onReady(fp.selectedDates);
            return fp;
        },
        dispatchEvent() {},
    };

    const box = { disabled: false, value: '', dataset: { name: 'At' }, dispatchEvent() {}, focus() {} };
    const sent = [];
    const picker = date_picker();
    picker._config = { mode: 'single', locale: 'en', ...config };
    picker._defaultDate = dates.map(date => picker.dateText.call({ ...picker, _config: config }, date));
    picker.$refs = { input: box };
    picker.$el = { closest: () => null, querySelectorAll: () => [], appendChild() {} };
    picker.updateHiddenInputs = list => {
        picker.held = list;
        picker.noteDates();
    };
    picker.dispatchChange = list => sent.push(list);
    picker.triggerHtmx = () => {};
    picker.triggerTouched = () => {};
    picker.notifyNestedPopoverClosed = () => {};
    await picker.setup();

    const change = list => {
        fp.selectedDates = list;
        fp.config.onValueUpdate(list);
        fp.config.onChange(list);
    };
    return {
        picker, box, sent, change,
        // A change of settings makes a new one.
        get fp() { return fp; },
        open() { fp.isOpen = true; },
        close() { fp.isOpen = false; fp.config.onClose(fp.selectedDates); },
    };
}

test('a picker that is opened and closed sends nothing, and one that is cleared does', async t => {
    for (const mode of ['single', 'multiple', 'range']) {
        const empty = await setupPicker(t, { mode });
        empty.open();
        empty.close();
        assert.deepEqual(empty.sent, [], `${mode}, empty`);

        const filled = await setupPicker(t, { mode }, { dates: [day(3), day(9)].slice(0, mode === 'single' ? 1 : 2) });
        filled.open();
        filled.close();
        assert.deepEqual(filled.sent, [], `${mode}, filled`);

        filled.open();
        filled.change([]);
        assert.deepEqual(filled.sent, [], `${mode}, still open`);
        filled.close();
        assert.deepEqual(filled.sent, [[]], `${mode}, cleared`);
    }
});

// A date could be taken away only with Backspace or Delete, and only while its
// calendar was open.
test('a picker is cleared by its button, and by Backspace or Delete on its box', async t => {
    const press = key => picker => picker.handleInputKeydown({ key, preventDefault() {} });
    for (const [how, clear] of [['the button', picker => picker.clear()], ['Backspace', press('Backspace')], ['Delete', press('Delete')]]) {
        for (const [mode, dates] of [['single', [day(3)]], ['multiple', [day(3), day(9)]], ['range', [day(3), day(9)]]]) {
            const { picker, sent, change } = await setupPicker(t, { mode }, { dates });
            picker.$refs.clear = {};
            assert.equal(picker.hasDates, true);
            clear(picker);
            assert.deepEqual([sent, picker.held, picker.hasDates], [[[]], [], false], `${mode}, ${how}`);

            // Picking again undoes it.
            change(dates);
            assert.deepEqual([sent.at(-1), picker.held, picker.hasDates], [dates, dates, true], `${mode}, ${how}, picked again`);
        }
    }

    const open = await setupPicker(t, {}, { dates: [day(3)] });
    open.open();
    open.change([day(9)]);
    open.picker.clear();
    assert.deepEqual([open.sent, open.fp.isOpen], [[[]], false], 'its calendar open');
});

// Backspace in a box that can't be edited goes back a page in some browsers.
test('Backspace and Delete leave a date that has to stay, and edit the text of a box that takes typing', async t => {
    for (const [config, refs, prevented] of [[{}, {}, 2], [{ allowInput: true }, { clear: {} }, 0]]) {
        const { picker, sent } = await setupPicker(t, config, { dates: [day(3)] });
        Object.assign(picker.$refs, refs);
        const preventDefault = t.mock.fn();
        for (const key of ['Backspace', 'Delete']) picker.handleInputKeydown({ key, preventDefault });
        assert.deepEqual([sent, picker.hasDates, preventDefault.mock.callCount()], [[], true, prevented]);
    }
});

test('a range is sent once, when the calendar closes', async t => {
    const { sent, change, open, close } = await setupPicker(t, { mode: 'range' });
    open();
    change([day(3)]);
    change([day(3), day(9)]);
    assert.deepEqual(sent, []);
    close();
    assert.deepEqual(sent, [[day(3), day(9)]]);
});

// flatpickr reads the box when it loses the focus, after the calendar closed.
test('a date typed into the box is sent once', async t => {
    const { sent, change, open, close } = await setupPicker(t, { allowInput: true }, { dates: [day(3)] });
    open();
    close();
    change([day(9)]);
    assert.deepEqual(sent, [[day(9)]]);

    // Enter reads the box before it closes the calendar.
    open();
    change([day(10)]);
    close();
    assert.deepEqual(sent, [[day(9)], [day(10)]]);
});

// flatpickr puts a time typed in its clock in the box once the clock is left,
// and reports it a moment later. A quick press on Save came between the two, and
// the time from before was saved.
test('a time is in the form as soon as the box shows it', async t => {
    const { picker, sent, fp, open, close } = await setupPicker(t, { enableTime: true }, { dates: [clock(9, 0)] });
    open();
    // The calendar closes as the pointer leaves it, with the clock unread.
    close();
    assert.deepEqual(picker.held, [clock(9, 0)]);
    fp.selectedDates = [clock(14, 30)];
    fp.config.onValueUpdate(fp.selectedDates);
    assert.deepEqual(picker.held, [clock(14, 30)]);

    fp.config.onChange(fp.selectedDates);
    assert.deepEqual(sent, [[clock(14, 30)]], 'and is sent once');
});

test('an inline calendar, which never closes, sends a date as it is chosen', async t => {
    const single = await setupPicker(t, { inline: true }, { fp: { isOpen: true } });
    single.change([day(3)]);
    assert.deepEqual(single.sent, [[day(3)]]);

    const range = await setupPicker(t, { inline: true, mode: 'range' }, { fp: { isOpen: true } });
    range.change([day(3)]);
    assert.deepEqual(range.sent, []);
    range.change([day(3), day(9)]);
    assert.deepEqual(range.sent, [[day(3), day(9)]]);
});

const timeOnly = { enableTime: true, noCalendar: true };
const controls = { hourElement: { value: '02' }, minuteElement: { value: '15' }, amPM: { textContent: 'PM' } };

test("the clock's time doesn't replace one that was cleared, typed or chosen on a phone", async t => {
    const cleared = await setupPicker(t, timeOnly, { dates: [clock(14, 15)], fp: controls });
    cleared.open();
    cleared.change([]);
    cleared.close();
    assert.deepEqual(cleared.picker.held, []);

    // The box holds a time flatpickr hasn't read yet.
    const typed = await setupPicker(t, { ...timeOnly, allowInput: true }, { dates: [clock(14, 15)], fp: controls });
    typed.open();
    typed.box.value = '7:5';
    let reset = 0;
    typed.fp.setDate = () => { reset++; };
    typed.close();
    assert.equal(reset, 0);

    const phone = await setupPicker(t, timeOnly, { dates: [clock(14, 15)], fp: { ...controls, isMobile: true } });
    phone.change([clock(7, 30)]);
    phone.close();
    assert.deepEqual(phone.picker.held, [clock(7, 30)]);
    assert.deepEqual(phone.sent, [[clock(7, 30)]]);
});

test("the clock's halves are read in the picker's language", () => {
    for (const halves of [['AM', 'PM'], ['ص', 'م'], ['오전', '오후']]) {
        const read = (hour, half) => {
            const picker = date_picker();
            picker._config = timeOnly;
            picker.fp = {
                hourElement: { value: hour },
                minuteElement: { value: '15' },
                amPM: { textContent: half },
                l10n: { amPM: halves },
            };
            return picker.dateFromTimeControls().getHours();
        };
        assert.deepEqual(
            [read('02', halves[0]), read('12', halves[0]), read('02', halves[1]), read('12', halves[1])],
            [2, 0, 14, 12],
            halves.join(),
        );
    }
});

// A live request can change a picker's settings while the user picks a date
// in it. The date was sent back as the server's old one, or the settings
// never arrived.
test('a picker changed since the request was sent takes new settings and keeps its date', async t => {
    const form = await setupPicker(t, {}, { dates: [day(3)] });
    form.open();
    form.change([day(9)]);
    form.fp.currentYear = 2026;
    form.fp.currentMonth = 6;
    const replaced = form.fp;
    let shownMonth;
    const { flatpickr } = globalThis.window;
    globalThis.window.flatpickr = (input, options) => Object.assign(flatpickr(input, options), {
        open() { this.isOpen = true; },
        jumpToDate(date) { shownMonth = date.getMonth(); },
    });

    const settings = JSON.stringify({ mode: 'single', locale: 'en', maxDate: '2026-06-20' });
    form.picker.applyServerState(settings, null, undefined, { edited: true });
    assert.notEqual(form.fp, replaced);
    assert.deepEqual(form.fp.config.maxDate, new Date(2026, 5, 20));
    assert.deepEqual(form.fp.selectedDates, [day(9)]);
    assert.equal(form.fp.isOpen, true);
    assert.equal(shownMonth, 6);
    assert.deepEqual(form.sent, []);

    form.close();
    assert.deepEqual(form.sent, [[day(9)]]);

    // The same settings again leave flatpickr as it is.
    const kept = form.fp;
    form.picker.applyServerState(settings, JSON.stringify('2026-06-09T00:00:00.000'), undefined);
    assert.equal(form.fp, kept);
});

// flatpickr reads limits given as text in the display format, and the server
// writes them as 2026-06-10: shown d/m/Y, that was 20 June.
test("a picker's limits and allowed days reach flatpickr as dates", async t => {
    const { fp } = await setupPicker(t, {
        dateFormat: 'd/m/Y H:i',
        enableTime: true,
        minDate: '2026-06-10',
        maxDate: '2026-06-20 09:30',
        enable: ['2026-06-12', { from: '2026-06-14', to: '2026-06-16 18:00:30' }],
    });
    assert.deepEqual(fp.config.minDate, new Date(2026, 5, 10));
    assert.deepEqual(fp.config.maxDate, new Date(2026, 5, 20, 9, 30));
    assert.deepEqual(fp.config.enable, [new Date(2026, 5, 12), { from: new Date(2026, 5, 14), to: new Date(2026, 5, 16, 18, 0, 30) }]);
});

// flatpickr rolls a day or month that doesn't exist over into another date,
// and reads text that fits only the start of its format from that start.
test('typed text is read only as the date it says', () => {
    assert.equal(typedAsShown('15/06/2026', '15/06/2026'), true);
    assert.equal(typedAsShown('5/6/2026', '05/06/2026'), true);
    assert.equal(typedAsShown('15.06.2026 10:30', '15/06/2026 10:30'), true);
    assert.equal(typedAsShown('15/06/2026', '15/06/2026 00:00'), true, 'a day typed into a box with a time');
    assert.equal(typedAsShown('15/06', '15/06/2026'), true, 'the year left out');
    assert.equal(typedAsShown('06/15/2026', '06/03/2027'), false, 'a month that rolled over');
    assert.equal(typedAsShown('2026-06-15', '20/06/2026'), false, 'text that fits the format only at its start');
    assert.equal(typedAsShown('25:70', '02:10'), false, 'a time that rolled over');
});

// flatpickr drops the pm of a time typed into a box that shows a 24-hour clock:
// 2:30 pm was saved as 02:30, and 2pm as 02:00 in either box.
test('a time typed with AM or PM is read on the 24-hour clock', () => {
    const reads = (typed, want, halves) => assert.equal(typedIn24Hours(typed, halves), want, typed);
    for (const typed of ['2:30 PM', '2:30pm', '02:30 p.m.', '2.30 Pm', '14:30 pm']) reads(typed, '14:30');
    reads('2:30 am', '02:30');
    reads('2pm', '14:00');
    reads('12 am', '00:00');
    reads('12:05 PM', '12:05');
    reads('2:30:15 pm', '14:30:15');
    reads('2026-06-15 2:30 pm', '2026-06-15 14:30');
    reads('15.06.2026 2 pm', '15.06.2026 14:00');
    reads('02:30 午後', '14:30', ['午前', '午後']);
    reads('2:30 م', '14:30', ['ص', 'م']);
    // Not times, or not where the half is read.
    for (const typed of ['14:30 AM', '25 pm', 'PM 2:30', '2026-06-15T2pm']) reads(typed, null);
    reads('2026-06-15 午前 9:05', null, ['午前', '午後']);
    // "am" is German for "on the".
    for (const typed of ['14:30', '2026-06-15 14:30', 'am 15.06.2026 14:30', '3 pmx', '']) reads(typed, typed);
});

// flatpickr keeps its clock within the limits whatever is entered: under "no
// later than now", 14:30 became the time the form was opened, without a word.
// A stored time outside them changed when its clock was opened and closed.
test('only a clock nobody has set is held to the limits', async t => {
    const setup = async (dates = []) => {
        const clockEvents = Object.assign(new EventTarget(), { toggleAttribute() {} });
        const picker = await setupPicker(t, { minTime: '13:00', maxTime: '17:00' }, {
            dates, fp: { minDateHasTime: true, maxDateHasTime: true, timeContainer: clockEvents },
        });
        const { fp } = picker;
        const holds = () => [fp.minDateHasTime, fp.maxDateHasTime, fp.config.minTime, fp.config.maxTime];
        return { ...picker, holds, event: (type, key) => clockEvents.dispatchEvent(Object.assign(new Event(type), { key })) };
    };
    const held = [true, true, '13:00', '17:00'];
    const free = [false, false, undefined, undefined];

    const stored = await setup([clock(8, 5)]);
    assert.deepEqual(stored.holds(), free, 'a stored time');
    stored.picker.clear();
    assert.deepEqual(stored.holds(), held, 'cleared');
    const filter = await setup([clock(8, 5)]);
    filter.picker.empty();
    assert.deepEqual(filter.holds(), held, 'emptied by its table');

    for (const [type, key] of [['input'], ['increment'], ['keydown', 'ArrowUp'], ['keydown', 'ArrowDown']]) {
        const untouched = await setup();
        for (const other of ['Tab', 'Shift', 'Enter', 'Escape']) untouched.event('keydown', other);
        untouched.event('click');
        assert.deepEqual(untouched.holds(), held, 'nothing entered');
        untouched.event(type, key);
        assert.deepEqual(untouched.holds(), free, `${type} ${key ?? ''}`);
    }
});

// It showed 12:00 until it was closed, and then 13:00.
test('a clock without a calendar starts within its limits', () => {
    const start = config => {
        const { defaultHour, defaultMinute } = pickerLimits({ noCalendar: true, ...config });
        return [defaultHour, defaultMinute];
    };
    assert.deepEqual(start({ minTime: '13:00', maxTime: '17:00' }), [13, 0]);
    assert.deepEqual(start({ maxTime: '11:30' }), [11, 30]);
    assert.deepEqual(start({ minTime: '12:00:30', defaultHour: 9 }), [12, 0]);
    assert.deepEqual(start({ minTime: '09:00', maxTime: '17:00', defaultHour: 10, defaultMinute: 45 }), [10, 45]);
    assert.deepEqual(start({}), [12, 0]);
    assert.deepEqual(start({ noCalendar: false, minTime: '13:00' }), [undefined, undefined]);
});

// flatpickr takes the day its script loaded for today, which a page that stays
// open, and moves on without a reload, outlives.
test("a calendar's today is the day it is made on, unless the app says another", async t => {
    const before = Date.now();
    const { fp } = await setupPicker(t, {});
    assert.ok(fp.config.now.getTime() >= before, String(fp.config.now));
    assert.equal((await setupPicker(t, { now: '2026-06-15' })).fp.config.now, '2026-06-15');
});
