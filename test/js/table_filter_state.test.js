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
