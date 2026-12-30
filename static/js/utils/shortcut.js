export function isApplePlatform(navigatorRef = globalThis.navigator) {
    const platform = navigatorRef?.userAgentData?.platform || navigatorRef?.platform || '';
    return /mac|iphone|ipad|ipod/i.test(platform);
}

export function shortcutConfig(dataset) {
    return {
        key: dataset.shortcutKey || '',
        primary: dataset.shortcutPrimary === 'true',
        meta: dataset.shortcutMeta === 'true',
        ctrl: dataset.shortcutCtrl === 'true',
        alt: dataset.shortcutAlt === 'true',
        shift: dataset.shortcutShift === 'true',
    };
}

export function shortcutDisplay(config, applePlatform) {
    const parts = [];

    if (config.primary) parts.push(applePlatform ? '⌘' : 'Ctrl+');
    if (config.meta) parts.push(applePlatform ? '⌘' : 'Win+');
    if (config.ctrl) parts.push(applePlatform ? '⌃' : 'Ctrl+');
    if (config.alt) parts.push(applePlatform ? '⌥' : 'Alt+');
    if (config.shift) parts.push(applePlatform ? '⇧' : 'Shift+');
    parts.push(displayKey(config.key));

    return parts.join('');
}

// How a hint shows the keys the browser names in words; the Go shortcuts
// package keeps the same list.
const KEY_LABELS = new Map([
    ['arrowup', '↑'], ['arrowdown', '↓'], ['arrowleft', '←'], ['arrowright', '→'],
    ['space', 'Space'], ['plus', '+'], ['escape', 'Esc'], ['enter', 'Enter'], ['tab', 'Tab'],
    ['backspace', 'Backspace'], ['delete', 'Delete'], ['insert', 'Insert'], ['home', 'Home'],
    ['end', 'End'], ['pageup', 'Page Up'], ['pagedown', 'Page Down'],
]);

// A character in capitals, and a key named in words as a keyboard labels it:
// Space, Enter, ↑, F5.
function displayKey(key) {
    const label = KEY_LABELS.get(key.toLowerCase());
    if (label) return label;
    const [first = '', ...rest] = Array.from(key);
    if (rest.length === 0) return first.toUpperCase();
    return first.toUpperCase() + rest.join('').toLowerCase();
}

// Ctrl, Cmd and Alt must be exactly the ones the shortcut names, so a plain
// `C` leaves Ctrl+C (copy) alone. Shift is only required when named: letters
// are shown in capitals and symbols such as `?` need it.
export function shortcutMatches(event, config, applePlatform) {
    const ctrl = config.ctrl || (config.primary && !applePlatform);
    const meta = config.meta || (config.primary && applePlatform);
    // AltGr arrives as Ctrl+Alt and types characters such as @ on many layouts.
    const altGraph = event.getModifierState?.('AltGraph') === true;
    return (
        (altGraph || (!!event.ctrlKey === ctrl && !!event.altKey === config.alt)) &&
        !!event.metaKey === meta &&
        (!config.shift || event.shiftKey) &&
        shortcutKeyMatches(event, config) &&
        !event.repeat
    );
}

// Keys a shortcut names in words, as the browser reports them. Every other
// key is named as the browser names it (Enter, ArrowUp, F2).
const KEY_NAMES = new Map([['space', ' '], ['plus', '+']]);

// Alt (Option on a Mac) and Shift change the character a key types: Option+1
// is ¡, Option+S is ß and Shift+1 is !. With either modifier a letter or digit
// also matches by the key pressed (event.code); every other key matches the
// character it types.
export function shortcutKeyMatches(event, config) {
    const named = config.key.toLowerCase();
    const key = KEY_NAMES.get(named) ?? named;
    if (String(event.key || '').toLowerCase() === key) return true;
    if (!config.alt && !config.shift) return false;
    if (/^[a-z]$/.test(key)) return event.code === `Key${key.toUpperCase()}`;
    if (/^[0-9]$/.test(key)) return event.code === `Digit${key}`;
    return false;
}

// The shortcuts an x-shortcut element answers: its own, or, for a menu's
// trigger, those of the menu's items (data-shortcuts).
function shortcutsOf(el) {
    const dataset = el?.dataset ?? {};
    if (!dataset.shortcuts) return [shortcutConfig(dataset)];
    return JSON.parse(dataset.shortcuts).map(shortcut => ({ ...shortcutConfig({}), ...shortcut }));
}

