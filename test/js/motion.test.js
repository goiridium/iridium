import test from 'node:test';
import assert from 'node:assert/strict';

import { motionDuration, motionIsDisabled, motionMode } from '../../static/js/utils/motion.js';

function withMotionEnvironment(mode, prefersReduced, callback) {
    const previousDocument = globalThis.document;
    const previousWindow = globalThis.window;

    globalThis.document = { documentElement: { dataset: { iridiumAnimationMode: mode } } };
    globalThis.window = {
        matchMedia: () => ({ matches: prefersReduced }),
    };

    try {
        callback();
    } finally {
        globalThis.document = previousDocument;
        globalThis.window = previousWindow;
    }
}

test('none mode disables scripted motion', () => {
    withMotionEnvironment('none', false, () => {
        assert.equal(motionMode(), 'none');
        assert.equal(motionIsDisabled(), true);
        assert.equal(motionDuration(200), 0);
    });
});

test('reduced mode shortens scripted motion', () => {
    withMotionEnvironment('reduced', false, () => {
        assert.equal(motionMode(), 'reduced');
        assert.equal(motionIsDisabled(), false);
        assert.equal(motionDuration(200), 100);
    });
});

test('system reduced-motion preference overrides full mode', () => {
    withMotionEnvironment('full', true, () => {
        assert.equal(motionMode(), 'reduced');
        assert.equal(motionIsDisabled(), true);
        assert.equal(motionDuration(200), 0);
    });
});
