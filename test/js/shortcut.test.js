import test from 'node:test';
import assert from 'node:assert/strict';

import {
    isApplePlatform,
    registerShortcutDirective,
    shortcutConfig,
    shortcutDisplay,
    shortcutKeyMatches,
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

    assert.equal(shortcutDisplay(config, false), 'Win+Alt+Shift+Delete');
    assert.equal(shortcutDisplay(config, true), '⌘⌥⇧Delete');
});

// A key the browser names in words was printed in capitals: "⌃SPACE",
// "Ctrl+ARROWUP", "⌘ENTER". The server sends the key in capitals.
test('hints name keys as a keyboard does', () => {
    for (const [dataset, apple, want] of [
        [{ shortcutKey: 'SPACE', shortcutCtrl: 'true' }, false, 'Ctrl+Space'],
        [{ shortcutKey: 'SPACE', shortcutCtrl: 'true' }, true, '⌃Space'],
        [{ shortcutKey: 'ARROWUP', shortcutCtrl: 'true' }, false, 'Ctrl+↑'],
        [{ shortcutKey: 'ARROWLEFT', shortcutAlt: 'true' }, true, '⌥←'],
        [{ shortcutKey: 'ENTER', shortcutPrimary: 'true' }, true, '⌘Enter'],
        [{ shortcutKey: 'PLUS', shortcutCtrl: 'true' }, false, 'Ctrl++'],
        [{ shortcutKey: '+', shortcutCtrl: 'true' }, false, 'Ctrl++'],
        [{ shortcutKey: 'PAGEDOWN' }, false, 'Page Down'],
        [{ shortcutKey: 'ESCAPE' }, false, 'Esc'],
        [{ shortcutKey: 'TAB', shortcutAlt: 'true' }, true, '⌥Tab'],
        [{ shortcutKey: 'F5', shortcutShift: 'true' }, false, 'Shift+F5'],
        [{ shortcutKey: 'PAUSE' }, false, 'Pause'],
        [{ shortcutKey: '?', shortcutShift: 'true' }, true, '⇧?'],
        [{ shortcutKey: 'g' }, false, 'G'],
    ]) {
        assert.equal(shortcutDisplay(shortcutConfig(dataset), apple), want, `${dataset.shortcutKey}`);
    }
});

test('primary shortcuts match Meta on Apple and Control elsewhere', () => {
    const appleEvent = { key: 'k', metaKey: true, ctrlKey: false, repeat: false };
    const windowsEvent = { key: 'k', metaKey: false, ctrlKey: true, repeat: false };

    assert.equal(shortcutMatches(appleEvent, primaryK, true), true);
    assert.equal(shortcutMatches(appleEvent, primaryK, false), false);
    assert.equal(shortcutMatches(windowsEvent, primaryK, true), false);
    assert.equal(shortcutMatches(windowsEvent, primaryK, false), true);
});