// Disabled and hidden controls stay inert when their shortcut is pressed, and
// so do the items of a menu whose trigger is one.
export function isInactiveShortcut(el) {
    const control = el.dataset?.shortcuts ? el.querySelector('button, a') : el;
    if (!control || control.disabled || control.getAttribute?.('aria-disabled') === 'true') return true;
    if (control.offsetParent === null && getComputedStyle(control).position !== 'fixed') return true;
    return false;
}

// The shortcuts of the x-shortcut element el that take this key press: they
// match, the element is active, the key doesn't belong to the field it was
// pressed in (unless the shortcut has Ctrl, Cmd or Alt), no modal covers the
// element, and a row action is on the focused row.
function shortcutsTakingKey(el, event, navigatorRef) {
    if (isOnAnotherRow(el)) return [];
    const applePlatform = isApplePlatform(navigatorRef);
    const matching = shortcutsOf(el).filter(config => config.key && shortcutMatches(event, config, applePlatform));
    if (matching.length === 0 || isInactiveShortcut(el) || isBehindOpenModal(el)) return [];
    if (!keyBelongsToField(keyEventTarget(event), event.key)) return matching;
    return matching.filter(hasCommandModifier);
}

// Whether a shortcut of the x-shortcut element el takes this key press.
export function shortcutTakesKey(el, event, navigatorRef = globalThis.navigator) {
    return shortcutsTakingKey(el, event, navigatorRef).length > 0;
}

// The item of a menu, or of a submenu in it, whose shortcut a key press
// matches. The menu may be shut, and its items unseen.
export function shortcutItem(menu, event, navigatorRef = globalThis.navigator) {
    const applePlatform = isApplePlatform(navigatorRef);
    return Array.from(menu?.querySelectorAll?.('[x-shortcut]') ?? []).find(item =>
        !item.disabled && item.getAttribute('aria-disabled') !== 'true'
        && shortcutMatches(event, shortcutConfig(item.dataset), applePlatform));
}

// Input types that take no typing; every other input type is a text field.
const BUTTON_INPUT_TYPES = new Set(['button', 'submit', 'reset', 'image']);

// Input types that take no typing but use a few keys: Space ticks a box,
// Enter sends its form, and the arrows, Home, End, Page Up and Page Down move
// a slider or a radio.
const CONTROL_INPUT_TYPES = new Set(['checkbox', 'radio', 'range', 'color', 'file']);
const CONTROL_KEYS = new Set([' ', 'Enter', 'ArrowUp', 'ArrowDown', 'ArrowLeft', 'ArrowRight', 'Home', 'End', 'PageUp', 'PageDown']);

// A key pressed in a field belongs to the field: a plain `D` or `Delete` is
// typing there, not a command. A checkbox, a radio, a slider, a colour or a
// file input keeps only the keys it uses, so ticking rows and pressing a bulk
// action's key runs the action.
export function keyBelongsToField(target, key) {
    if (!target || typeof target !== 'object') return false;
    if (target.isContentEditable) return true;
    const tag = String(target.tagName || '').toUpperCase();
    if (tag === 'TEXTAREA' || tag === 'SELECT') return true;
    if (tag !== 'INPUT') return false;
    const type = String(target.type || '').toLowerCase();
    if (CONTROL_INPUT_TYPES.has(type)) return CONTROL_KEYS.has(key);
    return !BUTTON_INPUT_TYPES.has(type);
}

// Ctrl, Cmd and Alt turn a key into a command that types nothing, so those
// shortcuts still work while a field has focus (Ctrl+S from a text input).
export function hasCommandModifier(config) {
    return config.primary || config.meta || config.ctrl || config.alt;
}

// The element the key was pressed in, looking through open shadow roots.
function keyEventTarget(event) {
    const path = typeof event.composedPath === 'function' ? event.composedPath() : null;
    return path?.[0] ?? event.target;
}

// While a modal dialog is open it covers the page, so only the controls
// inside the topmost one answer shortcuts. A <dialog> shown with showModal
// (the confirmation) sits above every other modal; otherwise the last open
// one in the document is on top.
export function isBehindOpenModal(el, documentRef = globalThis.document) {
    if (!documentRef?.querySelectorAll) return false;
    const open = Array.from(documentRef.querySelectorAll('[aria-modal="true"]'))
        .filter((modal) => modal.getClientRects?.().length > 0);
    if (open.length === 0) return false;
    const dialogs = open.filter((modal) => String(modal.tagName).toUpperCase() === 'DIALOG');
    const stack = dialogs.length > 0 ? dialogs : open;
    return !stack[stack.length - 1].contains(el);
}

