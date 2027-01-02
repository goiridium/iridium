import test from 'node:test';
import assert from 'node:assert/strict';

import {
    date_picker,
    resolveDatePickerReadyDates,
} from '../../static/js/components/date_picker.js';

test('picker readiness preserves server defaults when flatpickr reports no selection', () => {
    const fallback = new Date('2026-09-21T09:00:00');
    const selected = new Date('2026-09-21T10:00:00');

    assert.deepEqual(resolveDatePickerReadyDates([], fallback), [fallback]);
    assert.deepEqual(resolveDatePickerReadyDates([selected], fallback), [selected]);
    assert.deepEqual(resolveDatePickerReadyDates([], null), []);
});

test('picker readiness keeps a server-backed time when flatpickr loses its selection', () => {
    const picker = date_picker();
    picker._config = { noCalendar: true, enableTime: true, defaultHour: 12, defaultMinute: 0 };
    picker.fp = {
        hourElement: { value: '12' },
        minuteElement: { value: '00' },
    };

    const visibleTime = picker.dateFromTimeControls();
    const readyDates = resolveDatePickerReadyDates([], [], visibleTime);

    assert.equal(readyDates.length, 1);
    assert.equal(readyDates[0].getHours(), 12);
    assert.equal(readyDates[0].getMinutes(), 0);
});

// A table kept from an earlier visit was filtered by a day that its picker
// didn't show. Form pickers don't take a table's values, nor lose their own to
// one that has none.
test("a table's filter picker shows what the table is filtered by", () => {
    const mount = (value, { broadcast = true, mode = 'single', dates = [] } = {}) => {
        const root = { _x_dataStack: [{ filters: { StartsAt: value } }] };
        const picker = date_picker();
        const calls = { cleared: 0 };
        picker._config = { mode };
        picker.readMode();
        picker.$el = { closest: selector => selector === '[data-table-root]' ? root : null };
        picker.$refs = { input: { dataset: { name: 'StartsAt', ...(broadcast && { tableFilterBroadcast: 'true' }) } } };
        picker.$watch = (_current, callback) => { calls.change = callback; };
        picker.updateHiddenInputs = shown => { calls.hidden = shown.length; };
        picker.fp = {
            selectedDates: dates,
            parseDate: text => (/^\d{4}-\d\d-\d\d/.test(text) ? new Date(`${text.slice(0, 10)}T00:00:00`) : undefined),
            formatDate: date => picker.dateText(date).slice(0, 10),
            setDate(list) { this.selectedDates = list; },
        };
        picker.followTable();
        const shown = () => picker.fp.selectedDates.map(date => picker.fp.formatDate(date));
        return { picker, calls, shown };
    };
    const stored = new Date('2026-09-25T00:00:00');

    const kept = mount('2026-09-21');
    assert.deepEqual(kept.shown(), ['2026-09-21']);
    assert.equal(kept.calls.hidden, 1);
    kept.calls.change('2026-09-22', '2026-09-21');
    assert.deepEqual(kept.shown(), ['2026-09-22']);
    kept.calls.change(undefined, '2026-09-22');
    assert.deepEqual(kept.shown(), []);

    assert.deepEqual(mount(['2026-09-21', '2026-09-23'], { mode: 'range' }).shown(), ['2026-09-21', '2026-09-23']);
    assert.deepEqual(mount(['2026-09-21'], { mode: 'range' }).shown(), ['2026-09-21', '2026-09-21']);
    // The server showed the dates of an older link, which the picker can't read.
    assert.deepEqual(mount('2026-09-21 to 2026-09-23', { dates: [stored] }).shown(), ['2026-09-25']);

    // Text typed wrongly stays while the table has the value it had.
    kept.calls.change('2026-09-22');
    kept.picker._unread = '31/02/2026';
    kept.calls.change('2026-09-22', '2026-09-22');
    assert.equal(kept.picker._unread, '31/02/2026');

    const form = mount(undefined, { broadcast: false, dates: [stored] });
    assert.equal(form.calls.change, undefined);
    assert.deepEqual(form.shown(), ['2026-09-25']);
});

