import test from 'node:test';
import assert from 'node:assert/strict';

import {
    beginFormStateUpload,
    buildFormMeta,
    caretAfterChange,
    controlStateKey,
    createFormStateCoordinator,
    hasPendingLocalEdit,
    lockedValues,
    pendingRowOrder,
    queueFormStateCommand,
    registerFormStateCoordinator,
    snapshotFormState,
    snapshotsEqual,
} from '../../static/js/components/form_state.js';

function formWith(...controls) {
    return {
        elements: controls,
        dataset: { iridiumStateRevision: '7' },
        querySelectorAll(selector) {
            if (selector !== 'input[name]') return [];
            return controls.filter(control => String(control.tagName).toLowerCase() === 'input');
        },
    };
}

function input(name, value, extra = {}) {
    return { name, value, tagName: 'INPUT', type: 'text', disabled: false, dataset: {}, ...extra };
}

test('form metadata carries intent without duplicating submitted values', () => {
    const name = input('Name', 'new name');
    const age = input('Age', '42');
    const form = formWith(name, age);

    const meta = buildFormMeta(form, ['Name'], [
        { type: 'remove', path: 'Items', item_id: 'item-a' },
    ]);

    assert.equal(meta.version, 1);
    assert.deepEqual(meta.touched, ['Name']);
    assert.deepEqual(meta.commands, [{ type: 'remove', path: 'Items', item_id: 'item-a' }]);
    assert.equal('changes' in meta, false);
    assert.equal('base_revision' in meta, false);
    assert.equal('request_id' in meta, false);
});

test('complete request serialization preserves repeated values and omits empty repeated controls', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const tags = {
        name: 'Tags', tagName: 'SELECT', type: 'select', multiple: true,
        selectedOptions: [{ value: 'one' }, { value: 'two' }], disabled: false,
    };
    const empty = input('Tags', '', { dataset: { iridiumMultiple: 'true' } });
    const form = formWith(state, tags, empty);
    const coordinator = createFormStateCoordinator(form);
    const body = new FormData();

    coordinator.prepareRequest(body);

    assert.deepEqual(body.getAll('Tags'), ['one', 'two']);
    assert.equal(body.get('_iridium_delta'), null);
    assert.equal(JSON.parse(body.get('_iridium_meta')).version, 1);
    coordinator.destroy();
});

// An upload field the user emptied must send its clear: an omitted upload
// field keeps its stored files.
test('an empty repeated control marked as a clear is sent', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const logo = input('Logo', '', { type: 'hidden', dataset: { iridiumMultiple: 'true', iridiumClear: 'true' } });
    const tags = input('Tags', '', { type: 'hidden', dataset: { iridiumMultiple: 'true' } });
    const form = formWith(state, logo, tags);
    const coordinator = createFormStateCoordinator(form);
    const body = new FormData();

    coordinator.prepareRequest(body);

    assert.deepEqual(body.getAll('Logo'), ['']);
    assert.deepEqual(body.getAll('Tags'), []);
    assert.deepEqual([...snapshotFormState(form)].filter(([name]) => name !== '_iridium_state'), [['Logo', []], ['Tags', []]]);
    coordinator.destroy();
});

// An uploader writes one input per file; a refused upload's is empty and,
// sent as a value, cleared the stored file on save.
test('an empty input in a repeated-values group is not sent', () => {
    const group = { name: 'group' };
    const inGroup = selector => (selector === '[data-iridium-multiple-values]' ? group : null);
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const refused = input('Logo', '', { type: 'hidden', closest: inGroup });
    const stored = input('Documents', 'stored-id', { type: 'hidden', closest: inGroup });
    const name = input('Name', '');
    const form = formWith(state, refused, stored, name);
    const coordinator = createFormStateCoordinator(form);
    const body = new FormData();

    coordinator.prepareRequest(body);

    assert.deepEqual(body.getAll('Logo'), []);
    assert.deepEqual(body.getAll('Documents'), ['stored-id']);
    assert.deepEqual(body.getAll('Name'), ['']);
    coordinator.destroy();
});

test('state carrier hydrates a blank hidden state input before a request', () => {
    const state = input('_iridium_state', '', { type: 'hidden' });
    const name = input('Name', 'value');
    const carrier = { dataset: { iridiumStateFeid: 'form-1', iridiumStateToken: 'carrier-token' } };
    const form = formWith(state, name);
    form.id = 'form-1';
    const previousDocument = globalThis.document;
    globalThis.document = { querySelectorAll: () => [carrier] };
    const coordinator = createFormStateCoordinator(form);
    const body = new FormData();

    try {
        coordinator.prepareRequest(body);

        assert.equal(state.value, 'carrier-token');
        assert.equal(body.get('_iridium_state'), 'carrier-token');
    } finally {
        coordinator.destroy();
        if (previousDocument === undefined) delete globalThis.document;
        else globalThis.document = previousDocument;
    }
});

test('complete request serialization represents an empty multiselect as no values', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const tags = {
        name: 'Tags', tagName: 'SELECT', type: 'select', multiple: true,
        selectedOptions: [], disabled: false,
    };
    const form = formWith(state, tags);
    const coordinator = createFormStateCoordinator(form);
    const body = new FormData();

    coordinator.prepareRequest(body);

    assert.deepEqual(body.getAll('Tags'), []);
    assert.equal(body.get('_iridium_delta'), null);
    coordinator.destroy();
});

test('coordinator installs a response checkpoint while preserving newer local edits', () => {
    const state = input('_iridium_state', 'old-token', { type: 'hidden' });
    const name = input('Name', 'newer local edit');
    const form = formWith(state, name);
    const coordinator = createFormStateCoordinator(form);
    coordinator.acceptedSnapshot = new Map([['Name', ['old name']]]);
    const body = new FormData();

    coordinator.prepareRequest(body);
    assert.equal(body.get('_iridium_state'), 'old-token');
    assert.equal(body.get('Name'), 'newer local edit');
    assert.equal(body.get('_iridium_delta'), null);
    assert.deepEqual(JSON.parse(body.get('_iridium_meta')), {
        version: 1,
        touched: [],
        commands: [],
    });

    assert.equal(snapshotsEqual(snapshotFormState(form), coordinator.acceptedSnapshot), false);
    coordinator.destroy();
    assert.equal(form.__iridiumFormStateCoordinator, undefined);
});

test('coordinator captures the first edit against the hydrated baseline', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const name = input('Name', 'original');
    const form = formWith(state, name);
    const coordinator = createFormStateCoordinator(form);

    name.value = 'edited';
    const body = new FormData();
    coordinator.prepareRequest(body, { sourceElement: form, sourceEvent: { type: 'submit' }, request: { body } });

    assert.equal(body.get('Name'), 'edited');
    assert.equal(body.get('_iridium_delta'), null);
});

test('a server-rendered replacement draft resets a reused form coordinator', () => {
    const state = input('_iridium_state', 'old-token', { type: 'hidden' });
    const name = input('Name', 'old draft value');
    const form = formWith(state, name);
    form.dataset.iridiumStateDraft = 'old-draft';
    form.__iridiumFormStateCommands = [{ type: 'remove', path: 'Items', item_id: 'item-c' }];
    form.__iridiumFormStateRecovery = { snapshot: new Map([['Name', ['stale edit']]]) };
    const coordinator = createFormStateCoordinator(form);

    state.value = 'new-token';
    name.value = 'new draft value';
    form.dataset.iridiumStateRevision = '2';
    form.dataset.iridiumStateDraft = 'new-draft';
    form.dataset.iridiumStateDirty = 'false';

    const rehydrated = createFormStateCoordinator(form);

    assert.equal(rehydrated, coordinator);
    assert.equal(coordinator.acceptedRevision, 2);
    assert.equal(coordinator.draftID, 'new-draft');
    assert.deepEqual(coordinator.acceptedSnapshot.get('Name'), ['new draft value']);
    assert.equal(form.__iridiumFormStateCommands, undefined);
    assert.equal(form.__iridiumFormStateRecovery, undefined);
    assert.equal(coordinator.touchedStable.size, 0);
    coordinator.destroy();
});

