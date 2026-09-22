# FormState rebase review — 2026-09-22

Rebased this worktree onto `origin/main` at `4e4e7345`. The original tip is retained locally as `codex/form-state-kitchen-before-rebase-20260922` (`599ffeca`). No push or merge into the origin repository was performed. This worktree itself was already on a branch named `main`.

## Conflict decisions

- Preserved encrypted FormState transport, state-backed lifecycle/default handling, and all subsequent worktree fixes.
- Retained upstream `RerenderAfterSubmit()` and routed it through the same authenticated checkpoint attachment as the worktree's reload-disabled response. Its integration test now exercises a second submission with the returned checkpoint.
- Kept the worktree's modal-parent reload field and public method, including upstream assertions that parent reload does not suppress navigation or request a table-only refresh.
- Kept the worktree's typed/custom date configuration merge, time-only picker handling, select maximum enforcement, comma-delimited bulk IDs, and schema-backed sorting with validation of the resolved identifier. Retained additional upstream test coverage.
- Generated conflicts followed the replayed worktree. Assets and templ output still need regeneration as planned.

## Follow-up issues for separate commits

**P2 — RerenderAfterSubmit still closes modal forms.** The successful-submit resolver unconditionally emits `iridium:modal-close`, including when `RerenderAfterSubmit()` selects a rendered response. The handler in `static/js/components/modal.js` closes every open modal receiving that event. Consequently, a modal preview/summary using this option cannot remain visible after submission. This behaviour also exists in the incoming upstream implementation; it was retained rather than expanding the rebase into a behaviour change. Decide whether this option supports modals, then add a browser regression covering that contract and adjust the close trigger accordingly. Source-reviewed, not browser-reproduced.

**P1 — Changing the driver discards existing lifecycle hooks.** `Driver()` and `DriverFn()` in `core/form/form_definition_resolvable.go` assign a new `FormHooksArr`, erasing an already configured action and other lifecycle hooks. `TestDriverConfigurationPreservesLifecycleHooks/Driver` and `/DriverFn` both fail with `cannot save a form without a driver` because the test's custom action has been replaced with the default save action. These methods and the failing test are unchanged from the backed-up worktree tip; the failure is unrelated to the conflict resolutions. Preserve configured hooks when changing the driver in a separate fix. Losing custom action or validation hooks can change persistence behaviour and bypass application checks implemented in those hooks.

## Validation

- JavaScript tests: 328 passed.
- Initial Go pass: formstate, field/components, action/actions, and driver/gormdriver passed. The form package failed only the two driver-hook cases above. The overlapping time-picker test was duplicated during replay; the duplicate was removed. Recheck passed for bfield and form, with only `TestDriverConfigurationPreservesLifecycleHooks` explicitly excluded from the form recheck. The initial full form-package failure remains outstanding.
- Full repository suite and browser interaction checks were not run.
- Generated assets were not rebuilt.
- Conflict-marker scan and `git diff --check` passed. `origin/main` is an ancestor of the rebased worktree.
