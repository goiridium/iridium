import test from 'node:test';
import assert from 'node:assert/strict';

import createTable from '../../static/js/components/table.js';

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

test('active filter labels include every selected option', () => {
    const table = createTable();
    table.filterLabels = {
        Status: { draft: 'Draft', published: 'Published' },
    };

    assert.equal(table.filterDisplayValue('Status', ['draft', 'published']), 'Draft, Published');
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

test('active sorting labels can be disabled explicitly', () => {
    const table = createTable();
    table.showSortLabels = false;
    table.sorts = { Name: 'asc' };

    assert.equal(table.hasActiveFilters(), false);
    assert.deepEqual(table.activeSortEntries(), []);
});
