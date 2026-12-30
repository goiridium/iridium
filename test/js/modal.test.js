import test from 'node:test';
import assert from 'node:assert/strict';

import createModal from '../../static/js/components/modal.js';
import createForm, { isFormDirty } from '../../static/js/components/form.js';

test('closing a modal unmounts its transient form content after the leave transition', () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const previousCustomEvent = globalThis.CustomEvent;
    const previousSetTimeout = globalThis.setTimeout;
    const previousClearTimeout = globalThis.clearTimeout;
    const content = {
        dataset: {},
        replaceChildrenCalls: 0,
        replaceChildren() { this.replaceChildrenCalls++; },
    };
    let fireClear;
    globalThis.setTimeout = callback => {
        fireClear = callback;
        return 1;
    };
    globalThis.clearTimeout = () => {};
    globalThis.CustomEvent = class {
        constructor(type, init) {
            this.type = type;
            this.detail = init?.detail;
        }
    };
    globalThis.window = {
        dispatchEvent() {},
    };
    globalThis.document = {
        body: {
            dispatchEvent() {},
        },
        getElementById(id) {
            return id === 'modal-content' ? content : null;
        },
    };

    try {
        const modal = createModal();
        modal.open = true;
        modal.sizeClass = 'ir-modal-size-large';

        modal.handleClose();

        assert.equal(modal.open, false);
        assert.equal(modal.sizeClass, 'ir-modal-size-large');
        assert.equal(content.dataset.iridiumModalClosing, 'true');
        assert.equal(content.replaceChildrenCalls, 0);

        fireClear();

        assert.equal(modal.sizeClass, '');
        assert.equal(content.replaceChildrenCalls, 1);
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
        globalThis.CustomEvent = previousCustomEvent;
        globalThis.setTimeout = previousSetTimeout;
        globalThis.clearTimeout = previousClearTimeout;
    }
});

test('opening new modal content clears the closing state', () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const bodyListeners = new Map();
    const content = {
        id: 'modal-content',
        dataset: { iridiumModalClosing: 'true' },
        querySelector(selector) {
            return selector === '[data-form-modal]' ? { dataset: {} } : null;
        },
        querySelectorAll() { return []; },
        scrollTo() {},
        closest() { return null; },
    };

    globalThis.window = {
        addEventListener() {},
        removeEventListener() {},
        dispatchEvent() {},
        requestAnimationFrame(callback) { callback(); },
    };
    globalThis.document = {
        activeElement: null,
        body: {
            addEventListener(name, callback) { bodyListeners.set(name, callback); },
            removeEventListener(name) { bodyListeners.delete(name); },
        },
        getElementById(id) { return id === 'modal-content' ? content : null; },
    };

    try {
        const modal = createModal();
        modal.$nextTick = callback => callback();
        modal.init();

        bodyListeners.get('htmx:after:swap')({ detail: { ctx: { target: content } } });

        assert.equal(content.dataset.iridiumModalClosing, undefined);
        assert.equal(modal.open, true);
        modal.destroy();
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
    }
});

