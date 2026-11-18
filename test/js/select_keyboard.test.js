import test from 'node:test';
import assert from 'node:assert/strict';

import { select } from '../../static/js/components/select.js';
import createSelectOption from '../../static/js/components/select_option.js';

const REGIONS = [
    ['edmonton', 'Edmonton'],
    ['calgary', 'Calgary'],
    ['red-deer', 'Red Deer'],
    ['kamloops', 'Kamloops'],
];

// A select with its list rendered the way the browser shows it. Alpine mounts
// the list (and its search box) before the next tick once the select renders
// it, and the list stays hidden (its elements can't take focus) until the test
// shows it, as Alpine's enter transition does on an animation frame after the
// select opens.
function keyboardSelect({ options = REGIONS, keys = [], ...config } = {}) {
    const dom = { activeElement: null, mounted: false, shown: false };
    // inList: the element is in the list, so shown only while the list is.
    const element = (attrs = {}, inList = true) => ({
        dataset: {},
        attrs,
        value: '',
        isConnected: true,
        get offsetParent() { return !inList || dom.shown ? {} : null; },
        getAttribute(name) { return this.attrs[name] ?? null; },
        getClientRects() { return !inList || dom.shown ? [{}] : []; },
        focus() { if (!inList || dom.shown) dom.activeElement = this; },
    });

    // Options start as the client-rendered list starts them: from their key
    // and label alone.
    const optionElements = options.map(([key, value]) => {
        const el = element({ role: 'option' });
        const option = createSelectOption(key, value);
        option.$el = el;
        option.init();
        return el;
    });

    const ticks = [];
    const frames = [];
    const component = select();
    Object.assign(component, {
        id: 'Region',
        keys: [...keys],
        values: keys.map(key => options.find(([optionKey]) => optionKey === key)?.[1] ?? key),
        optionKeys: options.map(([key]) => key),
        optionValues: options.map(([, value]) => value),
        nullableSingle: false,
        ...config,
    });
    component.$el = {};
    const trigger = element({ role: 'combobox' }, false);
    const popover = element();
    const searchInput = config.searchable ? element({ role: 'combobox' }) : undefined;
    component.$refs = {
        trigger,
        get popover() { return dom.mounted ? popover : undefined; },
        get searchInput() { return dom.mounted ? searchInput : undefined; },
    };
    component.$nextTick = callback => {
        ticks.push(callback);
        return Promise.resolve();
    };
    component.liveInteractionLocked = () => false;
    component.notifySelectClosed = () => {};
    component._pointerDistanceCloser = { start() {}, stop() {} };

    const previous = {
        document: globalThis.document,
        window: globalThis.window,
        requestAnimationFrame: globalThis.requestAnimationFrame,
    };
    globalThis.document = {
        get activeElement() { return dom.activeElement; },
        getElementById(id) {
            if (id !== 'Region-listbox') return null;
            return { querySelectorAll: () => optionElements };
        },
    };
    globalThis.window = { dispatchEvent() {}, setTimeout: () => 1, clearTimeout() {} };
    globalThis.requestAnimationFrame = callback => frames.push(callback);

    // Runs the callbacks waiting for Alpine's next tick, after mounting the
    // list if the select renders it.
    const tick = () => {
        if (component.rendered) dom.mounted = true;
        ticks.splice(0).forEach(callback => callback());
    };
    // Runs one animation frame's callbacks.
    const frame = () => frames.splice(0).forEach(callback => callback());

    return {
        component,
        dom,
        optionElements,
        trigger,
        searchInput,
        option: label => optionElements[options.findIndex(([, value]) => value === label)],
        tick,
        frame,
        // Puts the list on screen, open, as a click on the trigger leaves it.
        openList() {
            component.rendered = true;
            component.open = true;
            dom.mounted = true;
            dom.shown = true;
        },
        // Shows the list on the next frame, after the callbacks already
        // waiting for it, as Alpine's enter transition does.
        showOnNextFrame: () => frames.push(() => { dom.shown = true; }),
        // Settles every pending tick and frame.
        settle() {
            for (let i = 0; i < 100 && (ticks.length || frames.length); i++) {
                tick();
                frame();
            }
        },
        restore() {
            for (const [name, value] of Object.entries(previous)) {
                if (value === undefined) delete globalThis[name];
                else globalThis[name] = value;
            }
        },
    };
}

function withKeyboardSelect(options, fn) {
    const fixture = keyboardSelect(options);
    try {
        return fn(fixture);
    } finally {
        fixture.restore();
    }
}

