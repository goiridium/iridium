import test from 'node:test';
import assert from 'node:assert/strict';

import { date_picker } from '../../static/js/components/date_picker.js';

const SERVER_VALUES = ['2026-09-22T09:30:00.000', '2026-09-24T09:30:00.000'];

function fakeContainer() {
    const attributes = new Set();
    return {
        toggleAttribute(name, force) {
            if (force) attributes.add(name);
            else attributes.delete(name);
            return force;
        },
        hasAttribute: name => attributes.has(name),
        addEventListener() {},
    };
}

function serverInput(value) {
    return { value, disabled: false, removed: false, remove() { this.removed = true; } };
}

// setupPicker runs setup() against a stand-in flatpickr instance and returns
// the hooks the picker registered, so a test can call them as flatpickr would.
async function setupPicker({ readOnly, config, defaultDate, serverValues }) {
    let hooks;
    const fp = {
        isOpen: false,
        setDateCalls: [],
        setDate(dates, triggerChange) { this.setDateCalls.push({ dates, triggerChange }); },
        destroy() {},
        innerContainer: fakeContainer(),
        timeContainer: fakeContainer(),
    };
    const inputs = serverValues.map(serverInput);
    const appended = [];
    const picker = date_picker();
    picker.readOnly = readOnly;
    picker._config = { locale: 'en', ...config };
    picker._defaultDate = defaultDate;
    picker.$refs = { input: { disabled: false, dataset: { name: 'Occurrences' } } };
    picker.$el = { closest: () => null, querySelectorAll: () => inputs, appendChild: el => appended.push(el) };

    const previousWindow = globalThis.window;
    globalThis.window = {
        flatpickr: (_input, options) => {
            hooks = options;
            return fp;
        },
    };
    try {
        await picker.setup();
    } finally {
        globalThis.window = previousWindow;
    }
    return { picker, hooks, fp, inputs, appended };
}

test('read-only state comes from the picker root, not the readonly attribute flatpickr adds', async () => {
    const readOnlyAfterInit = async dataset => {
        const picker = date_picker();
        picker.$el = { dataset };
        // Flatpickr sets readonly on every input it manages.
        picker.$refs = { input: { readOnly: true, dataset: { name: 'Occurrences' } } };
        picker.setup = async () => {};
        picker.setupPopoverListeners = () => {};
        picker.listenForExternalClear = () => {};
        await picker.init();
        return picker.readOnly;
    };

    assert.equal(await readOnlyAfterInit({ pickerConfig: '{}' }), false);
    assert.equal(await readOnlyAfterInit({ pickerConfig: '{}', pickerReadonly: '' }), true);
});