test('failed requests preserve edits for a later recovery pass', () => {    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const name = input('Name', 'original');
    const form = formWith(state, name);
    const coordinator = createFormStateCoordinator(form);
    const body = new FormData();
    const request = coordinator.prepareRequest(body, null, 'submit');
    name.value = 'edited while the request was in flight';
    const recoveryEvents = [];
    form.dispatchEvent = event => recoveryEvents.push(event);

    coordinator.finishFailure(request, 'request failed');

    assert.deepEqual(form.__iridiumFormStateRecovery.snapshot.get('Name'), [
        'edited while the request was in flight',
    ]);
    assert.equal(form.dataset.iridiumStateRecovery, 'true');
    assert.equal(recoveryEvents[0]?.type, 'iridium:form-state-recovery-required');
    name.value = '';
    assert.equal(coordinator.recoverPendingState(), true);
    assert.equal(name.value, 'edited while the request was in flight');
    assert.equal(form.__iridiumFormStateRecovery, undefined);
});

test('accepted server values survive morphing while newer edits remain local', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const name = input('Name', 'submitted value');
    const form = formWith(state, name);
    const coordinator = createFormStateCoordinator(form);
    const request = coordinator.prepareRequest(new FormData(), null, 'live');

    request.accepted = { snapshot: new Map([['Name', ['server value']]]) };
    request.pendingSnapshot = new Map([['Name', ['local edit']]]);
    name.value = '';
    coordinator.finishAccepted(request, { target: form }, false);

    assert.equal(name.value, 'local edit');
    coordinator.destroy();
});

// The edit was put back into the field and sent with the next request, which
// the server refused, like every request after it.
test('an edit to a field the response locked gives way to the response', () => {
    const inReadOnlyField = { closest: selector => (selector.includes('[data-readonly]') ? {} : null) };
    const inDisabledFieldset = { matches: selector => selector === ':disabled' };
    const rendered = ({ name, on, shape, size, day }) => [
        input('_iridium_state', 'token', { type: 'hidden' }),
        input('Name', name, { readOnly: true }),
        input('On', 'true', { type: 'checkbox', checked: on, disabled: true }),
        input('On', String(on), { type: 'hidden', ...inReadOnlyField }),
        input('Shape', 'round', { type: 'radio', checked: shape === 'round', ...inDisabledFieldset }),
        input('Shape', 'square', { type: 'radio', checked: shape === 'square', ...inDisabledFieldset }),
        {
            name: 'Size', tagName: 'SELECT', type: 'select-one', disabled: true, dataset: {},
            options: ['small', 'large'].map(value => ({ value, selected: value === size })),
        },
        input('Day', day, { type: 'hidden', ...inReadOnlyField }),
        input('Free', 'typed', {}),
    ];
    const controls = rendered({ name: 'typed', on: true, shape: 'square', size: 'large', day: '2020-03-06' });
    const form = formWith(...controls);
    const coordinator = createFormStateCoordinator(form);
    const request = coordinator.prepareRequest(new FormData(), null, 'live');
    const response = formWith(...rendered({ name: 'stored', on: false, shape: 'round', size: 'small', day: '2020-03-05' }));

    request.accepted = { snapshot: snapshotFormState(response), locked: lockedValues(response) };
    request.pendingSnapshot = new Map([
        ['Name', ['typed']], ['On', ['true']], ['Shape', ['square']], ['Size', ['large']], ['Day', ['2020-03-06']],
        ['Free', ['typed later']],
    ]);
    coordinator.finishAccepted(request, { target: form }, true);

    const [, name, checkbox, hidden, round, square, size, day, free] = controls;
    assert.equal(name.value, 'stored');
    assert.equal(checkbox.checked, false);
    assert.equal(hidden.value, 'false');
    assert.deepEqual([round.checked, square.checked], [true, false]);
    assert.deepEqual(size.options.map(option => option.selected), [true, false]);
    assert.equal(day.value, '2020-03-05');
    assert.equal(free.value, 'typed later', 'an edit to a field that is still open stays');
    assert.deepEqual([...coordinator.settledRestoration.pending.keys()], ['Free']);
    coordinator.destroy();
});

test('controls the server would refuse are not sent', () => {
    const form = formWith(
        input('_iridium_state', 'token', { type: 'hidden' }),
        // A radio option is disabled by its fieldset.
        input('Shape', 'round', { type: 'radio', checked: true, matches: selector => selector === ':disabled' }),
        // The server renders no password, so a typed one differs from it.
        input('Password', 's3cret', { type: 'password', readOnly: true, dataset: { iridiumUnretained: '' } }),
        input('Name', 'stored', { readOnly: true }),
    );
    const coordinator = createFormStateCoordinator(form);
    const body = new FormData();
    coordinator.prepareRequest(body, null, 'live');

    assert.equal(body.get('Shape'), null);
    assert.equal(body.get('Password'), null);
    assert.equal(body.get('Name'), 'stored');
    coordinator.destroy();
});

// A text box that moves its caret to the end when its value changes, as
// browsers do.
function typedInput(name, value, caret) {
    let current = value;
    const box = input(name, value, { selectionStart: caret, selectionEnd: caret, selectionDirection: 'none' });
    Object.defineProperty(box, 'value', {
        get: () => current,
        set: next => {
            next = String(next);
            if (next === current) return;
            current = next;
            box.selectionStart = next.length;
            box.selectionEnd = next.length;
        },
    });
    box.setSelectionRange = (start, end) => {
        box.selectionStart = start;
        box.selectionEnd = end;
    };
    return box;
}

function withActiveElement(element, run) {
    const previousDocument = globalThis.document;
    globalThis.document = { activeElement: element };
    try {
        run();
    } finally {
        if (previousDocument === undefined) delete globalThis.document;
        else globalThis.document = previousDocument;
    }
}

test('a server value written into the field being typed in keeps its caret', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const plate = typedInput('Plate', 'ABc 123', 3);
    const form = formWith(state, plate);
    withActiveElement(plate, () => {
        const coordinator = createFormStateCoordinator(form);
        const request = coordinator.prepareRequest(new FormData(), null, 'live');
        request.accepted = { snapshot: new Map([['Plate', ['ABC 123']]]) };
        request.pendingSnapshot = new Map();
        coordinator.finishAccepted(request, { target: form }, false);

        assert.equal(plate.value, 'ABC 123');
        assert.deepEqual([plate.selectionStart, plate.selectionEnd], [3, 3]);
        coordinator.destroy();
    });
});

test('a newer edit put back over the server value keeps its caret', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const plate = typedInput('Plate', 'ABcd 123', 4);
    const form = formWith(state, plate);
    withActiveElement(plate, () => {
        const coordinator = createFormStateCoordinator(form);
        const request = coordinator.prepareRequest(new FormData(), null, 'live');
        request.accepted = { snapshot: new Map([['Plate', ['ABC 123']]]) };
        request.pendingSnapshot = new Map([['Plate', ['ABcd 123']]]);
        coordinator.finishAccepted(request, { target: form }, false);

        assert.equal(plate.value, 'ABcd 123');
        assert.deepEqual([plate.selectionStart, plate.selectionEnd], [4, 4]);
        coordinator.destroy();
    });
});

