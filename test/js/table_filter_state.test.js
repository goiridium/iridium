import test from 'node:test';
import assert from 'node:assert/strict';

import { mergeProxies } from 'alpinejs/src/scope.js';
import { generateRuntimeFunction } from '@alpinejs/csp/src/parser.js';

import createTable from '../../static/js/components/table.js';
import { tableStateKey } from '../../static/js/utils/table_state.js';

test('table filters retain and clear multiple selected values', () => {
    const table = createTable();
    let refreshes = 0;
    table.$nextTick = callback => callback();
    table.updateAndRefresh = () => { refreshes++; };

    const selectKeys = ['draft'];
    table.setFilter('Status', selectKeys);

    assert.deepEqual(table.filters.Status, ['draft']);
    assert.equal(refreshes, 1);

    table.setFilter('Status', ['draft']);
    assert.equal(refreshes, 1);

    table.setFilter('Status', selectKeys);
    selectKeys.push('published');
    table.setFilter('Status', selectKeys);

    assert.deepEqual(table.filters.Status, ['draft', 'published']);
    assert.equal(refreshes, 2);

    table.setFilter('Status', []);

    assert.equal(Object.hasOwn(table.filters, 'Status'), false);
    assert.equal(refreshes, 3);
});

// A select dispatches its change event from a nextTick callback, and Alpine
// runs the nextTick callbacks queued meanwhile in the same loop, so the hold
// on the watchers was lifted before the filters watcher ran, a few microtasks
// later: every select filter asked the server for its rows twice.
test('a filter set in a nextTick callback asks for the rows once', async () => {
    const table = createTable();
    let requests = 0;
    const ticks = [];
    table.$nextTick = callback => ticks.push(callback);
    table.updateBrowserURL = () => {};
    table.triggerTableUpdate = () => { requests++; };
    let filters = {};
    Object.defineProperty(table, 'filters', {
        configurable: true,
        get: () => filters,
        set: value => {
            filters = value;
            // The filters watcher as init attaches it. Alpine runs its effect
            // in a microtask, and the callback in the next one.
            queueMicrotask(() => queueMicrotask(() => {
                if (table._suppressTableRefresh) return;
                table.sweepEmptyFilters();
                table.updateAndRefresh();
            }));
        },
    });

    ticks.push(() => table.setFilter('Country', 'JP'));
    while (ticks.length) ticks.shift()();
    await new Promise(resolve => setTimeout(resolve, 0));

    assert.deepEqual(table.filters, { Country: 'JP' });
    assert.equal(requests, 1);

    table.setFilter('Country', 'BR');
    while (ticks.length) ticks.shift()();
    await new Promise(resolve => setTimeout(resolve, 0));
    assert.equal(requests, 2);
});

// The server keeps a disabled filter to its default, so a field broadcasting a
// value for it changed the chip ("Country: Japan") and not the rows (Canada's).
test('a disabled filter keeps its value when something sets it', () => {
    const table = createTable();
    let refreshes = 0;
    table.$nextTick = callback => callback();
    table.updateAndRefresh = () => { refreshes++; };
    table.disabledFilters = ['Country'];
    table.filters = { Country: 'CA' };

    table.setFilter('Country', 'JP');
    assert.deepEqual(table.filters, { Country: 'CA' });
    assert.equal(refreshes, 0);

    table.setFilter('Status', 'active');
    assert.deepEqual(table.filters, { Country: 'CA', Status: 'active' });
    assert.equal(refreshes, 1);
});

test('active filter labels include every selected option', () => {
    const table = createTable();
    table.filterLabels = {
        Status: { draft: 'Draft', published: 'Published' },
    };

    assert.equal(table.filterDisplayValue('Status', ['draft', 'published']), 'Draft, Published');
});

// A picker with AM and PM shows 2:30 PM, and its filter's value has the time as
// 14:30, which the chip showed.
test('the chip of a time filter shows the clock its box shows', () => {
    const table = createTable();
    table.ampmFilters = ['At'];
    const chips = value => { table.filters = { At: value, Text: value }; return table.activeFilterEntries().map(entry => entry.label); };

    assert.deepEqual(chips('2026-06-15 14:30'), ['2026-06-15 2:30 PM', '2026-06-15 14:30']);
    assert.deepEqual(chips('00:05:09'), ['12:05:09 AM', '00:05:09']);
    assert.deepEqual(chips('12:00'), ['12:00 PM', '12:00']);
    assert.equal(chips(['2026-06-15 09:00', '2026-06-16 23:59'])[0], '2026-06-15 9:00 AM, 2026-06-16 11:59 PM');
    assert.equal(chips('2026-06-15')[0], '2026-06-15');

    table.ampm = ['午前', '午後'];
    assert.equal(chips('14:30')[0], '2:30 午後');
});

