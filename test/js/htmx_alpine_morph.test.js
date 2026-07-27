import test from 'node:test';
import assert from 'node:assert/strict';

import { RegisterHtmxAlpineMorph } from '../../static/js/htmx/htmx_alpine_morph.js';

test('data-no-morph replacement skips the detached Alpine subtree', () => {
    const previousAlpine = globalThis.Alpine;
    const previousHtmx = globalThis.htmx;
    const previousNode = globalThis.Node;
    let extension;
    let replacement;
    let skipCalls = 0;

    globalThis.Node = { DOCUMENT_FRAGMENT_NODE: 11 };
    globalThis.htmx = {
        registerExtension(_name, value) {
            extension = value;
        },
    };
    globalThis.Alpine = {
        morph(_target, _next, options) {
            const current = {
                hasAttribute(name) {
                    return name === 'data-no-morph';
                },
                replaceWith(value) {
                    replacement = value;
                },
            };
            const next = {
                cloneNode(deep) {
                    return { cloned: true, deep };
                },
            };

            options.updating(current, next, false, () => { skipCalls++; });
        },
    };

    try {
        RegisterHtmxAlpineMorph();
        const target = {};
        const result = extension.handle_swap('morph', target, {
            nodeType: 11,
            firstElementChild: {},
        });

        assert.deepEqual(replacement, { cloned: true, deep: true });
        assert.equal(skipCalls, 1);
        assert.deepEqual(result, [target]);
    } finally {
        globalThis.Alpine = previousAlpine;
        globalThis.htmx = previousHtmx;
        globalThis.Node = previousNode;
    }
});