test('applyServerState reconciles server state without firing a change event', () => {
    const picker = date_picker();
    picker._config = { mode: 'single', enableTime: false };
    let setDateArgs;
    picker.fp = {
        setDate(dates, triggerChange) {
            setDateArgs = { dates, triggerChange };
        },
    };
    picker.transformDefaultDate = () => new Date('2026-09-11T00:00:00');
    let hiddenInputs = 0;
    picker.updateHiddenInputs = () => { hiddenInputs++; };

    const result = picker.applyServerState(
        JSON.stringify({ mode: 'single', enableTime: false }),
        JSON.stringify('2026-09-11'),
    );

    assert.equal(result, true);
    assert.equal(picker.isMultiple, false);
    assert.equal(picker.isRange, false);
    assert.equal(setDateArgs.triggerChange, false);
    assert.equal(setDateArgs.dates.length, 1);
    assert.equal(hiddenInputs, 1);
});

test('date picker waits for the filter focus trap before opening', () => {
    const previousWindow = globalThis.window;
    const previousCustomEvent = globalThis.CustomEvent;
    const events = [];
    let nextTick;
    let opened = 0;

    globalThis.CustomEvent = class {
        constructor(type, options = {}) {
            this.type = type;
            this.detail = options.detail;
        }
    };
    globalThis.window = {
        dispatchEvent(event) { events.push(event); },
    };

    try {
        const picker = date_picker();
        picker.popoverId = 'date-picker:test';
        picker.$el = {};
        picker.$nextTick = callback => { nextTick = callback; };
        picker.fp = { isOpen: false, open() { opened++; } };

        picker.openPicker();

        assert.equal(opened, 0);
        assert.equal(events.some(event => event.type === 'modalfilter'), true);
        nextTick();
        assert.equal(opened, 1);
    } finally {
        globalThis.window = previousWindow;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

// On a page left open overnight the calendar called yesterday today, and a
// limit of "no later than today" still refused the new day.
test('a calendar opened on a later day turns to it, and its form is asked for again', () => {
    const previous = { window: globalThis.window, document: globalThis.document };
    const told = [];
    globalThis.window = { dispatchEvent() {} };
    globalThis.document = { body: { dispatchEvent: event => told.push([event.type, event.detail.resync]) } };
    const yesterday = new Date();
    yesterday.setDate(yesterday.getDate() - 1);
    try {
        const open = (now, config = {}) => {
            const picker = date_picker();
            const seen = [];
            picker._config = config;
            picker.$el = { closest: selector => selector === 'form[data-syncable]' ? { id: 'booking' } : null };
            picker.$nextTick = callback => callback();
            picker.fp = {
                isOpen: false, now,
                jumpToDate() { seen.push('turned'); },
                open() { seen.push(this.now.toDateString()); },
            };
            picker.openPicker();
            return seen;
        };
        const today = new Date().toDateString();

        assert.deepEqual(open(new Date()), [today]);
        assert.deepEqual(told, []);
        assert.deepEqual(open(yesterday), ['turned', today]);
        assert.deepEqual(told, [['sync-booking', true]]);
        // The app's own idea of today stays.
        assert.deepEqual(open(yesterday, { now: '2026-06-15' }), [yesterday.toDateString()]);
    } finally {
        Object.assign(globalThis, previous);
    }
});

test('a picker closed before its tick stays closed', () => {
    const previousWindow = globalThis.window;
    const previousCustomEvent = globalThis.CustomEvent;
    let nextTick;
    let opened = 0;

    globalThis.CustomEvent = class {
        constructor(type, options = {}) {
            this.type = type;
            this.detail = options.detail;
        }
    };
    globalThis.window = { dispatchEvent() {} };

    try {
        const picker = date_picker();
        picker.popoverId = 'date-picker:test';
        picker.$el = {};
        picker.$nextTick = callback => { nextTick = callback; };
        picker.fp = { isOpen: false, open() { opened++; } };

        picker.openPicker();
        picker.closePicker();
        nextTick();
        assert.equal(opened, 0);

        picker.openPicker();
        nextTick();
        assert.equal(opened, 1);
    } finally {
        globalThis.window = previousWindow;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

test('date picker releases the filter popover after closing', () => {
    const previousWindow = globalThis.window;
    const previousCustomEvent = globalThis.CustomEvent;
    let closedEvent;

    globalThis.CustomEvent = class {
        constructor(type, options = {}) {
            this.type = type;
            this.detail = options.detail;
        }
    };
    globalThis.window = {
        dispatchEvent(event) { closedEvent = event; },
    };

    try {
        const picker = date_picker();
        picker.popoverId = 'date-picker:test';
        picker.notifyNestedPopoverClosed();

        assert.equal(closedEvent.type, 'modalfilter-close');
        assert.equal(closedEvent.detail.id, 'date-picker:test');
    } finally {
        globalThis.window = previousWindow;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

test('native mobile picker keeps prefix and postfix icon spacing', () => {
    const picker = date_picker();
    picker.inputElement = { dataset: { iconLeft: '', iconRight: '' } };
    picker.fp = { mobileInput: { dataset: {} } };

    picker.syncMobileInputIconSpacing();

    assert.equal(picker.fp.mobileInput.dataset.iconLeft, '');
    assert.equal(picker.fp.mobileInput.dataset.iconRight, '');
});

// Mirrors flatpickr's selectDate ordering for a single-date picker:
// updateValue -> focusAndClose (onClose) -> triggerChange (onChange).
test('single date selection finalizes even though flatpickr closes before onChange', async () => {
    let hooks;
    const previous = globalThis.window;
    globalThis.window = {
        flatpickr: (_el, config) => {
            hooks = config;
            return { isOpen: false, open() {}, destroy() {} };
        },
        addEventListener() {},
        removeEventListener() {},
        dispatchEvent() {},
    };

    try {
        const picker = date_picker();
        const input = { dataset: { name: 'Date' }, value: '2026-09-22', dispatchEvent() {} };
        picker._config = { mode: 'single', locale: 'en', dateFormat: 'Y-m-d' };
        picker.$refs = { input };
        picker.$el = { closest: () => null, querySelectorAll: () => [], appendChild() {} };
        picker.$nextTick = fn => fn();

        let finalized = 0;
        picker.dispatchChange = () => {};
        picker.triggerHtmx = () => { finalized++; };
        picker.triggerTouched = () => {};
        picker.updateHiddenInputs = () => {};

        await picker.setup();
        hooks.onReady([]);

        const selected = [new Date(2026, 8, 22)];
        hooks.onValueUpdate(selected);
        hooks.onClose(selected);
        hooks.onChange(selected);
        assert.equal(finalized, 1);

        // Reopening and closing without picking anything stays quiet.
        picker.openPicker();
        hooks.onClose(selected);
        assert.equal(finalized, 1);
    } finally {
        globalThis.window = previous;
    }
});

// A range closed after its first day kept that day in its hidden input but
// sent no live request, and flatpickr then cleared the visible input when an
// outside click closed it.
test('a range closed after one day commits a range of that day', async () => {
    let hooks;
    let fpDates;
    const previous = globalThis.window;
    globalThis.window = {
        flatpickr: (_el, config) => {
            hooks = config;
            return {
                isOpen: false,
                open() {},
                destroy() {},
                setDate(dates, triggerChange) {
                    assert.equal(triggerChange, false);
                    fpDates = dates;
                },
            };
        },
        addEventListener() {},
        removeEventListener() {},
        dispatchEvent() {},
    };

    try {
        const picker = date_picker();
        const input = { dataset: { name: 'Period' }, value: '2026-09-22', dispatchEvent() {} };
        picker._config = { mode: 'range', locale: 'en', dateFormat: 'Y-m-d' };
        picker.$refs = { input };
        picker.$el = { closest: () => null, querySelectorAll: () => [], appendChild() {} };
        picker.$nextTick = fn => fn();

        let finalized = 0;
        let committed;
        let broadcast;
        picker.dispatchChange = dates => { broadcast = dates; };
        picker.triggerHtmx = () => { finalized++; };
        picker.triggerTouched = () => {};
        picker.updateHiddenInputs = dates => { committed = dates; };

        await picker.setup();
        hooks.onReady([]);

        const day = new Date(2026, 8, 22);
        hooks.onChange([day]);
        hooks.onClose([day]);

        assert.equal(finalized, 1);
        assert.deepEqual(fpDates, [day, day]);
        assert.deepEqual(committed, [day, day]);
        assert.deepEqual(broadcast, [day, day]);
    } finally {
        globalThis.window = previous;
    }
});

test('a table filter clear resets only that table\'s own filter picker', () => {
    const previousWindow = globalThis.window;
    const clearHandlers = [];
    globalThis.window = {
        addEventListener(name, handler) {
            if (name === 'table-filter:clear') clearHandlers.push(handler);
        },
    };

    const mountPicker = (feId, tableFilter) => {
        const picker = date_picker();
        const root = feId ? { id: feId } : null;
        picker.$el = { closest: selector => (selector === '[data-table-root]' ? root : null) };
        picker.$refs = {
            input: {
                dataset: tableFilter
                    ? { name: 'DueDate', tableFilterBroadcast: 'true' }
                    : { name: 'DueDate' },
            },
        };
        picker.clears = 0;
        picker.fp = { clear: () => { picker.clears++; } };
        picker.updateHiddenInputs = () => {};
        picker.listenForExternalClear();
        return picker;
    };

    try {
        const ordersFilter = mountPicker('orders', true);
        const invoicesFilter = mountPicker('invoices', true);
        // A record form's date field on the same page, named like the filter.
        const formField = mountPicker(null, false);

        clearHandlers.forEach(handler => handler({ detail: { name: 'DueDate', feId: 'orders' } }));

        assert.equal(ordersFilter.clears, 1);
        assert.equal(invoicesFilter.clears, 0);
        assert.equal(formField.clears, 0);
    } finally {
        globalThis.window = previousWindow;
    }
});

test('a disabled picker keeps its server-rendered hidden inputs', () => {
    const serverInput = { value: '2026-09-22T13:05:56.000', disabled: true, removed: false, remove() { this.removed = true; } };
    const appended = [];
    const picker = date_picker();
    picker._config = { enableTime: false };
    picker.$refs = { input: { disabled: true, dataset: { name: 'StartDate' } } };
    picker.$el = { querySelectorAll: () => [serverInput], appendChild: el => appended.push(el) };

    picker.updateHiddenInputs([new Date('2026-09-22T13:05:56')]);

    assert.equal(serverInput.removed, false);
    assert.equal(serverInput.value, '2026-09-22T13:05:56.000');
    assert.equal(appended.length, 0);
});

test('hidden inputs created for a disabled picker stay disabled', () => {
    const appended = [];
    const picker = date_picker();
    picker._config = { enableTime: false };
    picker.$refs = { input: { disabled: true, dataset: { name: 'StartDate' } } };
    picker.$el = { querySelectorAll: () => [], appendChild: el => appended.push(el) };
    const previousDocument = globalThis.document;
    globalThis.document = { createElement: () => ({ dataset: {} }) };
    try {
        picker.updateHiddenInputs([new Date('2026-09-22T13:05:56')]);
    } finally {
        globalThis.document = previousDocument;
    }

    assert.equal(appended.length, 1);
    assert.equal(appended[0].disabled, true);
});

// A range's input joins its dates with the locale's word for "to" (" to ",
// " bis ", " au "), and a range filter sent that text, which the server
// couldn't split outside English. The two dates now go out as a list.
test('a range picker broadcasts its two dates as a list', () => {
    const picker = date_picker();
    const events = [];
    picker.isRange = true;
    picker.isMultipleOrRange = true;
    picker._config = { dateFormat: 'Y-m-d' };
    picker.fp = { formatDate: date => date.toISOString().slice(0, 10) };
    picker.$refs = {
        input: {
            value: '2026-01-01 bis 2026-01-31',
            dataset: { name: 'CreatedAt', tableFilterBroadcast: 'true' },
            dispatchEvent: event => events.push(event),
        },
    };

    picker.dispatchChange([new Date('2026-01-01T00:00:00Z'), new Date('2026-01-31T00:00:00Z')]);

    const broadcast = events.find(event => event.type === 'iridium:field-broadcast');
    assert.ok(broadcast, 'no broadcast');
    assert.deepEqual(broadcast.detail.values, ['2026-01-01', '2026-01-31']);
    assert.equal(broadcast.detail.multiple, true);
});

// The box shows 2:30 PM beside a 12-hour clock. A table filter's query, the
// link to it and a field that listens keep the text they had: 14:30.
test('what a picker with a 12-hour clock broadcasts stays on the 24-hour one', () => {
    const sent = (config, box, dates) => {
        const picker = date_picker();
        const events = [];
        picker.isRange = picker.isMultipleOrRange = config.mode === 'range';
        picker._config = config;
        picker.fp = { formatDate: (date, format) => `${format} ${date.getHours()}` };
        picker.$refs = { input: { value: box, dataset: { name: 'At', tableFilterBroadcast: 'true' }, dispatchEvent: event => events.push(event) } };
        picker.dispatchChange(dates);
        return events[0].detail.values;
    };
    const at = hours => new Date(2026, 5, 15, hours, 30);
    const twelve = { mode: 'single', dateFormat: 'h:i K', valueFormat: 'H:i' };
    assert.deepEqual(sent(twelve, '2:30 PM', [at(14)]), ['H:i 14']);
    assert.deepEqual(sent(twelve, '', []), []);
    assert.deepEqual(sent({ ...twelve, mode: 'range' }, '2:30 PM to 5:30 PM', [at(14), at(17)]), ['H:i 14', 'H:i 17']);
    assert.deepEqual(sent({ mode: 'single', dateFormat: 'H:i' }, '14:30', [at(14)]), ['14:30']);
});
