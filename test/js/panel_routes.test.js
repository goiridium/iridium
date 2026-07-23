import test from 'node:test';
import assert from 'node:assert/strict';

import {
    bindPanelRelativeActions,
    normalisePanelPath,
} from '../../static/js/components/panel_routes.js';

test('panel paths are normalized for route prefixes', () => {
    assert.equal(normalisePanelPath('/admin/'), '/admin');
    assert.equal(normalisePanelPath('operator'), '/operator');
    assert.equal(normalisePanelPath('/'), '');
    assert.equal(normalisePanelPath(''), '');
});

test('panel-relative notification actions bind to the receiving panel', () => {
    const attributes = new Map([
        ['hx-post', '/ir/notifications/actions/retry/invoke?token=signed'],
        ['data-ir-panel-relative-action', ''],
    ]);
    const action = {
        getAttribute(name) {
            return attributes.get(name) ?? null;
        },
        setAttribute(name, value) {
            attributes.set(name, value);
        },
        removeAttribute(name) {
            attributes.delete(name);
        },
    };
    const root = {
        querySelectorAll(selector) {
            assert.equal(selector, '[data-ir-panel-relative-action]');
            return [action];
        },
    };
    const documentRoot = {
        querySelector(selector) {
            assert.equal(selector, 'meta[name="iridium-panel-path"]');
            return { getAttribute: () => '/admin/' };
        },
    };

    bindPanelRelativeActions(root, documentRoot);

    assert.equal(attributes.get('hx-post'), '/admin/ir/notifications/actions/retry/invoke?token=signed');
    assert.equal(attributes.has('data-ir-panel-relative-action'), false);
});
