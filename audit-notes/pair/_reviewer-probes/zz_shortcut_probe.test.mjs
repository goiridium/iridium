import test from 'node:test';
import assert from 'node:assert/strict';

import { registerShortcutDirective, shortcutConfig } from '../static/js/utils/shortcut.js';

// Reviewer probe: a shortcut fires while the user is typing in a field.
for (const [name, dataset, event] of [
    ['single key D typed into a text input', { shortcutKey: 'D' }, { key: 'd' }],
    ['Shift+N typed as a capital N into a textarea', { shortcutKey: 'N', shortcutShift: 'true' }, { key: 'N', shiftKey: true, tag: 'TEXTAREA' }],
    ['Delete pressed inside a text input', { shortcutKey: 'Delete' }, { key: 'Delete' }],
]) {
    test(`shortcut does not click while typing: ${name}`, () => {
        const previousWindow = globalThis.window;
        const previousGetComputedStyle = globalThis.getComputedStyle;
        const listeners = new Map();
        let directive;
        let clicked = 0;
        globalThis.window = {
            addEventListener(n, h) { listeners.set(n, h); },
            removeEventListener(n) { listeners.delete(n); },
        };
        globalThis.getComputedStyle = () => ({ position: 'static' });
        try {
            registerShortcutDirective({ directive(_n, cb) { directive = cb; } }, { platform: 'Linux x86_64' });
            const element = {
                dataset,
                disabled: false,
                offsetParent: {},
                getAttribute: () => null,
                querySelectorAll: () => [],
                click() { clicked++; },
            };
            directive(element, {}, { cleanup() {} });
            let prevented = false;
            const target = { tagName: event.tag || 'INPUT', isContentEditable: false, type: 'text' };
            listeners.get('keydown')({
                key: event.key,
                shiftKey: !!event.shiftKey,
                ctrlKey: false,
                metaKey: false,
                altKey: false,
                repeat: false,
                target,
                preventDefault() { prevented = true; },
            });
            assert.equal(clicked, 0, `the action button was clicked (typed character swallowed: ${prevented})`);
        } finally {
            globalThis.window = previousWindow;
            globalThis.getComputedStyle = previousGetComputedStyle;
        }
    });
}

test('shortcutConfig sanity', () => {
    assert.equal(shortcutConfig({ shortcutKey: 'D' }).key, 'D');
});
