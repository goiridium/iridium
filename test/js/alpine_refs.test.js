import test from 'node:test';
import assert from 'node:assert/strict';

import { registerStableRefs } from '../../static/js/utils/alpine_refs.js';

function setup() {
    const directives = {};
    const root = {};
    const Alpine = {
        skipDuringClone: callback => callback,
        closestRoot: () => root,
        directive(name, handler) { directives[name] = handler; },
    };
    registerStableRefs(Alpine);

    const mount = (el, name) => {
        let release;
        directives.ref.inline(el, { expression: name }, { cleanup: fn => { release = fn; } });
        return release;
    };
    return { root, mount };
}

test('keeps a replacement ref when the outgoing element is destroyed after it', () => {
    const { root, mount } = setup();
    const oldWrapper = {};
    const newWrapper = {};

    const releaseOld = mount(oldWrapper, 'tableScrollWrapper');
    mount(newWrapper, 'tableScrollWrapper');
    releaseOld();

    assert.equal(root._x_refs.tableScrollWrapper, newWrapper);
});

test('releases a ref when its own element is destroyed', () => {
    const { root, mount } = setup();
    const release = mount({}, 'tableScrollWrapper');

    release();

    assert.equal('tableScrollWrapper' in root._x_refs, false);
});
