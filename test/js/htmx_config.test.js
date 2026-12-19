import test from 'node:test';
import assert from 'node:assert/strict';

import { configureHtmx, keepHistoryForUnswappedErrors } from '../../static/js/utils/htmx_config.js';

test('disables settle transitions so swaps never borrow the outgoing attributes', () => {
    // A settle delay makes htmx copy the previous same-id element's attributes
    // (including input values and x-data) onto new content until it settles.
    const htmx = { config: { defaultSettleDelay: 1 } };
    configureHtmx(htmx, { dataset: {} });
    assert.equal(htmx.config.defaultSettleDelay, 0);
});

test('keeps validation responses swappable and follows the preload flag', () => {
    const htmx = { config: {} };
    configureHtmx(htmx, { dataset: { htmxPreload: 'true' } });

    assert.equal(htmx.config.noSwap.includes(422), false);
    assert.equal(htmx.config.noSwap.includes(404), true);
    assert.equal(htmx.config.noSwap.includes('5xx'), true);
    assert.equal(htmx.config.preload.autoBoost, true);

    configureHtmx(htmx, { dataset: {} });
    assert.equal(htmx.config.preload.autoBoost, false);
});

test('an error htmx does not swap leaves the address alone', () => {
    const listeners = {};
    const documentRef = { addEventListener: (name, handler) => { listeners[name] = handler; } };
    const htmx = { config: { noSwap: [204, 304, 403, '5xx'] } };
    assert.equal(keepHistoryForUnswappedErrors(htmx, documentRef), true);

    const kept = status => {
        let prevented = false;
        listeners['htmx:before:history:update']({ detail: { response: { status } }, preventDefault: () => { prevented = true; } });
        return prevented;
    };
    assert.equal(kept(403), true);
    assert.equal(kept(503), true);
    // A validation answer is swapped, and so is any status an app took out
    // of noSwap; a 204 may carry HX-Push-Url on purpose.
    assert.equal(kept(422), false);
    assert.equal(kept(404), false);
    assert.equal(kept(204), false);
    assert.equal(kept(200), false);
});

// A minimal element for a browser without relaxed DOM name validation:
// setAttribute rejects names such as @click, while the parser (and so an
// imported Attr node) accepts them.
function strictElement(documentRef, attributes = {}) {
    const values = new Map(Object.entries(attributes));
    return {
        ownerDocument: documentRef,
        get attributes() {
            return Array.from(values, ([name, value]) => ({ name, value }));
        },
        getAttribute: name => (values.has(name) ? values.get(name) : null),
        hasAttribute: name => values.has(name),
        setAttribute(name, value) {
            if (!/^[A-Za-z_:][-A-Za-z0-9_:.]*$/.test(name)) {
                const error = new Error(`'${name}' is not a valid attribute name.`);
                error.name = 'InvalidCharacterError';
                throw error;
            }
            values.set(name, String(value));
        },
        setAttributeNode(attr) {
            values.set(attr.name, attr.value);
        },
        removeAttribute: name => values.delete(name),
    };
}

function strictDocument() {
    const documentRef = {
        createElement: () => strictElement(documentRef),
        importNode: attr => ({ name: attr.name, value: attr.value }),
    };
    return documentRef;
}

// The attribute copy htmx 4's morph performs for each node it keeps.
function morphAttributes(extensions, oldNode, newNode) {
    for (const extension of extensions) {
        if (extension.htmx_before_morph_node?.(oldNode, { oldNode, newNode }) === false) return;
    }
    for (const attr of newNode.attributes) {
        if (oldNode.getAttribute(attr.name) !== attr.value) oldNode.setAttribute(attr.name, attr.value);
    }
    for (const attr of oldNode.attributes) {
        if (!newNode.hasAttribute(attr.name)) oldNode.removeAttribute(attr.name);
    }
}

// Removing the first repeater card morphs it into the next card, which changes
// its remove button's @click. On Chromium 141 htmx's setAttribute threw there,
// the swap stopped halfway, and the removed card stayed on screen.
test('morphing an Alpine shorthand attribute does not abort the swap', () => {
    const documentRef = strictDocument();
    const extensions = [];
    const htmx = { config: {}, registerExtension: (name, extension) => { extensions.push(extension); } };
    configureHtmx(htmx, { dataset: {}, ownerDocument: documentRef });

    const oldButton = strictElement(documentRef, { '@click': 'removeItem("item-a")', 'data-repeater-remove': '', class: 'old' });
    const newButton = strictElement(documentRef, { '@click': 'removeItem("item-b")', 'data-repeater-remove': '', class: 'new' });

    assert.doesNotThrow(() => morphAttributes(extensions, oldButton, newButton));
    assert.equal(oldButton.getAttribute('@click'), 'removeItem("item-b")');
    assert.equal(oldButton.getAttribute('class'), 'new');
});
