import test from "node:test";
import assert from "node:assert/strict";

import createTableSort from "../../static/js/components/table_sort.js";

// A sort change reloads the table's data region, which replaces the header
// while its sort indicator is still changing. The new header's indicator must
// carry the transition on from where the old one was.

function indicatorElement(sort) {
  const indicator = {
    dataset: { sort },
    properties: {},
    style: {
      setProperty(name, value) { indicator.properties[name] = value; },
      removeProperty(name) { delete indicator.properties[name]; },
    },
    lastElementChild: {},
  };
  return indicator;
}

function sortHeader(table, col, sorts, indicator) {
  const header = createTableSort();
  header.$el = {
    dataset: { sortCol: col },
    closest: selector => (selector === "[data-table-root]" ? { id: table } : null),
    querySelector: selector => (selector === ".ir-table-sort-indicator" ? indicator : null),
  };
  header.getSortDirection = column => sorts[column] || null;
  header.$watch = (property, callback) => {
    assert.equal(property, "direction");
    header.watcher = callback;
  };
  return header;
}

// Starts a header, noting the indicator's state each time the browser would
// compute its style.
function start(header, indicator) {
  const previous = globalThis.getComputedStyle;
  const flushedAt = [];
  globalThis.getComputedStyle = () => {
    flushedAt.push(indicator?.dataset.sort);
    return { opacity: "1" };
  };
  try {
    header.init();
  } finally {
    globalThis.getComputedStyle = previous;
  }
  return flushedAt;
}

// A header that sees its column's sort change, as a click would.
function changeSort(table, col, sorts, from, to) {
  const old = sortHeader(table, col, sorts, indicatorElement(from));
  start(old, null);
  sorts[col] = to === "none" ? undefined : to;
  old.watcher(to, from);
}

test("a replaced header carries the sort indicator's transition on", () => {
  const sorts = {};
  changeSort("cities", "Name", sorts, "none", "asc");

  const indicator = indicatorElement("asc");
  const flushedAt = start(sortHeader("cities", "Name", sorts, indicator), indicator);
  assert.deepEqual(flushedAt, ["none"], "the old state must be applied before the new one");
  assert.equal(indicator.dataset.sort, "asc");
  assert.match(indicator.properties["--ir-sort-delay"], /^-\d+ms$/);
});

test("a change is carried on once, and only by its own table and column", () => {
  const sorts = {};
  changeSort("cities", "Name", sorts, "asc", "desc");

  const other = indicatorElement("desc");
  start(sortHeader("venues", "Name", sorts, other), other);
  assert.equal(other.properties["--ir-sort-delay"], undefined, "another table's header must not animate");

  const replaced = indicatorElement("desc");
  start(sortHeader("cities", "Name", sorts, replaced), replaced);
  assert.ok(replaced.properties["--ir-sort-delay"]);

  const again = indicatorElement("desc");
  start(sortHeader("cities", "Name", sorts, again), again);
  assert.equal(again.properties["--ir-sort-delay"], undefined, "a later reload must not replay the change");
});

test("a finished transition is not replayed", async () => {
  const sorts = {};
  changeSort("cities", "Population", sorts, "none", "asc");
  await new Promise(resolve => setTimeout(resolve, 220));

  const indicator = indicatorElement("asc");
  assert.deepEqual(start(sortHeader("cities", "Population", sorts, indicator), indicator), []);
  assert.equal(indicator.properties["--ir-sort-delay"], undefined);
  assert.equal(indicator.dataset.sort, "asc");
});

test("reduced motion does not carry a transition over", () => {
  const previous = globalThis.document;
  globalThis.document = { documentElement: { dataset: { iridiumAnimationMode: "reduced" } } };
  try {
    const sorts = {};
    changeSort("cities", "Region", sorts, "none", "asc");
    const indicator = indicatorElement("asc");
    start(sortHeader("cities", "Region", sorts, indicator), indicator);
    assert.equal(indicator.properties["--ir-sort-delay"], undefined);
  } finally {
    globalThis.document = previous;
  }
});

test("the indicator's direction names the column's sort", () => {
  const sorts = { Name: "desc" };
  const name = sortHeader("cities", "Name", sorts, null);
  const population = sortHeader("cities", "Population", sorts, null);
  start(name, null);
  start(population, null);
  assert.equal(name.direction, "desc");
  assert.equal(population.direction, "none");
});
