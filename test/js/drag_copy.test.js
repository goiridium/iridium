import test from 'node:test';
import assert from 'node:assert/strict';

import { prepareDragCopies } from '../../static/js/utils/drag_copy.js';

function startDrag(copy, row) {
    let start;
    prepareDragCopies({
        addEventListener: (name, handler) => {
            assert.equal(name, 'start');
            start = handler;
        },
        querySelector: selector => (selector === '.sortable-fallback' ? copy : null),
    });
    start({ item: row });
}

test('Alpine leaves the copy of a dragged row alone, and it shows the row as it is', () => {
    const selects = [{ selectedIndex: 0 }, { selectedIndex: 2 }];
    const copy = {
        querySelectorAll: () => selects,
        // The row is 1000 by 200, drawn at 98% while it is dragged.
        style: { left: '30px', top: '52px', width: '980px', height: '196px' },
    };

    startDrag(copy, {
        offsetWidth: 1000,
        offsetHeight: 200,
        querySelectorAll: () => [{ selectedIndex: 1 }, { selectedIndex: 2 }],
    });

    assert.equal(copy._x_ignore, true);
    assert.deepEqual(copy.style, { left: '20px', top: '50px', width: '1000px', height: '200px' });
    assert.deepEqual(selects.map(select => select.selectedIndex), [1, 2]);
});

test('a drag without a copy, and an unrelated start event, change nothing', () => {
    const copy = {};
    assert.doesNotThrow(() => startDrag(null, {}));
    startDrag(copy, undefined);
    assert.deepEqual(copy, {});
});
