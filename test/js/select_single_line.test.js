import test from 'node:test';
import assert from 'node:assert/strict';

import { select } from '../../static/js/components/select.js';

function singleLineSelect(direction) {
    const component = select();
    component.multiple = true;
    const scrolls = [];
    component.$refs = {
        selectContent: {
            closest: selector => (selector === '[data-select-single-line]' ? {} : null),
            scrollWidth: 500,
            clientWidth: 300,
            direction,
            scrollTo: options => scrolls.push(options.left),
        },
    };
    const ticks = [];
    component.$nextTick = callback => ticks.push(callback);
    return { component, scrolls, flush: () => ticks.splice(0).forEach(callback => callback()) };
}

test('a single-line select scrolls to the option just chosen, in either direction', () => {
    const previousGetComputedStyle = globalThis.getComputedStyle;
    globalThis.getComputedStyle = element => ({ direction: element.direction });
    try {
        const ltr = singleLineSelect('ltr');
        ltr.component.selectOption('go', 'Go');
        ltr.flush();
        assert.deepEqual(ltr.scrolls, [200]);

        // A right-to-left row scrolls towards negative offsets.
        const rtl = singleLineSelect('rtl');
        rtl.component.selectOption('go', 'Go');
        rtl.flush();
        assert.deepEqual(rtl.scrolls, [-200]);
    } finally {
        globalThis.getComputedStyle = previousGetComputedStyle;
    }
});

test('a select that wraps its badges does not scroll', () => {
    const { component, scrolls, flush } = singleLineSelect('ltr');
    component.$refs.selectContent.closest = () => null;

    component.selectOption('go', 'Go');
    flush();

    assert.deepEqual(scrolls, []);
});
