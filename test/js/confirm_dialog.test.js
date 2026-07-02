import test from 'node:test';
import assert from 'node:assert/strict';

import createConfirmDialog from '../../static/js/components/confirm_dialog.js';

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
