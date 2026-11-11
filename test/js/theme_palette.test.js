import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const css = readFileSync(new URL('../../static/ir-theme.css', import.meta.url), 'utf8');

function block(selector) {
    const start = css.indexOf(selector + ' {');
    assert.ok(start >= 0, `${selector} block`);
    return css.slice(start, css.indexOf('}', start));
}

function channels(tokens, name) {
    const match = tokens.match(new RegExp(`--${name}:\\s*oklch\\(([^)]+)\\)`));
    assert.ok(match, `--${name} is an oklch colour`);
    return match[1].trim().split(/\s+/).map(Number);
}

function hue(tokens, name) {
    return channels(tokens, name)[2];
}

function chroma(tokens, name) {
    return channels(tokens, name)[1];
}

function hueDistance(a, b) {
    const d = Math.abs(a - b) % 360;
    return Math.min(d, 360 - d);
}

// Stat icons and a chart's first series use --chart-1. The built-in dark
// palette once kept shadcn's indigo there, so they turned a different colour
// from the primary in dark mode only. A neutral primary has no hue to follow,
// so the check only applies when the primary is a colour.
for (const [mode, selector] of [['light', ':root'], ['dark', '.dark']]) {
    test(`the ${mode} --chart-1 follows a coloured primary`, (t) => {
        const tokens = block(selector);
        if (chroma(tokens, 'primary') < 0.04) {
            t.skip('the primary is neutral');
            return;
        }
        assert.ok(hueDistance(hue(tokens, 'chart-1'), hue(tokens, 'primary')) <= 10,
            `--chart-1 hue ${hue(tokens, 'chart-1')} vs --primary hue ${hue(tokens, 'primary')}`);
    });
}

// The series are picked around the first one; none sits near another.
for (const [mode, selector] of [['light', ':root'], ['dark', '.dark']]) test(`the ${mode} chart series are distinct hues`, () => {
    const tokens = block(selector);
    const hues = [1, 2, 3, 4, 5].map(n => hue(tokens, `chart-${n}`));
    for (let i = 0; i < hues.length; i++) {
        for (let j = i + 1; j < hues.length; j++) {
            assert.ok(hueDistance(hues[i], hues[j]) >= 40,
                `chart-${i + 1} and chart-${j + 1} are ${hueDistance(hues[i], hues[j])} degrees apart`);
        }
    }
});
