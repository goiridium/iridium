import test from 'node:test';
import assert from 'node:assert/strict';

import createForm, {
    appendFormConfirmation,
    RECORD_CHANGE_WARNING_EVENT,
    RECORD_DELETE_WARNING_EVENT,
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
