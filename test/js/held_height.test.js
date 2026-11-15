import test from "node:test";
import assert from "node:assert/strict";

import { checkHeldHeight, holdHeight, releaseHeight } from "../../static/js/utils/held_height.js";

// A table holds its height while a filter, search or sort replaces its rows,
// and gives the space back once none of it is in view.

function fakeWindow(innerHeight = 800) {
  const listeners = { document: new Map(), window: new Map() };
  const add = map => (name, handler) => map.set(name, handler);
  const remove = map => (name, handler) => { if (map.get(name) === handler) map.delete(name); };
  const documentElement = {};
  return {
    innerHeight,
    listeners,
    document: { documentElement, addEventListener: add(listeners.document), removeEventListener: remove(listeners.document) },
    addEventListener: add(listeners.window),
    removeEventListener: remove(listeners.window),
    getComputedStyle: () => ({ overflowY: "visible" }),
  };
}

// A table root of the given height whose content ends at contentBottom.
function fakeTable(win, { top = 100, height = 600, contentBottom = 700 } = {}) {
  const properties = {};
  const attributes = new Set();
  const element = {
    isConnected: true,
    parentElement: win.document.documentElement,
    rect: { top, height },
    children: [{ getBoundingClientRect: () => ({ bottom: element.contentBottom }) }],
    contentBottom,
    getBoundingClientRect: () => element.rect,
    style: {
      setProperty: (name, value) => { properties[name] = value; },
      getPropertyValue: name => properties[name] || "",
      removeProperty: name => { delete properties[name]; },
    },
    setAttribute: name => attributes.add(name),
    removeAttribute: name => attributes.delete(name),
    hasAttribute: name => attributes.has(name),
    properties,
  };
  return element;
}

test("holding keeps the table's height while it is in view", () => {
  const win = fakeWindow(800);
  const table = fakeTable(win, { height: 600 });
  holdHeight(table, win);
  assert.equal(table.properties["--ir-held-height"], "600px");
  assert.ok(table.hasAttribute("data-held-height"));

  // The new rows end at 400px: the held space below them is in view.
  table.contentBottom = 400;
  checkHeldHeight(table);
  assert.ok(table.hasAttribute("data-held-height"));
  releaseHeight(table);
});

test("the held space is given back once it is below the visible area", () => {
  const win = fakeWindow(800);
  const table = fakeTable(win);
  holdHeight(table, win);
  table.contentBottom = 400;
  assert.equal(win.listeners.document.size, 1, "scrolls are watched while the height is held");

  // The reader scrolls up: the content now ends below the window.
  table.contentBottom = 850;
  win.listeners.document.get("scroll")();
  assert.equal(table.hasAttribute("data-held-height"), false);
  assert.equal(table.properties["--ir-held-height"], undefined);
  assert.equal(win.listeners.document.size, 0, "nothing is watched once the space is given back");
  assert.equal(win.listeners.window.size, 0);
});

test("a second reload keeps the larger of the held and current heights", () => {
  const win = fakeWindow(800);
  const table = fakeTable(win, { height: 600 });
  holdHeight(table, win);
  table.rect = { top: 100, height: 300 };
  holdHeight(table, win);
  assert.equal(table.properties["--ir-held-height"], "600px");
  assert.equal(win.listeners.document.size, 1, "one watcher per table");
  releaseHeight(table);
});

test("a table that left the page lets go of its held height", () => {
  const win = fakeWindow(800);
  const table = fakeTable(win);
  holdHeight(table, win);
  table.contentBottom = 400;
  table.isConnected = false;
  checkHeldHeight(table);
  assert.equal(table.hasAttribute("data-held-height"), false);
  assert.equal(win.listeners.document.size, 0);
});

test("inside a scrolling area, the area's bottom edge counts as the visible bottom", () => {
  const win = fakeWindow(800);
  const scroller = { parentElement: win.document.documentElement, scrollHeight: 2000, clientHeight: 500, getBoundingClientRect: () => ({ bottom: 500 }) };
  win.getComputedStyle = node => ({ overflowY: node === scroller ? "auto" : "visible" });
  const table = fakeTable(win);
  table.parentElement = scroller;
  holdHeight(table, win);
  table.contentBottom = 520;
  checkHeldHeight(table);
  assert.equal(table.hasAttribute("data-held-height"), false, "the content reaches past the scrolling area's bottom");
});
