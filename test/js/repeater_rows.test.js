import test from 'node:test';
import assert from 'node:assert/strict';

import { rowID, rowName } from '../../static/js/utils/repeater_rows.js';

test('an id in a row takes the row\'s new position', () => {
    assert.equal(rowID('Lines_0_Product', 'Lines', '0', '2'), 'Lines_2_Product');
    assert.equal(rowID('Lines_10_Product-listbox', 'Lines', '10', '9'), 'Lines_9_Product-listbox');
    // Layouts around the repeater come first, and only the row's part changes.
    assert.equal(rowID('t1_First_c1_Lines_1_t3-tab-Line_1_', 'Lines', '1', '0'), 't1_First_c1_Lines_0_t3-tab-Line_1_');
    // The repeater's name is part of a longer path, with other characters.
    assert.equal(rowID('Order_Lines_3_Qty', 'Order.Lines', '3', '4'), 'Order_Lines_4_Qty');
    // A modal's form or a form widget puts its slug first, whatever that is.
    assert.equal(rowID('add-order-Lines_1_Product-error', 'Lines', '1', '0'), 'add-order-Lines_0_Product-error');
    assert.equal(rowID('Lines-Lines_1_Product', 'Lines', '1', '2'), 'Lines-Lines_2_Product');
});

test('an id that is not in the row stays as it is', () => {
    // Row 1 is not row 11, and another field can end in the repeater's name.
    for (const id of ['Lines_11_Product', 'OtherLines_1_Product', 'Lines-label', 'filepond--browser-abc']) {
        assert.equal(rowID(id, 'Lines', '1', '2'), id);
    }
});

test('a control in a row takes the name of the row\'s new position', () => {
    assert.equal(rowName('Lines[0].Product', 'Lines', '0', '2'), 'Lines[2].Product');
    assert.equal(rowName('Order.Lines[10].Qty', 'Order.Lines', '10', '9'), 'Order.Lines[9].Qty');
    for (const name of ['Lines[1].Product', 'Lines[01].Product', 'OtherLines[0].Product', 'filepond', 'Lines']) {
        assert.equal(rowName(name, 'Lines', '0', '2'), name);
    }
});
