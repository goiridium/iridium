import test from 'node:test';
import assert from 'node:assert/strict';

import createTableRowCheck from '../../static/js/components/table_row_check.js';
import createTableSort from '../../static/js/components/table_sort.js';

test('nested table components serialize without evaluating parent-scoped getters', () => {
    const rowCheck = createTableRowCheck();
    rowCheck.rowId = '42';
    const sort = createTableSort();
    sort.col = 'Name';

    assert.deepEqual(JSON.parse(JSON.stringify(rowCheck)), { rowId: '42' });
    assert.deepEqual(JSON.parse(JSON.stringify(sort)), { col: 'Name' });
});
