import test from 'node:test';
import assert from 'node:assert/strict';

import {
    isApplePlatform,
    registerShortcutDirective,
    shortcutConfig,
    shortcutDisplay,
    shortcutMatches,
} from '../../static/js/utils/shortcut.js';

const primaryK = shortcutConfig({
    shortcutKey: 'K',
    shortcutPrimary: 'true',
});

test('platform detection supports modern and legacy navigator values', () => {
    assert.equal(isApplePlatform({ userAgentData: { platform: 'macOS' } }), true);
    assert.equal(isApplePlatform({ platform: 'MacIntel' }), true);
    assert.equal(isApplePlatform({ userAgentData: { platform: 'Windows' } }), false);
    assert.equal(isApplePlatform({ platform: 'Linux x86_64' }), false);
});

test('primary shortcuts render for the client platform', () => {
    assert.equal(shortcutDisplay(primaryK, true), '⌘K');
    assert.equal(shortcutDisplay(primaryK, false), 'Ctrl+K');
});

test('non-Apple shortcut labels use readable modifier names', () => {
    const config = shortcutConfig({
        shortcutKey: 'Delete',
        shortcutMeta: 'true',
        shortcutAlt: 'true',
        shortcutShift: 'true',
    });

    assert.equal(shortcutDisplay(config, false), 'Win+Alt+Shift+DELETE');
    assert.equal(shortcutDisplay(config, true), '⌘⌥⇧DELETE');
});

test('primary shortcuts match Meta on Apple and Control elsewhere', () => {
    const appleEvent = { key: 'k', metaKey: true, ctrlKey: false, repeat: false };
    const windowsEvent = { key: 'k', metaKey: false, ctrlKey: true, repeat: false };

    assert.equal(shortcutMatches(appleEvent, primaryK, true), true);
    assert.equal(shortcutMatches(appleEvent, primaryK, false), false);
    assert.equal(shortcutMatches(windowsEvent, primaryK, true), false);
    assert.equal(shortcutMatches(windowsEvent, primaryK, false), true);
});

test('explicit Meta remains the OS Meta key on every platform', () => {
    const config = shortcutConfig({ shortcutKey: 'L', shortcutMeta: 'true' });
    const event = { key: 'l', metaKey: true, ctrlKey: false, repeat: false };

    assert.equal(shortcutMatches(event, config, true), true);
    assert.equal(shortcutMatches(event, config, false), true);
});

test('shortcut directive updates hints and binds the platform primary key', () => {
    const previousWindow = globalThis.window;
    const previousGetComputedStyle = globalThis.getComputedStyle;
    const listeners = new Map();
    const hint = { textContent: '' };
    let directive;
    let clicked = 0;
    let cleanedUp;

    globalThis.window = {
        addEventListener(name, handler) { listeners.set(name, handler); },
        removeEventListener(name) { listeners.delete(name); },
    };
    globalThis.getComputedStyle = () => ({ position: 'static' });

    try {
        registerShortcutDirective({
            directive(name, callback) {
                assert.equal(name, 'shortcut');
                directive = callback;
            },
        }, { userAgentData: { platform: 'Windows' } });

        const element = {
            dataset: { shortcutKey: 'K', shortcutPrimary: 'true' },
            disabled: false,
            offsetParent: {},
            getAttribute: () => null,
            querySelectorAll: () => [hint],
            click() { clicked++; },
        };
        directive(element, {}, { cleanup(callback) { cleanedUp = callback; } });

        assert.equal(hint.textContent, 'Ctrl+K');
        assert.equal(globalThis.window.Iridium.isApplePlatform(), false);

        let prevented = false;
        listeners.get('keydown')({
            key: 'k',
            ctrlKey: true,
            metaKey: false,
            repeat: false,
            preventDefault() { prevented = true; },
        });
        assert.equal(clicked, 1);
        assert.equal(prevented, true);

        cleanedUp();
        assert.equal(listeners.has('keydown'), false);
    } finally {
        globalThis.window = previousWindow;
        globalThis.getComputedStyle = previousGetComputedStyle;
    }
});