// A row action is rendered on every row of its table, each copy with the same
// shortcut. Only the copy on the row that has focus (the row a click or the
// arrow keys moved to) answers, so one key press acts on one record. A row's
// open menu is in <body>, but the template it came from is in the row.
export function isOnAnotherRow(el, documentRef = globalThis.document) {
    const row = el.closest?.('tr[data-row-id]');
    if (!row) return false;
    const focused = documentRef?.activeElement;
    const template = focused?.closest?.('.ir-menu-popover')?._x_teleportBack;
    return !focused || !row.contains(template ?? focused);
}

// Where a shortcut's button is looked for, from the focus outwards.
const SCOPES = 'tr[data-row-id], [data-table-root], form, .ir-panel-page-widgets > *';

// The buttons in the order they come in on the page.
function inPageOrder(buttons) {
    const following = globalThis.Node?.DOCUMENT_POSITION_FOLLOWING ?? 4;
    return [...buttons].sort((a, b) => (a.compareDocumentPosition(b) & following ? -1 : 1));
}

// The one button a key press runs, of those (in page order) that have its
// shortcut: an open menu's item, which lies over the page; else the first in
// the row, table, form or widget that holds focus; else the first on the page.
export function shortcutButton(buttons, documentRef = globalThis.document) {
    if (buttons.length < 2) return buttons[0];
    const item = buttons.find(el => el.closest('.ir-menu-popover'));
    if (item) return item;
    let scope = documentRef.activeElement?.closest?.(SCOPES);
    while (scope) {
        const inside = buttons.find(el => scope.contains(el));
        if (inside) return inside;
        scope = scope.parentElement?.closest(SCOPES);
    }
    return buttons[0];
}

export function registerShortcutDirective(Alpine, navigatorRef = globalThis.navigator) {
    const applePlatform = isApplePlatform(navigatorRef);

    globalThis.window.Iridium ??= {};
    globalThis.window.Iridium.isApplePlatform = () => applePlatform;

    // Shortcuts named in the console already.
    const named = new Set();
    const nameSharedShortcut = (buttons, count, event) => {
        if (!globalThis.document?.documentElement?.hasAttribute('data-iridium-development')) return;
        const [config] = shortcutsTakingKey(buttons[0], event, navigatorRef);
        const shortcut = shortcutDisplay(config, applePlatform);
        if (named.has(shortcut)) return;
        named.add(shortcut);
        console.warn(`Iridium: the shortcut ${shortcut} belongs to ${count} buttons on this page. ` +
            'A press runs one: the one in the row, table, form or widget that has focus, else the first.', ...buttons);
    };

    // One listener for every button, so that one press runs one of them. Each
    // is bound with what runs it: a click, or a menu's own expression.
    const bound = new Map();
    const onKeydown = (event) => {
        const takers = new Map();
        for (const el of bound.keys()) {
            const { length } = shortcutsTakingKey(el, event, navigatorRef);
            if (length > 0) takers.set(el, length);
        }
        if (takers.size === 0) return;
        const buttons = inPageOrder(takers.keys());
        const button = shortcutButton(buttons);
        const count = Array.from(takers.values()).reduce((sum, length) => sum + length, 0);
        // An open menu's trigger answers for the item too: that is one button.
        if (count > 1 && !button.closest('.ir-menu-popover')) nameSharedShortcut(buttons, count, event);
        event.preventDefault();
        bound.get(button)(event);
    };

    Alpine.directive('shortcut', (el, { expression }, { cleanup, evaluateLater }) => {
        const shortcuts = shortcutsOf(el);
        if (!shortcuts.some(config => config.key)) return;

        if (!el.dataset.shortcuts) {
            el.querySelectorAll('[data-shortcut-hint]').forEach((hint) => {
                hint.textContent = shortcutDisplay(shortcuts[0], applePlatform);
            });
        }

        const evaluate = expression ? evaluateLater(expression) : null;
        if (bound.size === 0) window.addEventListener('keydown', onKeydown);
        bound.set(el, event => (evaluate ? evaluate(() => {}, { params: [event] }) : el.click()));
        cleanup(() => {
            bound.delete(el);
            if (bound.size === 0) window.removeEventListener('keydown', onKeydown);
        });
    });
}
