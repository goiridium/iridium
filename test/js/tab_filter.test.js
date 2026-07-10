import test from "node:test";
import assert from "node:assert/strict";

import createTabFilter from "../../static/js/components/tab_filter.js";

function multipleTab(key, filters = {}) {
  const tab = createTabFilter();
  tab.filterName = "Status";
  tab.filterKey = key;
  tab.multiple = true;
  tab.filters = filters;
  tab.setFilter = (name, value) => {
    tab.filters[name] = value;
  };
  return tab;
}

test("multiple tab filters toggle independent values and allow none", () => {
  const filters = {};
  const draft = multipleTab("draft", filters);
  const published = multipleTab("published", filters);

  draft.activate();
  published.activate();
  assert.deepEqual(filters.Status, ["draft", "published"]);

  draft.activate();
  assert.deepEqual(filters.Status, ["published"]);

  published.activate();
  assert.deepEqual(filters.Status, []);
});

test("single tab filters remain mutually exclusive", () => {
  const tab = createTabFilter();
  tab.filterName = "Status";
  tab.filterKey = "draft";
  tab.filters = {};
  tab.setFilter = (name, value) => {
    tab.filters[name] = value;
  };
  tab.clearFilter = (name) => {
    delete tab.filters[name];
  };

  tab.activate();
  assert.equal(tab.filters.Status, "draft");
  tab.activate();
  assert.equal(Object.hasOwn(tab.filters, "Status"), false);
});
