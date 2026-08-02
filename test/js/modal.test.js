import test from 'node:test';
import assert from 'node:assert/strict';

import createModal from '../../static/js/components/modal.js';

test('closing a modal unmounts its transient form content after the leave transition', () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const previousCustomEvent = globalThis.CustomEvent;
    const previousSetTimeout = globalThis.setTimeout;
    const previousClearTimeout = globalThis.clearTimeout;
    const content = {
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