// The server keeps a text input's value without the spaces around it. Its
// answer to "Ada " took the space from the box, and "Lovelace" then made
// "AdaLovelace".
test('the space after a word stays in the box being typed in', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const name = typedInput('Name', 'Ada ', 4);
    const form = formWith(state, name);
    const answered = () => {
        const coordinator = createFormStateCoordinator(form);
        const request = coordinator.prepareRequest(new FormData(), null, 'live');
        request.accepted = { snapshot: new Map([['Name', ['Ada']]]) };
        request.pendingSnapshot = new Map();
        coordinator.finishAccepted(request, { target: form }, true);
        coordinator.restoreAfterSettle();
        coordinator.destroy();
    };

    withActiveElement(name, answered);
    assert.equal(name.value, 'Ada ');
    assert.deepEqual([name.selectionStart, name.selectionEnd], [4, 4]);

    withActiveElement(null, answered);
    assert.equal(name.value, 'Ada', 'a box left alone shows what is saved');
});

// The server holds a whole number as its digits. Its answer to "1e1" put "10"
// in the box, and the 2 of "1e12" then made "102".
test('a number stays as it was typed in the box being typed in', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const quantity = input('Quantity', '1e1', { type: 'number' });
    const form = formWith(state, quantity);
    const answered = value => {
        const coordinator = createFormStateCoordinator(form);
        const request = coordinator.prepareRequest(new FormData(), null, 'live');
        request.accepted = { snapshot: new Map([['Quantity', [value]]]) };
        request.pendingSnapshot = new Map();
        coordinator.finishAccepted(request, { target: form }, true);
        coordinator.restoreAfterSettle();
        coordinator.destroy();
    };

    withActiveElement(quantity, () => answered('10'));
    assert.equal(quantity.value, '1e1');

    withActiveElement(null, () => answered('10'));
    assert.equal(quantity.value, '10', 'a box left alone shows what is saved');

    withActiveElement(quantity, () => answered('12'));
    assert.equal(quantity.value, '12', 'another number replaces the one typed');
});

test('a caret follows the text around it when a value is rewritten', () => {
    // Upper case in the middle: the text after the caret is unchanged.
    assert.equal(caretAfterChange('ABc 123', 'ABC 123', 3), 3);
    // Formatting a phone number typed to the end keeps the caret at the end.
    assert.equal(caretAfterChange('5551234567', '(555) 123-4567', 10), 14);
    // Before the first change, the offset holds.
    assert.equal(caretAfterChange('hello world', 'hello-world', 2), 2);
    // Inside the changed text, the caret goes after it.
    assert.equal(caretAfterChange('My New  Page!!', 'my-new-page', 5), 11);
    assert.equal(caretAfterChange('same', 'same', 2), 2);
});

test('accepted server values restore when no newer edit exists', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const name = input('Name', 'submitted value');
    const form = formWith(state, name);
    const coordinator = createFormStateCoordinator(form);
    const request = coordinator.prepareRequest(new FormData(), null, 'live');

    request.accepted = { snapshot: new Map([['Name', ['server value']]]) };
    request.pendingSnapshot = new Map();
    name.value = '';
    coordinator.finishAccepted(request, { target: form }, false);

    assert.equal(name.value, 'server value');
    coordinator.destroy();
});

test('accepted repeater commands clear equivalent commands recreated by a morph', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const name = input('Name', 'submitted value');
    const form = formWith(state, name);
    const coordinator = createFormStateCoordinator(form);
    form.__iridiumFormStateCommands = [{ type: 'remove', path: 'Items', item_id: 'item-a' }];
    const request = coordinator.prepareRequest(new FormData(), null, 'live');
    form.__iridiumFormStateCommands = [{ type: 'remove', path: 'Items', item_id: 'item-a' }];
    request.accepted = { snapshot: new Map([['Name', ['server value']]]) };
    request.pendingSnapshot = new Map();

    coordinator.finishAccepted(request, { target: form }, false);

    assert.equal(form.__iridiumFormStateCommands, undefined);
    coordinator.destroy();
});

test('claimed repeater commands do not survive an accepted response', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const name = input('Name', 'submitted value');
    const form = formWith(state, name);
    const coordinator = createFormStateCoordinator(form);
    form.__iridiumFormStateCommands = [{ type: 'remove', path: 'Items', item_id: 'item-a' }];
    const ctx = {
        sourceElement: form,
        sourceEvent: { type: 'change' },
        request: { body: new FormData(), method: 'POST' },
        target: form,
    };
    coordinator.onBeforeRequest({ detail: { ctx } });
    const request = coordinator.requests.get(ctx);
    assert.equal(form.__iridiumFormStateCommands, undefined);

    form.__iridiumFormStateCommands = [{ type: 'add', path: 'Items' }];
    request.accepted = { snapshot: new Map([['Name', ['server value']]]) };
    request.pendingSnapshot = new Map();
    coordinator.finishAccepted(request, { target: form }, false);

    assert.deepEqual(form.__iridiumFormStateCommands, [{ type: 'add', path: 'Items' }]);
    coordinator.destroy();
});

test('accepted server values survive the final Alpine settle pass', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const name = input('Name', 'submitted value');
    const form = formWith(state, name);
    const coordinator = createFormStateCoordinator(form);
    const request = coordinator.prepareRequest(new FormData(), null, 'live');

    request.accepted = { snapshot: new Map([['Name', ['server value']]]) };
    request.pendingSnapshot = new Map();
    coordinator.finishAccepted(request, { target: form }, true);
    name.value = '';
    coordinator.restoreAfterSettle();

    assert.equal(name.value, 'server value');
    coordinator.destroy();
});

test('a confirmed submit clears the warning after the saved values settle', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const name = input('Name', 'edited');
    const form = formWith(state, name);
    const events = [];
    form.dispatchEvent = event => events.push(event.type);
    const coordinator = createFormStateCoordinator(form);
    const request = coordinator.prepareRequest(new FormData(), null, 'submit');
    request.accepted = { dirty: false, snapshot: new Map([['Name', ['saved']]]) };
    request.pendingSnapshot = new Map();

    coordinator.finishAccepted(request, { target: form }, true);
    coordinator.restoreAfterSettle();

    assert.equal(name.value, 'saved');
    assert.deepEqual(events, ['iridium:form-saved']);
    coordinator.destroy();
});

test('a rejected or newly edited submit keeps the warning', () => {
    for (const { dirty, pending } of [
        { dirty: true, pending: new Map() },
        { dirty: false, pending: new Map([['Name', ['newer edit']]]) },
    ]) {
        const state = input('_iridium_state', 'token', { type: 'hidden' });
        const name = input('Name', 'edited');
        const form = formWith(state, name);
        const events = [];
        form.dispatchEvent = event => events.push(event.type);
        const coordinator = createFormStateCoordinator(form);
        const request = coordinator.prepareRequest(new FormData(), null, 'submit');
        request.accepted = { dirty, snapshot: new Map([['Name', ['saved']]]) };
        request.pendingSnapshot = pending;

        coordinator.finishAccepted(request, { target: form }, true);
        coordinator.restoreAfterSettle();

        assert.equal(events.includes('iridium:form-saved'), false);
        coordinator.destroy();
    }
});

test('settle restoration does not overwrite an edit made after the swap', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const name = input('Name', 'submitted value');
    const form = formWith(state, name);
    const coordinator = createFormStateCoordinator(form);
    const request = coordinator.prepareRequest(new FormData(), null, 'live');

    request.accepted = { snapshot: new Map([['Name', ['server value']]]) };
    request.pendingSnapshot = new Map();
    coordinator.finishAccepted(request, { target: form }, true);
    name.value = 'newer local edit';
    coordinator.noteLocalEdit({ target: name, type: 'input' });
    coordinator.restoreAfterSettle();

    assert.equal(name.value, 'newer local edit');
    coordinator.destroy();
});

