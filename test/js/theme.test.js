import test from 'node:test';
import assert from 'node:assert/strict';

import { registerDarkMode, syncBrowserThemeColour } from '../../static/js/utils/dark_mode.js';
import { registerThemeSwitcher } from '../../static/js/utils/theme.js';

function environment(storedTheme = null) {
    const listeners = new Map();
    const dispatched = [];
    const values = new Map();
    if (storedTheme) values.set('iridium-theme', storedTheme);

    let href = '/static/registered/app/slate.css';
    const link = {
        hrefSets: 0,
        get href() { return href; },
        set href(value) { this.hrefSets++; href = value; },
        getAttribute(name) { return name === 'href' ? href : null; },
        dataset: {
            theme: 'slate',
            themes: JSON.stringify([
                { name: 'slate', href: '/static/registered/app/slate.css' },
                { name: 'ocean', href: '/static/registered/app/ocean.css' },
            ]),
        },
        removeAttribute(name) {
            if (name === 'href') href = undefined;
        },
    };
    const body = {
        addEventListener(name, handler) { listeners.set(name, handler); },
        dispatchEvent(event) { dispatched.push(event); },
    };
    const documentRef = {
        body,
        documentElement: { dataset: {} },
        getElementById(id) { return id === 'iridium-theme' ? link : null; },
    };
    const storage = {
        getItem(key) { return values.get(key) || null; },
        setItem(key, value) { values.set(key, value); },
    };
    class CustomEvent {
        constructor(type, options) {
            this.type = type;
            Object.assign(this, options);
        }
    }
    const windowRef = { CustomEvent };

    return { body, dispatched, documentRef, link, listeners, storage, values, windowRef };
}

test('theme switcher restores a registered client preference', () => {
    const env = environment('ocean');

    const stores = new Map();
    const Alpine = {
        store(name, value) { return value === undefined ? stores.get(name) : stores.set(name, value); },
    };
    const manager = registerThemeSwitcher(Alpine, env);

    assert.deepEqual(manager.themes, ['slate', 'ocean']);
    assert.equal(env.link.href, '/static/registered/app/ocean.css');
    assert.equal(env.link.dataset.theme, 'ocean');
    assert.equal(env.documentRef.documentElement.dataset.theme, 'ocean');
    assert.equal(env.windowRef.Iridium.setTheme, manager.setTheme);
    assert.equal(stores.get('theme').current, 'ocean');
    assert.deepEqual(stores.get('theme').available, ['slate', 'ocean']);
});

test('theme switcher accepts client calls and rejects unregistered themes', () => {
    const env = environment();
    registerThemeSwitcher(null, env);

    assert.equal(env.windowRef.Iridium.setTheme('ocean'), true);
    assert.equal(env.link.href, '/static/registered/app/ocean.css');
    assert.equal(env.values.get('iridium-theme'), 'ocean');
    assert.equal(env.windowRef.Iridium.setTheme('https://evil.example/theme.css'), false);
    assert.equal(env.link.href, '/static/registered/app/ocean.css');
});

test('theme switcher responds to the iridium theme HTMX trigger', () => {
    const env = environment();
    registerThemeSwitcher(null, env);

    env.listeners.get('iridium:theme')({ detail: { theme: 'ocean' } });

    assert.equal(env.link.href, '/static/registered/app/ocean.css');
    assert.equal(env.dispatched.at(-1).type, 'iridium:theme-changed');
    assert.deepEqual(env.dispatched.at(-1).detail, { theme: 'ocean' });
});

test('theme switcher can return to the built-in Iridium theme', () => {
    const env = environment('ocean');
    const manager = registerThemeSwitcher(null, env);

    assert.equal(manager.setTheme('default'), true);
    assert.equal(env.link.getAttribute('href'), undefined);
    assert.equal(env.link.dataset.theme, '');
    assert.equal('theme' in env.documentRef.documentElement.dataset, false);
    assert.equal(env.values.get('iridium-theme'), 'default');
    assert.deepEqual(env.dispatched.at(-1).detail, { theme: '' });
});

test('dark mode preserves classes used by the selected theme and application', () => {
    const previousDocument = globalThis.document;
    const classes = new Set(['app-shell']);
    let darkMode;
    globalThis.document = {
        documentElement: {
            classList: {
                toggle(name, enabled) {
                    if (enabled) classes.add(name);
                    else classes.delete(name);
                },
            },
        },
    };
    const Alpine = {
        store(name, value) {
            if (name === 'darkMode') darkMode = value;
        },
        data() {},
    };

    try {
        registerDarkMode(Alpine);
        darkMode.on = true;
        darkMode.apply();

        assert.equal(classes.has('app-shell'), true);
        assert.equal(classes.has('dark'), true);
        assert.equal(classes.has('light'), false);
    } finally {
        globalThis.document = previousDocument;
    }
});

// From the dark theme, a page printed pale grey text and no lines.
test('a page is light while it prints, and dark again after', t => {
    const { document, window } = globalThis;
    t.after(() => { Object.assign(globalThis, { document, window }); });
    const names = new Set();
    const toggle = (name, enabled) => (enabled ? names.add(name) : names.delete(name));
    globalThis.document = { documentElement: { classList: { toggle }, toggleAttribute: toggle } };
    globalThis.window = Object.assign(new EventTarget(), { matchMedia: () => ({ matches: true }) });
    let darkMode;
    registerDarkMode({ store(name, value) { darkMode = value; }, data() {} });

    darkMode.init();
    assert.deepEqual([...names], ['dark']);
    globalThis.window.dispatchEvent(new Event('beforeprint'));
    assert.deepEqual([...names].sort(), ['data-printing', 'light']);
    assert.equal(darkMode.on, true, 'the reader is still in dark mode');
    globalThis.window.dispatchEvent(new Event('afterprint'));
    assert.deepEqual([...names], ['dark']);
});