// Chips showed the filter's key; the table config now names each filter.
test('active filter chips are named by the filter label', () => {
    const table = createTable();
    table.filterNames = { status_id: 'Status' };
    table.filters = { status_id: 'active', region: 'north' };
    assert.deepEqual(table.activeFilterEntries().map(entry => entry.name), ['Status', 'region']);
});

test('empty string filter values are swept from state and never surface as chips', () => {
    const table = createTable();
    let refreshes = 0;
    table.$nextTick = callback => callback();
    table.updateAndRefresh = () => { refreshes++; };

    // Simulates a text-filter x-model write landing after setFilter deleted
    // the key: filters keeps an empty string the same way typing-then-clearing
    // does today.
    table.filters = { Name: '', Status: 'active' };
    assert.equal(table.hasActiveFilters(), true);
    assert.equal(table.activeFilterCount(), 1);
    assert.deepEqual(table.activeFilterEntries().map(entry => entry.key), ['Status']);

    const swept = table.sweepEmptyFilters();
    assert.equal(swept, true);
    assert.equal(Object.hasOwn(table.filters, 'Name'), false);
    assert.deepEqual(table.filters, { Status: 'active' });
    assert.equal(table.visibleFilterKeys().includes('Name'), false);
});

test('sweepEmptyFilters is a no-op on clean state', () => {
    const table = createTable();
    table.$nextTick = callback => callback();
    table.filters = { Status: ['draft'] };
    assert.equal(table.sweepEmptyFilters(), false);
    assert.deepEqual(table.filters, { Status: ['draft'] });
});

test('active sorting is surfaced by default, even without filters or search', () => {
    const table = createTable();
    table.sorts = { Name: 'asc' };

    assert.equal(table.hasActiveFilters(), true);
    assert.deepEqual(table.activeSortEntries().map(entry => entry.col), ['Name']);
});

// A saved state can name a column that isn't sortable, one that was before
// an app changed it, say. The server sorts only by sortable columns, so
// restoring that sort would show a chip for a sort that isn't applied.
test('a saved sort on a column that is not sortable is not restored', () => {
    const previousStorage = globalThis.localStorage;
    const saved = new Map([[tableStateKey('people'), JSON.stringify({
        version: 1,
        state: { page: 1, perPage: 10, sorts: { Avatar: 'asc', Name: 'desc' } },
    })]]);
    globalThis.localStorage = {
        getItem: key => saved.get(key) ?? null,
        setItem: (key, value) => saved.set(key, String(value)),
        removeItem: key => saved.delete(key),
    };
    try {
        const table = createTable();
        table.feId = 'people';
        table.columnLabels = { Avatar: 'Avatar', Name: 'Name' };
        table.sortableColumns = ['Name'];
        table.allToggleableColumnKeys = [];

        assert.equal(table.restoreStateFromLocalStorage(), true);
        assert.deepEqual(table.sorts, { Name: 'desc' });
        assert.deepEqual(table.activeSortEntries().map(entry => entry.col), ['Name']);
    } finally {
        globalThis.localStorage = previousStorage;
    }
});

// A saved state can name a value a select or tab filter no longer offers (an
// option the app removed, say). The server applies only the values a filter
// offers, so restoring it showed a chip, "Status: terminated", over rows the
// filter didn't narrow.
test('a saved filter value the table no longer offers is not restored', () => {
    const previousStorage = globalThis.localStorage;
    const saved = new Map([[tableStateKey('people'), JSON.stringify({
        version: 1,
        state: { page: 1, perPage: 10, filters: { Status: 'terminated', Country: ['GB', 'BR'], Stage: ['done'], Active: 'true' } },
    })]]);
    globalThis.localStorage = {
        getItem: key => saved.get(key) ?? null,
        setItem: (key, value) => saved.set(key, String(value)),
        removeItem: key => saved.delete(key),
    };
    try {
        const table = createTable();
        table.feId = 'people';
        table.filterKeys = ['Status', 'Country', 'Stage', 'Active'];
        // Stage's options are all disabled; Active, a switch, has none.
        table.filterLabels = { Status: { active: 'Active', away: 'Away' }, Country: { CA: 'Canada', BR: 'Brazil' }, Stage: {} };
        table.allToggleableColumnKeys = [];

        assert.equal(table.restoreStateFromLocalStorage(), true);
        assert.deepEqual(table.filters, { Country: ['BR'], Active: 'true' });
        assert.deepEqual(table.activeFilterEntries().map(entry => entry.label), ['Brazil', 'true']);
    } finally {
        globalThis.localStorage = previousStorage;
    }
});

