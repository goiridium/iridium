import test from 'node:test';
import assert from 'node:assert/strict';

import createConfirmDialog from '../../static/js/components/confirm_dialog.js';
import { registerI18n } from '../../static/js/utils/i18n.js';

registerI18n({
    getElementById() {
        return {
            getAttribute: () => JSON.stringify({
                'ui.actions.cancel': 'Cancel',
                'ui.actions.close_form': 'Close form',
                'ui.actions.continue': 'Continue',
                'ui.actions.keep_editing': 'Keep editing',
                'ui.actions.keep_open': 'Keep open',
                'ui.actions.reload_form': 'Reload form',
                'ui.actions.reload_page': 'Reload page',
                'ui.confirm.record_changed': 'Record changed',
                'ui.confirm.record_changed_message': 'This record changed elsewhere.',
                'ui.confirm.record_deleted': 'Record deleted',
                'ui.confirm.record_deleted_message': 'This record was deleted elsewhere.',
                'ui.confirm.title': 'Please confirm',
                'ui.confirm.message': 'Are you sure?',
            }),
        };
    },
});

test('cancelling confirmation reports its originating element', () => {
    const dispatched = [];
    globalThis.CustomEvent = class {
        constructor(type, init) {
            this.type = type;
            this.detail = init.detail;
        }
    };
    globalThis.window = { dispatchEvent: event => dispatched.push(event) };

    const origin = {};
    const confirm = createConfirmDialog();
    confirm.dialog = { close() {} };
    confirm.confirmationElement = origin;
    confirm.issueRequest = () => {};

    confirm.cancel();

    assert.equal(dispatched.length, 1);
    assert.equal(dispatched[0].type, 'iridium:confirmation-cancelled');
    assert.equal(dispatched[0].detail.elt, origin);
    assert.equal(confirm.confirmationElement, null);
    assert.equal(confirm.issueRequest, null);

    delete globalThis.window;
    delete globalThis.CustomEvent;
});

test('a form confirmation resubmits the originating form once confirmed', () => {
    const listeners = new Map();
    const dialog = {
        addEventListener() {},
        showModalCalls: 0,
        close() {},
        showModal() { this.showModalCalls++; },
    };
    globalThis.document = {
        addEventListener(name, callback) { listeners.set(name, callback); },
    };

    let submissions = 0;
    const form = {
        dataset: {},
        isConnected: true,
        requestSubmit() { submissions++; },
    };
    const confirm = createConfirmDialog();
    confirm.$refs = { dialog };
    confirm.init();

    listeners.get('iridium:form-confirmation')({
        target: { closest: selector => selector === 'form' ? form : null },
        detail: { title: 'Confirm save', message: 'Save this record?' },
    });

    assert.equal(confirm.title, 'Confirm save');
    assert.equal(confirm.message, 'Save this record?');
    assert.equal(dialog.showModalCalls, 1);

    confirm.proceed();

    assert.equal(form.dataset.iridiumConfirmation, 'confirmed');
    assert.equal(submissions, 1);

    delete globalThis.document;
});

test('an action confirmation resumes HTMX before closing its dialog', () => {
    const origin = { isConnected: true };
    let requests = 0;
    const confirm = createConfirmDialog();
    confirm.dialog = {
        close() { origin.isConnected = false; },
    };
    confirm.confirmationElement = origin;
    confirm.issueRequest = skipConfirmation => {
        if (origin.isConnected && skipConfirmation) requests++;
    };

    confirm.proceed();

    assert.equal(requests, 1);
    assert.equal(origin.isConnected, false);
    assert.equal(confirm.issueRequest, null);
    assert.equal(confirm.confirmationElement, null);
});

test('a record change offers to reload only the affected form', () => {
    const previousDocument = globalThis.document;
    const previousCustomEvent = globalThis.CustomEvent;
    const listeners = new Map();
    const bodyEvents = [];
    const dialog = {
        addEventListener() {},
        showModalCalls: 0,
        close() {},
        showModal() { this.showModalCalls++; },
    };

    globalThis.CustomEvent = class {
        constructor(type, init) {
            this.type = type;
            Object.assign(this, init);
        }
    };
    globalThis.document = {
        addEventListener(name, callback) { listeners.set(name, callback); },
        body: {
            dispatchEvent(event) { bodyEvents.push(event); },
        },
    };

    try {
        const form = { id: 'customer-form', isConnected: true };
        const confirm = createConfirmDialog();
        confirm.$refs = { dialog };
        confirm.init();

        listeners.get('iridium:record-change-warning')({
            detail: { form, changedAt: 200 },
        });
        listeners.get('iridium:record-change-warning')({
            detail: { form, changedAt: 300 },
        });

        assert.equal(confirm.title, 'Record changed');
        assert.equal(confirm.cancelLabel, 'Keep editing');
        assert.equal(confirm.proceedLabel, 'Reload form');
        assert.equal(dialog.showModalCalls, 1);

        confirm.proceed();

        assert.equal(bodyEvents.length, 1);
        assert.equal(bodyEvents[0].type, 'sync-customer-form');
        assert.deepEqual(bodyEvents[0].detail, { recordChanged: true });
    } finally {
        globalThis.document = previousDocument;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

test('a record deletion replaces an active change warning without another dialog', () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const previousCustomEvent = globalThis.CustomEvent;
    const listeners = new Map();
    const bodyEvents = [];
    const dialog = {
        addEventListener() {},
        showModalCalls: 0,
        close() {},
        showModal() { this.showModalCalls++; },
    };

    globalThis.CustomEvent = class {
        constructor(type, init = {}) {
            this.type = type;
            Object.assign(this, init);
        }
    };
    globalThis.window = {};
    globalThis.document = {
        addEventListener(name, callback) { listeners.set(name, callback); },
        body: {
            dispatchEvent(event) { bodyEvents.push(event); },
        },
    };

    try {
        const form = {
            id: 'customer-form',
            isConnected: true,
            closest(selector) {
                return selector === '#modal-content' ? {} : null;
            },
        };
        const confirm = createConfirmDialog();
        confirm.$refs = { dialog };
        confirm.init();

        listeners.get('iridium:record-change-warning')({ detail: { form, changedAt: 200 } });
        listeners.get('iridium:record-delete-warning')({ detail: { form, changedAt: 300 } });
        listeners.get('iridium:record-delete-warning')({ detail: { form, changedAt: 400 } });

        assert.equal(confirm.title, 'Record deleted');
        assert.equal(confirm.cancelLabel, 'Keep open');
        assert.equal(confirm.proceedLabel, 'Close form');
        assert.equal(dialog.showModalCalls, 1);

        confirm.proceed();

        assert.equal(bodyEvents.length, 1);
        assert.equal(bodyEvents[0].type, 'iridium:modal-close');
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
        globalThis.CustomEvent = previousCustomEvent;
    }
});