test('repeated custom multiselect controls preserve every selected key', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const first = input('Tags', '', { dataset: { iridiumMultiple: 'true' } });
    const second = input('Tags', 'one', { dataset: { iridiumMultiple: 'true' } });
    const third = input('Tags', 'two', { dataset: { iridiumMultiple: 'true' } });
    const form = formWith(state, first, second, third);

    assert.deepEqual(snapshotFormState(form).get('Tags'), ['one', 'two']);
    const coordinator = createFormStateCoordinator(form);
    const body = new FormData();
    coordinator.prepareRequest(body);
    assert.deepEqual(body.getAll('Tags'), ['one', 'two']);
    assert.equal(body.get('_iridium_delta'), null);
    coordinator.destroy();
});

test('repeated hidden inputs use the rendered boolean data attribute', () => {
    const first = input('Tags', 'one', {
        dataset: { iridiumMultiple: '' },
        hasAttribute: name => name === 'data-iridium-multiple',
    });
    const second = input('Tags', 'two', {
        dataset: { iridiumMultiple: '' },
        hasAttribute: name => name === 'data-iridium-multiple',
    });
    const form = formWith(first, second);

    assert.deepEqual(snapshotFormState(form).get('Tags'), ['one', 'two']);
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    form.elements.unshift(state);
    const coordinator = createFormStateCoordinator(form);
    const body = new FormData();
    coordinator.prepareRequest(body);
    assert.deepEqual(body.getAll('Tags'), ['one', 'two']);
    assert.equal(body.get('_iridium_delta'), null);
    coordinator.destroy();
});

test('recovery keeps a repeated field intact until all hidden controls are available', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const first = input('Tags', 'one', {
        dataset: { iridiumMultiple: '' },
        hasAttribute: name => name === 'data-iridium-multiple',
    });
    const form = formWith(state, first);
    const coordinator = createFormStateCoordinator(form);
    form.__iridiumFormStateRecovery = {
        snapshot: new Map([['Tags', ['one', 'two']]]),
        requestID: 'recovery-1',
    };

    assert.equal(coordinator.recoverPendingState(), false);
    assert.deepEqual(form.__iridiumFormStateRecovery.snapshot.get('Tags'), ['one', 'two']);

    const second = input('Tags', 'two', {
        dataset: { iridiumMultiple: '' },
        hasAttribute: name => name === 'data-iridium-multiple',
    });
    form.elements.push(second);
    assert.equal(coordinator.recoverPendingState(), true);
    assert.equal(form.__iridiumFormStateRecovery, undefined);
    assert.equal(first.value, 'one');
    assert.equal(second.value, 'two');
});

test('repeater snapshots keep the same identity when an item receives a new numeric index', () => {
    const card = { dataset: { repeaterItemId: 'item-b' } };
    const repeater = { dataset: { repeaterName: 'Items' } };
    card.closest = selector => selector === '[data-field-repeater]' ? repeater : null;
    const name = input('Items[1].Name', 'B', { dataset: { name: 'Items[1].Name' } });
    name.closest = selector => selector === '[data-repeater-card]' ? card : null;
    const form = formWith(name);

    const before = controlStateKey(form, name);
    name.name = 'Items[0].Name';
    name.dataset.name = 'Items[0].Name';
    const after = controlStateKey(form, name);

    assert.equal(before, 'Items::item-b::.Name');
    assert.equal(after, before);
    assert.deepEqual(buildFormMeta(form, [before]).touched, ['Items[0].Name']);
});

test('a vanished live source never falls back to the form save route', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const name = input('Name', 'value');
    const form = formWith(state, name);
    form.getAttribute = name => name === 'hx-post' ? '/save' : null;
    const coordinator = createFormStateCoordinator(form);
    const source = { isConnected: false, getAttribute: () => '/live' };
    let ajaxCalls = 0;
    const previousHtmx = globalThis.htmx;
    const previousCustomEvent = globalThis.CustomEvent;
    globalThis.htmx = { ajax: () => { ajaxCalls += 1; return Promise.resolve(); } };
    globalThis.CustomEvent ||= class CustomEvent {
        constructor(type, options) { this.type = type; this.detail = options?.detail; }
    };
    const recoveries = [];
    form.dispatchEvent = event => recoveries.push(event);

    coordinator.dispatchIntent({ kind: 'live', eventType: 'change', source, field: 'Name' });

    assert.equal(ajaxCalls, 0);
    assert.equal(recoveries[0]?.type, 'iridium:form-state-recovery-required');
    globalThis.htmx = previousHtmx;
    if (previousCustomEvent === undefined) delete globalThis.CustomEvent;
    else globalThis.CustomEvent = previousCustomEvent;
});

test('direct submit waits for an in-flight upload before dispatching', async () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const name = input('Name', 'value');
    const form = formWith(state, name);
    form.getAttribute = name => name === 'hx-post' ? '/save' : null;
    const coordinator = createFormStateCoordinator(form);
    const release = beginFormStateUpload(form);
    const body = new FormData();
    const event = {
        detail: {
            ctx: {
                sourceElement: form,
                sourceEvent: { type: 'submit' },
                request: { body, method: 'POST' },
                target: form,
            },
        },
        preventDefault() { this.prevented = true; },
    };
    let calls = 0;
    const previousHtmx = globalThis.htmx;
    globalThis.htmx = { ajax: () => { calls += 1; return Promise.resolve(); } };

    coordinator.onConfigRequest(event);
    assert.equal(event.prevented, true);
    assert.equal(calls, 0);
    release();
    await new Promise(resolve => setImmediate(resolve));
    assert.equal(calls, 1);
    globalThis.htmx = previousHtmx;
});

// A picked file is held as an upload until FilePond lists it, which holds
// it in turn: a submit that waited for the first went without the file.
test('a waiting submit also waits for an upload begun while it waits', async () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const form = formWith(state, input('Name', 'value'));
    form.getAttribute = name => name === 'hx-post' ? '/save' : null;
    const coordinator = createFormStateCoordinator(form);
    const picked = beginFormStateUpload(form);
    const event = {
        detail: {
            ctx: {
                sourceElement: form,
                sourceEvent: { type: 'submit' },
                request: { body: new FormData(), method: 'POST' },
                target: form,
            },
        },
        preventDefault() { this.prevented = true; },
    };
    let calls = 0;
    const previousHtmx = globalThis.htmx;
    globalThis.htmx = { ajax: () => { calls += 1; return Promise.resolve(); } };
    try {
        coordinator.onConfigRequest(event);
        const listed = beginFormStateUpload(form);
        picked();
        await new Promise(resolve => setImmediate(resolve));
        assert.equal(calls, 0);
        listed();
        await new Promise(resolve => setImmediate(resolve));
        assert.equal(calls, 1);
    } finally {
        globalThis.htmx = previousHtmx;
        coordinator.destroy();
    }
});

// Each press of Submit while a save waited was a save of its own, sent once
// the first one was over.
test('pressing Submit again while a save waits for uploads asks for no other save', async () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const form = formWith(state, input('Name', 'value'));
    form.getAttribute = name => name === 'hx-post' ? '/save' : null;
    const waits = [];
    form.dispatchEvent = event => {
        if (event.type === 'iridium:form-uploads-wait') waits.push(Boolean(form.__iridiumUploadsWaitSince));
    };
    const coordinator = createFormStateCoordinator(form);
    const release = beginFormStateUpload(form);
    const submit = () => ({
        detail: {
            ctx: {
                sourceElement: form,
                sourceEvent: { type: 'submit' },
                request: { body: new FormData(), method: 'POST' },
                target: form,
            },
        },
        preventDefault() { this.prevented = true; },
    });
    let saves = 0;
    const previousHtmx = globalThis.htmx;
    globalThis.htmx = {
        ajax: async () => {
            saves += 1;
            const request = submit();
            coordinator.onBeforeRequest(request);
            coordinator.onFinallyRequest(request);
        },
    };
    try {
        const [first, second] = [submit(), submit()];
        coordinator.onConfigRequest(first);
        coordinator.onConfigRequest(second);
        assert.deepEqual([first.prevented, second.prevented, saves], [true, true, 0]);
        assert.deepEqual(waits, [true]);

        release();
        await new Promise(resolve => setImmediate(resolve));
        assert.equal(saves, 1);
        assert.deepEqual(waits, [true, false]);
    } finally {
        globalThis.htmx = previousHtmx;
        coordinator.destroy();
    }
});

