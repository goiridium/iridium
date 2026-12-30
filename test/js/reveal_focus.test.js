import test from 'node:test';
import assert from 'node:assert/strict';

import { registerRevealFocusDirective } from '../../static/js/utils/reveal_focus.js';

// A browser leaves a control that Tab reaches where it is when part of it
// already shows, so its end stayed past the edge of a table or a strip.
test('x-reveal-focus brings a control that Tab reached wholly into view, and stops on cleanup', () => {
    let directive;
    registerRevealFocusDirective({ directive(name, callback) { if (name === 'reveal-focus') directive = callback; } });

    const listeners = new Map();
    const area = {
        addEventListener: (type, listener) => listeners.set(type, listener),
        removeEventListener: type => listeners.delete(type),
    };
    let stop;
    directive(area, {}, { cleanup: callback => { stop = callback; } });

    const scrolls = [];
    const control = { scrollIntoView: options => scrolls.push(options) };
    listeners.get('keyup')({ key: 'a', target: control });
    assert.equal(scrolls.length, 0, 'typing moves nothing');
    listeners.get('keyup')({ key: 'Tab', target: control });
    assert.deepEqual(scrolls, [{ block: 'nearest', inline: 'nearest' }]);

    stop();
    assert.equal(listeners.size, 0);
});
