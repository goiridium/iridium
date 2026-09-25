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