test('repeater structural triggers never enter the complete submission', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const trigger = input('Items', '', { type: 'hidden', dataset: { iridiumStructuralTrigger: 'repeater' } });
    const name = input('Items[0].Name', 'value');
    const form = formWith(state, trigger, name);
    const coordinator = createFormStateCoordinator(form);
    const body = new FormData();

    coordinator.prepareRequest(body);

    assert.equal(body.get('Items'), null);
    assert.equal(body.get('Items[0].Name'), 'value');
    assert.equal(snapshotFormState(form).has('Items'), false);
    coordinator.destroy();
});

test('a queued edit is dispatched after the in-flight request fails', async () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const name = input('Name', 'original');
    const form = formWith(state, name);
    const coordinator = createFormStateCoordinator(form);
    const body = new FormData();
    const request = coordinator.prepareRequest(body, null, 'live');
    const intent = { kind: 'live', eventType: 'change', source: name, field: 'Name' };
    coordinator.queueIntent(intent);
    const dispatched = [];
    coordinator.dispatchIntent = captured => dispatched.push(captured);

    coordinator.finishFailure(request, 'request failed');
    await new Promise(resolve => queueMicrotask(resolve));

    assert.deepEqual(dispatched, [intent]);
    assert.equal(coordinator.pendingIntent, null);
});

test('a submit registers the request and carries the checkpoint metadata', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const name = input('Name', 'value');
    const form = formWith(state, name);
    form.getAttribute = attribute => attribute === 'hx-post' ? '/save' : null;
    const coordinator = createFormStateCoordinator(form);
    const event = requestEvent({
        sourceElement: form,
        sourceEvent: { type: 'submit' },
        request: { body: new FormData(), method: 'POST', headers: {} },
        target: form,
    });

    coordinator.onConfigRequest(event);
    coordinator.onBeforeRequest(event);

    assert.equal(event.defaultPrevented, false);
    assert.equal(coordinator.active?.kind, 'submit');
    assert.notEqual(event.detail.ctx.request.body.get('_iridium_meta'), null);
    coordinator.destroy();
});

function requestEvent(ctx) {
    return {
        detail: { ctx },
        defaultPrevented: false,
        preventDefault() { this.defaultPrevented = true; },
    };
}

function liveContext(source, form) {
    return {
        sourceElement: source,
        sourceEvent: { type: 'change' },
        request: { body: new FormData(), method: 'POST', headers: {} },
        target: form,
    };
}

test('a request is only registered once HTMX admits it', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const toggle = input('Featured', 'true', { type: 'checkbox', checked: true, dataset: { iridiumLiveField: 'Featured' } });
    const form = formWith(state, toggle);
    const coordinator = createFormStateCoordinator(form);

    // HTMX can drop a request after config:request (for example when the
    // source element's own queue is busy). That request never reaches
    // before:request, so it must not leave the form marked as busy.
    const dropped = liveContext(toggle, form);
    coordinator.onConfigRequest(requestEvent(dropped));
    assert.equal(coordinator.active, null);

    const admitted = liveContext(toggle, form);
    const event = requestEvent(admitted);
    coordinator.onConfigRequest(event);
    coordinator.onBeforeRequest(event);
    assert.equal(event.defaultPrevented, false);
    assert.equal(coordinator.active, coordinator.requests.get(admitted));
    coordinator.destroy();
});

test('a second request for a busy form is held until the first finishes', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const toggle = input('Featured', 'true', { type: 'checkbox', checked: true, dataset: { iridiumLiveField: 'Featured' } });
    const other = input('Region', 'Kamloops', { dataset: { iridiumLiveField: 'Region' } });
    const form = formWith(state, toggle, other);
    const coordinator = createFormStateCoordinator(form);
    coordinator.onBeforeRequest(requestEvent(liveContext(toggle, form)));

    const second = requestEvent(liveContext(other, form));
    coordinator.onConfigRequest(second);
    assert.equal(second.defaultPrevented, true);
    assert.equal(coordinator.pendingIntent?.source, other);

    // A request that reached before:request another way is held as well.
    const late = requestEvent(liveContext(other, form));
    coordinator.onBeforeRequest(late);
    assert.equal(late.defaultPrevented, true);
    coordinator.destroy();
});

test('an edit to a plain field during a live request does not queue a request', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const toggle = input('Featured', 'true', { type: 'checkbox', checked: true, dataset: { iridiumLiveField: 'Featured' } });
    const name = input('Name', 'original');
    const form = formWith(state, toggle, name);
    const coordinator = createFormStateCoordinator(form);
    coordinator.onBeforeRequest(requestEvent(liveContext(toggle, form)));

    name.value = 'typed during flight';
    coordinator.noteLocalEdit({ target: name, type: 'input' });

    // Replaying the toggle's trigger would ask the server to process a
    // Featured change that never happened, and the server rejects that.
    assert.equal(coordinator.pendingIntent, null);
    assert.equal(coordinator.touchedStable.has('Name'), true);
    coordinator.destroy();
});

test('a queued live request is skipped when nothing is left to send', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const population = input('Population', '5', { dataset: { iridiumLiveField: 'Population' } });
    population.isConnected = true;
    population.getAttribute = name => name === 'hx-post' ? '/live' : null;
    const form = formWith(state, population);
    const coordinator = createFormStateCoordinator(form);
    let ajaxCalls = 0;
    const previousHtmx = globalThis.htmx;
    globalThis.htmx = { ajax: () => { ajaxCalls += 1; return Promise.resolve(); } };
    try {
        coordinator.dispatchIntent({ kind: 'live', eventType: 'change', source: population, field: 'Population' });
        assert.equal(ajaxCalls, 0);

        population.value = '6';
        coordinator.dispatchIntent({ kind: 'live', eventType: 'change', source: population, field: 'Population' });
        assert.equal(ajaxCalls, 1);
    } finally {
        globalThis.htmx = previousHtmx;
        coordinator.destroy();
    }
});

test('components edited during a request are reported as pending', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const region = input('Region', 'Kamloops', { type: 'hidden' });
    const name = input('Name', 'value');
    const form = formWith(state, region, name);
    const coordinator = createFormStateCoordinator(form);
    const component = selectedControls => ({
        closest: selector => selector === 'form' ? form : null,
        querySelectorAll: () => selectedControls,
    });

    assert.equal(hasPendingLocalEdit(component([region])), false);
    coordinator.settledRestoration = {
        accepted: new Map(),
        pending: new Map([['Region', ['Kamloops']]]),
        edited: new Set(),
    };
    assert.equal(hasPendingLocalEdit(component([region])), true);
    assert.equal(hasPendingLocalEdit(component([name])), false);
    coordinator.destroy();
});

function claimCommands(coordinator, form, commands) {
    form.__iridiumFormStateCommands = commands;
    const ctx = {
        sourceElement: form,
        sourceEvent: { type: 'change' },
        request: { body: new FormData(), method: 'POST' },
        target: form,
    };
    coordinator.onBeforeRequest({ detail: { ctx } });
    assert.equal(form.__iridiumFormStateCommands, undefined, 'the request claims the queued commands');
    return ctx;
}

