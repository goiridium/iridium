import test from 'node:test';
import assert from 'node:assert/strict';

import createForm, {
    appendFormConfirmation,
    findUnsavedFormForRequest,
    isFormDirty,
    isHtmxNavigationRequest,
    RECORD_CHANGE_WARNING_EVENT,
    RECORD_DELETE_WARNING_EVENT,
    RECORD_INVALID_WARNING_EVENT,
    serializeFormState,
} from '../../static/js/components/form.js';

test('confirmed form submissions carry a one-shot confirmation marker', () => {
    const form = { dataset: { iridiumConfirmation: 'confirmed' } };
    const formData = new FormData();

    appendFormConfirmation(form, formData);

    assert.equal(formData.get('_iridium_confirmation'), 'confirmed');
    assert.equal(form.dataset.iridiumConfirmation, undefined);
});

test('matching record changes warn the open form once', () => {
    const previousDocument = globalThis.document;
    const previousCustomEvent = globalThis.CustomEvent;
    const bodyListeners = new Map();
    const warnings = [];

    globalThis.CustomEvent = class {
        constructor(type, init) {
            this.type = type;
            this.detail = init?.detail;
        }
    };
    globalThis.document = {
        body: {
            addEventListener(name, callback) { bodyListeners.set(name, callback); },
            removeEventListener(name) { bodyListeners.delete(name); },
        },
        dispatchEvent(event) { warnings.push(event); },
    };

    try {
        const element = {
            id: 'customer-form',
            addEventListener() {},
        };
        const component = createForm([], {
            enabled: true,
            recordId: '42',
            observedAt: 100,
            instanceId: 'origin-a',
        });
        component.$el = element;
        component.init();

        const changed = bodyListeners.get('record-changed-customer-form');
        changed({ detail: { recordId: '41', changedAt: 200 } });
        changed({ detail: { recordId: '42', changedAt: 99 } });
        changed({ detail: { recordId: '42', changedAt: 200, originInstance: 'origin-a' } });
        changed({ detail: { recordId: '42', changedAt: 200 } });
        changed({ detail: { recordId: '42', changedAt: 200 } });

        assert.equal(warnings.length, 1);
        assert.equal(warnings[0].type, RECORD_CHANGE_WARNING_EVENT);
        assert.equal(warnings[0].detail.form, element);

        component.destroy();
        assert.equal(bodyListeners.has('record-changed-customer-form'), false);
        assert.equal(bodyListeners.has('record-deleted-customer-form'), false);
    } finally {
        globalThis.document = previousDocument;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

test('matching record deletions warn the open form', () => {
    const previousDocument = globalThis.document;
    const previousCustomEvent = globalThis.CustomEvent;
    const bodyListeners = new Map();
    const warnings = [];

    globalThis.CustomEvent = class {
        constructor(type, init) {
            this.type = type;
            this.detail = init?.detail;
        }
    };
    globalThis.document = {
        body: {
            addEventListener(name, callback) { bodyListeners.set(name, callback); },
            removeEventListener(name) { bodyListeners.delete(name); },
        },
        dispatchEvent(event) { warnings.push(event); },
    };

    try {
        const element = {
            id: 'customer-form',
            addEventListener() {},
        };
        const component = createForm([], {
            enabled: true,
            recordId: '42',
            observedAt: 100,
            instanceId: 'origin-a',
        });
        component.$el = element;
        component.init();

        const deleted = bodyListeners.get('record-deleted-customer-form');
        deleted({ detail: { recordId: '41', changedAt: 200 } });
        deleted({ detail: { recordId: '42', changedAt: 200 } });
        deleted({ detail: { recordId: '42', changedAt: 200 } });

        assert.equal(warnings.length, 1);
        assert.equal(warnings[0].type, RECORD_DELETE_WARNING_EVENT);
        assert.equal(warnings[0].detail.form, element);
    } finally {
        globalThis.document = previousDocument;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

test('matching record invalidations warn the open form with the redirect url', () => {
    const previousDocument = globalThis.document;
    const previousCustomEvent = globalThis.CustomEvent;
    const bodyListeners = new Map();
    const warnings = [];

    globalThis.CustomEvent = class {
        constructor(type, init) {
            this.type = type;
            this.detail = init?.detail;
        }
    };
    globalThis.document = {
        body: {
            addEventListener(name, callback) { bodyListeners.set(name, callback); },
            removeEventListener(name) { bodyListeners.delete(name); },
        },
        dispatchEvent(event) { warnings.push(event); },
    };

    try {
        const element = {
            id: 'customer-form',
            addEventListener() {},
        };
        const component = createForm([], {
            enabled: true,
            recordId: '42',
            observedAt: 100,
            instanceId: 'origin-a',
        });
        component.$el = element;
        component.init();

        const invalid = bodyListeners.get('record-invalid-customer-form');
        invalid({ detail: { recordId: '41', changedAt: 200, url: '/customers/41' } });
        invalid({ detail: { recordId: '42', changedAt: 99, url: '/customers/42' } });
        invalid({ detail: { recordId: '42', changedAt: 200, originInstance: 'origin-a' } });
        invalid({
            detail: {
                recordId: '42',
                changedAt: 200,
                url: '/customers/42',
                title: 'Record out of stock',
                message: 'The import job marked this record invalid.',
            },
        });

        assert.equal(warnings.length, 1);
        assert.equal(warnings[0].type, RECORD_INVALID_WARNING_EVENT);
        assert.equal(warnings[0].detail.form, element);
        assert.equal(warnings[0].detail.url, '/customers/42');
        assert.equal(warnings[0].detail.title, 'Record out of stock');
        assert.equal(warnings[0].detail.message, 'The import job marked this record invalid.');

        component.destroy();
        assert.equal(bodyListeners.has('record-invalid-customer-form'), false);
    } finally {
        globalThis.document = previousDocument;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

test('record advisories are suppressed while a form submit is in flight', () => {
    const previousDocument = globalThis.document;
    const previousCustomEvent = globalThis.CustomEvent;
    const bodyListeners = new Map();
    const elementListeners = new Map();
    const warnings = [];

    globalThis.CustomEvent = class {
        constructor(type, init) {
            this.type = type;
            this.detail = init?.detail;
        }
    };
    globalThis.document = {
        body: {
            addEventListener(name, callback) { bodyListeners.set(name, callback); },
            removeEventListener(name) { bodyListeners.delete(name); },
        },
        dispatchEvent(event) { warnings.push(event); },
    };

    try {
        const element = {
            id: 'customer-form',
            isConnected: true,
            addEventListener(name, callback) { elementListeners.set(name, callback); },
            removeEventListener(name) { elementListeners.delete(name); },
        };
        const component = createForm([], {
            enabled: true,
            recordId: '42',
            observedAt: 100,
            instanceId: 'origin-a',
        });
        component.$el = element;
        component.init();

        const invalid = bodyListeners.get('record-invalid-customer-form');

        elementListeners.get('htmx:before:request')({
            detail: { ctx: { sourceElement: element, sourceEvent: { type: 'submit' } } },
        });
        invalid({ detail: { recordId: '42', changedAt: 200, url: '/customers/42' } });
        invalid({ detail: { recordId: '42', changedAt: 300, url: '/customers/42' } });

        assert.equal(warnings.length, 0);

        elementListeners.get('htmx:finally:request')({
            detail: { ctx: { sourceElement: element, sourceEvent: { type: 'submit' } } },
        });
        invalid({ detail: { recordId: '42', changedAt: 400, url: '/customers/42' } });

        assert.equal(warnings.length, 1);
        assert.equal(warnings[0].type, RECORD_INVALID_WARNING_EVENT);
        assert.equal(warnings[0].detail.form, element);
    } finally {
        globalThis.document = previousDocument;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

// Two people can save one record at the same moment: the other save's
// change event then arrives while this form's own submit is under way. It
// carries the other form's origin, so it can't be this save's echo.
test('a save from another copy of the form warns while this form submits', () => {
    const previousDocument = globalThis.document;
    const previousCustomEvent = globalThis.CustomEvent;
    const bodyListeners = new Map();
    const elementListeners = new Map();
    const warnings = [];

    globalThis.CustomEvent = class {
        constructor(type, init) {
            this.type = type;
            this.detail = init?.detail;
        }
    };
    globalThis.document = {
        body: {
            addEventListener(name, callback) { bodyListeners.set(name, callback); },
            removeEventListener(name) { bodyListeners.delete(name); },
        },
        dispatchEvent(event) { warnings.push(event); },
    };

    try {
        const element = {
            id: 'customer-form',
            isConnected: true,
            addEventListener(name, callback) { elementListeners.set(name, callback); },
            removeEventListener(name) { elementListeners.delete(name); },
        };
        const component = createForm([], {
            enabled: true,
            recordId: '42',
            observedAt: 100,
            instanceId: 'origin-a',
        });
        component.$el = element;
        component.init();

        const changed = bodyListeners.get('record-changed-customer-form');
        elementListeners.get('htmx:before:request')({
            detail: { ctx: { sourceElement: element, sourceEvent: { type: 'submit' } } },
        });

        // This form's own save, and an event without an origin that it could
        // have sent, are both dropped.
        changed({ detail: { recordId: '42', changedAt: 200, originInstance: 'origin-a' } });
        changed({ detail: { recordId: '42', changedAt: 250 } });
        assert.equal(warnings.length, 0);

        changed({ detail: { recordId: '42', changedAt: 300, originInstance: 'origin-b' } });
        assert.equal(warnings.length, 1);
        assert.equal(warnings[0].type, RECORD_CHANGE_WARNING_EVENT);
        assert.equal(warnings[0].detail.form, element);
        assert.equal(warnings[0].detail.changedAt, 300);
    } finally {
        globalThis.document = previousDocument;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

test('non-submit htmx requests do not suppress record advisories', () => {
    const previousDocument = globalThis.document;
    const previousCustomEvent = globalThis.CustomEvent;
    const bodyListeners = new Map();
    const elementListeners = new Map();
    const warnings = [];

    globalThis.CustomEvent = class {
        constructor(type, init) {
            this.type = type;
            this.detail = init?.detail;
        }
    };
    globalThis.document = {
        body: {
            addEventListener(name, callback) { bodyListeners.set(name, callback); },
            removeEventListener(name) { bodyListeners.delete(name); },
        },
        dispatchEvent(event) { warnings.push(event); },
    };

    try {
        const element = {
            id: 'customer-form',
            isConnected: true,
            addEventListener(name, callback) { elementListeners.set(name, callback); },
            removeEventListener(name) { elementListeners.delete(name); },
        };
        const component = createForm([], {
            enabled: true,
            recordId: '42',
            observedAt: 100,
            instanceId: 'origin-a',
        });
        component.$el = element;
        component.init();

        const changed = bodyListeners.get('record-changed-customer-form');

        elementListeners.get('htmx:before:request')({
            detail: { ctx: { sourceElement: element, sourceEvent: { type: 'input' } } },
        });
        changed({ detail: { recordId: '42', changedAt: 200 } });

        assert.equal(warnings.length, 1);
        assert.equal(warnings[0].type, RECORD_CHANGE_WARNING_EVENT);
    } finally {
        globalThis.document = previousDocument;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

test('mass record events warn regardless of the open record id', () => {
    const previousDocument = globalThis.document;
    const previousCustomEvent = globalThis.CustomEvent;
    const bodyListeners = new Map();
    const warnings = [];

    globalThis.CustomEvent = class {
        constructor(type, init) {
            this.type = type;
            this.detail = init?.detail;
        }
    };
    globalThis.document = {
        body: {
            addEventListener(name, callback) { bodyListeners.set(name, callback); },
            removeEventListener(name) { bodyListeners.delete(name); },
        },
        dispatchEvent(event) { warnings.push(event); },
    };

    try {
        const component = createForm([], {
            enabled: true,
            recordId: '42',
            observedAt: 100,
            instanceId: 'origin-a',
        });
        component.$el = {
            id: 'customer-form',
            addEventListener() {},
        };
        component.init();

        bodyListeners.get('record-changed-customer-form')({
            detail: { allRecords: true, changedAt: 200 },
        });
        bodyListeners.get('record-deleted-customer-form')({
            detail: { allRecords: true, changedAt: 300 },
        });

        assert.deepEqual(warnings.map(event => event.type), [
            RECORD_CHANGE_WARNING_EVENT,
            RECORD_DELETE_WARNING_EVENT,
        ]);
    } finally {
        globalThis.document = previousDocument;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

test('a disconnected modal form unregisters before handling a record event', () => {
    const previousDocument = globalThis.document;
    const previousCustomEvent = globalThis.CustomEvent;
    const bodyListeners = new Map();
    const warnings = [];

    globalThis.CustomEvent = class {
        constructor(type, init) {
            this.type = type;
            this.detail = init?.detail;
        }
    };
    globalThis.document = {
        body: {
            addEventListener(name, callback) { bodyListeners.set(name, callback); },
            removeEventListener(name) { bodyListeners.delete(name); },
        },
        dispatchEvent(event) { warnings.push(event); },
    };

    try {
        const element = {
            id: 'customer-form',
            isConnected: true,
            addEventListener() {},
        };
        const component = createForm([], {
            enabled: true,
            recordId: '42',
            observedAt: 100,
        });
        component.$el = element;
        component.init();

        const changed = bodyListeners.get('record-changed-customer-form');
        element.isConnected = false;
        changed({ detail: { recordId: '42', changedAt: 200 } });

        assert.equal(warnings.length, 0);
        assert.equal(bodyListeners.has('record-changed-customer-form'), false);
        assert.equal(bodyListeners.has('record-deleted-customer-form'), false);
    } finally {
        globalThis.document = previousDocument;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

test('a closing modal form unregisters before handling a record event', () => {
    const previousDocument = globalThis.document;
    const previousCustomEvent = globalThis.CustomEvent;
    const bodyListeners = new Map();
    const warnings = [];
    const closingModal = {};

    globalThis.CustomEvent = class {
        constructor(type, init) {
            this.type = type;
            this.detail = init?.detail;
        }
    };
    globalThis.document = {
        body: {
            addEventListener(name, callback) { bodyListeners.set(name, callback); },
            removeEventListener(name) { bodyListeners.delete(name); },
        },
        dispatchEvent(event) { warnings.push(event); },
    };

    try {
        const element = {
            id: 'customer-form',
            isConnected: true,
            addEventListener() {},
            closest(selector) {
                return selector === '[data-iridium-modal-closing="true"]' ? closingModal : null;
            },
        };
        const component = createForm([], {
            enabled: true,
            recordId: '42',
            observedAt: 100,
        });
        component.$el = element;
        component.init();

        const invalid = bodyListeners.get('record-invalid-customer-form');
        invalid({ detail: { recordId: '42', changedAt: 200 } });

        assert.equal(warnings.length, 0);
        assert.equal(bodyListeners.has('record-changed-customer-form'), false);
        assert.equal(bodyListeners.has('record-deleted-customer-form'), false);
        assert.equal(bodyListeners.has('record-invalid-customer-form'), false);
    } finally {
        globalThis.document = previousDocument;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

test('change events still mark fields touched when unsaved warnings are disabled', () => {
    const listeners = new Map();
    const component = createForm();
    component.$el = {
        addEventListener(name, callback) { listeners.set(name, callback); },
        removeEventListener() {},
    };
    component.init();

    listeners.get('change')({ target: { name: 'status' } });

    assert.equal(component.isTouched('status'), true);
});

test('opt-in forms become dirty after meaningful edits and can be marked clean', () => {
    const previousWindow = globalThis.window;
    const listeners = new Map();
    globalThis.window = {
        addEventListener(name, callback) { listeners.set(name, callback); },
        removeEventListener(name) { listeners.delete(name); },
    };

    const control = { tagName: 'INPUT', type: 'text', name: 'name', value: 'Before', disabled: false };
    const formListeners = new Map();
    const form = {
        dataset: { iridiumUnsavedChanges: 'true' },
        elements: [control],
        isConnected: true,
        addEventListener(name, callback) { formListeners.set(name, callback); },
        removeEventListener(name) { formListeners.delete(name); },
        dispatchEvent() {},
    };

    try {
        const component = createForm([], {}, true);
        component.$el = form;
        component.init();

        assert.equal(component.isDirty(), false);
        control.value = 'After';
        formListeners.get('input')({ target: control });
        assert.equal(component.isDirty(), true);
        assert.equal(isFormDirty(form), true);

        formListeners.get('htmx:after:request')({
            detail: {
                ctx: { sourceElement: form, target: form, response: { status: 200, headers: { get() { return null; } } } },
                successful: true,
            },
        });
        assert.equal(component.isDirty(), true);

        form.dataset.iridiumFormDirty = 'false';
        formListeners.get('htmx:after:settle')({ detail: { ctx: { target: form } } });
        assert.equal(component.isDirty(), true);
        assert.equal(isFormDirty(form), true);

        component.markClean();
        control.value = 'Changed by custom select';
        formListeners.get('change')({ target: control });
        assert.equal(component.isDirty(), true);
        assert.equal(component.isTouched('name'), true);

        component.markClean();
        control.value = 'uploaded-file-id';
        formListeners.get('iridium:file-upload-complete')({});
        assert.equal(component.isDirty(), true);

        const dirtyUnload = {
            prevented: false,
            preventDefault() { this.prevented = true; },
            returnValue: 'unchanged',
        };
        listeners.get('beforeunload')(dirtyUnload);
        assert.equal(dirtyUnload.prevented, true);
        assert.equal(dirtyUnload.returnValue, '');

        formListeners.get('htmx:after:request')({
            detail: {
                ctx: { sourceElement: form, target: form, sourceEvent: { type: 'submit' }, response: { status: 200, headers: { get() { return null; } } } },
                successful: true,
            },
        });
        assert.equal(component.isDirty(), false);

        control.value = 'Rejected';
        formListeners.get('input')({ target: control });
        formListeners.get('htmx:after:request')({
            detail: {
                ctx: { sourceElement: form, target: form, response: { status: 422, headers: { get() { return null; } } } },
                successful: false,
            },
        });
        assert.equal(component.isDirty(), true);

        formListeners.get('htmx:after:request')({
            detail: {
                ctx: { sourceElement: { name: 'status' }, target: form, sourceEvent: { type: 'change' }, response: { status: 200, headers: { get() { return null; } } } },
                successful: true,
            },
        });
        assert.equal(component.isDirty(), true);

        control.value = 'Preflight';
        formListeners.get('input')({ target: control });
        formListeners.get('htmx:after:request')({
            detail: {
                ctx: { sourceElement: form, target: form, response: { status: 200, headers: { get(name) { return name === 'HX-Reswap' ? 'none' : null; } } } },
                successful: true,
            },
        });
        assert.equal(component.isDirty(), true);

        component.markClean();
        assert.equal(component.isDirty(), false);
        assert.equal(serializeFormState(form), component.unsavedChangesBaseline);

        const cleanUnload = {
            prevented: false,
            preventDefault() { this.prevented = true; },
            returnValue: 'unchanged',
        };
        listeners.get('beforeunload')(cleanUnload);
        assert.equal(cleanUnload.prevented, false);
        assert.equal(cleanUnload.returnValue, 'unchanged');

        component.destroy();
        assert.equal(listeners.has('beforeunload'), false);
    } finally {
        globalThis.window = previousWindow;
    }
});

test('a live form morph keeps the original baseline when Alpine reinitializes', () => {
    const previousWindow = globalThis.window;
    const previousRequestAnimationFrame = globalThis.requestAnimationFrame;
    const control = { tagName: 'INPUT', type: 'hidden', name: 'destination', value: 'source-a', disabled: false };
    const listeners = new Map();
    const form = {
        dataset: { iridiumUnsavedChanges: 'true' },
        elements: [control],
        addEventListener(name, callback) { listeners.set(name, callback); },
        removeEventListener() {},
        dispatchEvent() {},
    };
    globalThis.window = {
        addEventListener() {},
        removeEventListener() {},
    };
    globalThis.requestAnimationFrame = callback => callback();

    try {
        const initialComponent = createForm([], {}, true);
        initialComponent.$el = form;
        initialComponent.init();
        assert.equal(initialComponent.isDirty(), false);

        control.value = 'destination-b';
        listeners.get('change')({ target: control });
        assert.equal(initialComponent.isDirty(), true);

        // A live response can reinitialize Alpine and reset the server-rendered
        // dirty attribute while retaining the existing form node.
        form.dataset.iridiumFormDirty = 'false';
        const replacementComponent = createForm([], {}, true);
        replacementComponent.$el = form;
        replacementComponent.init();

        assert.equal(replacementComponent.isDirty(), true);
        assert.equal(form.dataset.iridiumFormDirty, 'true');

        replacementComponent.markClean();
        assert.equal(replacementComponent.isDirty(), false);

        control.value = 'destination-c';
        listeners.get('change')({ target: control });
        assert.equal(replacementComponent.isDirty(), true);
    } finally {
        globalThis.window = previousWindow;
        globalThis.requestAnimationFrame = previousRequestAnimationFrame;
    }
});

test('initial component updates do not mark a fresh form dirty', () => {
    const previousWindow = globalThis.window;
    const previousRequestAnimationFrame = globalThis.requestAnimationFrame;
    const control = { tagName: 'INPUT', type: 'hidden', name: 'serviceType', value: '', disabled: false };
    const listeners = new Map();
    let settle;
    const form = {
        dataset: { iridiumUnsavedChanges: 'true' },
        elements: [control],
        addEventListener(name, callback) { listeners.set(name, callback); },
        removeEventListener() {},
        dispatchEvent() {},
    };
    globalThis.window = {
        addEventListener() {},
        removeEventListener() {},
    };
    globalThis.requestAnimationFrame = callback => { settle = callback; };

    try {
        const component = createForm([], {}, true);
        component.$el = form;
        component.init();

        // Custom fields can write their hidden request value and dispatch a
        // synthetic change while Alpine is still initialising the form.
        control.value = '1';
        listeners.get('change')({ target: control, isTrusted: false });

        assert.equal(component.isDirty(), false);
        settle();
        assert.equal(component.isDirty(), false);
        assert.equal(component.unsavedChangesBaseline, serializeFormState(form));

        control.value = '2';
        listeners.get('change')({ target: control, isTrusted: false });
        assert.equal(component.isDirty(), true);
    } finally {
        globalThis.window = previousWindow;
        globalThis.requestAnimationFrame = previousRequestAnimationFrame;
    }
});

test('dirty opt-in forms block page navigation but not their own HTMX requests', () => {
    const dirtyForm = {
        dataset: { iridiumUnsavedChanges: 'true', iridiumFormDirty: 'true' },
        closest() { return this; },
    };
    const root = { querySelectorAll: () => [dirtyForm] };
    const navigation = {
        tagName: 'A',
        getAttribute(name) {
            return name === 'hx-target' ? '#content' : null;
        },
        closest() { return null; },
        matches(selector) { return selector === 'a[hx-get]' || selector === 'a[hx-boost]'; },
    };
    const formRequest = {
        closest() { return dirtyForm; },
        getAttribute(name) { return name === 'hx-target' ? '#content' : null; },
        matches() { return false; },
    };
    const submitter = {
        closest() { return dirtyForm; },
        getAttribute(name) { return name === 'hx-target' ? '#content' : null; },
        matches() { return false; },
    };
    const confirmedForm = {
        dataset: { iridiumConfirmation: 'confirmed' },
    };
    const confirmedSubmitter = {
        closest() { return confirmedForm; },
        getAttribute() { return null; },
        matches() { return false; },
    };
    const boostedNavigation = {
        tagName: 'A',
        getAttribute() { return null; },
        closest(selector) { return selector === '[hx-boost="true"]' ? {} : null; },
        matches(selector) { return selector === 'a'; },
    };

    assert.equal(isHtmxNavigationRequest({ ctx: { sourceElement: navigation, target: { id: 'content' } } }), true);
    assert.equal(findUnsavedFormForRequest({ ctx: { sourceElement: navigation, target: { id: 'content' } } }, root), dirtyForm);
    assert.equal(isHtmxNavigationRequest({ ctx: { sourceElement: boostedNavigation } }), true);
    assert.equal(isHtmxNavigationRequest({ ctx: { sourceElement: formRequest, target: { id: 'content' } } }), true);
    assert.equal(isHtmxNavigationRequest({
        ctx: {
            sourceElement: submitter,
            target: { id: 'content' },
            sourceEvent: { type: 'submit', submitter },
        },
    }), false);
    assert.equal(isHtmxNavigationRequest({
        ctx: { sourceElement: confirmedSubmitter, target: { id: 'content' } },
    }), false);
    assert.equal(isHtmxNavigationRequest({ ctx: { sourceElement: dirtyForm, target: { id: 'content' } } }), false);
});

function unsavedChangesHarness({ warn = true, value = 'Unit 1', dataset } = {}) {
    const windowListeners = new Map();
    const formListeners = new Map();
    const control = { tagName: 'INPUT', type: 'text', name: 'Name', value, disabled: false };
    const form = {
        dataset: dataset ?? (warn ? { iridiumUnsavedChanges: 'true', iridiumFormDirty: 'false' } : {}),
        elements: [control],
        isConnected: true,
        addEventListener(name, callback) { formListeners.set(name, callback); },
        removeEventListener(name) { formListeners.delete(name); },
        dispatchEvent() {},
    };
    let settle = () => {};
    const previousWindow = globalThis.window;
    const previousRequestAnimationFrame = globalThis.requestAnimationFrame;
    globalThis.window = {
        addEventListener(name, callback) { windowListeners.set(name, callback); },
        removeEventListener(name) { windowListeners.delete(name); },
    };
    globalThis.requestAnimationFrame = callback => { settle = callback; };
    const component = createForm([], {}, warn);
    component.$el = form;
    return {
        component,
        control,
        form,
        formListeners,
        windowListeners,
        init() { component.init(); },
        settle() { settle(); },
        restore() {
            globalThis.window = previousWindow;
            globalThis.requestAnimationFrame = previousRequestAnimationFrame;
        },
    };
}

function liveResponse(form, sourceElement) {
    return {
        detail: {
            ctx: {
                sourceElement,
                target: form,
                sourceEvent: { type: 'change' },
                response: { status: 200, headers: { get() { return null; } } },
            },
        },
    };
}

function formsMatching(forms) {
    return {
        querySelectorAll(selector) {
            return forms.filter(form =>
                (!selector.includes('data-iridium-unsaved-changes="true"') || form.dataset.iridiumUnsavedChanges === 'true') &&
                (!selector.includes('data-iridium-form-dirty="true"') || form.dataset.iridiumFormDirty === 'true'));
        },
    };
}

const contentNavigation = {
    ctx: {
        sourceElement: {
            closest() { return null; },
            getAttribute(name) { return name === 'hx-target' ? '#content' : null; },
            matches() { return false; },
        },
        target: { id: 'content' },
    },
};

test('opted-out forms never track edits, warn on unload, or block navigation', () => {
    const harness = unsavedChangesHarness({ warn: false });
    try {
        harness.init();
        harness.settle();

        assert.equal(harness.formListeners.has('input'), false);
        assert.equal(harness.formListeners.has('htmx:after:settle'), false);
        assert.equal(harness.windowListeners.has('beforeunload'), false);

        harness.control.value = 'Edited';
        harness.formListeners.get('change')({ target: harness.control, isTrusted: true });
        harness.form.dataset.iridiumStateDirty = 'true';
        harness.formListeners.get('touched')({ detail: { name: 'Name' }, isTrusted: true });

        assert.equal(harness.component.isDirty(), false);
        assert.equal(harness.form.dataset.iridiumFormDirty, undefined);
        assert.equal(isFormDirty(harness.form), false);
        assert.equal(harness.component.isTouched('Name'), true);
        assert.equal(findUnsavedFormForRequest(contentNavigation, formsMatching([harness.form])), null);
    } finally {
        harness.restore();
    }
});

test('a dirty marker without the opt-in attribute does not block navigation', () => {
    const stale = { dataset: { iridiumFormDirty: 'true' } };
    assert.equal(isFormDirty(stale), false);
    assert.equal(findUnsavedFormForRequest(contentNavigation, formsMatching([stale])), null);
});

test('an unedited opt-in form stays clean through settles and live responses', () => {
    const harness = unsavedChangesHarness();
    try {
        harness.init();
        harness.settle();
        const { component, form, formListeners, windowListeners, control } = harness;

        // A live response morphs the form with the same server values and
        // re-renders the dirty marker; neither is a user edit.
        formListeners.get('htmx:after:request')(liveResponse(form, control));
        form.dataset.iridiumFormDirty = 'false';
        form.dataset.iridiumStateDirty = 'false';
        formListeners.get('htmx:after:settle')({ detail: { ctx: { target: form } } });
        formListeners.get('change')({ target: control, isTrusted: false });

        assert.equal(component.isDirty(), false);
        assert.equal(isFormDirty(form), false);
        assert.equal(findUnsavedFormForRequest(contentNavigation, formsMatching([form])), null);

        const unload = { prevented: false, preventDefault() { this.prevented = true; } };
        windowListeners.get('beforeunload')(unload);
        assert.equal(unload.prevented, false);
    } finally {
        harness.restore();
    }
});

test('each rendered form node baselines its own values, not the previous page', () => {
    // Record pages for the same definition share a form id, so navigating
    // between records renders a same-id form node with different values.
    const first = unsavedChangesHarness({ value: 'Unit 1' });
    try {
        first.init();
        first.settle();
    } finally {
        first.restore();
    }

    const second = unsavedChangesHarness({ value: 'Unit 2' });
    try {
        second.init();
        second.settle();
        second.formListeners.get('htmx:after:settle')({ detail: { ctx: { target: second.form } } });

        assert.equal(second.component.isDirty(), false);
        assert.equal(second.component.unsavedChangesBaseline, serializeFormState(second.form));
        assert.match(second.component.unsavedChangesBaseline, /Unit 2/);
    } finally {
        second.restore();
    }
});

test('the server dirty flag marks the form dirty until the server clears it', () => {
    const harness = unsavedChangesHarness();
    try {
        harness.init();
        harness.settle();
        const { component, form, formListeners } = harness;

        form.dataset.iridiumStateDirty = 'true';
        formListeners.get('htmx:after:settle')({ detail: { ctx: { target: form } } });
        assert.equal(component.isDirty(), true);
        assert.equal(isFormDirty(form), true);

        form.dataset.iridiumStateDirty = 'false';
        formListeners.get('htmx:after:settle')({ detail: { ctx: { target: form } } });
        assert.equal(component.isDirty(), false);
        assert.equal(isFormDirty(form), false);
    } finally {
        harness.restore();
    }
});

test('a server-dirty form rendered fresh starts dirty', () => {
    const harness = unsavedChangesHarness({
        dataset: { iridiumUnsavedChanges: 'true', iridiumFormDirty: 'false', iridiumStateDirty: 'true' },
    });
    try {
        harness.init();
        harness.settle();
        assert.equal(harness.component.isDirty(), true);
        assert.equal(harness.form.dataset.iridiumFormDirty, 'true');
    } finally {
        harness.restore();
    }
});

test('resetting a dirty form marks it clean', async () => {
    const harness = unsavedChangesHarness();
    try {
        harness.init();
        harness.settle();
        const { component, control, formListeners } = harness;

        control.value = 'Edited';
        formListeners.get('input')({ target: control, isTrusted: true });
        assert.equal(component.isDirty(), true);

        control.value = 'Unit 1';
        formListeners.get('reset')();
        await Promise.resolve();
        assert.equal(component.isDirty(), false);
    } finally {
        harness.restore();
    }
});

test('reverting an edit makes the form clean again', () => {
    const harness = unsavedChangesHarness();
    try {
        harness.init();
        harness.settle();
        const { component, control, formListeners } = harness;

        control.value = 'Edited';
        formListeners.get('input')({ target: control, isTrusted: true });
        assert.equal(component.isDirty(), true);

        control.value = 'Unit 1';
        formListeners.get('input')({ target: control, isTrusted: true });
        assert.equal(component.isDirty(), false);
    } finally {
        harness.restore();
    }
});

test('form state preserves repeated values from multiple fields', () => {
    const form = {
        elements: [
            { tagName: 'INPUT', type: 'hidden', name: 'statuses', value: 'draft', disabled: false },
            { tagName: 'INPUT', type: 'hidden', name: 'statuses', value: 'published', disabled: false },
        ],
    };

    assert.equal(serializeFormState(form), JSON.stringify([
        ['statuses', 'draft'],
        ['statuses', 'published'],
    ]));
});

test('form state captures file metadata and native multiple selections', () => {
    const form = {
        elements: [
            {
                tagName: 'INPUT',
                type: 'file',
                name: 'documents',
                files: [
                    { name: 'brief.pdf', size: 12, lastModified: 100, type: 'application/pdf' },
                    { name: 'notes.txt', size: 8, lastModified: 200, type: 'text/plain' },
                ],
                disabled: false,
            },
            {
                tagName: 'SELECT',
                name: 'statuses',
                multiple: true,
                selectedOptions: [{ value: 'draft' }, { value: 'published' }],
                disabled: false,
            },
        ],
    };

    assert.equal(serializeFormState(form), JSON.stringify([
        ['documents', [
            { name: 'brief.pdf', size: 12, lastModified: 100, type: 'application/pdf' },
            { name: 'notes.txt', size: 8, lastModified: 200, type: 'text/plain' },
        ]],
        ['statuses', ['draft', 'published']],
    ]));
});

test('a saved form turns clean and still tracks later picker edits', () => {
    const harness = unsavedChangesHarness();
    try {
        harness.init();
        harness.settle();
        const { component, control, form, formListeners } = harness;

        control.value = 'Edited';
        formListeners.get('input')({ target: control, isTrusted: true });
        assert.equal(component.isDirty(), true);

        form.dataset.iridiumStateDirty = 'false';
        formListeners.get('iridium:form-saved')();
        harness.settle();
        harness.settle();
        assert.equal(component.isDirty(), false);
        assert.equal(isFormDirty(form), false);

        // Date pickers and custom selects report edits with synthetic events.
        control.value = 'Picked';
        formListeners.get('touched')({ target: control, isTrusted: false, detail: { name: 'Name' } });
        assert.equal(component.isDirty(), true);
    } finally {
        harness.restore();
    }
});

test('a save that does not settle clean does not stop tracking synthetic edits', () => {
    const harness = unsavedChangesHarness();
    try {
        harness.init();
        harness.settle();
        const { component, control, form, formListeners } = harness;

        control.value = 'Edited';
        formListeners.get('input')({ target: control, isTrusted: true });
        formListeners.get('iridium:form-saved')();
        // The server still reports the draft dirty when the frames run, so
        // this is not a clean save point.
        form.dataset.iridiumStateDirty = 'true';
        harness.settle();
        harness.settle();

        form.dataset.iridiumStateDirty = 'false';
        control.value = 'Picked';
        formListeners.get('touched')({ target: control, isTrusted: false, detail: { name: 'Name' } });
        assert.equal(component.isDirty(), true, 'synthetic edits must be tracked once the save settles');
    } finally {
        harness.restore();
    }
});

// While a save waited for uploads, Submit looked as if it had done nothing.
test('a form says that a save waits for uploads, once it has for a second', t => {
    t.mock.timers.enable({ apis: ['setTimeout', 'Date'], now: 1000 });
    const { component, form, formListeners, init, restore } = unsavedChangesHarness({ warn: false });
    const note = since => {
        form.__iridiumUploadsWaitSince = since;
        formListeners.get('iridium:form-uploads-wait')();
    };
    const said = () => [component.submitNotice, component.isBusy()];
    try {
        init();
        note(Date.now());
        t.mock.timers.tick(999);
        assert.deepEqual(said(), ['', false]);
        t.mock.timers.tick(1);
        assert.deepEqual(said(), ['ui.form.saving_after_uploads', true]);
        note(undefined);
        assert.deepEqual(said(), ['', false]);

        // A wait that is over sooner shows nothing.
        note(Date.now());
        t.mock.timers.tick(500);
        note(undefined);
        t.mock.timers.tick(5000);
        assert.deepEqual(said(), ['', false]);
    } finally {
        restore();
    }
});

// Alpine sets the component up again when a live answer changes its x-data.
test('a form set up again while a save waits for uploads still says so', t => {
    t.mock.timers.enable({ apis: ['setTimeout', 'Date'], now: 1000 });
    const { component, form, init, restore } = unsavedChangesHarness({ warn: false });
    try {
        form.__iridiumUploadsWaitSince = Date.now();
        t.mock.timers.tick(700);
        init();
        t.mock.timers.tick(300);
        assert.equal(component.isBusy(), true);
        component.destroy();
        t.mock.timers.tick(5000);
        assert.equal(component.isBusy(), true, 'a component that is gone changes no more');
    } finally {
        restore();
    }
});
