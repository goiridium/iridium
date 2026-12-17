import test from 'node:test';
import assert from 'node:assert/strict';

import { date_picker } from '../../static/js/components/date_picker.js';

// New York's clocks go from 02:00 to 03:00 on 2026-03-08.
process.env.TZ = 'America/New_York';

// setupPicker runs setup() against a stand-in flatpickr and returns the
// picker, the hooks it registered, and a way to read its hidden inputs.
async function setupPicker(config, defaultDate) {
    let hooks;
    let inputs = [];
    const picker = date_picker();
    picker._config = { locale: 'en', enableTime: true, ...config };
    picker._defaultDate = defaultDate;
    picker.$refs = { input: { disabled: false, dataset: { name: 'At' } } };
    picker.$el = {
        closest: () => null,
        querySelectorAll: () => [...inputs],
        appendChild: el => {
            el.remove = () => { inputs = inputs.filter(other => other !== el); };
            inputs.push(el);
        },
    };
    globalThis.document = { createElement: () => ({ dataset: {} }) };
    globalThis.window = {
        flatpickr: (_input, options) => {
            hooks = options;
            return { isOpen: true, setDate() {}, destroy() {} };
        },
    };
    await picker.setup();
    return { picker, hooks, submits: () => inputs.map(input => input.value) };
}

const at = text => new Date(text);

// A picker wrote its own reading over each value it was given: 02:30 became
// 03:30 in a browser whose clocks skip that hour, and 42.345 seconds 42, or 0
// once the picker was opened. Saving anything else on the form stored that.
test('dates the user leaves alone are sent back as the server wrote them', async () => {
    for (const [config, given] of [
        [{}, ['2026-03-08T02:30:00.000']],
        [{}, ['2026-06-15T10:15:42.345']],
        [{ enableSeconds: true }, ['2026-06-15T10:15:42.345']],
        [{ noCalendar: true }, ['0001-01-01T10:15:42.345']],
        [{ mode: 'range' }, ['2026-03-08T02:30:00.000', '2026-03-08T03:30:00.000']],
        [{ mode: 'multiple' }, ['2026-06-15T10:15:42.345', '2026-06-16T10:15:42.345']],
    ]) {
        const { picker, hooks, submits } = await setupPicker(config, given);
        const dates = given.map(text => picker.parsePickerDate(text));
        hooks.onReady(dates);
        assert.deepEqual(submits(), given, `${JSON.stringify(config)} on load`);

        // Flatpickr reads its time inputs again when it closes: without
        // seconds, unless it shows them.
        if (!config.enableSeconds) dates.forEach(date => date.setSeconds(0, 0));
        picker.updateHiddenInputs(dates);
        assert.deepEqual(submits(), given, `${JSON.stringify(config)} after closing`);
    }
});

test('a date the user changes is sent as the picker shows it', async () => {
    const { hooks, submits } = await setupPicker({ mode: 'multiple' }, ['2026-03-08T02:30:00.000', '2026-06-15T10:15:42.345']);
    const skipped = at('2026-03-08T03:30:00');

    hooks.onChange([skipped, at('2026-06-15T10:16:00')]);
    assert.deepEqual(submits(), ['2026-03-08T02:30:00.000', '2026-06-15T10:16:00.000']);

    // Back to the minute it started on: picked now, not left alone.
    hooks.onChange([skipped, at('2026-06-15T10:15:00')]);
    assert.deepEqual(submits(), ['2026-03-08T02:30:00.000', '2026-06-15T10:15:00.000']);
});

test('a refresh brings the server\'s new values', async () => {
    const { picker, submits } = await setupPicker({}, '2026-06-15T10:15:42.345');
    picker.syncReadOnlyLock = () => {};

    picker.applyServerState(JSON.stringify({ locale: 'en', enableTime: true }), JSON.stringify('2026-06-15T10:15:07.890'), undefined);
    assert.deepEqual(submits(), ['2026-06-15T10:15:07.890']);
});