test('closing a dirty modal form requests confirmation before unmounting', () => {
    const previousDocument = globalThis.document;
    const previousCustomEvent = globalThis.CustomEvent;
    const events = [];
    const form = {
        dataset: { iridiumUnsavedChanges: 'true', iridiumFormDirty: 'true' },
    };
    const content = {
        querySelectorAll() { return [form]; },
        replaceChildren() {},
    };
    globalThis.CustomEvent = class {
        constructor(type, init) {
            this.type = type;
            this.detail = init?.detail;
        }
    };
    globalThis.document = {
        body: {
            dispatchEvent() {},
        },
        getElementById(id) { return id === 'modal-content' ? content : null; },
        dispatchEvent(event) {
            events.push(event);
            event.detail.handled = true;
        },
    };

    try {
        const modal = createModal();
        modal.open = true;
        modal.close();

        assert.equal(events.length, 1);
        assert.equal(events[0].type, 'iridium:unsaved-changes-request');
        assert.equal(events[0].detail.form, form);
    } finally {
        globalThis.document = previousDocument;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

test('a successful form submit can close a dirty modal without confirmation', () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const previousCustomEvent = globalThis.CustomEvent;
    const bodyListeners = new Map();
    const content = {
        dataset: {},
        querySelectorAll() {
            return [{ dataset: { iridiumUnsavedChanges: 'true', iridiumFormDirty: 'true' } }];
        },
        replaceChildren() {},
    };

    globalThis.CustomEvent = class {
        constructor(type, init) {
            this.type = type;
            this.detail = init?.detail;
        }
    };
    globalThis.window = {
        addEventListener() {},
        removeEventListener() {},
        dispatchEvent() {},
    };
    globalThis.document = {
        body: {
            addEventListener(name, callback) { bodyListeners.set(name, callback); },
            removeEventListener(name) { bodyListeners.delete(name); },
        },
        getElementById(id) { return id === 'modal-content' ? content : null; },
    };

    try {
        const modal = createModal();
        modal.open = true;
        modal.init();

        bodyListeners.get('iridium:modal-close')({ detail: { skipUnsaved: true } });

        assert.equal(modal.open, false);
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

test('a dirty modal stays open when no confirmation handler is mounted', () => {
    const previousDocument = globalThis.document;
    const previousCustomEvent = globalThis.CustomEvent;
    let replacements = 0;
    const form = {
        dataset: { iridiumUnsavedChanges: 'true', iridiumFormDirty: 'true' },
    };
    const content = {
        querySelectorAll() { return [form]; },
        replaceChildren() { replacements++; },
    };
    globalThis.CustomEvent = class {
        constructor(type, init) {
            this.type = type;
            this.detail = init?.detail;
        }
    };
    globalThis.document = {
        getElementById(id) { return id === 'modal-content' ? content : null; },
        dispatchEvent() {},
    };

    try {
        const modal = createModal();
        modal.open = true;
        modal.close();

        assert.equal(modal.open, true);
        assert.equal(replacements, 0);
    } finally {
        globalThis.document = previousDocument;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

test('a modal form remains guarded after a live select response', () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const listeners = new Map();
    const events = [];
    const control = { tagName: 'INPUT', type: 'hidden', name: 'status', value: 'draft', disabled: false };
    const form = {
        dataset: { iridiumUnsavedChanges: 'true' },
        elements: [control],
        addEventListener(name, callback) { listeners.set(name, callback); },
        removeEventListener(name) { listeners.delete(name); },
        dispatchEvent() {},
    };
    const content = {
        querySelectorAll() { return [form]; },
    };

    globalThis.window = {
        addEventListener() {},
        removeEventListener() {},
    };
    globalThis.document = {
        getElementById(id) { return id === 'modal-content' ? content : null; },
        dispatchEvent(event) {
            events.push(event);
            event.detail.handled = true;
        },
    };

    try {
        const formComponent = createForm([], {}, true);
        formComponent.$el = form;
        formComponent.init();

        control.value = 'published';
        listeners.get('input')({ target: control });
        listeners.get('htmx:after:request')({
            detail: {
                ctx: { sourceElement: { name: 'status' }, target: form, sourceEvent: { type: 'change' }, response: { status: 200, headers: { get() { return null; } } } },
                successful: true,
            },
        });

        assert.equal(isFormDirty(form), true);

        const modal = createModal();
        modal.open = true;
        modal.close();

        assert.equal(events.length, 1);
        assert.equal(events[0].type, 'iridium:unsaved-changes-request');
        assert.equal(events[0].detail.form, form);
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
    }
});

// Back left a modal open over the page it reached. With unsaved changes in
// its form, the reader was asked before that page was loaded, and isn't asked
// again as the modal closes.
test('Back or Forward closes an open modal without asking about its form again', () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const previousCustomEvent = globalThis.CustomEvent;
    const swapHandlers = [];
    const events = [];
    const form = { dataset: { iridiumUnsavedChanges: 'true', iridiumFormDirty: 'true' } };
    const content = {
        id: 'modal-content',
        dataset: {},
        querySelectorAll() { return [form]; },
        replaceChildren() {},
    };
    const listen = (name, handler) => { if (name === 'htmx:after:swap') swapHandlers.push(handler); };
    globalThis.CustomEvent = class {
        constructor(type, init) {
            this.type = type;
            this.detail = init?.detail;
        }
    };
    globalThis.window = {
        addEventListener() {},
        removeEventListener() {},
        dispatchEvent() {},
        matchMedia: () => ({ matches: true }),
    };
    globalThis.document = {
        body: { addEventListener: listen, removeEventListener() {} },
        addEventListener() {},
        removeEventListener() {},
        getElementById(id) { return id === 'modal-content' ? content : null; },
        dispatchEvent(event) { events.push(event); },
    };

    try {
        const modal = createModal();
        modal.init();
        modal.open = true;
        const page = { id: 'content' };
        const swap = headers => swapHandlers.forEach(handler => handler({ detail: { ctx: { target: page, request: { headers } } } }));

        swap({});
        assert.equal(modal.open, true, 'a swap of the page behind closed the modal');

        swap({ 'HX-History-Restore-Request': 'true' });
        assert.equal(modal.open, false);
        assert.deepEqual(events.map(event => event.type), []);
        modal.destroy();
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
        globalThis.CustomEvent = previousCustomEvent;
    }
});

// A field's tooltip opens in the document body, and a toast lies over the
// modal, so a click on either landed outside the dialog and closed it.
test('a click on a tooltip or a toast leaves the modal open', () => {
    const modal = createModal();
    let closed = 0;
    modal.close = () => { closed++; };

    for (const over of ['.ir-tooltip', '.ir-toast-container']) {
        modal.handleClickOutside({ target: { closest: selector => (selector.split(', ').includes(over) ? {} : null) } });
        assert.equal(closed, 0, over);
    }

    modal.handleClickOutside({ target: { closest: () => null } });
    assert.equal(closed, 1);
});

// A click's target is the nearest element holding both ends of the press, so
// a text selection dragged out of the dialog ended in a click on the overlay
// and closed the modal.
test('a press that began inside the modal and ended outside it leaves the modal open', () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const windowListeners = new Map();
    globalThis.window = {
        addEventListener(name, callback) { windowListeners.set(name, callback); },
        removeEventListener(name) { windowListeners.delete(name); },
    };
    globalThis.document = {
        body: { addEventListener() {}, removeEventListener() {} },
    };

    try {
        const modal = createModal();
        let closed = 0;
        modal.close = () => { closed++; };
        modal.init();

        const label = { closest: selector => (selector.includes('.ir-modal-dialog') ? {} : null) };
        const overlay = { closest: () => null };

        windowListeners.get('pointerdown')({ target: label });
        modal.handleClickOutside({ target: overlay });
        assert.equal(closed, 0);

        windowListeners.get('pointerdown')({ target: overlay });
        modal.handleClickOutside({ target: overlay });
        assert.equal(closed, 1);

        modal.destroy();
        assert.equal(windowListeners.has('pointerdown'), false);
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
    }
});

// A wizard's Submit is in the dialog on every step but shows on the last one:
// Tab from Next, the last control on show, walked on into the page behind.
test('Tab wraps at the last control on show, and comes back from the page behind', () => {
    const previousDocument = globalThis.document;
    const stop = (shown = true) => {
        const element = {
            focused: 0,
            checkVisibility: () => shown,
            closest: selector => (selector.includes('.ir-modal-dialog') ? {} : null),
            focus() { element.focused++; },
        };
        return element;
    };
    const closeButton = stop();
    const next = stop();
    const submit = stop(false);
    const behind = { closest: () => null };

    const press = (modal, active, shiftKey = false) => {
        let prevented = false;
        globalThis.document = { body: {}, activeElement: active };
        modal.keepTabInside({ shiftKey, preventDefault() { prevented = true; } });
        return prevented;
    };

    try {
        const modal = createModal();
        modal.$el = { querySelector: () => ({ querySelectorAll: () => [closeButton, next, submit] }) };

        assert.equal(press(modal, next), true);
        assert.equal(closeButton.focused, 1);
        assert.equal(press(modal, closeButton, true), true);
        assert.equal(next.focused, 1);
        assert.equal(press(modal, closeButton), false, 'Tab moves on by itself between the ends');

        assert.equal(press(modal, behind), true);
        assert.equal(closeButton.focused, 2);
        assert.equal(submit.focused, 0);
    } finally {
        globalThis.document = previousDocument;
    }
});
