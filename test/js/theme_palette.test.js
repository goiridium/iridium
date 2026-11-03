import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const css = readFileSync(new URL('../../static/ir-theme.css', import.meta.url), 'utf8');

function block(selector) {
    const start = css.indexOf(selector + ' {');
    assert.ok(start >= 0, `${selector} block`);
    return css.slice(start, css.indexOf('}', start));
}

function hue(tokens, name) {
    const match = tokens.match(new RegExp(`--${name}:\\s*oklch\\(([^)]+)\\)`));
    assert.ok(match, `--${name} is an oklch colour`);
    return Number(match[1].trim().split(/\s+/)[2]);
}

function hueDistance(a, b) {
    const d = Math.abs(a - b) % 360;
    return Math.min(d, 360 - d);
}

// Stat icons and a chart's first series use --chart-1. The built-in dark
// palette kept shadcn's indigo there, so they turned blue beside the orange
// primary in dark mode only.
for (const [mode, selector] of [['light', ':root'], ['dark', '.dark']]) {
    test(`the ${mode} --chart-1 follows the primary`, () => {
        const tokens = block(selector);
        assert.ok(hueDistance(hue(tokens, 'chart-1'), hue(tokens, 'primary')) <= 10,
            `--chart-1 hue ${hue(tokens, 'chart-1')} vs --primary hue ${hue(tokens, 'primary')}`);
    });
}

// The dark series were re-picked around the orange first one; none sits near
// another. (The light palette is shadcn's and keeps two neighbouring ambers.)
test('the dark chart series are distinct hues', () => {
    const tokens = block('.dark');
    const hues = [1, 2, 3, 4, 5].map(n => hue(tokens, `chart-${n}`));
    for (let i = 0; i < hues.length; i++) {
        for (let j = i + 1; j < hues.length; j++) {
            assert.ok(hueDistance(hues[i], hues[j]) >= 40,
                `chart-${i + 1} and chart-${j + 1} are ${hueDistance(hues[i], hues[j])} degrees apart`);
        }
    }
});
