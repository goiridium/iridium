import test from 'node:test';
import assert from 'node:assert/strict';

import { formatLocalTime, registerLocalTimeDirective } from '../../static/js/utils/local_time.js';

// Notification times were formatted on the server, in the server's time zone
// and a fixed format.
test('a time is shown in the viewer\'s time zone and language', () => {
    const options = { dateStyle: 'medium', timeStyle: 'short', timeZone: 'America/Toronto' };
    assert.equal(formatLocalTime('2026-09-29T16:05:00Z', 'en-CA', options), 'Sep 29, 2026, 12:05 p.m.');
    assert.match(formatLocalTime('2026-09-29T16:05:00Z', 'de', options), /29\.09\.2026, 12:05/);
    assert.equal(formatLocalTime('', 'en'), null);
    assert.equal(formatLocalTime('not a date', 'en'), null);
});

test('x-local-time replaces the server text and leaves it when it cannot format', () => {
    let directive;
    const Alpine = { directive(name, callback) { if (name === 'local-time') directive = callback; } };
    registerLocalTimeDirective(Alpine, { documentElement: { lang: 'en' } });

    const time = { textContent: '2026-09-29 16:05 UTC', getAttribute: () => '2026-09-29T16:05:00Z' };
    directive(time);
    assert.notEqual(time.textContent, '2026-09-29 16:05 UTC');
    assert.match(time.textContent, /2026/);

    const broken = { textContent: 'kept', getAttribute: () => 'nope' };
    directive(broken);
    assert.equal(broken.textContent, 'kept');
});
