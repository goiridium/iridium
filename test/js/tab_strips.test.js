import test from "node:test";
import assert from "node:assert/strict";

import { registerTabStrips, revealSelectedTab } from "../../static/js/utils/tab_strips.js";

// A tab strip wider than its container scrolls sideways; the selected tab is
// kept in view by scrolling the strip, never the page.

function strip({ left = 0, width = 300, scrollWidth = 500, tabLeft, tabWidth = 80 }) {
  const tab = { getBoundingClientRect: () => ({ left: tabLeft - list.scrollLeft, right: tabLeft - list.scrollLeft + tabWidth }) };
  const list = {
    scrollLeft: 0,
    clientWidth: width,
    scrollWidth,
    getBoundingClientRect: () => ({ left, right: left + width }),
    querySelector: selector => (selector === '[role="tab"][aria-selected="true"]' ? tab : null),
  };
  return list;
}

test("a selected tab past the end of the strip is scrolled into view", () => {
  const list = strip({ tabLeft: 400 });
  revealSelectedTab(list);
  // The tab ends at 480; the strip shows up to 300, less 16 for the edge shadow.
  assert.equal(list.scrollLeft, 196);
});

test("a selected tab before the start of the strip is scrolled into view", () => {
  const list = strip({ tabLeft: 40 });
  list.scrollLeft = 150;
  revealSelectedTab(list);
  assert.equal(list.scrollLeft, 24);
});

test("a visible tab, or a strip that fits, is left alone", () => {
  const visible = strip({ tabLeft: 100 });
  revealSelectedTab(visible);
  assert.equal(visible.scrollLeft, 0);

  const fits = strip({ tabLeft: 400, scrollWidth: 300 });
  revealSelectedTab(fits);
  assert.equal(fits.scrollLeft, 0);
});

test("choosing a tab reveals it once Alpine has marked it selected", () => {
  const listeners = new Map();
  const documentRef = {
    body: { addEventListener() {}, removeEventListener() {} },
    addEventListener: (name, handler) => listeners.set(name, handler),
    removeEventListener: name => listeners.delete(name),
  };
  const frames = [];
  const list = strip({ tabLeft: 400 });
  const tab = { closest: selector => (selector === '[role="tablist"]' ? list : null) };
  const remove = registerTabStrips(documentRef, { requestAnimationFrame: callback => frames.push(callback) });

  listeners.get("click")({ target: { closest: selector => (selector === '[role="tab"]' ? tab : null) } });
  assert.equal(list.scrollLeft, 0, "waits a frame for the selection");
  frames.forEach(callback => callback());
  assert.equal(list.scrollLeft, 196);

  remove();
  assert.equal(listeners.size, 0);
});
