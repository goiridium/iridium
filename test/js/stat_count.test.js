import test from 'node:test';
import assert from 'node:assert/strict';

import { statCount } from '../../static/js/components/stat_count.js';

function frameStub() {
    const previousRaf = globalThis.requestAnimationFrame;
    const previousCaf = globalThis.cancelAnimationFrame;
    const frames = [];
    globalThis.requestAnimationFrame = callback => {
        frames.push(callback);
        return frames.length;
    };
    globalThis.cancelAnimationFrame = () => {};
    return {
        frames,
        restore() {
            globalThis.requestAnimationFrame = previousRaf;
            globalThis.cancelAnimationFrame = previousCaf;
        },
    };
}

test('stat count counts up to the target value', () => {
    const stub = frameStub();

    try {
        const component = statCount();
        component.$el = { dataset: { countTo: '250' }, textContent: '250' };
        component.init();

        const base = performance.now();
        stub.frames.shift()(base);
        assert.equal(component.displayValue, '0');

        stub.frames.shift()(base + 400);
        assert.equal(component.displayValue, '219');

        stub.frames.shift()(base + 10_000);
        assert.equal(component.displayValue, '250');
        assert.equal(stub.frames.length, 0);
    } finally {
        stub.restore();
    }
});

test('non-numeric stat values render as-is', () => {
    const component = statCount();
    component.$el = { dataset: { countTo: '$12k' }, textContent: '$12k' };

    component.init();

    assert.equal(component.displayValue, '$12k');
});

test('decimal stat values preserve precision at the end of the count-up', () => {
    const stub = frameStub();

    try {
        const component = statCount();
        component.$el = { dataset: { countTo: '12.50' }, textContent: '12.50' };
        component.init();

        const base = performance.now();
        stub.frames.shift()(base + 10_000);

        assert.equal(component.displayValue, '12.50');
    } finally {
        stub.restore();
    }
});

test('stat count stays at zero when an animation frame arrives early', () => {
    const stub = frameStub();

    try {
        const component = statCount();
        component.$el = { dataset: { countTo: '100' }, textContent: '100' };
        component.init();

        const base = performance.now();
        stub.frames.shift()(base - 250);

        assert.equal(component.displayValue, '0');
    } finally {
        stub.restore();
    }
});