test('a shortcut does not fire when Ctrl, Cmd or Alt is held and it names none of them', () => {
    const noModifiers = { shiftKey: false, ctrlKey: false, metaKey: false, altKey: false, repeat: false };
    const plainC = shortcutConfig({ shortcutKey: 'C' });
    for (const [name, event, apple] of [
        ['Ctrl+C (copy) on Windows', { key: 'c', ctrlKey: true }, false],
        ['Cmd+C (copy) on a Mac', { key: 'c', metaKey: true }, true],
        ['Alt+C', { key: 'c', altKey: true }, false],
    ]) {
        assert.equal(shortcutMatches({ ...noModifiers, ...event }, plainC, apple), false, `${name} matched the shortcut C`);
    }

    const ctrlK = shortcutConfig({ shortcutKey: 'K', shortcutCtrl: 'true' });
    assert.equal(shortcutMatches({ ...noModifiers, key: 'k', ctrlKey: true, altKey: true }, ctrlK, false), false, 'Ctrl+Alt+K matched Ctrl+K');
    assert.equal(shortcutMatches({ ...noModifiers, key: 'k', ctrlKey: true, metaKey: true }, primaryK, true), false, 'Cmd+Ctrl+K matched Cmd+K on a Mac');

    // Shift stays optional: the hint shows letters in capitals, and symbols such as ? need it.
    assert.equal(shortcutMatches({ ...noModifiers, key: 'C', shiftKey: true }, plainC, false), true, 'Shift+C did not match C');
    assert.equal(shortcutMatches({ ...noModifiers, key: '?', shiftKey: true }, shortcutConfig({ shortcutKey: '?' }), false), true, 'Shift+/ did not match ?');
    assert.equal(shortcutMatches({ ...noModifiers, key: 'c' }, plainC, false), true, 'c did not match C');

    // AltGr (reported as Ctrl+Alt) types characters such as @ on many layouts.
    const altGraphAt = { ...noModifiers, key: '@', ctrlKey: true, altKey: true, getModifierState: (name) => name === 'AltGraph' };
    assert.equal(shortcutMatches(altGraphAt, shortcutConfig({ shortcutKey: '@' }), false), true, 'AltGr+Q (@) did not match @');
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

// Mounts the directive on a fake button and returns a function that presses a
// key, reporting whether the button was clicked and the keystroke prevented.
function mountShortcut(dataset, { documentRef } = {}) {
    const previousWindow = globalThis.window;
    const previousDocument = globalThis.document;
    const previousGetComputedStyle = globalThis.getComputedStyle;
    const listeners = new Map();
    let directive;
    let clicked = 0;

    globalThis.window = {
        addEventListener(name, handler) { listeners.set(name, handler); },
        removeEventListener(name) { listeners.delete(name); },
    };
    globalThis.document = documentRef;
    globalThis.getComputedStyle = () => ({ position: 'static' });

    const element = {
        dataset,
        disabled: false,
        offsetParent: {},
        getAttribute: () => null,
        querySelectorAll: () => [],
        click() { clicked++; },
    };

    function restore() {
        globalThis.window = previousWindow;
        globalThis.document = previousDocument;
        globalThis.getComputedStyle = previousGetComputedStyle;
    }

    try {
        registerShortcutDirective({ directive(_name, callback) { directive = callback; } }, { platform: 'Linux x86_64' });
        directive(element, {}, { cleanup() {} });
    } catch (error) {
        restore();
        throw error;
    }

    function press(event) {
        const before = clicked;
        let prevented = false;
        listeners.get('keydown')({
            shiftKey: false,
            ctrlKey: false,
            metaKey: false,
            altKey: false,
            repeat: false,
            ...event,
            preventDefault() { prevented = true; },
        });
        return { clicked: clicked > before, prevented };
    }

    return { element, press, restore };
}

const textInput = { tagName: 'INPUT', type: 'text', isContentEditable: false };
const pageBody = { tagName: 'BODY', isContentEditable: false };

test('a shortcut without Ctrl, Cmd or Alt leaves keys typed into a field alone', () => {
    for (const [name, dataset, event] of [
        ['D typed into a text input', { shortcutKey: 'D' }, { key: 'd', target: textInput }],
        ['a capital N typed into a textarea', { shortcutKey: 'N', shortcutShift: 'true' }, { key: 'N', shiftKey: true, target: { tagName: 'TEXTAREA' } }],
        ['Delete pressed in a text input', { shortcutKey: 'Delete' }, { key: 'Delete', target: textInput }],
        ['Enter pressed in a number input', { shortcutKey: 'Enter' }, { key: 'Enter', target: { tagName: 'INPUT', type: 'number' } }],
        ['a letter typed into a select', { shortcutKey: 'A' }, { key: 'a', target: { tagName: 'SELECT' } }],
        ['a letter typed into a rich text editor', { shortcutKey: 'B' }, { key: 'b', target: { tagName: 'DIV', isContentEditable: true } }],
        ['a letter typed into a field inside a shadow root', { shortcutKey: 'D' }, { key: 'd', target: { tagName: 'X-EDITOR' }, composedPath: () => [textInput] }],
        ['Enter pressed on a checkbox', { shortcutKey: 'Enter' }, { key: 'Enter', target: { tagName: 'INPUT', type: 'checkbox' } }],
        ['an arrow pressed on a radio', { shortcutKey: 'ArrowDown' }, { key: 'ArrowDown', target: { tagName: 'INPUT', type: 'radio' } }],
        ['an arrow pressed on a slider', { shortcutKey: 'ArrowRight' }, { key: 'ArrowRight', target: { tagName: 'INPUT', type: 'range' } }],
        ['Home pressed on a slider', { shortcutKey: 'Home' }, { key: 'Home', target: { tagName: 'INPUT', type: 'range' } }],
    ]) {
        const shortcut = mountShortcut(dataset);
        try {
            const { clicked, prevented } = shortcut.press(event);
            assert.equal(clicked, false, `${name}: the button was clicked`);
            assert.equal(prevented, false, `${name}: the keystroke was swallowed`);
        } finally {
            shortcut.restore();
        }
    }
});

test('shortcuts still fire outside fields, and with Ctrl, Cmd or Alt inside them', () => {
    for (const [name, dataset, event] of [
        ['D pressed on the page', { shortcutKey: 'D' }, { key: 'd', target: pageBody }],
        ['D pressed on a focused button', { shortcutKey: 'D' }, { key: 'd', target: { tagName: 'BUTTON' } }],
        ['D pressed on a submit input', { shortcutKey: 'D' }, { key: 'd', target: { tagName: 'INPUT', type: 'submit' } }],
        ['Ctrl+K pressed in a text input', { shortcutKey: 'K', shortcutPrimary: 'true' }, { key: 'k', ctrlKey: true, target: textInput }],
        ['Alt+N pressed in a textarea', { shortcutKey: 'N', shortcutAlt: 'true' }, { key: 'n', altKey: true, target: { tagName: 'TEXTAREA' } }],
        ['Shift+A pressed on a ticked checkbox', { shortcutKey: 'A', shortcutShift: 'true' }, { key: 'A', shiftKey: true, target: { tagName: 'INPUT', type: 'checkbox' } }],
        ['N pressed on a radio', { shortcutKey: 'N' }, { key: 'n', target: { tagName: 'INPUT', type: 'radio' } }],
        ['N pressed on a slider', { shortcutKey: 'N' }, { key: 'n', target: { tagName: 'INPUT', type: 'range' } }],
        ['N pressed on a colour input', { shortcutKey: 'N' }, { key: 'n', target: { tagName: 'INPUT', type: 'color' } }],
        ['N pressed on a file input', { shortcutKey: 'N' }, { key: 'n', target: { tagName: 'INPUT', type: 'file' } }],
        ['Delete pressed on a checkbox', { shortcutKey: 'Delete' }, { key: 'Delete', target: { tagName: 'INPUT', type: 'checkbox' } }],
    ]) {
        const shortcut = mountShortcut(dataset);
        try {
            const { clicked, prevented } = shortcut.press(event);
            assert.equal(clicked, true, `${name}: the button was not clicked`);
            assert.equal(prevented, true, `${name}: the keystroke was not taken`);
        } finally {
            shortcut.restore();
        }
    }
});

// The space bar reports its key as " " and plus as "+", so the names Space
// and Plus never matched, and neither key could be bound at all.
test('Space and Plus are bound by their names', () => {
    for (const [name, dataset, event] of [
        ['Ctrl+Space', { shortcutKey: 'SPACE', shortcutCtrl: 'true' }, { key: ' ', code: 'Space', ctrlKey: true, target: pageBody }],
        ['Ctrl+Plus', { shortcutKey: 'PLUS', shortcutCtrl: 'true' }, { key: '+', code: 'Equal', ctrlKey: true, shiftKey: true, target: pageBody }],
        ['Ctrl++', { shortcutKey: '+', shortcutCtrl: 'true' }, { key: '+', code: 'Equal', ctrlKey: true, shiftKey: true, target: pageBody }],
    ]) {
        const shortcut = mountShortcut(dataset);
        try {
            assert.equal(shortcut.press(event).clicked, true, `${name} did not click the button`);
        } finally {
            shortcut.restore();
        }
    }
});

test('copying with Ctrl+C on the page leaves a button with the shortcut C alone', () => {
    const shortcut = mountShortcut({ shortcutKey: 'C' });
    try {
        const { clicked, prevented } = shortcut.press({ key: 'c', ctrlKey: true, target: pageBody });
        assert.equal(clicked, false, 'Ctrl+C clicked the button');
        assert.equal(prevented, false, 'Ctrl+C was swallowed');
        assert.equal(shortcut.press({ key: 'c', target: pageBody }).clicked, true, 'C alone did not click the button');
    } finally {
        shortcut.restore();
    }
});

test('while a modal is open only the buttons inside it answer shortcuts', () => {
    const inside = [];
    const openModal = { getClientRects: () => [{}], contains: (el) => inside.includes(el) };
    const closedModal = { getClientRects: () => [], contains: () => false };
    let modals = [closedModal];
    const documentRef = {
        querySelectorAll(selector) {
            assert.equal(selector, '[aria-modal="true"]');
            return modals;
        },
    };

    const shortcut = mountShortcut({ shortcutKey: 'N', shortcutPrimary: 'true' }, { documentRef });
    try {
        const key = { key: 'n', ctrlKey: true, target: pageBody };
        assert.equal(shortcut.press(key).clicked, true, 'no modal open: the page button was not clicked');

        modals = [closedModal, openModal];
        const { clicked, prevented } = shortcut.press(key);
        assert.equal(clicked, false, 'a modal is open: the page button behind it was clicked');
        assert.equal(prevented, false, 'a modal is open: the keystroke was swallowed');

        inside.push(shortcut.element);
        assert.equal(shortcut.press(key).clicked, true, 'the button inside the open modal was not clicked');
    } finally {
        shortcut.restore();
    }
});

test('a confirmation dialog over a modal form covers the form\'s buttons', () => {
    const formButtons = [];
    const modalForm = { tagName: 'DIV', getClientRects: () => [{}], contains: (el) => formButtons.includes(el) };
    const confirmation = { tagName: 'DIALOG', getClientRects: () => [{}], contains: () => false };
    const closedConfirmation = { ...confirmation, getClientRects: () => [] };
    let modals = [];
    const documentRef = { querySelectorAll: () => modals };

    const shortcut = mountShortcut({ shortcutKey: 'Enter', shortcutPrimary: 'true' }, { documentRef });
    try {
        formButtons.push(shortcut.element);
        const key = { key: 'Enter', ctrlKey: true, target: pageBody };

        modals = [closedConfirmation, modalForm];
        assert.equal(shortcut.press(key).clicked, true, 'the modal form\'s button was not clicked');

        // A dialog shown with showModal sits above everything, wherever it is in the document.
        for (const order of [[confirmation, modalForm], [modalForm, confirmation]]) {
            modals = order;
            const { clicked, prevented } = shortcut.press(key);
            assert.equal(clicked, false, 'the confirmation is open: the modal form\'s button behind it was clicked');
            assert.equal(prevented, false, 'the confirmation is open: the keystroke was swallowed');
        }
    } finally {
        shortcut.restore();
    }
});

test('a row action\'s shortcut acts on the focused row only', () => {
    const previousWindow = globalThis.window;
    const previousDocument = globalThis.document;
    const previousGetComputedStyle = globalThis.getComputedStyle;
    const listeners = [];
    globalThis.window = {
        addEventListener(name, handler) { if (name === 'keydown') listeners.push(handler); },
        removeEventListener() {},
    };
    const documentRef = { activeElement: pageBody, querySelectorAll: () => [] };
    globalThis.document = documentRef;
    globalThis.getComputedStyle = () => ({ position: 'static' });

    try {
        let directive;
        registerShortcutDirective({ directive(_name, callback) { directive = callback; } }, { platform: 'Linux x86_64' });

        // The table renders the same row action, with the same shortcut, on every row.
        const clicked = [];
        const rows = ['1', '2', '3'].map((id) => {
            const row = { tagName: 'TR', id, children: [] };
            row.contains = (node) => node === row || row.children.includes(node);
            const button = {
                dataset: { shortcutKey: 'E' },
                disabled: false,
                offsetParent: {},
                getAttribute: () => null,
                querySelectorAll: () => [],
                closest: (selector) => (selector === 'tr[data-row-id]' ? row : null),
                click() { clicked.push(id); },
            };
            row.children.push(button);
            directive(button, {}, { cleanup() {} });
            return row;
        });

        const press = () => {
            for (const listener of listeners) {
                listener({ key: 'e', shiftKey: false, ctrlKey: false, metaKey: false, altKey: false, repeat: false, target: documentRef.activeElement, preventDefault() {} });
            }
        };

        press();
        assert.deepEqual(clicked, [], `no row has focus: one key press clicked the action on rows ${clicked}`);

        documentRef.activeElement = rows[1];
        press();
        assert.deepEqual(clicked, ['2'], `row 2 has focus: the key press clicked the action on rows ${clicked}`);

        clicked.length = 0;
        documentRef.activeElement = rows[2].children[0];
        press();
        assert.deepEqual(clicked, ['3'], `row 3's button has focus: the key press clicked the action on rows ${clicked}`);
    } finally {
        globalThis.window = previousWindow;
        globalThis.document = previousDocument;
        globalThis.getComputedStyle = previousGetComputedStyle;
    }
});

// Elements in document order, each inside the containers given, innermost
// first, with one shortcut bound to every one of them.
function pageOfButtons(shortcutKey, { development = false } = {}) {
    const listeners = [];
    const clicked = [];
    const order = [];
    const documentRef = {
        activeElement: pageBody,
        documentElement: { hasAttribute: (name) => development && name === 'data-iridium-development' },
        querySelectorAll: () => [],
    };
    const previous = {
        window: globalThis.window, document: globalThis.document, getComputedStyle: globalThis.getComputedStyle,
    };
    globalThis.window = {
        addEventListener(name, handler) { if (name === 'keydown') listeners.push(handler); },
        removeEventListener(name, handler) { if (name === 'keydown') listeners.splice(listeners.indexOf(handler), 1); },
    };
    globalThis.document = documentRef;
    globalThis.getComputedStyle = () => ({ position: 'static' });

    let directive;
    registerShortcutDirective({ directive(_name, callback) { directive = callback; } }, { platform: 'Linux x86_64' });

    // selector is what the container matches, as the shortcut script asks.
    const container = (selector, parentElement = null) => {
        const el = { tagName: 'DIV', parentElement, inside: [] };
        el.closest = (wanted) => (wanted.split(',').map(part => part.trim()).includes(selector) ? el : parentElement?.closest(wanted) ?? null);
        el.contains = (node) => node === el || el.inside.some(child => child === node || child.contains?.(node));
        parentElement?.inside.push(el);
        return el;
    };
    const button = (name, parent, props = {}, expression = '') => {
        const el = {
            name,
            dataset: { shortcutKey },
            disabled: false,
            offsetParent: {},
            getAttribute: () => null,
            querySelectorAll: () => [],
            closest: (wanted) => parent?.closest(wanted) ?? null,
            compareDocumentPosition: (other) => (order.indexOf(other) > order.indexOf(el) ? 4 : 2),
            click() { clicked.push(name); },
            ...props,
        };
        order.push(el);
        parent?.inside.push(el);
        el.unbind = () => el.cleanup();
        directive(el, { expression }, {
            cleanup(callback) { el.cleanup = callback; },
            evaluateLater: () => (_receiver, { params: [event] }) => clicked.push(`${name}: ${event.key}`),
        });
        return el;
    };
    // A menu's trigger, which answers for the shortcuts of the menu's items.
    const menuTrigger = (name, parent, ...shortcuts) => {
        const control = { disabled: false, offsetParent: {}, getAttribute: () => null };
        const el = button(name, parent, {
            dataset: { shortcuts: JSON.stringify(shortcuts) },
            querySelector: () => control,
        }, 'runItemShortcut');
        el.control = control;
        return el;
    };
    const press = () => {
        clicked.length = 0;
        for (const listener of [...listeners]) {
            listener({
                key: shortcutKey.toLowerCase(), shiftKey: false, ctrlKey: false, metaKey: false, altKey: false,
                repeat: false, target: documentRef.activeElement, preventDefault() {},
            });
        }
        return [...clicked];
    };
    return { documentRef, container, button, menuTrigger, press, restore: () => Object.assign(globalThis, previous) };
}

// Each button listened for its own key, so a page of two tables with a New
// button on N in each ran both from one press.
test('one key press runs one button: the one where the focus is, else the first on the page', () => {
    const page = pageOfButtons('N');
    try {
        const east = page.container('[data-table-root]');
        const west = page.container('[data-table-root]');
        const form = page.container('form');
        const widget = page.container('.ir-panel-page-widgets > *');
        const tableInWidget = page.container('[data-table-root]', widget);
        // Bound out of order, as a table a swap brought in is.
        const westButton = page.button('west', west);
        const eastButton = page.button('east', east);
        page.button('form', form);
        page.button('widget', widget);

        assert.deepEqual(page.press(), ['west'], 'no focus: the first button on the page did not run alone');
        page.documentRef.activeElement = eastButton;
        assert.deepEqual(page.press(), ['east'], 'focus in the second table');
        page.documentRef.activeElement = form;
        assert.deepEqual(page.press(), ['form'], 'focus in the form');
        // The widget's table has no such button, so the widget around it is next.
        page.documentRef.activeElement = tableInWidget;
        assert.deepEqual(page.press(), ['widget'], 'focus in a table inside the widget');

        // A button that can't be pressed, or has left the page, isn't the one.
        page.documentRef.activeElement = pageBody;
        westButton.disabled = true;
        assert.deepEqual(page.press(), ['east'], 'the first button is disabled');
        westButton.disabled = false;
        westButton.unbind();
        assert.deepEqual(page.press(), ['east'], 'the first button has left the page');
    } finally {
        page.restore();
    }
});

test("a row action runs before its table's action with the same shortcut while its row has focus", () => {
    const page = pageOfButtons('E');
    try {
        const table = page.container('[data-table-root]');
        const row = page.container('tr[data-row-id]', table);
        page.button('export', table);
        page.button('edit', row);
        assert.deepEqual(page.press(), ['export'], 'no row has focus');
        page.documentRef.activeElement = row;
        assert.deepEqual(page.press(), ['edit'], 'the row has focus');
    } finally {
        page.restore();
    }
});

test("an open menu's item runs before a button of the page with the same shortcut", () => {
    const page = pageOfButtons('D');
    try {
        page.button('page', page.container('[data-table-root]'));
        page.button('item', page.container('.ir-menu-popover'));
        assert.deepEqual(page.press(), ['item']);
    } finally {
        page.restore();
    }
});

// A shut menu's items aren't in the page, so their shortcuts did nothing until
// the menu opened.
test("a menu's trigger answers for its items' shortcuts on the focused row, with the menu open or shut", () => {
    const page = pageOfButtons('D');
    try {
        const table = page.container('[data-table-root]');
        const rows = [1, 2].map(() => page.container('tr[data-row-id]', table));
        const [first, second] = rows.map((row, i) => page.menuTrigger(`menu ${i + 1}`, row, { key: 'M' }, { key: 'D' }));
        assert.deepEqual(page.press(), [], 'no row has focus');
        page.documentRef.activeElement = second;
        assert.deepEqual(page.press(), ['menu 2: d']);

        // With the menu open, the focus is on an item in <body>.
        const open = page.container('.ir-menu-popover');
        open._x_teleportBack = second;
        page.documentRef.activeElement = open;
        assert.deepEqual(page.press(), ['menu 2: d'], "an item of a closed submenu isn't there to answer itself");
        const item = page.button('item', open);
        assert.deepEqual(page.press(), ['item'], 'the open item and its trigger both answered');
        item.unbind();

        page.documentRef.activeElement = first;
        assert.deepEqual(page.press(), ['menu 1: d']);
        first.control.disabled = true;
        assert.deepEqual(page.press(), [], "a disabled trigger's menu can't be used");
    } finally {
        page.restore();
    }
});

test('in development the console names a shortcut that several buttons have, once', () => {
    const previousWarn = console.warn;
    const warnings = [];
    console.warn = (...args) => warnings.push(args);
    try {
        for (const [development, want] of [[false, 0], [true, 1]]) {
            warnings.length = 0;
            const page = pageOfButtons('N', { development });
            try {
                const first = page.button('first', page.container('[data-table-root]'));
                page.press();
                assert.equal(warnings.length, 0, 'one button has the shortcut');
                const second = page.button('second', page.container('[data-table-root]'));
                page.press();
                page.press();
                assert.equal(warnings.length, want, `development ${development}`);
                if (!want) continue;
                const [message, ...buttons] = warnings[0];
                assert.match(message, /\bN\b.*\b2 buttons\b/);
                assert.deepEqual(buttons, [first, second], 'the buttons are there to be found in the page');
            } finally {
                page.restore();
            }
        }
        // Two items of one menu, whose trigger answers for both; then one of
        // them alone, in the open menu.
        warnings.length = 0;
        const page = pageOfButtons('N', { development: true });
        try {
            page.menuTrigger('user menu', null, { key: 'N' });
            const item = page.button('item', page.container('.ir-menu-popover'));
            page.press();
            assert.equal(warnings.length, 0, 'an open item and its trigger are one button');
            item.unbind();
            page.menuTrigger('other menu', null, { key: 'N' }, { key: 'N' });
            page.press();
            assert.equal(warnings.length, 1);
            assert.match(warnings[0][0], /\bN\b.*\b3 buttons\b/);
        } finally {
            page.restore();
        }
    } finally {
        console.warn = previousWarn;
    }
});

test('Alt and Shift shortcuts match the key pressed when it types another character', () => {
    const none = { shiftKey: false, ctrlKey: false, metaKey: false, altKey: false, repeat: false };
    const altOne = shortcutConfig({ shortcutKey: '1', shortcutAlt: 'true' });
    const altS = shortcutConfig({ shortcutKey: 's', shortcutAlt: 'true' });
    const shiftOne = shortcutConfig({ shortcutKey: '1', shortcutShift: 'true' });

    // Option+1 types ¡ and Option+S types ß on a Mac; Shift+1 types ! everywhere.
    assert.equal(shortcutMatches({ ...none, altKey: true, key: '¡', code: 'Digit1' }, altOne, true), true);
    assert.equal(shortcutMatches({ ...none, altKey: true, key: 'ß', code: 'KeyS' }, altS, true), true);
    assert.equal(shortcutMatches({ ...none, shiftKey: true, key: '!', code: 'Digit1' }, shiftOne, false), true);
    // Where Alt types the letter itself, the character still matches.
    assert.equal(shortcutMatches({ ...none, altKey: true, key: 's', code: 'KeyS' }, altS, false), true);

    // Without Alt or Shift in the shortcut, the character decides.
    assert.equal(shortcutKeyMatches({ key: '¡', code: 'Digit1' }, shortcutConfig({ shortcutKey: '1' })), false);
    // Another key never matches.
    assert.equal(shortcutMatches({ ...none, altKey: true, key: '™', code: 'Digit2' }, altOne, true), false);
});
