import test from "node:test";
import assert from "node:assert/strict";

import createWizard from "../../static/js/components/wizard.js";

function errorOnStep(index) {
  return { currentTarget: { dataset: { stepIndex: String(index) } } };
}

const settle = () => new Promise((resolve) => queueMicrotask(resolve));

// Submit only shows on the last step, so a validation error on an earlier
// step used to stay hidden: the submit did nothing visible, and the browser's
// own required-field check could not focus the hidden field.
test("a validation error on an earlier step opens that step", async () => {
  const wizard = createWizard({ stepCount: 3 });
  wizard.next();
  wizard.next();
  assert.equal(wizard.active, 2);

  wizard.revealStep(errorOnStep(0));
  assert.equal(wizard.active, 0);
  assert.equal(wizard.furthest, 2, "revealing a step keeps the progress reached");

  await settle();
  wizard.revealStep(errorOnStep(1));
  assert.equal(wizard.active, 1, "a later burst of errors can open another step");
});

test("errors surfacing together open the earliest step", async () => {
  const wizard = createWizard({ stepCount: 4, skipable: true });
  wizard.go(3);
  assert.equal(wizard.active, 3);

  wizard.revealStep(errorOnStep(2));
  wizard.revealStep(errorOnStep(1));
  wizard.revealStep(errorOnStep(3));
  assert.equal(wizard.active, 1);
  await settle();
});

test("revealStep ignores events without a valid step index", () => {
  const wizard = createWizard({ stepCount: 2 });
  wizard.next();
  for (const event of [undefined, {}, errorOnStep(-1), errorOnStep(2), { currentTarget: { dataset: { stepIndex: "x" } } }]) {
    wizard.revealStep(event);
  }
  assert.equal(wizard.active, 1);
});

// A live update that shows or hides a step changes the rendered steps, but
// the morph keeps the component's state: the wizard kept its old step count
// and active index, so it could point past the last step or at another step.
function wizardRoot(keys) {
  const root = {
    dataset: { stepCount: String(keys.length) },
    querySelectorAll: () => keys.map((key, index) => ({ dataset: { stepIndex: String(index), stepKey: key } })),
  };
  return {
    root,
    setSteps(next) {
      keys = next;
      root.dataset.stepCount = String(next.length);
    },
  };
}

test("a step shown or hidden by a live update keeps the same step active", () => {
  const previousObserver = globalThis.MutationObserver;
  let notify;
  globalThis.MutationObserver = class {
    constructor(callback) { notify = callback; }
    observe() {}
    disconnect() {}
  };
  try {
    const { root, setSteps } = wizardRoot(["account", "billing", "profile", "confirm"]);
    const wizard = createWizard({ stepCount: 4, skipable: true });
    // Alpine runs the component's watchers after a change; flush() stands in.
    const watchers = [];
    wizard.$watch = (_name, callback) => watchers.push(callback);
    const flush = () => watchers.forEach(callback => callback());
    wizard.$root = root;
    wizard.init();
    wizard.go(2);
    flush();
    assert.equal(wizard.activeKey, "profile");

    // "billing" is hidden: "profile" moves to index 1 and stays active.
    setSteps(["account", "profile", "confirm"]);
    notify();
    assert.equal(wizard.stepCount, 3);
    assert.equal(wizard.active, 1);
    assert.equal(wizard.stepKey(wizard.active), "profile");

    // The active step itself is hidden, and it was the last: the nearest step stays in range.
    wizard.go(2);
    flush();
    setSteps(["account", "profile"]);
    notify();
    assert.equal(wizard.active, 1);
    assert.equal(wizard.furthest <= 1, true);
    wizard.next();
    assert.equal(wizard.active, 1, "next stops at the new last step");
  } finally {
    globalThis.MutationObserver = previousObserver;
  }
});
