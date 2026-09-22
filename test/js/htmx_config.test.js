import test from 'node:test';
import assert from 'node:assert/strict';

import { configureHtmx } from '../../static/js/utils/htmx_config.js';

test('disables settle transitions so swaps never borrow the outgoing attributes', () => {
    // A settle delay makes htmx copy the previous same-id element's attributes
    // (including input values and x-data) onto new content until it settles.
    const htmx = { config: { defaultSettleDelay: 1 } };
    configureHtmx(htmx, { dataset: {} });
    assert.equal(htmx.config.defaultSettleDelay, 0);
});

test('keeps validation responses swappable and follows the preload flag', () => {
    const htmx = { config: {} };
    configureHtmx(htmx, { dataset: { htmxPreload: 'true' } });

    assert.equal(htmx.config.noSwap.includes(422), false);
    assert.equal(htmx.config.noSwap.includes(404), true);
    assert.equal(htmx.config.noSwap.includes('5xx'), true);
    assert.equal(htmx.config.preload.autoBoost, true);

    configureHtmx(htmx, { dataset: {} });
    assert.equal(htmx.config.preload.autoBoost, false);
});
