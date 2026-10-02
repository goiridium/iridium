import test from 'node:test';
import assert from 'node:assert/strict';

import { errorResponseDescription } from '../../static/js/utils/request_errors.js';

function errorContext(contentType, text) {
    return {
        text,
        response: { headers: { get: name => (name === 'Content-Type' ? contentType : null) } },
    };
}

const fallback = 'An error occurred while processing your request.';

test("a short plain-text error message is shown as it is", () => {
    const ctx = errorContext('text/plain; charset=utf-8', ' The form could not be saved. \n');
    assert.equal(errorResponseDescription(ctx, fallback), 'The form could not be saved.');
});

test('other error bodies get the generic description', () => {
    const nginx = '<html><head><title>502 Bad Gateway</title></head><body>nginx</body></html>';
    assert.equal(errorResponseDescription(errorContext('text/html', nginx), fallback), fallback);
    assert.equal(errorResponseDescription(errorContext('application/json', '{"error":"db"}'), fallback), fallback);
    assert.equal(errorResponseDescription(errorContext(null, 'no type'), fallback), fallback);
    assert.equal(errorResponseDescription(errorContext('text/plain', '   '), fallback), fallback);
    assert.equal(errorResponseDescription(errorContext('text/plain', 'x'.repeat(301)), fallback), fallback);
    assert.equal(errorResponseDescription(undefined, fallback), fallback);
});
