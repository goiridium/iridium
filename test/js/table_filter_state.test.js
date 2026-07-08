import test from 'node:test';
import assert from 'node:assert/strict';

import createTable from '../../static/js/components/table.js';

test('table filters retain and clear multiple selected values', () => {
    const table = createTable();
    let refreshes = 0;
    table.$nextTick = callback => callback();
    table.updateAndRefresh = () => { refreshes++; };

    table.setFilter('Status', ['draft', 'published']);

    assert.deepEqual(table.filters.Status, ['draft', 'published']);
    assert.equal(refreshes, 1);

    table.setFilter('Status', []);

    assert.equal(Object.hasOwn(table.filters, 'Status'), false);
    assert.equal(refreshes, 2);
});

test('active filter labels include every selected option', () => {
    const table = createTable();
    table.filterLabels = {
        Status: { draft: 'Draft', published: 'Published' },
    };

    assert.equal(table.filterDisplayValue('Status', ['draft', 'published']), 'Draft, Published');
});
