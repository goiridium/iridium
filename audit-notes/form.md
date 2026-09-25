# Form audit notes (round 1)

Stopped early (budget). Only FORM-1 is verified and on `audit/r1-form`. Five more fixes are complete and
committed on the side branch `audit/r1-form-unverified` (tip `3e9195d`, based on this branch): their tests were
written first, but the fixed code was never run (the machine was too loaded to compile `core/form` again), so
they are parked there, not merged. See "Left to do".

## Files read
| File | Status | Note |
|---|---|---|
| core/form/default_notification.go | Full | |
| core/form/dynamic_resolvers.go | Full | |
| core/form/formConfig/constants.go | Full | |
| core/form/form_concrete.go | Full | |
| core/form/form_definition_concrete.go | Full | |
| core/form/form_definition_resolvable.go | Full | |
| core/form/form_page_definition.go | Full | |
| core/form/form_resolvable.go | Full | |
| core/form/form_resolvers.go | Full | |
| core/form/form_state_transport.go | Full | |
| core/form/lifecycle.go | Full | |
| core/form/modal.go | Full | |
| core/form/options/field_validation.go | Full | |
| core/form/record_change.go | Full | |
| core/form/node.go, root.go, halt.go, decoder.go, file_net.go, form_net.go | Full | re-read as context |
| view/core/form/form.templ, view/core/modal/modal_form.templ | Full | |
| static/js/components/modal.js | Partial | lines 1-140 (open/close handlers) |

## Findings
| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| FORM-1 | P1 | form/lifecycle.go `currentFormModel` | **Data loss on every edit save.** The saved model was rebuilt from the record encoded to form values and decoded again, so every field the form does not show went through that round trip: a nil `*time.Time` became year 1, fields tagged `form:"-"` (the tag the framework asks for on back-references and secrets) and values kept in unexported fields (decimals) became zero, timestamps were truncated to ms. Drivers write the whole model (GORM `Select("*")`). Now the model starts from a copy of the record and only the paths the form writes (editable fields, repeaters, route ID) come from the decoded values (`record_overlay.go`). | FIXED 08efb3a |
| FORM-2 | P1 | form/decoder.go `*time.Time` decoder | Clearing an optional date (`*time.Time` Time field) on an edit form saved `0001-01-01` instead of nil. Fix: decode `""` as a nil pointer. | FLAG — fix d2806a7 on `audit/r1-form-unverified`, not run |
| FORM-3 | P1 | form/lifecycle.go `runPreparedActionLifecycle` | After the action ran, ctx.Save's state change triggered a full revalidation; a rule that checks the store ("slot already booked") fails right after the create, so a committed save answered 422 with that error, no success/reload; resubmitting duplicates the record. AfterAction's FormModel failed the same way. Fix: after the action completes, switch to `IgnoreAll` validation. | FLAG — fix 8559e6e, not run |
| FORM-4 | P1 | form/lifecycle.go `runPreparedActionLifecycle` (`undoActionPreparation` on success) | An action that persists through its own code (FormModel + service, no ctx.Save / MarkStateClean) succeeded and then had its promoted uploads deleted; the record points at missing files. Fix: drop the undo once the action completed. | FLAG — fix 388893e, not run |
| FORM-5 | P1 | form/form_resolvers.go `prepareActionFileReferences` | A disabled/read-only/hidden upload field holding the record's stored file made every save answer 400 (the locked field was refused whenever it had a value). Fix: stored, record-owned refs pass on locked fields; only new uploads are refused. | FLAG — fix c3e934a, not run |
| FORM-6 | P2 | form/form_resolvers.go refresh/live/action | A form whose DisabledFn turned true while open answered refresh (sent by UpdateByFEID), live and action with a 500 ("Form is disabled"). Fix: refresh re-renders disabled; live/action return `FailureInvalid` (400). | FLAG — fix 3e9195d, not run |
| FORM-7 | P2 | form/form_state_transport.go `restoreFormRecord` | A record deleted while its edit form is open: refresh/live/action answer 500 (raw driver error), the fill route answers 404. Sketch: wrap the lookup error in `driver.RecordLookupError` when there is no FillModel. Test written: scratchpad `form_state_change_status_test.full` (`TestRecordDeletedWhileFormIsOpenAnswersNotFound`). | FLAG |
| FORM-8 | P1 | form/file_net.go DELETE + static/js/components/file_upload.js `remove` | Unconfirmed. Removing a stored file in the uploader deletes it from storage immediately, before the form is saved; abandoning the edit leaves the record pointing at a deleted file. Sketch: for record-owned stored files answer 200 without deleting, and delete record refs dropped from the draft after a successful action. | FLAG (check) |
| FORM-9 | P1 | form/form_state_transport.go `fileReferenceOwnedByRecord` | Unconfirmed. Ownership is checked at the same indexed path (`Items[0].Doc`); after reordering/removing repeater rows that hold uploads, moved refs fail the check → save 400 (and the GET preview 400). Sketch: for paths inside a collection, accept a ref held by any row of that collection field. | FLAG (check) |
| FORM-10 | P2 | field/components/select_resolvers.go:75 → lifecycle Get/Set | Unconfirmed, out of area. A select whose value is not among its options calls `ctx.SetArr(i.GetDataPath())`; inside a repeater the data path (`Lines[0].Status`) is not a tree path, so Set asserts (panic with asserts on). Probe was written, not run. | FLAG (check) |
| FORM-11 | P3 | form/form_resolvers.go action success + ctxForm `Save` | Unconfirmed. A create form that re-renders after submit (RerenderAfterSubmit / DisableReloadAfterSubmit): Save binds the draft to the new record (`TransitionRecord`) but the form still posts to the create route, so a second submit likely fails "can no longer be continued". Probably INPUT (reset to a new create draft vs redirect to edit). | FLAG (check) |
| FORM-12 | P3 | form/lifecycle.go `currentFormModel` ID | Unconfirmed. If the model's ID has a `form` tag and the form has an editable field on it, the body's value can win over the route ID. Sketch: `core.SetID(model, TargetID)` after the overlay. | FLAG (check) |
| FM9 | P3 | form/lifecycle.go Get/Set, node.go `navigateTree` | Not fixed. Sketch: in `navigateTree`, a missing `[n]` segment under a data-shaping layout returns a sentinel error; Get/Set skip the assert for it. Test written: scratchpad `repeater_row_path_test.go.fm9`. | FLAG |
| RB-P1 | — | form_definition_resolvable.go `Driver`/`DriverFn` | REBASE_REVIEW "Changing the driver discards hooks" no longer holds: they only set `ModelDriver`; `TestDriverConfigurationPreservesLifecycleHooks` passes. | ACCEPTED |
| RB-P2 | — | form_resolvers.go action success | REBASE_REVIEW "RerenderAfterSubmit closes modals" no longer holds server-side: `iridium:modal-close` is only sent when not re-rendered; `TestSuccessfulModalFormRerenderKeepsModalOpen` covers it; modal.js closes only on that event. No browser test run. | ACCEPTED |

