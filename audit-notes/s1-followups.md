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
| core/form/halt.go | Full | |
| core/context/ctxForm/form_submit.go | Full | |
| core/field/components/select_resolvers.go | Full | |
| core/field/components/select_concrete.go | Full | hand-written part |
| core/field/components/select_resolvable.go | Partial | hand-written part (lines 1-360) |
| core/blocks/bfield/select_resolvable.go | Partial | struct, constructor, Clone |
| core/table/column/components/select_column_resolvable.go | Partial | builders, HandleInlineUpdate, resolveField, inline contexts |
| core/widget/widget_resolvable.go, widget_resolvers.go, widget_concrete.go, base_widget.go | Full | |
| core/widget/{table,form,stats,chart}/*_resolvable.go | Partial | constructors, RegisterRoutes, SetSlug, GetActionable, Component |
| core/page/panel/panel_page_resolvable.go | Partial | RegisterCarrier, RegisterWidgets, GetCarrier |
| core/action/traits/actionable.go | Full | |
| core/action/actions/action_resolvable.go | Partial | Callback (Can check), Can |
| network/wrapper/general.go, mux_middleware.go | Full | |
| core/interfaces.go | Partial | GetID, SetID, model info, GetIDFieldName |
| core/form/form_definition_resolvable.go | Partial | NewForm, Schema, resolveFields/resolveFieldMap, hook builders |
| core/field/components/time_resolvable.go | Partial | state codec (lines 1-420) |
| core/field/components/file_upload_concrete.go | Partial | Component |

## Findings
| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| FORM-2 | P1 | form/decoder.go `*time.Time` decoder | Clearing an optional date (`*time.Time` Time field) on an edit form saved `0001-01-01` instead of nil: the decoder turned the empty value into a pointer to the zero time. It now decodes `""` as nil, like the typed state API (`ParseState`) and numeric pointers. | FIXED 5a8ea9b |
| FORM-3 | P1 | form/lifecycle.go `runPreparedActionLifecycle`, `reconcileSavedModel` | After a save, every later read of the form ran every field rule again. A rule that checks the store ("that slot is already booked") passes before a create and fails right after it: the record was saved but the user got a 422 with that error, no success message and no reload (the save looked failed); an AfterAction, or an action reading `ctx.FormModel()` after `ctx.Save()`, got a 500. Rules now stop once `ctx.Save` has stored the model and once the action has completed. The parked patch only switched after the action, which left "FormModel after Save inside the action" at 500; extended. | FIXED ee7e105 |
| FORM-4 | P1 | form/lifecycle.go `runPreparedActionLifecycle` | An action that stores the model through its own code (`ctx.FormModel` + a service, without `ctx.Save`/`MarkStateClean`) succeeded and then had its promoted uploads deleted by the rollback: the stored record pointed at files that no longer exist. A completed action now keeps its promoted uploads; the rollback runs only when the action fails or halts. Trade-off: an action that does not store the reference leaves the promoted file in storage (a leak, not data loss). | FIXED c6a965b (+ guard 1e17d6f) |
| FORM-5 | P1 | form/form_resolvers.go `prepareActionFileReferences` | A disabled, read-only or hidden upload field holding the record's stored file made every save answer 400 ("This form can no longer be continued"): locked fields were refused whenever they had a value. Stored files on a locked field now go through the record-ownership check like an editable one; a locked field carrying a new upload is still refused. The parked test's hidden case failed even with the fix because the shared test helper posted the hidden field's control, which a browser never does (hidden fields render nothing); the helper now leaves hidden fields out. | FIXED 9e17fc0 (+ guard 1e17d6f) |
| FORM-6 | P2 | form/form_resolvers.go refresh/live/action | A form whose `DisabledFn` turned true while open answered refresh, live and action with a 500 ("Form is disabled") whenever the body carried no unsaved change (a changed value is refused earlier as an edit to a disabled field): the refresh `UpdateByFEID` sends, a submit after an accepted live update. Refresh now re-renders the form disabled; live and action answer 400 like any stale form. The parked test covered refresh and action in one `Fatalf` chain (only the first failure was observable) and not live; now three independent subtests. | FIXED 590b72b |
| FORM-12 | P1 (security) | form/lifecycle.go `currentFormModel` | Confirmed over HTTP. An edit form pinned the route's record ID by writing it under the ID field's struct name before decoding; the decoder and the owned-field overlay name a tagged ID by its tag (`form:"id"`), and an IDAware model keyed by another field (`Code`) has no field named ID. With a form field on the ID (a key the create form lets users choose, left editable on edit), a user submitted another record's ID and the save overwrote that record (status 200). The route ID is now set with `core.SetID` after the model is built. (SC-3: `SetID` cannot set a UUID/array ID; being handled.) | FIXED 4c7e66e |
| FLD-7 | P1 (security) | field/components select_resolvers.go, select_concrete.go `GenerateImplicitRules`, select_resolvable.go `ValidateKey`; blocks/bfield select_resolvable.go | A remote-search select (`SearchResultsUsing`) saved any submitted key: no options rule for remote search, and the resolver added any current value to the options through a default label lookup that accepted every key. A remote-search select now keeps the options rule; its options are the empty-search results plus current keys `OptionLabelFromValue` finds (error = unknown; no default lookup any more). `ValidateKey` now sets `HasCustomKeyValidation` and replaces the options rule. Breaking (see below). | FIXED 2537700 |
| SC-1 | P1 (security) | table/column/components select_column_resolvable.go `HandleInlineUpdate` | An inline select column stored a posted value outside its `Options`/`OptionsFn` (how an app limits which statuses a role may pick): the select dropped the value before validating it, so the rule passed, and the handler stored its unfiltered copy. The handler now answers 422 unless the field kept the posted value. | FIXED cbbab7d |
| PGS-9 | P2 (security) | page/panel `RegisterWidgets`; core/widget `HiddenFor` | A hidden widget's routes stayed reachable to anyone who could open the page (table data/rows/inline update, row actions, form fill/live/action/upload, remote select search, chart). Every route a page registers for a widget, including the actions it carries, now checks `Hidden` per request (after the page's own middleware and access checks, so `HiddenFn` can read the user) and answers like a failed action `Can` check: 403 `errors.forbidden`. Decided by the owner, see Decided. | FIXED e213fd2 |
| S1-1 | P3 | widget/chart `ChartWidgetResolvable.RegisterRoutes` | The chart widget registers `"/widget/" + Slug`; under a page that is `/widget//reportssales` (page slug joined to a slug without a leading `/`, then a doubled `/`). net/http cleans that path and redirects before routing, so the route cannot be reached, and no client code calls it. Dead or broken route; for the Widget API work (section 3): remove it or normalise the slug like table/form widgets. | FLAG |
| S1-2 | P3 | form/decoder.go `[]*time.Time` decoder (RV-20 note) | Returns an empty slice when the first value is "" (dropping later values) and turns an empty middle element into a pointer to year 1. The picker never sends empty repeated values; only a typed hook or `Set` with a nil element reaches it. Fix sketch: decode each "" as a nil element. | FLAG |

## Regression verification
| ID | Test | Old-code failure (observed by reverting only the fix) |
|---|---|---|
| FORM-2 | core/form `TestClearingAnOptionalTimeSavesNil` | `DueAt = 0001-01-01 00:00:00 +0000 UTC, want nil` |
| FORM-3 | core/form `TestSuccessfulSaveIsNotReportedAsAValidationFailure` | default save: status 422; after action reads the form model: 500; action reads the form model after saving: 500 (this subtest also fails with only the parked patch applied) |
| FORM-4 | core/form `TestCustomActionKeepsPromotedUploads` | `the stored record references a file that is gone (deleted: [upload-1])` |
| FORM-5 | core/form `TestLockedUploadFieldDoesNotBlockSaving` | disabled, read-only, hidden: `save: status 400, body "This form can no longer be continued. Reload it to continue."` |
| FORM-6 | core/form `TestFormDisabledWhileOpenIsNotAServerError` | refresh, live, action: status 500, "Something went wrong" |
| FORM-12 | core/form `TestEditFormSavesIntoTheRouteRecord` | tagged ID: `editing record 1 changed record 2: [{ID:1 Name:one} {ID:2 Name:changed}] (status 200)`; IDAware: `editing de changed fr: [... {Code:fr Name:changed}] (status 200)` |
| FLD-7 | core/form `TestRemoteSearchSelectRejectsUnknownKeys` | "key the lookup rejects", "key outside the results without a lookup": `key "99": status 200, rows [{ID:1 Owner:99}], want a validation failure` (the four accepting and ValidateKey cases passed before too) |
| SC-1 | core/table `TestInlineSelectStoresOnlyItsOptions` | "a value outside the options": `"approved-by-admin" was stored: status 200, UpdateUsing got ["approved-by-admin"]` |
| PGS-9 | core/page/panel `TestHiddenWidgetRoutesRefuseTheUsersTheyAreHiddenFrom` | guest: table data/row 200, row action 200, select search 200, chart 200, form routes 400/500 instead of 403; `a guest's requests reached the hidden widgets: map[chart data:1 form driver:1 row action:1 select search:3 table driver:3]` |
| RV-22 guard | core/form `TestFailedActionRemovesItsPromotedUploads` | (guard) with the undo call disabled: `the failed action's upload stayed in storage (deleted: [])` |

## Review
| Item | Outcome |
|---|---|
| RV-1 | open, next (P1: repeater rows lose row fields the repeater does not show on every edit save) |
| RV-2 | open (P2: repeater first-render count matches a nested same-named repeater) |
| RV-3..RV-8, RV-10..RV-12, RV-14..RV-19, RV-21, RV-24 | OK, nothing to do |
| RV-9 | open (P2: page route middleware order within the list) |
| RV-13 | OK; the typed-nil header action note belongs with TBL-12 (actions, section 4) |
| RV-20 | OK; note recorded as S1-2 (FLAG) |
| RV-22 | test added in 1e17d6f |
| RV-23 | guard kept in 1e17d6f |
| SC-1 | FIXED cbbab7d |
| SC-2 | open (typed Input value that does not fit its Go type answers 500) |
| SC-3 | open (UUID/array-keyed models cannot be saved; FORM-12's SetID would fail too) |

## Breaking changes
| Change | Migration |
|---|---|
| A remote-search select (`SearchResultsUsing`) only accepts keys among its empty-search results, keys `OptionLabelFromValue` finds, or keys `ValidateKey` accepts; the default label lookup that accepted every key is gone (`OptionLabelFromValueCallback` is nil unless set). | Add `OptionLabelFromValue` that looks the key up (returning an error for keys the user may not pick), or `ValidateKey`. |
| A widget hidden with `SetHidden`/`SetHiddenFn` now refuses its routes with 403 for the requests it is hidden from. | None unless something called a hidden widget's routes on purpose; use `CanAccess` or a visible widget for that. |

## INPUT
None yet.

## Decided
- PGS-9 (owner, 2026-09-25): "Hidden means prevent the routes." A hidden widget's routes are refused, evaluated per
  request (`HiddenFn` may depend on the user), with the same response a failed action `Can` check gives (403,
  `errors.forbidden`). No reason found to prefer 404: the page itself is open to the user, so the widget's existence is
  no secret worth hiding behind a 404. Implemented in e213fd2.

## Left to do
- Reviewer items: RV-1, SC-3, RV-2, RV-9, SC-2.
- Scope item 2: FLD-10 (FileRules), PGS-10 (401 error page).
- Scope items 3 and 4.

## Checks run
- `TZ=UTC go test -count=1 -p 2 ./core/form/...` after each form fix: ok.
- `TZ=UTC go test -count=1 -p 1 ./core/field/... ./core/blocks/... ./core/table/... ./core/form/...` after FLD-7 and SC-1: ok.
- `TZ=UTC go test -count=1 -p 1 ./core/page/... ./core/widget/... ./core/panel/... ./core/resource/...` after PGS-9: ok.
- `go build ./...` at e213fd2: ok.
