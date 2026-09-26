# Section 1 notes: finish round 1 (verify, secure, review)

Branch `audit/s1-followups`, based on `audit/hardening` @ `e387ce6`. Implementer notes; the reviewer's verdicts
and suspects are in the pair's `review.md` and answered under Review below.

## Files read
| File | Status | Note |
|---|---|---|
| core/form/lifecycle.go | Full | |
| core/form/form_resolvers.go | Full | |
| core/form/form_state_transport.go | Full | |
| core/form/decoder.go | Full | |
| core/form/record_overlay.go | Full | |
| core/form/file_net.go | Full | |
| core/form/form_net.go | Full | |
| core/context/ctxForm/form_submit.go | Full | |
| core/form/form_definition_resolvable.go | Partial | NewForm, Schema, resolveFields/resolveFieldMap, hook builders |
| core/field/components/time_resolvable.go | Partial | state codec (lines 1-420) |
| core/field/components/file_upload_concrete.go | Partial | Component |

## Findings
| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| FORM-2 | P1 | form/decoder.go `*time.Time` decoder | Clearing an optional date (`*time.Time` Time field) on an edit form saved `0001-01-01` instead of nil: the decoder turned the empty value into a pointer to the zero time. It now decodes `""` as nil, like the typed state API (`ParseState`) and numeric pointers. | FIXED 5a8ea9b |
| FORM-3 | P1 | form/lifecycle.go `runPreparedActionLifecycle`, `reconcileSavedModel` | After a save, every later read of the form ran every field rule again. A rule that checks the store ("that slot is already booked") passes before a create and fails right after it: the record was saved but the user got a 422 with that error, no success message and no reload (the save looked failed); an AfterAction, or an action reading `ctx.FormModel()` after `ctx.Save()`, got a 500. Rules now stop once `ctx.Save` has stored the model and once the action has completed. The parked patch only switched after the action, which left "FormModel after Save inside the action" at 500; extended. | FIXED ee7e105 |
| FORM-4 | P1 | form/lifecycle.go `runPreparedActionLifecycle` | An action that stores the model through its own code (`ctx.FormModel` + a service, without `ctx.Save`/`MarkStateClean`) succeeded and then had its promoted uploads deleted by the rollback: the stored record pointed at files that no longer exist. A completed action now keeps its promoted uploads; the rollback runs only when the action fails or halts. Trade-off: an action that does not store the reference leaves the promoted file in storage (a leak, not data loss). | FIXED c6a965b |
| FORM-5 | P1 | form/form_resolvers.go `prepareActionFileReferences` | A disabled, read-only or hidden upload field holding the record's stored file made every save answer 400 ("This form can no longer be continued"): locked fields were refused whenever they had a value. Stored files on a locked field now go through the record-ownership check like an editable one; a locked field carrying a new upload is still refused. The parked test's hidden case failed even with the fix because the shared test helper posted the hidden field's control, which a browser never does (hidden fields render nothing); the helper now leaves hidden fields out. | FIXED 9e17fc0 |
| FORM-6 | P2 | form/form_resolvers.go refresh/live/action | A form whose `DisabledFn` turned true while open answered refresh, live and action with a 500 ("Form is disabled") whenever the body carried no unsaved change (a changed value is refused earlier as an edit to a disabled field): the refresh `UpdateByFEID` sends, a submit after an accepted live update. Refresh now re-renders the form disabled; live and action answer 400 like any stale form. The parked test covered refresh and action in one `Fatalf` chain (only the first failure was observable) and not live; now three independent subtests. | FIXED 590b72b |

## Regression verification
| ID | Test | Old-code failure (observed by reverting only the fix) |
|---|---|---|
| FORM-2 | core/form `TestClearingAnOptionalTimeSavesNil` | `DueAt = 0001-01-01 00:00:00 +0000 UTC, want nil` |
| FORM-3 | core/form `TestSuccessfulSaveIsNotReportedAsAValidationFailure` | default save: status 422; after action reads the form model: 500; action reads the form model after saving: 500 (this subtest also fails with only the parked patch applied) |
| FORM-4 | core/form `TestCustomActionKeepsPromotedUploads` | `the stored record references a file that is gone (deleted: [upload-1])` |
| FORM-5 | core/form `TestLockedUploadFieldDoesNotBlockSaving` | disabled, read-only, hidden: `save: status 400, body "This form can no longer be continued. Reload it to continue."` |
| FORM-6 | core/form `TestFormDisabledWhileOpenIsNotAServerError` | refresh, live, action: status 500, "Something went wrong" |

## Review
| Item | Outcome |
|---|---|
| RV-1 | open (P1: repeater rows lose unshown row fields on every edit save) |
| RV-2 | open (P2: repeater first-render count matches a nested same-named repeater) |
| RV-3..RV-8, RV-10..RV-12, RV-14..RV-18 | OK, nothing to do |
| RV-9 | open (P2: page route middleware order within the list) |
| RV-13 | note only (typed-nil header action concrete, TBL-12 class) |
| SC-1 | open (P1 security: inline select column saves any value) |

## Breaking changes
| Change | Migration |
|---|---|

## INPUT
None yet.

## Decided
- PGS-9 (owner, 2026-09-25): "Hidden means prevent the routes." A hidden widget's routes are refused, evaluated per
  request (`HiddenFn` may depend on the user), with the same response a failed action `Can` check gives. Not yet
  implemented.

## Left to do
- Scope item 2 (security): FORM-12, FLD-7 (+ SC-1), PGS-9, FLD-10, PGS-10.
- Reviewer items: RV-1, RV-2, RV-9, SC-1.
- Scope items 3 and 4.

## Checks run
- `TZ=UTC go test -count=1 -p 2 ./core/form/...` after each fix: ok.
- `TZ=UTC go test -count=1 -p 2 ./core/field/... ./core/context/...` after FORM-3: ok.
- `go build ./... && go vet ./core/form/...` at 9c3dffc: ok.