test('client-rendered select options carry the key and value server-rendered ones do', () => {
    const option = createSelectOption('scheduled', 'Scheduled');
    option.$el = { dataset: {} };

    option.init();

    assert.equal(option.$el.dataset.optionKey, 'scheduled');
    assert.equal(option.$el.dataset.optionValue, 'Scheduled');
});

test('an open select focuses its chosen client-rendered option and the one typed', () => withKeyboardSelect({ keys: ['calgary'] }, ({ component, dom, option, openList, settle }) => {
    openList();

    component.focusSelectedOrFirstOption();
    settle();
    assert.equal(dom.activeElement, option('Calgary'));

    component.matchOptionByTypeahead('r');
    settle();
    assert.equal(dom.activeElement, option('Red Deer'));
}));

const keydown = (key, extra = {}) => ({ key, preventDefault() {}, ...extra });

// Presses a key on a closed select's trigger, then lets Alpine open the list
// and show it on the next frame.
function pressOnClosedTrigger({ component, tick, showOnNextFrame, settle }, key) {
    component.handleTriggerKeydown(keydown(key));
    tick();
    assert.equal(component.open, true);
    showOnNextFrame();
    settle();
}

test('Enter on a closed select focuses its chosen option once the list shows', () => withKeyboardSelect({ keys: ['calgary'] }, fixture => {
    pressOnClosedTrigger(fixture, 'Enter');

    assert.equal(fixture.dom.activeElement, fixture.option('Calgary'));
}));

test('Space on a closed select with nothing chosen focuses its first option', () => withKeyboardSelect({}, fixture => {
    pressOnClosedTrigger(fixture, ' ');

    assert.equal(fixture.dom.activeElement, fixture.option('Edmonton'));
}));

test('arrow keys on a closed select focus its first or last option once the list shows', () => {
    withKeyboardSelect({ keys: ['calgary'] }, fixture => {
        pressOnClosedTrigger(fixture, 'ArrowDown');
        assert.equal(fixture.dom.activeElement, fixture.option('Edmonton'));
    });
    withKeyboardSelect({ keys: ['calgary'] }, fixture => {
        pressOnClosedTrigger(fixture, 'ArrowUp');
        assert.equal(fixture.dom.activeElement, fixture.option('Kamloops'));
    });
});

test('a key typed on a closed select without a search box focuses the option it starts', () => withKeyboardSelect({}, fixture => {
    pressOnClosedTrigger(fixture, 'k');

    assert.equal(fixture.dom.activeElement, fixture.option('Kamloops'));
}));

test('a select closed before its list shows gives no option focus', () => withKeyboardSelect({ keys: ['calgary'] }, ({ component, dom, tick, showOnNextFrame, settle }) => {
    component.handleTriggerKeydown(keydown('Enter'));
    tick();
    component.closeDropdown();
    showOnNextFrame();
    settle();

    assert.equal(dom.activeElement, null);
}));

test('the first key typed on a closed searchable select starts its search', () => withKeyboardSelect({ searchable: true, keys: ['calgary'] }, fixture => {
    pressOnClosedTrigger(fixture, 'r');

    assert.equal(fixture.component.search, 'r');
    assert.equal(fixture.searchInput.value, 'r');
    assert.equal(fixture.dom.activeElement, fixture.searchInput);
}));

test('a key that opens a searchable select replaces the search left from its last visit', () => withKeyboardSelect({ searchable: true }, fixture => {
    fixture.component.search = 'kam';

    pressOnClosedTrigger(fixture, 'r');

    assert.equal(fixture.component.search, 'r');
}));

test('keys typed while a searchable select opens add to its search', () => withKeyboardSelect({ searchable: true }, ({ component, dom, searchInput, tick, showOnNextFrame, settle }) => {
    component.handleTriggerKeydown(keydown('r'));
    component.handleTriggerKeydown(keydown('e'));
    tick();
    component.handleTriggerKeydown(keydown('d'));
    showOnNextFrame();
    settle();

    assert.equal(component.search, 'red');
    assert.equal(searchInput.value, 'red');
    assert.equal(dom.activeElement, searchInput);
}));

test('a key typed on a closed remote select goes into its search box, not the client filter', () => withKeyboardSelect({ searchable: true, searchingRemote: true }, fixture => {
    let searches = 0;
    fixture.component.scheduleRemoteSearch = () => { searches++; };

    pressOnClosedTrigger(fixture, 'r');

    assert.equal(fixture.component.search, '');
    assert.equal(fixture.searchInput.value, 'r');
    assert.equal(fixture.dom.activeElement, fixture.searchInput);
    assert.equal(searches, 1);
}));