// A saved state can set a filter the app has since disabled, which the server
// keeps to its own value whatever a request says. Restoring it showed a chip
// that couldn't be dismissed, "Status: Terminated", over rows that were all
// Active.
test('a saved value for a disabled filter is not restored', () => {
    const previousStorage = globalThis.localStorage;
    const saved = new Map([[tableStateKey('people'), JSON.stringify({
        version: 1,
        state: { page: 1, perPage: 10, filters: { Status: 'terminated', Region: 'north', City: 'Lyon' } },
    })]]);
    globalThis.localStorage = {
        getItem: key => saved.get(key) ?? null,
        setItem: (key, value) => saved.set(key, String(value)),
        removeItem: key => saved.delete(key),
    };
    try {
        const table = createTable();
        table.feId = 'people';
        table.filterKeys = ['Status', 'Region', 'City'];
        // Status is locked to Active; Region is locked to no value.
        table.disabledFilters = ['Status', 'Region'];
        table.filters = { Status: 'active' };
        table.allToggleableColumnKeys = [];

        assert.equal(table.restoreStateFromLocalStorage(), true);
        assert.deepEqual(table.filters, { Status: 'active', City: 'Lyon' });
    } finally {
        globalThis.localStorage = previousStorage;
    }
});

// The table saves its state on every visit, so a filter on today, which the
// table sets and the user never touched, was restored as the day before.
test('a saved filter the user left at its default follows the default', () => {
    const previousStorage = globalThis.localStorage;
    const saved = new Map();
    globalThis.localStorage = {
        getItem: key => saved.get(key) ?? null,
        setItem: (key, value) => saved.set(key, String(value)),
        removeItem: key => saved.delete(key),
    };
    const visit = (day, filters) => {
        const table = createTable();
        table.feId = 'visits';
        table.persistLocal = true;
        table.filterKeys = ['Day', 'Tags', 'Status'];
        table.defaultFilters = { Day: day, Tags: ['new', day] };
        table.filters = filters ?? {};
        table.allToggleableColumnKeys = [];
        return table;
    };
    const save = table => { saved.clear(); table.persistStateToLocalStorage(); };
    const restoredNextDay = () => {
        const table = visit('2026-06-16');
        assert.equal(table.restoreStateFromLocalStorage(), true);
        return table.filters;
    };
    try {
        save(visit('2026-06-15', { Day: '2026-06-15', Tags: ['new', '2026-06-15'], Status: 'open' }));
        assert.deepEqual(restoredNextDay(), { Status: 'open' });

        // A day the user chose stays, as does one of several values.
        save(visit('2026-06-15', { Day: '2026-06-10', Tags: ['new'], Status: 'open' }));
        assert.deepEqual(restoredNextDay(), { Day: '2026-06-10', Tags: ['new'], Status: 'open' });

        // A state saved without its defaults doesn't say who chose those.
        saved.set(tableStateKey('visits'), JSON.stringify({
            version: 1,
            state: { page: 1, perPage: 10, filters: { Day: '2026-06-10', Status: 'open' } },
        }));
        assert.deepEqual(restoredNextDay(), { Status: 'open' });
    } finally {
        globalThis.localStorage = previousStorage;
    }
});

