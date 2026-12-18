import test from "node:test";
import assert from "node:assert/strict";

import createWizard from "../../static/js/components/wizard.js";

function errorOnStep(index) {
  return { currentTarget: { dataset: { stepIndex: String(index) } } };
}

const settle = () => new Promise((resolve) => setTimeout(resolve));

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

// The browser's own check fires an `invalid` event per field, and microtasks
// run between them: the last step with a problem used to open.
test("errors the browser reports one by one open the earliest step", async () => {
  const wizard = createWizard({ stepCount: 4, skipable: true });
  wizard.go(3);
  for (const step of [0, 1, 2]) {
    wizard.revealStep(errorOnStep(step));
    await Promise.resolve();
  }
  assert.equal(wizard.active, 0);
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

// Enter in a field submitted the form through the wizard's Submit, its
// default button even while hidden, from any step. Before the last step it
// moves to the next step.
function enterIn(tagName, type = "text", defaultPrevented = false) {
  const event = {
    target: { tagName, type },
    defaultPrevented,
    prevented: false,
    preventDefault() { this.prevented = true; },
  };
  return event;
}

test("Enter in a field moves to the next step until the last one", () => {
  const wizard = createWizard({ stepCount: 3 });
  const first = enterIn("INPUT");
  wizard.handleEnter(first);
  assert.equal(first.prevented, true);
  assert.equal(wizard.active, 1);

  wizard.handleEnter(enterIn("INPUT", "email"));
  assert.equal(wizard.active, 2);

  const last = enterIn("INPUT");
  wizard.handleEnter(last);
  assert.equal(last.prevented, false, "Enter on the last step submits");
  assert.equal(wizard.active, 2);
});

test("Enter keeps its meaning in a text area, on a button and where a component took it", () => {
  const wizard = createWizard({ stepCount: 3 });
  for (const event of [enterIn("TEXTAREA"), enterIn("BUTTON", "button"), enterIn("INPUT", "submit"), enterIn("INPUT", "text", true)]) {
    wizard.handleEnter(event);
    assert.equal(event.prevented, false);
  }
  assert.equal(wizard.active, 0);
});

// A disabled step's marker looked like the others and the step could be
// visited. Next, Back and the markers pass over it, and Submit shows on the
// last step that can be visited.
function stepsWithDisabled(disabled, count) {
  return {
    dataset: { stepCount: String(count) },
    querySelectorAll: () => Array.from({ length: count }, (_, index) => ({
      dataset: disabled.includes(index)
        ? { stepIndex: String(index), stepKey: `step${index}`, stepDisabled: "" }
        : { stepIndex: String(index), stepKey: `step${index}` },
    })),
  };
}

test("a disabled step is passed over and can't be opened", () => {
  const wizard = createWizard({ stepCount: 4, skipable: true });
  wizard.$root = stepsWithDisabled([1, 3], 4);
  wizard.next();
  assert.equal(wizard.active, 2, "Next passes over the disabled step");
  assert.equal(wizard.onLastStep(), true, "the last step that can be visited shows Submit");
  assert.equal(wizard.hasNext(), false);
  wizard.back();
  assert.equal(wizard.active, 0, "Back passes over it too");
  wizard.go(1);
  assert.equal(wizard.active, 0, "its marker doesn't open it");
  assert.equal(wizard.markerLocked(1), "true");
  assert.equal(wizard.markerLocked(2), null);
});

test("a guided wizard's markers open the steps reached, not those ahead", () => {
  const wizard = createWizard({ stepCount: 3 });
  wizard.next();
  assert.equal(wizard.markerLocked(0), null);
  assert.equal(wizard.markerLocked(2), "true");
  wizard.go(2);
  assert.equal(wizard.active, 1);
  wizard.go(0);
  assert.equal(wizard.active, 0);
});

test("a wizard whose first step is disabled starts on the first open one", () => {
  const wizard = createWizard({ stepCount: 3 });
  wizard.$root = stepsWithDisabled([0], 3);
  wizard.init();
  assert.equal(wizard.active, 1);
  assert.equal(wizard.hasBack(), false);
});

// A wizard in a form: the form is an event target, as in the page.
function wizardInForm(root) {
  const form = new EventTarget();
  root.closest = (selector) => (selector === "form" ? form : null);
  return form;
}

// A create form that stays on its page after a save is morphed into a fresh
// one, and the morph keeps the component's state: the next record started on
// the step that saved, the last, with the steps before it behind it.
test("a fresh create form starts on its first step, with none reached beyond it", () => {
  const wizard = createWizard({ stepCount: 3 });
  wizard.$root = stepsWithDisabled([], 3);
  const form = wizardInForm(wizard.$root);
  wizard.init();
  wizard.next();
  wizard.next();
  assert.equal(wizard.active, 2);

  form.dispatchEvent(new Event("iridium:form-fresh"));
  assert.equal(wizard.active, 0);
  assert.equal(wizard.furthest, 0);
  assert.equal(wizard.activeKey, "step0");
  assert.equal(wizard.markerLocked(2), "true", "a guided wizard's steps ahead are locked again");
  assert.equal(wizard.onLastStep(), false, "Submit is hidden");

  wizard.destroy();
  wizard.next();
  form.dispatchEvent(new Event("iridium:form-fresh"));
  assert.equal(wizard.active, 1, "a destroyed wizard no longer listens");
});

test("a fresh create form whose first step is disabled starts on the first open one", () => {
  const wizard = createWizard({ stepCount: 3 });
  wizard.$root = stepsWithDisabled([0], 3);
  const form = wizardInForm(wizard.$root);
  wizard.init();
  wizard.next();
  assert.equal(wizard.active, 2);

  form.dispatchEvent(new Event("iridium:form-fresh"));
  assert.equal(wizard.active, 1);
  assert.equal(wizard.furthest, 1);
});
