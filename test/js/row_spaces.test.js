import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createPageHeights, rowSpaceScale, steadyRowSpace, tallestRowSpace } from '../../static/js/utils/row_spaces.js';

test('the spaces never grow taller than a browser can draw at its pixel ratio', () => {
    assert.equal(tallestRowSpace(1), 16_000_000);
    assert.equal(tallestRowSpace(2), 8_000_000);
    assert.equal(tallestRowSpace(3), 5_333_333);
    assert.equal(tallestRowSpace(0.5), 16_000_000);
    assert.equal(tallestRowSpace(undefined), 16_000_000);
});

test('the page heights stay raw under Alpine', () => {
    assert.ok(Object.isFrozen(createPageHeights()));
});

test('pages not measured yet are as tall as their rows at the average height', () => {
    const heights = createPageHeights({ defaultRowHeight: 40 });
    heights.configure({ total: 2_000, perPage: 30 });
    assert.equal(heights.lastPage(), 67);
    assert.equal(heights.rowsIn(67), 20);
    assert.equal(heights.rowsIn(68), 0);
    assert.equal(heights.height(67), 800);
    assert.equal(heights.between(1, 67), 80_000);
    assert.equal(heights.between(5, 4), 0);
});

test('a measured page keeps its height and moves the average', () => {
    const heights = createPageHeights({ defaultRowHeight: 40 });
    heights.configure({ total: 100, perPage: 10 });
    assert.equal(heights.measure(2, 600, 10), true);
    assert.equal(heights.rowHeight(), 60);
    assert.equal(heights.measure(3, 400, 10), true);
    assert.equal(heights.rowHeight(), 50);
    assert.equal(heights.height(2), 600);
    assert.equal(heights.height(4), 500);
    assert.equal(heights.between(1, 2), 1_100);
    assert.equal(heights.between(3, 3), 400);
    assert.equal(heights.between(1, 10), 5_000);
    assert.equal(heights.measure(4, 300, 9), false, 'a page missing rows is not measured');
    assert.equal(heights.height(4), 500);
});

test('the last page leaves the average alone while other pages are measured', () => {
    const heights = createPageHeights({ defaultRowHeight: 40 });
    heights.configure({ total: 1_000, perPage: 10 });
    heights.measure(1, 370, 10);
    // The result's last row has no border below it.
    heights.measure(100, 369.5, 10);
    assert.equal(heights.rowHeight(), 37);
    assert.equal(heights.height(50), 370);
    assert.equal(heights.between(1, 100), 99 * 370 + 369.5);

    // With nothing else measured, the last page is all there is to go by.
    const short = createPageHeights({ defaultRowHeight: 40 });
    short.configure({ total: 95, perPage: 10 });
    short.measure(10, 150, 5);
    assert.equal(short.rowHeight(), 30);
});

test('a place found at an offset leads back to the same offset', () => {
    const heights = createPageHeights({ defaultRowHeight: 40 });
    heights.configure({ total: 100, perPage: 10 });
    heights.measure(2, 600, 10);
    heights.measure(3, 200, 10);
    assert.deepEqual(heights.at(0), { page: 1, fraction: 0 });
    assert.deepEqual(heights.at(700), { page: 2, fraction: 0.5 });
    assert.deepEqual(heights.at(1_100), { page: 3, fraction: 0.5 });
    assert.deepEqual(heights.at(4_000), { page: 10, fraction: 1 });
    assert.deepEqual(heights.at(9_999), { page: 10, fraction: 1 });
    for (const offset of [1, 250, 399.5, 400, 999, 1_000, 1_150, 2_345, 3_999]) {
        const place = heights.at(offset);
        assert.ok(Math.abs(heights.offset(place.page, place.fraction) - offset) < 1e-9, `offset ${offset}`);
    }
});

test('a new total drops the pages it changed and a new page size drops every page', () => {
    const heights = createPageHeights({ defaultRowHeight: 40 });
    heights.configure({ total: 25, perPage: 10 });
    assert.equal(heights.measure(3, 250, 5), true);
    assert.equal(heights.measure(1, 300, 10), true);
    heights.configure({ total: 26, perPage: 10 });
    assert.equal(heights.rowHeight(), 30);
    assert.equal(heights.height(1), 300);
    assert.equal(heights.height(3), 180);
    heights.configure({ total: 26, perPage: 5 });
    assert.equal(heights.rowHeight(), 40);
    assert.equal(heights.height(1), 200);
});

test('only the latest measurements are kept', () => {
    const heights = createPageHeights({ defaultRowHeight: 40 });
    heights.configure({ total: 2_001, perPage: 1 });
    heights.measure(1, 100, 1);
    for (let page = 2; page <= 2_001; page++) heights.measure(page, 40, 1);
    assert.equal(heights.height(1), 40);
});

test('the spaces shrink to fit under the cap and go back to their size when they drift', () => {
    assert.equal(rowSpaceScale(1_000, 500, 16_000_000), 1);
    assert.equal(rowSpaceScale(32_000_000, 0, 16_000_000), 0.5);
    assert.equal(rowSpaceScale(0, 500, 16_000_000), 1);
    assert.equal(steadyRowSpace(900, 1_000), 900);
    assert.equal(steadyRowSpace(400, 1_000), 1_000);
    assert.equal(steadyRowSpace(2_500, 1_000), 1_000);
    assert.equal(steadyRowSpace(300, 0), 0);
});