test('browser theme colour follows the rendered application background', () => {
    let content = '';
    const body = {};
    const meta = {
        setAttribute(name, value) {
            if (name === 'content') content = value;
        },
    };
    const documentRef = {
        body,
        documentElement: {},
        getElementById(id) {
            return id === 'iridium-theme-color' ? meta : null;
        },
    };

    const colour = syncBrowserThemeColour(documentRef, element => {
        assert.equal(element, body);
        return { backgroundColor: 'rgb(9, 9, 11)' };
    });

    assert.equal(colour, 'rgb(9, 9, 11)');
    assert.equal(content, 'rgb(9, 9, 11)');
});

test('theme toggle runs inside a view transition with a wipe reveal when supported', async () => {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;
    const previousSetTimeout = globalThis.setTimeout;
    const previousClearTimeout = globalThis.clearTimeout;
    const previousLocalStorage = globalThis.localStorage;
    globalThis.setTimeout = () => 1;
    globalThis.clearTimeout = () => {};
    globalThis.localStorage = { getItem: () => null, setItem() {} };

    const toggled = [];
    let applyCallback = null;
    let animated = null;
    globalThis.window = {
        innerWidth: 1000,
        innerHeight: 800,
        addEventListener() {},
    };
    globalThis.document = {
        body: { addEventListener() {} },
        documentElement: {
            classList: {
                toggle(name, enabled) {
                    toggled.push(`${name}=${enabled}`);
                },
            },
            animate(keyframes, options) {
                animated = { keyframes, options };
            },
        },
        startViewTransition(callback) {
            applyCallback = callback;
            return { ready: Promise.resolve() };
        },
    };
    let darkMode;
    const Alpine = {
        store(name, value) {
            if (name === 'darkMode') darkMode = value;
        },
        data() {},
    };

    try {
        registerDarkMode(Alpine);
        darkMode.on = false;
        darkMode.toggle();

        assert.equal(animated, null);

        applyCallback();
        await Promise.resolve();

        assert.deepEqual(toggled, ['dark=true', 'light=false']);
        assert.ok(animated);
        assert.equal(animated.keyframes.clipPath[0], 'inset(0 0 100% 0)');
        assert.equal(animated.keyframes.clipPath[1], 'inset(0 0 0 0)');
        assert.equal(animated.options.pseudoElement, '::view-transition-new(root)');
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
        globalThis.setTimeout = previousSetTimeout;
        globalThis.clearTimeout = previousClearTimeout;
        globalThis.localStorage = previousLocalStorage;
    }
});

// Dark mode started from the stored choice alone, defaulting to light, so a
// system set to dark mode was never followed. Without a choice the page
// follows the system, as it changes; once the user picks a theme with the
// switcher, that choice stays.
test('dark mode follows the operating system until the user picks a theme', () => {
    const previousWindow = globalThis.window;
    const previousDocument = globalThis.document;
    const classes = new Set();
    const stored = new Map();
    let systemChanged = null;
    const darkScheme = {
        matches: true,
        addEventListener(type, listener) {
            if (type === 'change') systemChanged = listener;
        },
    };
    globalThis.window = {
        localStorage: {
            getItem: key => stored.get(key) ?? null,
            setItem: (key, value) => stored.set(key, value),
        },
        matchMedia: media => (media === '(prefers-color-scheme: dark)' ? darkScheme : { matches: true }),
    };
    globalThis.document = {
        documentElement: {
            classList: {
                toggle(name, enabled) {
                    if (enabled) classes.add(name);
                    else classes.delete(name);
                },
            },
        },
    };
    let darkMode;
    const Alpine = {
        store(name, value) {
            if (name === 'darkMode') darkMode = value;
        },
        data() {},
    };

    try {
        registerDarkMode(Alpine);
        darkMode.init();
        assert.equal(darkMode.on, true);
        assert.equal(classes.has('dark'), true);

        darkScheme.matches = false;
        systemChanged();
        assert.equal(darkMode.on, false);
        assert.equal(classes.has('light'), true);

        darkMode.toggle();
        assert.equal(stored.get('theme'), 'dark');
        darkScheme.matches = false;
        systemChanged();
        assert.equal(darkMode.on, true);
        assert.equal(classes.has('dark'), true);
    } finally {
        globalThis.window = previousWindow;
        globalThis.document = previousDocument;
    }
});

// The head script gives the theme link the saved theme before the page runs;
// setting the same href again fetched that stylesheet a second time.
test('theme switcher leaves the link alone when it already has the saved theme', () => {
    const env = environment('slate');
    registerThemeSwitcher({ store() {} }, env);

    assert.equal(env.link.dataset.theme, 'slate');
    assert.equal(env.link.hrefSets, 0);

    env.windowRef.Iridium.setTheme('ocean');
    assert.equal(env.link.href, '/static/registered/app/ocean.css');
    assert.equal(env.link.hrefSets, 1);
});

// Alpine.store wraps the object it is given in a reactive proxy. The switcher
// kept writing `current` on its own object, so the theme changed but nothing
// bound to $store.theme.current (a picker's pressed state) ever updated.
test('theme switcher updates the store Alpine registered', () => {
    const env = environment();
    const stores = new Map();
    const Alpine = {
        store(name, value) {
            if (value === undefined) return stores.get(name);
            stores.set(name, { ...value });
        },
    };
    const manager = registerThemeSwitcher(Alpine, env);

    manager.setTheme('ocean');
    assert.equal(Alpine.store('theme').current, 'ocean');

    manager.clearTheme();
    assert.equal(Alpine.store('theme').current, '');
});