test('a key typed on an open remote select\'s trigger adds to its search box', () => withKeyboardSelect({ searchable: true, searchingRemote: true }, ({ component, dom, searchInput, openList, settle }) => {
    let searches = 0;
    component.scheduleRemoteSearch = () => { searches++; };
    openList();
    searchInput.value = 'ka';

    component.handleTriggerKeydown(keydown('m'));
    settle();

    assert.equal(searchInput.value, 'kam');
    assert.equal(dom.activeElement, searchInput);
    assert.equal(searches, 1);
}));

test('a select learns from its config whether it has a search box', () => {
    const component = select();

    component.applyServerConfig(JSON.stringify({ searchable: true }));
    assert.equal(component.searchable, true);

    component.applyServerConfig(JSON.stringify({}));
    assert.equal(component.searchable, false);
});

const LOGOS = [
    ['round', 'Round'],
    ['square', 'Square'],
    ['shield', 'Shield'],
    ['star', 'Star'],
];

test('keys typed in the open list of a select without a search box keep matching options', () => withKeyboardSelect({ options: LOGOS }, fixture => {
    pressOnClosedTrigger(fixture, 's');
    assert.equal(fixture.dom.activeElement, fixture.option('Square'));

    fixture.component.handlePopoverKeydown(keydown('h', { target: fixture.dom.activeElement }));
    fixture.settle();

    assert.equal(fixture.dom.activeElement, fixture.option('Shield'));
}));

test('a key typed on an option of a searchable select goes into its search box', () => withKeyboardSelect({ searchable: true, keys: ['calgary'] }, fixture => {
    pressOnClosedTrigger(fixture, 'Enter');
    assert.equal(fixture.dom.activeElement, fixture.option('Calgary'));

    fixture.component.handlePopoverKeydown(keydown('k', { target: fixture.dom.activeElement }));
    fixture.settle();

    assert.equal(fixture.component.search, 'k');
    assert.equal(fixture.searchInput.value, 'k');
    assert.equal(fixture.dom.activeElement, fixture.searchInput);
}));

test('a key typed in the search box is left to the box', () => withKeyboardSelect({ searchable: true }, ({ component, searchInput, openList, settle }) => {
    openList();
    let prevented = false;

    component.handleSearchKeydown(keydown('k', { target: searchInput, preventDefault() { prevented = true; } }));
    settle();

    assert.equal(prevented, false);
    assert.equal(component.search, '');
}));

test('clicking the chosen option of a required select closes it with its value kept', () => withKeyboardSelect({ keys: ['calgary'] }, ({ component, openList }) => {
    openList();

    component.selectOption('calgary', 'Calgary');

    assert.equal(component.open, false);
    assert.deepEqual(component.keys, ['calgary']);
    assert.deepEqual(component.values, ['Calgary']);
}));

test('Enter on the chosen option of a required select closes it and focuses the trigger', () => withKeyboardSelect({ keys: ['calgary'] }, fixture => {
    pressOnClosedTrigger(fixture, 'Enter');
    const chosen = fixture.dom.activeElement;
    assert.equal(chosen, fixture.option('Calgary'));

    // The option takes its own Enter, as in the browser.
    const option = createSelectOption('calgary', 'Calgary');
    option.$el = chosen;
    option.optionDisabled = key => fixture.component.optionDisabled(key);
    option.selectOption = (...args) => fixture.component.selectOption(...args);
    option.select({ type: 'keydown' });
    fixture.settle();

    assert.equal(fixture.component.open, false);
    assert.deepEqual(fixture.component.keys, ['calgary']);
    assert.equal(fixture.dom.activeElement, fixture.trigger);
}));

test('an arrow key in the search box moves focus one option', () => {
    for (const [key, label] of [['ArrowDown', 'Edmonton'], ['ArrowUp', 'Kamloops']]) {
        withKeyboardSelect({ searchable: true }, ({ component, dom, searchInput, option, openList, settle }) => {
            openList();
            searchInput.focus();

            // The browser runs the search box's handler, then the popover's,
            // as the keydown bubbles up to it.
            const event = keydown(key, { target: searchInput });
            component.handleSearchKeydown(event);
            component.handlePopoverKeydown(event);
            settle();

            assert.equal(dom.activeElement, option(label), key);
        });
    }
});