// The table saves its state on every visit, its hidden columns included, so
// the columns a table hid by default then were restored as the user's
// choice: a column the app added since, hidden by default, showed for
// everyone who had opened the table before, as did one whose default the app
// changed to hidden.
test('a saved state keeps the columns the user showed or hid, and the rest follow the defaults', () => {
    const previousStorage = globalThis.localStorage;
    const saved = new Map();
    globalThis.localStorage = {
        getItem: key => saved.get(key) ?? null,
        setItem: (key, value) => saved.set(key, String(value)),
        removeItem: key => saved.delete(key),
    };
    const mount = () => {
        const table = createTable();
        table.feId = 'people';
        table.persistLocal = true;
        table.columnLabels = { Name: 'Name', Country: 'Country', Phone: 'Phone', Email: 'Email', Notes: 'Notes', Fax: 'Fax' };
        // Country and Phone are new. Notes was shown by default, Fax hidden.
        table.allToggleableColumnKeys = ['Country', 'Phone', 'Email', 'Notes', 'Fax'];
        table.defaultHiddenColumns = ['Country', 'Notes', 'Fax'];
        return table;
    };
    try {
        // The user hid Email and showed Fax.
        saved.set(tableStateKey('people'), JSON.stringify({
            version: 1,
            state: { page: 1, perPage: 10, hiddenColumns: ['Email'], defaultHiddenColumns: ['Fax'] },
        }));
        let table = mount();
        assert.equal(table.restoreStateFromLocalStorage(), true);
        assert.deepEqual(table.hiddenColumns, ['Country', 'Email', 'Notes']);

        table.persistStateToLocalStorage();
        const { state } = JSON.parse(saved.get(tableStateKey('people')));
        assert.deepEqual(state.defaultHiddenColumns, ['Country', 'Notes', 'Fax']);
        table = mount();
        assert.equal(table.restoreStateFromLocalStorage(), true);
        assert.deepEqual(table.hiddenColumns, ['Country', 'Email', 'Notes']);

        // A state saved without its defaults keeps the columns it hid.
        saved.set(tableStateKey('people'), JSON.stringify({
            version: 1,
            state: { page: 1, perPage: 10, hiddenColumns: ['Email'] },
        }));
        table = mount();
        assert.equal(table.restoreStateFromLocalStorage(), true);
        assert.deepEqual(table.hiddenColumns, ['Country', 'Email', 'Notes', 'Fax']);
    } finally {
        globalThis.localStorage = previousStorage;
    }
});

// The server searches without the spaces around a search, so a search of
// only spaces filters nothing and showed a blank "Search:" chip.
test('a search of only spaces is no active filter', () => {
    const table = createTable();
    table.showSortLabels = false;

    table.search = '   ';
    assert.equal(table.hasActiveFilters(), false);
    assert.equal(table.activeSearch(), '');

    table.search = ' Ada ';
    assert.equal(table.hasActiveFilters(), true);
    assert.equal(table.activeSearch(), 'Ada');
});

// The server matches a text filter without the spaces around its value, so a
// value of only spaces filters nothing and showed a blank "City:" chip.
test('a text filter of only spaces is no active filter', () => {
    const table = createTable();
    table.showSortLabels = false;

    table.filters = { City: '   ' };
    assert.equal(table.hasActiveFilters(), false);
    assert.deepEqual(table.activeFilterEntries(), []);

    table.filters = { City: ' Calgary ' };
    assert.equal(table.activeFilterCount(), 1);
});

test('active sorting labels can be disabled explicitly', () => {
    const table = createTable();
    table.showSortLabels = false;
    table.sorts = { Name: 'asc' };

    assert.equal(table.hasActiveFilters(), false);
    assert.deepEqual(table.activeSortEntries(), []);
});

// A select filter's change expression runs inside the select, and Alpine calls
// the table's setFilter with the select's state in front of the table's: the
// select's own search box stood in for the table's search.
test('a select filter asks for the rows with the table\'s search', () => {
    // The evaluator refuses these DOM elements by class.
    globalThis.HTMLIFrameElement ??= class {};
    globalThis.HTMLScriptElement ??= class {};
    const sent = [];
    const ticks = [];
    const table = createTable();
    table.feId = 'cities';
    table.updateBrowserURL = () => {};
    table.triggerTableUpdate = function () { sent.push(this.getServerParams()); };
    const root = { _x_dataStack: [table] };
    const magics = el => ({ $el: el, $nextTick: callback => ticks.push(callback) });
    // init runs on the table's element, as Alpine calls it.
    table.pinMethodsToTable.call(mergeProxies([magics(root), table]));

    const select = { search: 'Kam', name: 'Region' };
    const change = generateRuntimeFunction('setFilter("Region", $event.target.value)');
    const choose = (value, tableSearch) => {
        table.search = tableSearch;
        change({
            scope: mergeProxies([{ $event: { target: { value } } }, magics({}), select, table]),
            forceBindingRootScopeToFunctions: true,
        });
        ticks.splice(0).forEach(callback => callback());
    };

    choose('Kamloops', '');
    choose('Red Deer', 'an');

    assert.deepEqual(sent.map(params => [params['filter[Region]'], params.search]), [
        ['Kamloops', undefined],
        ['Red Deer', 'an'],
    ]);
});
