import test from 'node:test';
import assert from 'node:assert/strict';

import { isBehindOpenModal } from '../static/js/utils/shortcut.js';

// Reviewer probe: a confirmation dialog opened over a modal form. The form's
// button sits in the lower modal, which the confirmation covers.
test('a button in a modal covered by a confirmation dialog', () => {
    const button = { name: 'modal form submit' };
    const modalForm = { contains: (el) => el === button, getClientRects: () => [{}] };
    const confirmation = { contains: () => false, getClientRects: () => [{}] };
    const documentRef = { querySelectorAll: () => [modalForm, confirmation] };
    const behind = isBehindOpenModal(button, documentRef);
    console.log(`isBehindOpenModal(button in the covered modal) = ${behind}`);
    assert.equal(behind, true, 'the covered modal form still answers its shortcut');
});