## Regression verification
| ID | Test | Old-code failure (observed by reverting only the fix) |
|---|---|---|
| FORM-1 | `TestSavingAnEditFormKeepsFieldsItDoesNotShow` | ArchivedAt = 0001-01-01; CreatedAt truncated to .123; Balance, Secret (`form:"-"`), Address.Geo zeroed |
| FORM-2 | `TestClearingAnOptionalTimeSavesNil` (unverified branch) | `DueAt = 0001-01-01 00:00:00 +0000 UTC, want nil` (fixed code not run) |

## Breaking changes
None.

## INPUT (owner decisions)
None yet (FORM-11 may become one).

## Out of area
- field/components/select_resolvers.go:75 — `SetArr` with a data path inside a repeater (FORM-10) — use the tree name or let Get/Set accept data paths.
- field/components/input_resolvable.go `Rules` — replaces the field's rules, so `.Required().Rules(x)` silently drops Required — check; append or document.
- field: hidden fields are still validated (`BaseFieldConcrete.Validate` skips only disabled/read-only) but not rendered, so a hidden Required field may block submit with an invisible error — check.
- context/ctxForm `MarkStateClean` doc still says custom actions should call it to keep durable results; revisit after FORM-4.

## Left to do
1. Verify the five parked fixes: check out `audit/r1-form-unverified`, run each test before and after its commit
   (`go test -p 1 -gcflags=-c=1 ./core/form/ -run <Test>`), then move the passing commits onto `audit/r1-form`.
2. FORM-7 and FM9: apply the sketches with the tests from the scratchpad.
3. Confirm FORM-8 to FORM-12 with real-path tests before fixing.
4. `static/js/components/modal.js` lines 140+ not read.

## Checks run
- `go test -p 2 ./core/form/` at 08efb3a: ok except `TestTimeFieldTimezone` (known TZ failure, fields auditor).
- `go build ./... && go vet ./...` at the notes commit: see the final report.
