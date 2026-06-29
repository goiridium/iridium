import test from 'node:test';
import assert from 'node:assert/strict';

import { select } from '../../static/js/components/select.js';

test('table select filter hydrates its displayed value from restored state', () => {
    const component = select();
    component.optionKeys = ['draft', 'published'];
    component.optionValues = ['Draft', 'Published'];

    component.hydrateTableFilterSelection('published');

    assert.deepEqual(component.keys, ['published']);
    assert.deepEqual(component.values, ['Published']);
});