test('a read-only picker still opens for browsing, a disabled one does not', () => {
    const previousWindow = globalThis.window;
    const previousCustomEvent = globalThis.CustomEvent;
    globalThis.window = { dispatchEvent() {} };
    globalThis.CustomEvent = class {};

    try {
        const opens = input => {
            let opened = 0;
            const picker = date_picker();
            picker.readOnly = true;
            picker.inputElement = input;
            picker.$el = {};
            picker.$nextTick = callback => callback();
            picker.fp = { isOpen: false, open() { opened++; } };
            picker.openPicker();
            return opened;
        };

        assert.equal(opens({ disabled: false }), 1);
        assert.equal(opens({ disabled: true }), 0);
    } finally {
        globalThis.window = previousWindow;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

test('a read-only calendar keeps month navigation but makes days and time controls inert', () => {
    const picker = date_picker();
    picker.fp = {
        monthNav: fakeContainer(),
        innerContainer: fakeContainer(),
        timeContainer: fakeContainer(),
        mobileInput: { readOnly: false },
    };

    picker.readOnly = true;
    picker.syncReadOnlyLock();
    assert.equal(picker.fp.monthNav.hasAttribute('inert'), false);
    assert.equal(picker.fp.innerContainer.hasAttribute('inert'), true);
    assert.equal(picker.fp.timeContainer.hasAttribute('inert'), true);
    assert.equal(picker.fp.mobileInput.readOnly, true);

    picker.readOnly = false;
    picker.syncReadOnlyLock();
    assert.equal(picker.fp.innerContainer.hasAttribute('inert'), false);
    assert.equal(picker.fp.timeContainer.hasAttribute('inert'), false);
    assert.equal(picker.fp.mobileInput.readOnly, false);
});

test('a read-only picker locks its calendar as soon as flatpickr is ready', async () => {
    const { fp } = await setupPicker({
        readOnly: true,
        config: { mode: 'multiple', enableTime: true },
        defaultDate: SERVER_VALUES,
        serverValues: SERVER_VALUES,
    });

    assert.equal(fp.innerContainer.hasAttribute('inert'), true);
    assert.equal(fp.timeContainer.hasAttribute('inert'), true);
});

test('a read-only picker keeps its server-rendered hidden inputs', () => {
    const inputs = SERVER_VALUES.map(serverInput);
    const appended = [];
    const picker = date_picker();
    picker.readOnly = true;
    picker._config = { mode: 'multiple', enableTime: true };
    picker.$refs = { input: { disabled: false, dataset: { name: 'Occurrences' } } };
    picker.$el = { querySelectorAll: () => inputs, appendChild: el => appended.push(el) };

    picker.updateHiddenInputs([new Date(2026, 8, 23, 22, 45)]);

    assert.equal(inputs.some(input => input.removed), false);
    assert.deepEqual(inputs.map(input => input.value), SERVER_VALUES);
    assert.equal(appended.length, 0);
});

test('a change flatpickr reports on a read-only picker is put back on the server value', async () => {
    const { picker, hooks, fp, inputs, appended } = await setupPicker({
        readOnly: true,
        config: { mode: 'multiple', enableTime: true },
        defaultDate: SERVER_VALUES,
        serverValues: SERVER_VALUES,
    });
    const [first, second] = picker.serverDates();

    // A day toggled on, with the time controls stepped.
    hooks.onChange([first, second, new Date(2026, 8, 23, 22, 45)]);

    assert.equal(fp.setDateCalls.length, 1);
    assert.deepEqual(fp.setDateCalls[0].dates.map(date => date.getTime()), [first.getTime(), second.getTime()]);
    assert.equal(fp.setDateCalls[0].triggerChange, false);
    assert.equal(inputs.some(input => input.removed), false);
    assert.equal(appended.length, 0);

    // An unchanged selection is left alone, so a browsed month does not jump back.
    hooks.onChange([new Date(first), new Date(second)]);
    assert.equal(fp.setDateCalls.length, 1);
});

test('closing a read-only picker commits, broadcasts and touches nothing', async () => {
    // Closing an empty time-only picker would normally commit the visible time.
    const { picker, hooks, fp, inputs, appended } = await setupPicker({
        readOnly: true,
        config: { noCalendar: true, enableTime: true },
        defaultDate: '',
        serverValues: [''],
    });
    fp.hourElement = { value: '12' };
    fp.minuteElement = { value: '00' };
    let finalized = 0;
    let broadcast = 0;
    let touched = 0;
    let released = 0;
    picker.triggerHtmx = () => { finalized++; };
    picker.dispatchChange = () => { broadcast++; };
    picker.triggerTouched = () => { touched++; };
    picker.notifyNestedPopoverClosed = () => { released++; };

    hooks.onValueUpdate([]);
    hooks.onClose([]);

    assert.equal(fp.setDateCalls.length, 0);
    assert.equal(inputs[0].removed, false);
    assert.equal(appended.length, 0);
    assert.deepEqual({ finalized, broadcast, touched, released }, { finalized: 0, broadcast: 0, touched: 0, released: 1 });
});

test('Backspace and Delete never reach flatpickr on a read-only picker', () => {
    const input = {};
    const stopped = (picker, key, target = input) => {
        const event = {
            key,
            target,
            prevented: false,
            propagationStopped: false,
            preventDefault() { this.prevented = true; },
            stopPropagation() { this.propagationStopped = true; },
        };
        picker.guardReadOnlyKeydown(event);
        assert.equal(event.prevented, event.propagationStopped);
        return event.propagationStopped;
    };
    const picker = date_picker();
    picker.$refs = { input };

    picker.readOnly = true;
    assert.equal(stopped(picker, 'Backspace'), true);
    assert.equal(stopped(picker, 'Delete'), true);
    assert.equal(stopped(picker, 'Enter'), false);
    assert.equal(stopped(picker, 'Backspace', {}), false);

    picker.readOnly = false;
    assert.equal(stopped(picker, 'Backspace'), false);
});

test('a morph can make a picker read-only and editable again', () => {
    const inputs = SERVER_VALUES.map(serverInput);
    const appended = [];
    const picker = date_picker();
    picker.$refs = { input: { disabled: false, dataset: { name: 'Occurrences' } } };
    picker.$el = { querySelectorAll: () => inputs, appendChild: el => appended.push(el) };
    picker.fp = { setDate() {}, innerContainer: fakeContainer(), timeContainer: fakeContainer() };
    picker._config = { mode: 'multiple', enableTime: true };
    const config = JSON.stringify(picker._config);
    const value = JSON.stringify(SERVER_VALUES);

    picker.applyServerState(config, value, '');
    assert.equal(picker.readOnly, true);
    assert.equal(picker.fp.innerContainer.hasAttribute('inert'), true);
    assert.equal(inputs.some(input => input.removed), false);
    assert.equal(appended.length, 0);

    const previousDocument = globalThis.document;
    globalThis.document = { createElement: () => ({ dataset: {} }) };
    try {
        picker.applyServerState(config, value, undefined);
    } finally {
        globalThis.document = previousDocument;
    }
    assert.equal(picker.readOnly, false);
    assert.equal(picker.fp.innerContainer.hasAttribute('inert'), false);
    assert.equal(inputs.every(input => input.removed), true);
    assert.deepEqual(appended.map(input => input.value), SERVER_VALUES);
});