// A structural command the server refused (e.g. removing a row at MinCount, or
// a row another tab already removed) was put back in the queue and re-sent
// with every later request, so each of them failed until the page was
// reloaded. A refusal is final; only transport or server failures retry.
test('structural commands the server refused are not re-sent', () => {
    const form = formWith(input('_iridium_state', 'token', { type: 'hidden' }));
    const coordinator = createFormStateCoordinator(form);

    for (const status of [400, 403, 404, 413, 422]) {
        const ctx = claimCommands(coordinator, form, [{ type: 'remove', path: 'Items', item_id: 'item-a' }]);
        ctx.response = { status };
        coordinator.onAfterRequest({ detail: { ctx } });
        assert.equal(form.__iridiumFormStateCommands, undefined, `status ${status} must drop the refused command`);
    }
    coordinator.destroy();
});

test('structural commands survive failures that may succeed on retry', () => {
    const form = formWith(input('_iridium_state', 'token', { type: 'hidden' }));
    const coordinator = createFormStateCoordinator(form);
    const command = { type: 'remove', path: 'Items', item_id: 'item-a' };

    for (const status of [500, 502, 503, 408, 429]) {
        const ctx = claimCommands(coordinator, form, [command]);
        ctx.response = { status };
        coordinator.onAfterRequest({ detail: { ctx } });
        assert.deepEqual(form.__iridiumFormStateCommands, [command], `status ${status} keeps the command`);
    }

    const ctx = claimCommands(coordinator, form, [command]);
    coordinator.onError({ detail: { ctx } });
    assert.deepEqual(form.__iridiumFormStateCommands, [command], 'a network failure keeps the command');
    coordinator.destroy();
});

// Clicking "Add item" again while the first add was in flight queued a second,
// identical add. Accepting the first response removed the sent commands from
// the queue a second time, which took the new click with them: two clicks
// added one row. Only a repeated remove or reorder, which could no longer
// apply, is dropped.
test('a structural command repeated during a request is still sent', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const name = input('Name', 'value');
    const form = formWith(state, name);
    const coordinator = createFormStateCoordinator(form);
    const add = { type: 'add', path: 'Items' };
    const duplicate = { type: 'duplicate', path: 'Items', item_id: 'item-a' };
    const remove = { type: 'remove', path: 'Items', item_id: 'item-b' };
    const ctx = claimCommands(coordinator, form, [add, duplicate, remove]);
    const request = coordinator.requests.get(ctx);

    form.__iridiumFormStateCommands = [{ ...add }, { ...duplicate }, { ...remove }];
    request.accepted = { snapshot: new Map([['Name', ['value']]]) };
    request.pendingSnapshot = new Map();
    coordinator.finishAccepted(request, { target: form }, false);

    assert.deepEqual(form.__iridiumFormStateCommands, [add, duplicate]);
    coordinator.destroy();
});

// A row moved down, up and down again during the first move's request asks for
// that request's order twice. The one that stays is the last one asked for, not
// the one in between.
test('the last order given to a repeater\'s rows is the one kept', () => {
    const form = formWith(input('_iridium_state', 'token', { type: 'hidden' }));
    const coordinator = createFormStateCoordinator(form);
    form.__iridiumFormStateCoordinator = coordinator;
    const order = (...ids) => ({ type: 'reorder', path: 'Items', order: ids });
    const ctx = claimCommands(coordinator, form, [order('b', 'a', 'c')]);
    const request = coordinator.requests.get(ctx);
    assert.deepEqual(pendingRowOrder(form, 'Items'), ['b', 'a', 'c'], 'an order on its way counts');
    assert.equal(pendingRowOrder(form, 'Others'), null);

    queueFormStateCommand(form, order('a', 'b', 'c'));
    assert.deepEqual(pendingRowOrder(form, 'Items'), ['a', 'b', 'c']);
    queueFormStateCommand(form, order('b', 'a', 'c'));
    assert.deepEqual(form.__iridiumFormStateCommands, [order('b', 'a', 'c')]);

    request.accepted = { snapshot: new Map() };
    request.pendingSnapshot = new Map();
    coordinator.finishAccepted(request, { target: form }, false);
    assert.equal(form.__iridiumFormStateCommands, undefined, 'the rows are in that order already');
    assert.equal(pendingRowOrder(form, 'Items'), null);
    coordinator.destroy();
});

// htmx dispatches on `document` once the morph has detached the request's
// source element. A coordinator listening only on the body never finished
// such a request, so every later request for the form stayed queued.
test('a request whose source was detached still finishes its coordinator', () => {
    const previousDocument = globalThis.document;
    const previousRequestAnimationFrame = globalThis.requestAnimationFrame;
    const documentTarget = new EventTarget();
    const body = new EventTarget();
    documentTarget.body = body;
    globalThis.document = documentTarget;
    globalThis.requestAnimationFrame = () => {};
    try {
        registerFormStateCoordinator();
        const calls = [];
        const ctx = {
            __iridiumFormStateCoordinator: {
                onFinallyRequest: () => calls.push('finally'),
                onAfterSwap: () => calls.push('swap'),
            },
        };
        const htmxEvent = type => Object.assign(new Event(type), { detail: { ctx } });

        documentTarget.dispatchEvent(htmxEvent('htmx:after:swap'));
        documentTarget.dispatchEvent(htmxEvent('htmx:finally:request'));
        assert.deepEqual(calls, ['swap', 'finally']);

        // An attached source still reaches the coordinator through the body.
        body.dispatchEvent(htmxEvent('htmx:finally:request'));
        assert.deepEqual(calls, ['swap', 'finally', 'finally']);
    } finally {
        globalThis.document = previousDocument;
        globalThis.requestAnimationFrame = previousRequestAnimationFrame;
    }
});

// The server never renders a password back, so the response's snapshot held
// it empty and restoring it after a live update wiped what the user typed.
// The server marks such a control, and form state leaves its value to the
// browser while still sending it.
test('a response does not write over a password the server never renders', () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const name = input('Name', 'Edmonton');
    const password = input('Password', 's3cret', { type: 'password', dataset: { iridiumUnretained: '' } });
    const form = formWith(state, name, password);
    const coordinator = createFormStateCoordinator(form);
    const body = new FormData();
    const request = coordinator.prepareRequest(body, null, 'live');
    assert.equal(body.get('Password'), 's3cret');

    const rendered = formWith(
        input('_iridium_state', 'next-token', { type: 'hidden' }),
        input('Name', 'Edmonton'),
        input('Password', '', { type: 'password', dataset: { iridiumUnretained: '' } }),
    );
    request.accepted = { snapshot: snapshotFormState(rendered) };
    request.pendingSnapshot = new Map();
    coordinator.finishAccepted(request, { target: form }, false);

    assert.equal(password.value, 's3cret');
    assert.equal(name.value, 'Edmonton');
    coordinator.destroy();
});

// A save clicked while a live request ran was not marked until that
// request finished and the save was sent.
test('a save queued behind another request marks the form until it is sent', async () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const name = input('Name', 'original');
    const form = formWith(state, name);
    form.getAttribute = attribute => attribute === 'hx-post' ? '/save' : null;
    const coordinator = createFormStateCoordinator(form);
    const live = coordinator.prepareRequest(new FormData(), null, 'live');
    let finishSave;
    const previousHtmx = globalThis.htmx;
    globalThis.htmx = { ajax: () => new Promise(resolve => { finishSave = resolve; }) };

    try {
        coordinator.queueIntent({ kind: 'submit', eventType: 'submit', source: form });
        assert.equal(form.dataset.iridiumStateSubmitQueued, 'true');

        coordinator.finishFailure(live, 'request failed');
        await new Promise(resolve => setImmediate(resolve));
        assert.equal(typeof finishSave, 'function', 'the queued save was sent');
        assert.equal(form.dataset.iridiumStateSubmitQueued, 'true');

        finishSave();
        await new Promise(resolve => setImmediate(resolve));
        assert.equal(form.dataset.iridiumStateSubmitQueued, undefined);
    } finally {
        globalThis.htmx = previousHtmx;
        coordinator.destroy();
    }
});

