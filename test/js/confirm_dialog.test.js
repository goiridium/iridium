import test from 'node:test';
import assert from 'node:assert/strict';

import createConfirmDialog from '../../static/js/components/confirm_dialog.js';
import createForm from '../../static/js/components/form.js';
import { registerI18n } from '../../static/js/utils/i18n.js';

registerI18n({
    getElementById() {
        return {
            getAttribute: () => JSON.stringify({
                'ui.actions.cancel': 'Cancel',
                'ui.actions.close_form': 'Close form',
                'ui.actions.continue': 'Continue',
                'ui.actions.keep_editing': 'Keep editing',
                'ui.actions.reload_form': 'Reload form',
                'ui.actions.reload_page': 'Reload page',
                'ui.confirm.record_changed': 'Record changed',
                'ui.confirm.record_changed_message': 'This record changed elsewhere.',
                'ui.confirm.record_deleted': 'Record deleted',
                'ui.confirm.record_deleted_message': 'This record was deleted elsewhere.',
                'ui.confirm.record_invalid': 'Record invalid',
                'ui.confirm.record_invalid_message': 'This record is no longer valid. The form will be closed.',
                'ui.confirm.title': 'Please confirm',
                'ui.confirm.message': 'Are you sure?',
                'ui.form.unsaved_changes_title': 'Unsaved changes',
                'ui.form.unsaved_changes_message': 'You have unsaved changes. Leave without saving?',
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
    let dropped = 0;
    confirm.dropRequest = () => { dropped++; };

    confirm.cancel();

    assert.equal(dispatched.length, 1);
    assert.equal(dispatched[0].type, 'iridium:confirmation-cancelled');
    assert.equal(dispatched[0].detail.elt, origin);
    assert.equal(confirm.confirmationElement, null);
    assert.equal(confirm.issueRequest, null);
    assert.equal(confirm.dropRequest, null);
    assert.equal(dropped, 1);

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

test('a dirty modal close uses the shared confirmation dialog', () => {
    const previousDocument = globalThis.document;
    const listeners = new Map();
    const dialog = {
        addEventListener() {},
        showModalCalls: 0,
        close() {},
        showModal() { this.showModalCalls++; },
        open: false,
    };
    globalThis.document = {
        addEventListener(name, callback) { listeners.set(name, callback); },
        removeEventListener() {},
    };

    try {
        const form = {
            dataset: { iridiumUnsavedChanges: 'true', iridiumFormDirty: 'true' },
            isConnected: true,
        };
        let proceeded = 0;
        const confirm = createConfirmDialog();
        confirm.$refs = { dialog };
        confirm.init();

        const request = {
            detail: {
                form,
                handled: false,
                proceed() { proceeded++; },
            },
        };
        listeners.get('iridium:unsaved-changes-request')(request);

        assert.equal(request.detail.handled, true);
        assert.equal(confirm.title, 'Unsaved changes');
        assert.equal(dialog.showModalCalls, 1);

        confirm.proceed();
        assert.equal(proceeded, 1);
    } finally {
        globalThis.document = previousDocument;
    }
});

test('a dirty form guards an HTMX navigation link', () => {
    const previousDocument = globalThis.document;
    const listeners = new Map();
    const dialog = {
        addEventListener() {},
        showModalCalls: 0,
        close() {},
        showModal() { this.showModalCalls++; },
        open: false,
    };
    const form = {
        dataset: { iridiumUnsavedChanges: 'true', iridiumFormDirty: 'true' },
        isConnected: true,
    };
    const link = {
        tagName: 'A',
        closest() { return null; },
        getAttribute() { return null; },
        matches(selector) { return selector === 'a[hx-get]'; },
    };
    globalThis.document = {
        addEventListener(name, callback) { listeners.set(name, callback); },
        querySelectorAll() { return form.dataset.iridiumFormDirty === 'true' ? [form] : []; },
    };

    try {
        const confirm = createConfirmDialog();
        confirm.$refs = { dialog };
        confirm.init();

        let prevented = false;
        const event = {
            preventDefault() { prevented = true; },
            detail: {
                ctx: { sourceElement: link, target: { id: 'content' } },
                issueRequest() {},
            },
        };
        listeners.get('htmx:config:request')(event);
        assert.equal(event.detail.ctx.confirm, 'You have unsaved changes. Leave without saving?');
        listeners.get('htmx:confirm')(event);

        assert.equal(prevented, true);
        assert.equal(confirm.message, 'You have unsaved changes. Leave without saving?');
        assert.equal(confirm.confirmationKind, 'unsaved-changes');
        assert.equal(dialog.showModalCalls, 1);

        event.detail.ctx.confirm = 'Delete this record?';
        listeners.get('htmx:config:request')(event);
        listeners.get('htmx:confirm')(event);
        assert.equal(confirm.message, 'Delete this record?\n\nYou have unsaved changes. Leave without saving?');

        form.dataset.iridiumFormDirty = 'false';
        event.detail.ctx.confirm = null;
        listeners.get('htmx:config:request')(event);
        assert.equal(event.detail.ctx.confirm, null);
    } finally {
        globalThis.document = previousDocument;
    }
});

// The browser asked about unsaved changes as well when the page agreed to
// loaded in full, as another panel's does.
test('a page load someone agreed to is not asked about again', async () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const previousCustomEvent = globalThis.CustomEvent;
    globalThis.CustomEvent = Event;
    const documentRef = new EventTarget();
    documentRef.querySelectorAll = () => [form];
    globalThis.document = documentRef;
    globalThis.window = new EventTarget();
    const form = {
        dataset: { iridiumUnsavedChanges: 'true' },
        elements: [],
        addEventListener() {},
        dispatchEvent() {},
    };
    const component = createForm([], {}, true);
    component.$el = form;
    component.init();
    await Promise.resolve();
    component.unsavedChangesDirty = true;
    form.dataset.iridiumFormDirty = 'true';

    const confirm = createConfirmDialog();
    confirm.$refs = { dialog: { addEventListener() {}, close() {}, showModal() {} } };
    confirm.init();
    const send = (name, detail) => documentRef.dispatchEvent(Object.assign(new Event(name, { cancelable: true }), { detail }));
    const leave = (hx) => {
        const link = { tagName: 'A', closest: () => null, getAttribute: () => null };
        const ctx = { sourceElement: link, target: { id: 'content' } };
        send('htmx:config:request', { ctx });
        send('htmx:confirm', { ctx, issueRequest() {} });
        confirm.proceed();
        ctx.hx = hx;
        send('htmx:after:request', { ctx });
    };
    const browserAsks = () => !globalThis.window.dispatchEvent(new Event('beforeunload', { cancelable: true }));

    try {
        assert.equal(browserAsks(), true, 'closing the tab');
        for (const hx of [{ redirect: '/other' }, { refresh: 'true' }]) {
            leave(hx);
            assert.equal(browserAsks(), false, 'the page load agreed to');
            // It was a download, so the page is still there.
            await new Promise(resolve => setTimeout(resolve));
            assert.equal(browserAsks(), true, 'closing the tab after it');
        }
        leave({});
        assert.equal(browserAsks(), true, 'an answer that is swapped in');
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

// Back over an open confirmation showed the previous page with the question
// about the other one still over it.
test('Back closes a question about the page it leaves, unanswered', () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const previousCustomEvent = globalThis.CustomEvent;
    globalThis.CustomEvent = Event;
    globalThis.window = new EventTarget();
    const documentRef = new EventTarget();
    documentRef.body = new EventTarget();
    documentRef.querySelectorAll = () => [];
    globalThis.document = documentRef;
    const dialog = {
        open: false,
        addEventListener() {},
        showModal() { this.open = true; },
        close() { this.open = false; },
    };
    const swap = headers => documentRef.body.dispatchEvent(Object.assign(
        new Event('htmx:after:swap'), { detail: { ctx: { request: { headers } } } },
    ));

    try {
        const confirm = createConfirmDialog();
        confirm.$refs = { dialog };
        confirm.init();
        const answers = [];
        const button = { closest: () => null, getAttribute: () => null };
        documentRef.dispatchEvent(Object.assign(new Event('htmx:confirm', { cancelable: true }), {
            detail: {
                ctx: { sourceElement: button, confirm: 'Clear every note?' },
                issueRequest: () => answers.push('yes'),
                dropRequest: () => answers.push('no'),
            },
        }));
        assert.equal(dialog.open, true);

        swap({});
        assert.equal(dialog.open, true, 'a table refresh behind it');
        swap({ 'HX-History-Restore-Request': 'true' });
        assert.equal(dialog.open, false);
        assert.deepEqual(answers, ['no']);

        // "Record deleted" has one button, which goes to the record's list.
        const form = { id: 'edit', isConnected: true, closest: () => ({}) };
        globalThis.window.location = { href: 'http://localhost/orders/4', origin: 'http://localhost' };
        confirm.handleRecordAdvisory('record-delete', { form, url: 'http://localhost/orders' });
        assert.equal(dialog.open, true);
        swap({ 'HX-History-Restore-Request': 'true' });
        assert.equal(dialog.open, false);
        assert.equal(globalThis.window.location.href, 'http://localhost/orders/4');
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

test('a dirty form keeps a navigation confirmation and the unsaved warning', () => {
    const previousDocument = globalThis.document;
    const form = {
        dataset: { iridiumUnsavedChanges: 'true', iridiumFormDirty: 'true' },
    };
    const link = {
        tagName: 'A',
        closest() { return null; },
        getAttribute(name) { return name === 'hx-confirm-title' ? 'Delete record' : null; },
        matches(selector) { return selector === 'a[hx-get]'; },
    };
    globalThis.document = {
        querySelectorAll() { return [form]; },
    };

    try {
        const confirm = createConfirmDialog();
        const result = confirm.resolveConfirmation({
            detail: {
                ctx: { sourceElement: link, target: { id: 'content' }, confirm: 'Delete this record?' },
            },
        });

        assert.equal(result.title, 'Delete record');
        assert.equal(result.message, 'Delete this record?\n\nYou have unsaved changes. Leave without saving?');
        assert.equal(result.kind, 'unsaved-changes');
    } finally {
        globalThis.document = previousDocument;
    }
});

test('the confirm button says what the action does', () => {
    const previousDocument = globalThis.document;
    const listeners = new Map();
    globalThis.document = {
        addEventListener(name, callback) { listeners.set(name, callback); },
        querySelectorAll() { return []; },
    };
    try {
        const confirm = createConfirmDialog();
        confirm.$refs = { dialog: { addEventListener() {}, showModal() {} } };
        confirm.init();
        const ask = attributes => {
            listeners.get('htmx:confirm')({
                preventDefault() {},
                detail: {
                    ctx: {
                        confirm: 'Are you sure?',
                        sourceElement: {
                            tagName: 'BUTTON',
                            closest() { return null; },
                            getAttribute(name) { return attributes[name] ?? null; },
                            matches() { return false; },
                        },
                    },
                },
            });
            return [confirm.title, confirm.proceedLabel];
        };

        assert.deepEqual(ask({ 'hx-confirm-title': 'Delete?', 'hx-confirm-button': 'Delete' }), ['Delete?', 'Delete']);
        assert.deepEqual(ask({}), ['Please confirm', 'Continue']);
    } finally {
        globalThis.document = previousDocument;
    }
});

test('an action confirmation resumes HTMX before closing its dialog', () => {
    const origin = { isConnected: true };
    let requests = 0;
    const confirm = createConfirmDialog();
    confirm.dialog = {
        close() { origin.isConnected = false; },
    };
    confirm.confirmationElement = origin;
    confirm.issueRequest = () => {
        if (origin.isConnected) requests++;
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

test('a record invalidation offers a single option and force-closes the modal', () => {
    const previousDocument = globalThis.document;
    const previousCustomEvent = globalThis.CustomEvent;
    const listeners = new Map();
    const bodyEvents = [];
    const dialog = {
        addEventListener() {},
        showModalCalls: 0,
        closeCalls: 0,
        close() { this.closeCalls++; },
        showModal() { this.showModalCalls++; },
        open: false,
    };

    globalThis.CustomEvent = class {
        constructor(type, init = {}) {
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

        listeners.get('iridium:record-invalid-warning')({
            detail: {
                form,
                changedAt: 200,
                url: '',
                title: 'Record out of stock',
                message: 'The import job marked this record invalid.',
            },
        });

        assert.equal(confirm.title, 'Record out of stock');
        assert.equal(confirm.message, 'The import job marked this record invalid.');
        assert.equal(confirm.proceedLabel, 'Close form');
        assert.equal(confirm.singleOption, true);
        assert.equal(dialog.showModalCalls, 1);

        confirm.cancel();

        assert.equal(bodyEvents.length, 1);
        assert.equal(bodyEvents[0].type, 'iridium:modal-close');
        assert.deepEqual(bodyEvents[0].detail, { skipUnsaved: true });
    } finally {
        globalThis.document = previousDocument;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

test('a record invalidation redirects when a url is provided', () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const previousCustomEvent = globalThis.CustomEvent;
    const listeners = new Map();
    const bodyEvents = [];
    const dialog = {
        addEventListener() {},
        showModal() {},
        close() {},
    };

    globalThis.CustomEvent = class {
        constructor(type, init = {}) {
            this.type = type;
            Object.assign(this, init);
        }
    };
    globalThis.window = { location: { href: 'https://admin.example.test/customers/42/edit', origin: 'https://admin.example.test' } };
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
            closest() { return null; },
        };
        const confirm = createConfirmDialog();
        confirm.$refs = { dialog };
        confirm.init();

        listeners.get('iridium:record-invalid-warning')({
            detail: { form, changedAt: 200, url: '/customers/42' },
        });
        assert.equal(confirm.singleOption, true);

        confirm.proceed();

        assert.equal(globalThis.window.location.href, 'https://admin.example.test/customers/42');
        assert.equal(bodyEvents.length, 0);
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

test('a record invalidation replaces an active change warning', () => {
    const previousDocument = globalThis.document;
    const previousCustomEvent = globalThis.CustomEvent;
    const listeners = new Map();
    const bodyEvents = [];
    const dialog = {
        addEventListener() {},
        showModalCalls: 0,
        close() {},
        showModal() { this.showModalCalls++; },
        open: false,
    };

    globalThis.CustomEvent = class {
        constructor(type, init = {}) {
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
        listeners.get('iridium:record-invalid-warning')({ detail: { form, changedAt: 300, url: '' } });

        assert.equal(confirm.title, 'Record invalid');
        assert.equal(confirm.singleOption, true);
        assert.equal(dialog.showModalCalls, 1);

        confirm.proceed();

        assert.equal(bodyEvents.length, 1);
        assert.equal(bodyEvents[0].type, 'iridium:modal-close');
    } finally {
        globalThis.document = previousDocument;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

test('a record change shows the advisory title and message when provided', () => {
    const previousDocument = globalThis.document;
    const previousCustomEvent = globalThis.CustomEvent;
    const listeners = new Map();
    const dialog = {
        addEventListener() {},
        showModalCalls: 0,
        close() {},
        showModal() { this.showModalCalls++; },
        open: false,
    };

    globalThis.CustomEvent = class {
        constructor(type, init = {}) {
            this.type = type;
            Object.assign(this, init);
        }
    };
    globalThis.document = {
        addEventListener(name, callback) { listeners.set(name, callback); },
        body: {
            dispatchEvent() {},
        },
    };

    try {
        const form = { id: 'customer-form', isConnected: true };
        const confirm = createConfirmDialog();
        confirm.$refs = { dialog };
        confirm.init();

        listeners.get('iridium:record-change-warning')({
            detail: {
                form,
                changedAt: 200,
                title: 'Price changed',
                message: 'The price was updated by an import job.',
            },
        });

        assert.equal(confirm.title, 'Price changed');
        assert.equal(confirm.message, 'The price was updated by an import job.');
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
        assert.equal(confirm.cancelLabel, '');
        assert.equal(confirm.proceedLabel, 'Close form');
        assert.equal(confirm.singleOption, true);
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

// The page of a deleted record was offered "Reload page", which answered 404.
test('a non-modal record deletion without a url goes to the panel\'s root', () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const previousCustomEvent = globalThis.CustomEvent;
    const listeners = new Map();
    const dialog = {
        addEventListener() {},
        showModalCalls: 0,
        close() {},
        showModal() { this.showModalCalls++; },
        open: false,
    };

    globalThis.CustomEvent = class {
        constructor(type, init = {}) {
            this.type = type;
            Object.assign(this, init);
        }
    };
    const location = { href: 'https://admin.example.test/admin/customers/42/edit', origin: 'https://admin.example.test' };
    globalThis.window = { location };
    globalThis.document = {
        addEventListener(name, callback) { listeners.set(name, callback); },
        querySelector: selector => selector === 'meta[name="iridium-panel-path"]' ? { getAttribute: () => '/admin' } : null,
        body: {
            dispatchEvent() {},
        },
    };

    try {
        const form = { id: 'customer-form', isConnected: true, closest() { return null; } };
        const confirm = createConfirmDialog();
        confirm.$refs = { dialog };
        confirm.init();

        listeners.get('iridium:record-delete-warning')({ detail: { form, changedAt: 200 } });

        assert.equal(confirm.proceedLabel, 'Close form');
        assert.equal(confirm.singleOption, true);

        confirm.cancel();

        assert.equal(location.href, '/admin');
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

test('a record deletion redirects when a url is provided', () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const previousCustomEvent = globalThis.CustomEvent;
    const listeners = new Map();
    const bodyEvents = [];
    const dialog = {
        addEventListener() {},
        showModal() {},
        close() {},
        open: false,
    };

    globalThis.CustomEvent = class {
        constructor(type, init = {}) {
            this.type = type;
            Object.assign(this, init);
        }
    };
    globalThis.window = { location: { href: 'https://admin.example.test/customers/42/edit', origin: 'https://admin.example.test' } };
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

        listeners.get('iridium:record-delete-warning')({
            detail: { form, changedAt: 200, url: '/customers' },
        });

        confirm.proceed();

        assert.equal(bodyEvents.length, 1);
        assert.equal(bodyEvents[0].type, 'iridium:modal-close');
        assert.equal(globalThis.window.location.href, 'https://admin.example.test/customers');
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

// The advisory's URL arrives in the SSE payload. Only a page of this site is
// followed; anything else is treated as if no URL had been sent.
test('record advisories follow only same-site page URLs', () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const previousCustomEvent = globalThis.CustomEvent;

    globalThis.CustomEvent = class {
        constructor(type, init = {}) {
            this.type = type;
            Object.assign(this, init);
        }
    };

    const advise = (kind, url) => {
        const listeners = new Map();
        const location = {
            href: 'https://admin.example.test/admin/customers/42/edit',
            origin: 'https://admin.example.test',
        };
        globalThis.window = { location };
        globalThis.document = {
            addEventListener(name, callback) { listeners.set(name, callback); },
            querySelector: () => null,
            body: { dispatchEvent() {} },
        };
        const dialog = { addEventListener() {}, close() {}, showModal() {}, open: false };
        const form = { id: 'customer-form', isConnected: true, closest() { return null; } };
        const confirm = createConfirmDialog();
        confirm.$refs = { dialog };
        confirm.init();
        listeners.get(`iridium:${kind}-warning`)({ detail: { form, changedAt: 200, url } });
        confirm.proceed();
        return location.href;
    };

    try {
        for (const url of ['javascript:alert(1)', 'https://evil.example/phish', '//evil.example/x', 'data:text/html,hi']) {
            assert.equal(advise('record-delete', url), '/', `${url}: a deletion without a usable URL goes home`);
            assert.equal(advise('record-invalid', url), 'https://admin.example.test/admin/customers/42/edit', url);
        }

        assert.equal(advise('record-delete', '/admin/customers'), 'https://admin.example.test/admin/customers');
        assert.equal(advise('record-invalid', 'https://admin.example.test/admin/customers?x=1'), 'https://admin.example.test/admin/customers?x=1');
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

// A click on the backdrop targets the dialog, and so does a click whose press
// began on the dialog's text and was released over the backdrop.
test('only a press that began on the backdrop cancels the confirmation', () => {
    const dialogListeners = new Map();
    const dialog = {
        addEventListener(name, callback) { dialogListeners.set(name, callback); },
        closeCalls: 0,
        close() { this.closeCalls++; },
    };
    globalThis.document = { addEventListener() {} };

    try {
        const confirm = createConfirmDialog();
        confirm.$refs = { dialog };
        confirm.init();

        const click = target => dialogListeners.get('click')({
            target,
            preventDefault() {},
            stopPropagation() {},
        });

        dialogListeners.get('pointerdown')({ target: { id: 'confirm-message' } });
        click(dialog);
        assert.equal(dialog.closeCalls, 0);

        dialogListeners.get('pointerdown')({ target: dialog });
        click(dialog);
        assert.equal(dialog.closeCalls, 1);
    } finally {
        delete globalThis.document;
    }
});
