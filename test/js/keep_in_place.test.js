import test from "node:test";
import assert from "node:assert/strict";

import { keepInPlace, releaseRoom } from "../../static/js/utils/keep_in_place.js";

// Bars that open above a table's rows must not move the row under the pointer:
// the page scrolls by as much as they pushed it.

// A window 800px high whose main area, 600px high from 100px down, scrolls. In
// it, a table with its bars, rows and whatever follows them.
function fakePage({ bars = 0, rows = 2000, scrollTop = 0, mainScrolls = true } = {}) {
  const page = { bars, rows, scrollTop };
  const documentElement = {};
  const properties = {};
  const attributes = new Set();
  const viewTop = mainScrolls ? 100 : 0;
  const scroller = {
    clientTop: 0,
    clientHeight: mainScrolls ? 600 : 800,
    get scrollTop() { return page.scrollTop; },
    get scrollHeight() {
      const room = attributes.has("data-page-room") ? parseFloat(properties["--ir-page-room"]) : 0;
      return Math.max(this.clientHeight, page.bars + page.rows, room);
    },
    parentElement: null,
    getBoundingClientRect: () => ({ top: viewTop }),
    scrollBy({ top, behavior }) {
      assert.equal(behavior, "instant", "a scroll that takes time shows the rows moving");
      page.scrollTop = Math.min(Math.max(0, page.scrollTop + top), this.scrollHeight - this.clientHeight);
    },
  };
  const win = {
    innerHeight: 800,
    document: { documentElement, scrollingElement: mainScrolls ? documentElement : scroller },
    getComputedStyle: node => ({ overflowY: node === scroller && mainScrolls ? "auto" : "visible" }),
  };
  const table = {
    parentElement: mainScrolls ? scroller : documentElement,
    getBoundingClientRect: () => ({ top: viewTop - page.scrollTop }),
    setAttribute: name => attributes.add(name),
    removeAttribute: name => attributes.delete(name),
    hasAttribute: name => attributes.has(name),
    style: {
      setProperty: (name, value) => { properties[name] = value; },
      removeProperty: name => { delete properties[name]; },
    },
  };
  const content = {
    isConnected: true,
    parentElement: table,
    getBoundingClientRect: () => ({ top: viewTop + page.bars - page.scrollTop }),
  };
  return Object.assign(page, { win, table, content, properties, scroller });
}

for (const mainScrolls of [true, false]) {
  const where = mainScrolls ? "the panel's main area" : "the document";

  test(`rows stay where they are when bars open above them, in ${where}`, () => {
    const page = fakePage({ scrollTop: 40, mainScrolls });
    const before = page.content.getBoundingClientRect().top;
    const putBack = keepInPlace(page.content, page.table, page.win);
    page.bars = 97;
    putBack();
    assert.equal(page.content.getBoundingClientRect().top, before);
    assert.equal(page.scrollTop, 137);
    assert.equal(page.table.hasAttribute("data-page-room"), false, "a long page has room to scroll");
  });

  test(`a page that fits its window gets room to scroll, in ${where}`, () => {
    const page = fakePage({ rows: 300, mainScrolls });
    const before = page.content.getBoundingClientRect().top;
    const opened = keepInPlace(page.content, page.table, page.win);
    page.bars = 97;
    opened();
    assert.equal(page.content.getBoundingClientRect().top, before);
    assert.ok(page.table.hasAttribute("data-page-room"));
    // No more than it takes: the page ends where it is scrolled to.
    assert.equal(page.scroller.scrollHeight, page.scrollTop + page.scroller.clientHeight);

    const closed = keepInPlace(page.content, page.table, page.win);
    page.bars = 0;
    closed();
    releaseRoom(page.table);
    assert.equal(page.content.getBoundingClientRect().top, before);
    assert.equal(page.scrollTop, 0);
    assert.equal(page.table.hasAttribute("data-page-room"), false);
    assert.deepEqual(page.properties, {});
  });
}

test("a page the browser kept in place itself isn't scrolled again", () => {
  const page = fakePage({ scrollTop: 500 });
  const putBack = keepInPlace(page.content, page.table, page.win);
  page.bars = 97;
  page.scrollTop += 97;
  putBack();
  assert.equal(page.scrollTop, 597);
});

test("a page scrolls no further up than its top when the bars close", () => {
  const page = fakePage({ bars: 97, scrollTop: 30 });
  const putBack = keepInPlace(page.content, page.table, page.win);
  page.bars = 0;
  putBack();
  assert.equal(page.scrollTop, 0);
});

test("a table below the window, or gone from the page, moves nothing", () => {
  const below = fakePage({ bars: 900 });
  const putBack = keepInPlace(below.content, below.table, below.win);
  below.bars = 997;
  putBack();
  assert.equal(below.scrollTop, 0);

  const gone = fakePage();
  const forget = keepInPlace(gone.content, gone.table, gone.win);
  gone.bars = 97;
  gone.content.isConnected = false;
  forget();
  assert.equal(gone.scrollTop, 0);

  assert.doesNotThrow(() => {
    keepInPlace(null, null)();
    releaseRoom(null);
  });
});