test('a save waiting for an upload marks the form while it waits', async () => {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const form = formWith(state, input('Name', 'value'));
    form.getAttribute = name => name === 'hx-post' ? '/save' : null;
    const coordinator = createFormStateCoordinator(form);
    const release = beginFormStateUpload(form);
    const event = {
        detail: {
            ctx: {
                sourceElement: form,
                sourceEvent: { type: 'submit' },
                request: { body: new FormData(), method: 'POST' },
                target: form,
            },
        },
        preventDefault() {},
    };
    const previousHtmx = globalThis.htmx;
    globalThis.htmx = { ajax: () => Promise.resolve() };

    try {
        coordinator.onConfigRequest(event);
        await new Promise(resolve => setImmediate(resolve));
        assert.equal(form.dataset.iridiumStateSubmitQueued, 'true');

        release();
        await new Promise(resolve => setImmediate(resolve));
        assert.equal(form.dataset.iridiumStateSubmitQueued, undefined);
    } finally {
        globalThis.htmx = previousHtmx;
        coordinator.destroy();
    }
});

// A form on a page of its own, driven by the events htmx sends. A save is
// answered with `draft`; swapIn morphs the form into that draft's, which
// changes the markup (the defaults) and leaves what the user typed.
function formPage(t, ...controls) {
    const state = input('_iridium_state', 'token', { type: 'hidden' });
    const form = formWith(state, ...controls);
    const events = [];
    Object.assign(form, { tagName: 'FORM', id: 'city-form', dispatchEvent: event => events.push(event.type) });
    form.dataset.iridiumStateDraft = 'first-draft';

    const { document: previousDocument, requestAnimationFrame: previousFrame, DOMParser: previousParser } = globalThis;
    t.after(() => Object.assign(globalThis, {
        document: previousDocument, requestAnimationFrame: previousFrame, DOMParser: previousParser,
    }));
    const body = new EventTarget();
    globalThis.document = Object.assign(new EventTarget(), {
        body,
        querySelectorAll: selector => (selector === 'form' ? [form] : []),
    });
    globalThis.requestAnimationFrame = () => {};
    registerFormStateCoordinator();
    const dispatch = (type, ctx) => body.dispatchEvent(Object.assign(new Event(type), { detail: { ctx } }));
    let saving = null;

    return {
        form,
        events,
        // htmx starts the page reload as it reads the save's answer, before
        // the save's own request ends.
        reload({ holdsForm = true } = {}) {
            const reload = { request: { method: 'GET' }, target: { contains: element => holdsForm && element === form } };
            dispatch('htmx:config:request', reload);
            dispatch('htmx:finally:request', saving);
            return reload;
        },
        finish(ctx) {
            dispatch('htmx:finally:request', ctx);
        },
        save({ draft, revision, headers = {} }) {
            const token = input('_iridium_state', 'next-token', { type: 'hidden' });
            const answer = formWith(token);
            token.closest = () => answer;
            answer.id = form.id;
            answer.dataset = { iridiumStateRevision: revision, iridiumStateDraft: draft, iridiumStateDirty: 'false' };
            globalThis.DOMParser = class {
                parseFromString() { return { querySelectorAll: () => [token], querySelector: () => null }; }
            };
            const ctx = {
                sourceElement: form,
                sourceEvent: { type: 'submit' },
                request: { form, body: new FormData(), method: 'POST', headers: {} },
                target: form,
                response: { status: 200, headers: new Headers(headers) },
                text: 'the form',
            };
            saving = ctx;
            dispatch('htmx:before:request', ctx);
            dispatch('htmx:after:request', ctx);
        },
        // `creates` marks the draft of a create form, as the server does.
        swapIn(draft, { creates = false } = {}) {
            state.value = 'fresh-token';
            form.dataset.iridiumStateDraft = draft;
            form.dataset.iridiumStateRevision = '1';
            form.dataset.iridiumStateCreates = String(creates);
            dispatch('htmx:after:swap', { target: form });
        },
    };
}

// The save's own answer, when the page then reloads.
const reloads = { draft: 'first-draft', revision: '8', headers: { 'HX-Location': '/cities/create' } };
// The save's answer when it is the fresh form itself.
const freshForm = { draft: 'fresh-draft', revision: '1' };

// A create form that stays on its page is morphed into a blank one. It kept
// what the user had typed, so a second submit created the record again.
for (const [title, answer] of [['reloaded with its page', reloads], ['answered by the save', freshForm]]) {
    test(`a fresh form ${title} shows the values the server rendered`, t => {
        const name = input('Name', 'Moncton', { defaultValue: '' });
        const population = input('Population', '79000', { type: 'number', defaultValue: '1' });
        const description = input('Description', 'On the bend', { tagName: 'TEXTAREA', type: 'textarea', defaultValue: '' });
        const password = input('Password', 's3cret', { type: 'password', defaultValue: '', dataset: { iridiumUnretained: '' } });
        const reason = input('Reason', 'typed before it was disabled', { defaultValue: '', disabled: true });
        const featured = input('Featured', 'true', { type: 'checkbox', checked: true, defaultChecked: false });
        const round = input('Shape', 'round', { type: 'radio', checked: false, defaultChecked: true });
        const square = input('Shape', 'square', { type: 'radio', checked: true, defaultChecked: false });
        const region = input('Region', 'kamloops', {
            tagName: 'SELECT', type: 'select-one',
            options: [{ value: 'calgary', selected: false, defaultSelected: true }, { value: 'kamloops', selected: true, defaultSelected: false }],
        });
        const page = formPage(t, name, population, description, password, reason, featured, round, square, region);

        page.save(answer);
        page.swapIn('fresh-draft');

        assert.deepEqual(
            [name, population, description, password, reason].map(control => control.value),
            ['', '1', '', '', ''],
        );
        assert.deepEqual([featured, round, square].map(control => control.checked), [false, true, false]);
        assert.deepEqual(region.options.map(option => option.selected), [true, false]);
        assert.equal(page.events.at(-1), 'iridium:form-saved', 'nothing in the form is unsaved');
        assert.equal(page.events.includes('iridium:form-state-recovery-required'), false);
        assert.equal(page.form.dataset.iridiumStateSubmitting, undefined);
    });
}

test('a fresh form keeps what the user typed after the save', t => {
    const name = input('Name', 'Moncton', { defaultValue: '' });
    const population = input('Population', '79000', { defaultValue: '' });
    const page = formPage(t, name, population);

    page.save(reloads);
    const coordinator = page.form.__iridiumFormStateCoordinator;
    name.value = 'Gander';
    coordinator.noteLocalEdit({ target: name, type: 'input' });
    // Sent as the field loses focus, for typing that the save took.
    coordinator.noteLocalEdit({ target: population, type: 'change' });
    page.swapIn('fresh-draft');

    assert.equal(name.value, 'Gander');
    assert.equal(population.value, '');
    assert.deepEqual(page.events, ['iridium:form-saved'], 'only the save itself: the new name is unsaved');
});

test('a form reloaded by something else on its page keeps what the user typed', t => {
    const name = input('Name', 'Moncton', { defaultValue: '' });
    const page = formPage(t, name);
    createFormStateCoordinator(page.form);

    page.swapIn('fresh-draft');

    assert.equal(name.value, 'Moncton');
});

// With the fields touched before the save, a refresh of the blank form would
// report each required one as missing.
test('a fresh form forgets the fields touched before the save', t => {
    const name = input('Name', 'Moncton', { defaultValue: '' });
    const page = formPage(t, name);
    page.form.__iridiumFormStateTouched = new Set(['Name']);
    const touched = () => {
        const body = new FormData();
        const coordinator = createFormStateCoordinator(page.form);
        coordinator.prepareRequest(body, null, 'live');
        coordinator.active = null;
        return JSON.parse(body.get('_iridium_meta')).touched;
    };
    assert.deepEqual(touched(), ['Name']);

    page.save(reloads);
    page.swapIn('fresh-draft');

    assert.deepEqual(touched(), []);
});

