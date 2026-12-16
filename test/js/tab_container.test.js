import test from "node:test";
import assert from "node:assert/strict";

import createTabContainer from "../../static/js/components/tab_container.js";

const settle = () => new Promise((resolve) => setTimeout(resolve));

function panelsOf(...names) {
  const parent = { children: [] };
  parent.children = names.map((name) => ({ name, parentElement: parent }));
  return Object.fromEntries(parent.children.map((panel) => [panel.name, panel]));
}

// Each panel with an error opened itself, so the last one stayed open.
test("errors in several tabs open the earliest", async () => {
  const container = createTabContainer();
  container.currentTab = "b";
  const { a, b, c } = panelsOf("a", "b", "c");

  for (const panel of [b, a, c]) {
    container.revealPanel(panel, panel.name);
    await Promise.resolve();
  }
  assert.equal(container.currentTab, "a");

  await settle();
  container.revealPanel(c, "c");
  assert.equal(container.currentTab, "c", "a later burst of errors can open another tab");
});