// A morph keeps what a layout remembers, so a wizard stayed on the step that
// saved, its last, and the next record started there.
for (const [title, answer] of [['reloaded with its page', reloads], ['answered by the save', freshForm]]) {
    test(`a fresh create form ${title} tells its layouts to start over`, t => {
        const name = input('Name', 'Moncton', { defaultValue: '' });
        const page = formPage(t, name);

        page.save(answer);
        page.swapIn('fresh-draft', { creates: true });

        assert.deepEqual(page.events.slice(-2), ['iridium:form-saved', 'iridium:form-fresh']);
        assert.equal(page.events.filter(type => type === 'iridium:form-fresh').length, 1);
    });
}

test('an edit form reloaded after its save leaves its layouts where they are', t => {
    const name = input('Name', 'Moncton', { defaultValue: 'Moncton' });
    const page = formPage(t, name);

    page.save(reloads);
    page.swapIn('fresh-draft');

    assert.equal(page.events.at(-1), 'iridium:form-saved');
    assert.equal(page.events.includes('iridium:form-fresh'), false);
});

test('a fresh create form typed in after the save leaves its layouts where they are', t => {
    const name = input('Name', 'Moncton', { defaultValue: '' });
    const page = formPage(t, name);

    page.save(reloads);
    name.value = 'Gander';
    page.form.__iridiumFormStateCoordinator.noteLocalEdit({ target: name, type: 'input' });
    page.swapIn('fresh-draft', { creates: true });

    assert.equal(name.value, 'Gander');
    assert.equal(page.events.includes('iridium:form-fresh'), false);
});

test('a create form given a new draft without a save leaves its layouts where they are', t => {
    const name = input('Name', 'Moncton', { defaultValue: '' });
    const page = formPage(t, name);
    createFormStateCoordinator(page.form);

    page.swapIn('fresh-draft', { creates: true });

    assert.deepEqual(page.events, []);
});

// The page reload that follows a save brings the fresh draft. A request made
// before it was in went out for the draft the save used up, and the server
// refused it: "This form can no longer be continued".
function whileFreshFormLoads(t) {
    const name = input('Name', 'Moncton', { defaultValue: '' });
    const population = input('Population', '79000', { defaultValue: '', dataset: { iridiumLiveField: 'Population' } });
    const page = formPage(t, name, population);
    page.save(reloads);
    const reload = page.reload();
    const coordinator = page.form.__iridiumFormStateCoordinator;
    const sent = [];
    coordinator.dispatchIntent = intent => sent.push(intent);
    return { ...page, name, population, reload, coordinator, sent };
}

const settled = () => new Promise(resolve => setImmediate(resolve));

test('a live edit made while the fresh form loads is sent once it is in', async t => {
    const page = whileFreshFormLoads(t);
    page.population.value = '9000';
    page.coordinator.noteLocalEdit({ target: page.population, type: 'input' });
    const live = requestEvent(liveContext(page.population, page.form));
    page.coordinator.onConfigRequest(live);
    assert.equal(live.defaultPrevented, true, 'not sent for the used-up draft');

    page.swapIn('fresh-draft');
    page.finish(page.reload);
    assert.deepEqual(page.sent, []);
    // The settle pass, once Alpine has hydrated the fresh form.
    createFormStateCoordinator(page.form);
    await settled();

    assert.deepEqual(page.sent.map(intent => intent.field), ['Population']);
    assert.deepEqual([page.name.value, page.population.value], ['', '9000']);
    // The fresh draft has none of it: Population is unsaved and touched.
    assert.equal(page.coordinator.acceptedSnapshot.has('Population'), false);
    assert.deepEqual([...page.coordinator.touchedStable], ['Population']);
});

// A second click on Submit, before the fresh form showed the first had saved.
test('a submit made while the fresh form loads, with nothing typed, is dropped', async t => {
    const page = whileFreshFormLoads(t);
    const again = requestEvent({
        sourceElement: page.form,
        sourceEvent: { type: 'submit' },
        request: { body: new FormData(), method: 'POST', headers: {} },
        target: page.form,
    });
    page.coordinator.onConfigRequest(again);
    assert.equal(again.defaultPrevented, true);

    page.swapIn('fresh-draft');
    page.finish(page.reload);
    createFormStateCoordinator(page.form);
    await settled();

    assert.deepEqual(page.sent, []);
    assert.equal(page.form.dataset.iridiumStateSubmitQueued, undefined);
});

test('a request held for a reload that brings no fresh form is sent', async t => {
    const page = whileFreshFormLoads(t);
    page.population.value = '9000';
    const live = requestEvent(liveContext(page.population, page.form));
    page.coordinator.onConfigRequest(live);
    assert.equal(live.defaultPrevented, true);

    // The reload failed: the server answers why the form cannot continue.
    page.finish(page.reload);
    await settled();

    assert.deepEqual(page.sent.map(intent => intent.field), ['Population']);
    assert.equal(page.coordinator.freshDraftWait, null);
});

test('a form its page reload does not hold sends its requests at once', t => {
    const population = input('Population', '79000', { defaultValue: '', dataset: { iridiumLiveField: 'Population' } });
    const page = formPage(t, population);
    page.save(reloads);
    page.reload({ holdsForm: false });

    const live = requestEvent(liveContext(population, page.form));
    page.form.__iridiumFormStateCoordinator.onConfigRequest(live);
    assert.equal(live.defaultPrevented, false);
});

test('a form knows whether it holds something that is not saved', () => {
    const name = input('Name', 'Ada');
    const secret = input('Password', '', { type: 'password', dataset: { iridiumUnretained: '' } });
    const form = formWith(input('_iridium_state', 'token', { type: 'hidden' }), name, secret);
    const coordinator = createFormStateCoordinator(form);
    assert.equal(coordinator.hasUnsavedEdits(), false, 'as it was opened');

    name.value = 'Ada Lovelace';
    assert.equal(coordinator.hasUnsavedEdits(), true, 'something typed');
    coordinator.acceptedSnapshot = snapshotFormState(form);
    assert.equal(coordinator.hasUnsavedEdits(), false, 'a save took it');
    coordinator.acceptedServerDirty = true;
    assert.equal(coordinator.hasUnsavedEdits(), true, 'a live request took it');

    coordinator.acceptedServerDirty = false;
    secret.value = 'typed';
    assert.equal(coordinator.hasUnsavedEdits(), true, 'a password, which is in no snapshot');
    coordinator.destroy();
});

// An upload field writes its stored files into the form after the form's first
// snapshot, so a page nobody had touched seemed to hold something unsaved.
test('the files an upload field came with are not an edit', () => {
    const photo = id => input('Photos', id, { type: 'hidden', dataset: { iridiumMultiple: 'true' } });
    const controls = [input('_iridium_state', 'token', { type: 'hidden' })];
    const form = formWith(...controls);
    const inputs = form.querySelectorAll;
    form.querySelectorAll = selector => (selector.includes('[data-current-files]')
        ? [{ dataset: { name: 'Photos', currentFiles: '["a","b"]' } }, { dataset: { name: 'Cover', currentFiles: '[""]' } }]
        : inputs(selector));
    const coordinator = createFormStateCoordinator(form);
    const holding = (...files) => {
        form.elements = [...controls, ...files.map(photo), input('Cover', '', { type: 'hidden', dataset: { iridiumMultiple: 'true' } })];
        return coordinator.hasUnsavedEdits();
    };

    assert.equal(holding('a', 'b'), false);
    assert.equal(holding('a', 'b', 'c'), true, 'one added');
    assert.equal(holding('a'), true, 'one removed');
    assert.equal(holding('b', 'a'), true, 'moved');
    assert.equal(holding(''), true, 'all removed');
    coordinator.destroy();
});
