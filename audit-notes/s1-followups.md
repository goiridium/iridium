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
| core/formstate/state.go | Partial | item IDs, collection state, structural commands |
| core/field/components/select_resolvers.go | Full | |
| core/field/components/select_concrete.go | Full | hand-written part |
| core/field/components/select_resolvable.go | Partial | hand-written part (lines 1-360) |
| core/blocks/bfield/select_resolvable.go | Partial | struct, constructor, Clone |
| core/field/components/file_upload_concrete.go, file_upload_resolvers.go | Full | |
| core/field/components/file_upload_resolvable.go | Partial | FileRules, limits, driver builders |
| core/field/fieldUtil/typed.go, model_path.go | Full | |
| core/field/layout/repeater/repeater_resolvable.go | Partial | first-render count, state paths |
| core/table/column/components/select_column_resolvable.go | Partial | builders, HandleInlineUpdate, resolveField, inline contexts |
| core/widget/widget_resolvable.go, widget_resolvers.go, widget_concrete.go, base_widget.go | Full | |
| core/widget/{table,form,stats,chart}/*_resolvable.go | Partial | constructors, RegisterRoutes, SetSlug, GetActionable, Component |
| core/page/panel/panel_page_resolvable.go | Partial | RegisterCarrier, RegisterWidgets, GetCarrier |
| core/page/base_page.go | Partial | page route, GetPageMux, middleware lists |
| core/action/traits/actionable.go | Full | |
| core/action/actions/action_resolvable.go | Partial | Callback (Can check), Can |
| network/wrapper/general.go, mux_middleware.go | Full | |
| network/middleware/error_pages.go | Full | |
| view/root/page/errors.templ | Full | |
| bootstrap/registry.go | Partial | named views |
| core/interfaces.go | Partial | GetID, SetID, CopyID, model info, GetIDFieldName |
| core/form/form_definition_resolvable.go | Partial | NewForm, Schema, resolveFields/resolveFieldMap, hook builders |
| core/field/components/time_resolvable.go | Partial | state codec (lines 1-420) |

## Findings
| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| FORM-2 | P1 | form/decoder.go `*time.Time` decoder | Clearing an optional date (`*time.Time` Time field) on an edit form saved `0001-01-01` instead of nil: the decoder turned the empty value into a pointer to the zero time. It now decodes `""` as nil, like the typed state API (`ParseState`) and numeric pointers. | FIXED 5a8ea9b |
| FORM-3 | P1 | form/lifecycle.go `runPreparedActionLifecycle`, `reconcileSavedModel` | After a save, every later read of the form ran every field rule again. A rule that checks the store ("that slot is already booked") passes before a create and fails right after it: the record was saved but the user got a 422 with that error, no success message and no reload (the save looked failed); an AfterAction, or an action reading `ctx.FormModel()` after `ctx.Save()`, got a 500. Rules now stop once `ctx.Save` has stored the model and once the action has completed. The parked patch only switched after the action, which left "FormModel after Save inside the action" at 500; extended. | FIXED ee7e105 |
| FORM-4 | P1 | form/lifecycle.go `runPreparedActionLifecycle` | An action that stores the model through its own code (`ctx.FormModel` + a service, without `ctx.Save`/`MarkStateClean`) succeeded and then had its promoted uploads deleted by the rollback: the stored record pointed at files that no longer exist. A completed action now keeps its promoted uploads; the rollback runs only when the action fails or halts. Trade-off: an action that does not store the reference leaves the promoted file in storage (a leak, not data loss). | FIXED c6a965b (+ guard 1e17d6f) |
| FORM-5 | P1 | form/form_resolvers.go `prepareActionFileReferences` | A disabled, read-only or hidden upload field holding the record's stored file made every save answer 400 ("This form can no longer be continued"): locked fields were refused whenever they had a value. Stored files on a locked field now go through the record-ownership check like an editable one; a locked field carrying a new upload is still refused. The parked test's hidden case failed even with the fix because the shared test helper posted the hidden field's control, which a browser never does (hidden fields render nothing); the helper now leaves hidden fields out. | FIXED 9e17fc0 (+ guard 1e17d6f) |
| FORM-6 | P2 | form/form_resolvers.go refresh/live/action | A form whose `DisabledFn` turned true while open answered refresh, live and action with a 500 ("Form is disabled") whenever the body carried no unsaved change (a changed value is refused earlier as an edit to a disabled field): the refresh `UpdateByFEID` sends, a submit after an accepted live update. Refresh now re-renders the form disabled; live and action answer 400 like any stale form. The parked test covered refresh and action in one `Fatalf` chain (only the first failure was observable) and not live; now three independent subtests. | FIXED 590b72b |
| FORM-12 | P1 (security) | form/lifecycle.go `currentFormModel` | Confirmed over HTTP. An edit form pinned the route's record ID by writing it under the ID field's struct name before decoding; the decoder and the owned-field overlay name a tagged ID by its tag (`form:"id"`), and an IDAware model keyed by another field (`Code`) has no field named ID. With a form field on the ID (a key the create form lets users choose, left editable on edit), a user submitted another record's ID and the save overwrote that record (status 200). The ID is now set after the model is built (4c7e66e); SC-3 then replaced the route-ID round trip with a copy of the loaded record's own ID (b9e0707). | FIXED 4c7e66e, b9e0707 |
| FLD-7 | P1 (security) | field/components select_resolvers.go, select_concrete.go `GenerateImplicitRules`, select_resolvable.go `ValidateKey`; blocks/bfield select_resolvable.go | A remote-search select (`SearchResultsUsing`) saved any submitted key: no options rule for remote search, and the resolver added any current value to the options through a default label lookup that accepted every key. A remote-search select now keeps the options rule; its options are the empty-search results plus current keys `OptionLabelFromValue` finds (error = unknown; no default lookup any more). `ValidateKey` now sets `HasCustomKeyValidation` and replaces the options rule. Breaking (see below). | FIXED 2537700 |
| SC-1 | P1 (security) | table/column/components select_column_resolvable.go `HandleInlineUpdate` | An inline select column stored a posted value outside its `Options`/`OptionsFn` (how an app limits which statuses a role may pick): the select dropped the value before validating it, so the rule passed, and the handler stored its unfiltered copy. The handler now answers 422 unless the field kept the posted value. | FIXED cbbab7d |
| PGS-9 | P2 (security) | page/panel `RegisterWidgets`; core/widget `HiddenFor` | A hidden widget's routes stayed reachable to anyone who could open the page (table data/rows/inline update, row actions, form fill/live/action/upload, remote select search, chart). Every route a page registers for a widget, including the actions it carries, now checks `Hidden` per request (after the page's own middleware and access checks, so `HiddenFn` can read the user) and answers like a failed action `Can` check: 403 `errors.forbidden`. Decided by the owner, see Decided. | FIXED e213fd2 |
| FLD-10 | P1 (security) | field/components file_upload_concrete.go, file_upload_resolvers.go | An upload field's `FileRules` (allowed types, sizes, counts) were stored on the resolvable and never read: the upload route checked only the built-in limits, so any file was accepted and stored. The rules now resolve onto the field and run on every upload, against the field's stored files plus the new one, after the built-in limits; a failing rule refuses the upload (400) before the driver stores it. | FIXED 28d8c7c |
| PGS-10 | P2 | view/root/page errors.templ | The 401 page asked for the error view with a value while the view is registered for a pointer, so it never resolved, and every error page rendered the component it got back even when resolution failed (nil). Whenever the ErrorPages middleware answered a full page load with 401, the render panicked partway through the response (status written, body cut off); any error page did the same when its view could not be resolved. The 401 page now passes a pointer, and each page renders a plain message when the view does not resolve. | FIXED 96c8e89 |
| RV-1 | P1 | form/lifecycle.go `currentFormModel`, `reconcileSavedModel`; form_state_transport.go `setRepeaterStateMetadata`; record_overlay.go `restoreRecordRows` | FORM-1 one level down: repeater rows were rebuilt only from the draft, so every row field the repeater does not show (the row's ID, timestamps, `form:"-"` fields) was zeroed on every edit save. Rows loaded from the record now carry their origin (stored index and a key fingerprint) in their sealed item IDs; each such row starts from its stored row and takes only the repeater's own fields from the draft. Rows match by index and key, else by key (reordered, or rows removed meanwhile); keyless rows by index. After a save, the IDs of rows whose stored position changed are re-minted. Added and duplicated rows start blank, as before. | FIXED 950b883 |
| RV-2 | P2 | field/layout/repeater `extractRepeaterIndex` | FST-1 one level down: a repeater's first-render card count matched any key containing `Items[`, so a nested same-named repeater (`Archive.Items`) added cards, then blank rows on save. It now reads only keys that start with the repeater's own path. | FIXED 331321a |
| SC-3 | P1 | form/lifecycle.go `currentFormModel`; core/interfaces.go `SetID`, `CopyID` | Edit forms over a UUID- or array-keyed model (`uuid.UUID`) always answered 500: the route ID string was decoded into `[16]byte`. The saved model now copies the loaded record's own ID (`core.CopyID`, any key type), which also keeps FORM-12's guarantee; the route ID is parsed only when the record has no ID, and `core.SetID` now tries `encoding.TextUnmarshaler` first. With a custom `FillModel`, the form saves into the ID of the record `FillModel` returns (the route ID when that record has none). | FIXED b9e0707 |
| RV-9 | P2 | page/base_page.go | A page's own route ran its middleware list last-listed first, while the routes beneath it ran first-listed first (a50bcbd aligned only the order between the general and the auth group). Both now use `pageMiddleware()` with `ChainHandlers`. Behaviour change, see Breaking changes. | FIXED 47c9569 |
| SC-2 | P1 | form/lifecycle.go; field/fieldUtil typed.go | A value that does not fit a field's Go type (`abc`, `12.5`, `1e3` or an overflow for an int, `300` for an int8) answered 500 with no message, with or without a typed hook, and on a typed live hook. Typed hook parse failures and model decode failures (mapped to their field by namespace, array fields included) now fail that field with `validation.invalid_value` ("Please enter a valid value", 9 locales): 422, nothing saved. A decode error whose namespace belongs to no field still fails the request. | FIXED 4c1c0c3 |
| RV-36 (2) | P3 | formstate `NewRecordItemID`; form/record_overlay.go `rowKeyFingerprint` | The RV-1 item IDs in the page carried a plain SHA-256 prefix of each row's key, so small integer row IDs the repeater does not show could be recovered from the markup. The fingerprint is now an HMAC under a secret derived from `AppEncryptionKey`; without a key it is empty and rows fall back to index matching. | FIXED c9dafe6 |
| S1-1 | P3 | widget/chart `ChartWidgetResolvable.RegisterRoutes` | The chart widget registers `"/widget/" + Slug`; under a page that is `/widget//reportssales` (page slug joined to a slug without a leading `/`, then a doubled `/`). net/http cleans that path and redirects before routing, so the route cannot be reached, and no client code calls it. Dead or broken route; for the Widget API work (section 3): remove it or normalise the slug like table/form widgets. | FLAG |
| S1-2 | P3 | form/decoder.go `[]*time.Time` decoder (RV-20 note) | Returns an empty slice when the first value is "" (dropping later values) and turns an empty middle element into a pointer to year 1. The picker never sends empty repeated values; only a typed hook or `Set` with a nil element reaches it. Fix sketch: decode each "" as a nil element. | FLAG |
| S1-3 | P3 | form/lifecycle.go `rebaseRecordItemIDs` (RV-36 note 1) | Since 950b883 a save re-mints the item IDs of rows whose stored position changed (added, reordered, after a removed row), so each row keeps finding its stored row on the next save. A structural command the user queues while that save is in flight still carries the old ID (form_state.js never remaps queued commands); the server refuses the unknown ID and answers 400 "This form can no longer be continued" (a reload recovers). Before, item IDs survived saves. Fix sketch: keep item IDs stable and store each ID's origin beside it in the sealed collection state, updated on save; that changes the checkpoint payload format, so it belongs with the form-state work, not a follow-up patch. | FLAG |
| S1-4 | — | form/record_overlay.go `restoreRow` (RV-36 note 4) | A repeater that shows an editable row key field takes the row's key from the draft, as before. See INPUT. | INPUT |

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
| RV-2 | core/form `TestSameNamedNestedRepeaterDoesNotAddRows` | `Items has one row but rendered 3 cards` |
| RV-1 | core/form `TestRepeaterRowsKeepTheFieldsTheRepeaterDoesNotShow` (6), `TestRepeaterRowsFollowTheirRecordRow` (2), `TestKeylessRepeaterRowsKeepTheirFieldsAcrossSaves` | all 9 cases save rows as `{ID:0 ... CreatedAt:0001-01-01 ... Secret:}`; with only the post-save re-mint disabled, the keyless test fails `after the second save: [{Note:b2 CreatedAt:0001-01-01 ...}]` |
| SC-3 | core/form `TestEditFormSavesAUUIDKeyedRecord`; core `TestArrayIDs` | `status 500, body "Something went wrong"` (log `Invalid Unsigned Integer Value '550e8400-…' Type 'uint8' Namespace 'ID'`); `TestArrayIDs` uses the new `CopyID` (does not compile on the old code). FORM-12's test still passes. |
| RV-9 | core/page/panel `TestPageMiddlewareRunsInListedOrderOnEveryRoute` | `/billing: status = 418, want 200` |
| SC-2 | core/form `TestValuesThatDoNotFitTheFieldTypeAreValidationErrors` (8, one a typed live hook); `TestTypedStateHookRefusesAValueOutsideItsType` tightened to 422 | all 8: `status 500, body "Something went wrong"; want a validation failure` (log e.g. `Invalid Integer Value '12.5' Type 'int' Namespace 'Count'`) |
| RV-36 (2) | core/form `TestRepeaterItemIDsDoNotRevealRowKeys` | `item ID "r0-4fc82b26aecb47d2-…" reveals row key 11` |
| FLD-10 | core/form `TestUploadFieldEnforcesItsFileRules` | "a file the rules refuse": `status 200, processed [tool.exe]; want the upload refused before it is stored` |
| PGS-10 | view/root/page `TestErrorPagesRender` | failing view: all six pages `panicked: runtime error: invalid memory address or nil pointer dereference`; working view: `the 401 page panicked` |

## Review
| Item | Outcome |
|---|---|
| RV-1 | FIXED 950b883 |
| RV-2 | FIXED 331321a |
| RV-3..RV-8, RV-10..RV-12, RV-14..RV-19, RV-21, RV-24, RV-26..RV-28, RV-32..RV-35 | OK, nothing to do |
| RV-9 | FIXED 47c9569; breaking change listed |
| RV-13 | OK; the typed-nil header action note belongs with TBL-12 (actions, section 4) |
| RV-20 | OK; note recorded as S1-2 (FLAG) |
| RV-22 | test added in 1e17d6f |
| RV-23 | guard kept in 1e17d6f |
| RV-25 | OK; the route-ID round trip it pointed at was replaced by SC-3's fix |
| RV-29 | OK; the range test now expects 422 (4c1c0c3) |
| RV-30 | OK; FM19 wiring is scope item 4 |
| RV-31 | OK; AUDIT.md's findings table still shows FM17 and FM18 as FLAG although a2d34bd and 39391fe fixed them: for the lead's fold (implementers do not edit AUDIT.md) |
| RV-36 | OK; note 1 is FLAG S1-3; note 2 FIXED c9dafe6; note 3 accepted (keyless rows can only match by index); note 4 is INPUT S1-4 |
| RV-37 | OK; the `FillModel` nuance is in SC-3's row |
| RV-38 | OK; breaking change and migration listed |
| RV-39 | OK; listed as a breaking change; N3's `Count=abc` case left as is (the new test covers it) |
| RV-40 | OK |
| SC-1 | FIXED cbbab7d |
| SC-2 | FIXED 4c1c0c3 |
| SC-3 | FIXED b9e0707 |
| SC-4..SC-7 | open (next) |

## Breaking changes
| Change | Migration |
|---|---|
| A remote-search select (`SearchResultsUsing`) only accepts keys among its empty-search results, keys `OptionLabelFromValue` finds, or keys `ValidateKey` accepts; the default label lookup that accepted every key is gone (`OptionLabelFromValueCallback` is nil unless set). | Add `OptionLabelFromValue` that looks the key up (returning an error for keys the user may not pick), or `ValidateKey`. |
| A widget hidden with `SetHidden`/`SetHiddenFn` now refuses its routes with 403 for the requests it is hidden from. | None unless something called a hidden widget's routes on purpose; use `CanAccess` or a visible widget for that. |
| An upload field's `FileRules` now apply: an upload that breaks them is refused (400). | Check the rules on existing upload fields and drop any that were never meant to refuse. |
| A page's own route now runs its middleware and access checks first listed first, as the routes beneath it already did. | Reverse the list if a page relied on the old order on its own route. |
| A value that does not fit its field's Go type is now a field validation failure (422, `validation.invalid_value`), not an error from the action/live lifecycle; a typed state hook's parse failure no longer fails the request. `FieldStateTypeConverter` errors are now `*fieldUtil.StateParseError`. | Read the field's error instead of the request error; use `errors.As` (or `errors.Unwrap`) where code compared the converter's error directly. |
| An edit form saves into the ID of the record it loaded (or `FillModel` returned) instead of the route ID parsed again; `core.SetID` tries `encoding.TextUnmarshaler` before its built-in kinds. | None for route-loaded records; a custom `FillModel` must return the record the form edits. |

## INPUT
- S1-4 (RV-36 note 4): a repeater that shows an editable row key field (the row's ID) takes that key from the draft,
  so a user can give a stored row another row's key. Whether that matters depends on how the app saves rows: one that
  upserts rows by key would write over that row, possibly one belonging to another record. Options: (a) pin the stored
  key on rows that came from the record, as FORM-12 pins the record ID (a shown key field becomes read-only on stored
  rows, editable on new ones); (b) leave it to the app and document that a shown row key is user input. Recommendation:
  (a); each row's origin is known since 950b883, and an editable key on a stored row is almost always a mistake. Low
  priority: repeaters rarely show their key.

## Decided
- PGS-9 (owner, 2026-09-25): "Hidden means prevent the routes." A hidden widget's routes are refused, evaluated per
  request (`HiddenFn` may depend on the user), with the same response a failed action `Can` check gives (403,
  `errors.forbidden`). No reason found to prefer 404: the page itself is open to the user, so the widget's existence is
  no secret worth hiding behind a 404. Implemented in e213fd2.

## Left to do
- Reviewer items: SC-4 (read-only switch), SC-5 (native select without a value), SC-6 (locked upload stays
  interactive), SC-7 (textarea leading newline).
- Scope item 3: FST-11/FORM-11, FORM-8, FORM-9, FST-12, FORM-7, FLD-13, FLD-15, TBL-6.
- Scope item 4: FM9, FM19 wiring, FORM-10, FST-6/FST-7; then remove `audit-notes/pending/`.

## Checks run
- `TZ=UTC go test -count=1 -p 2 ./core/form/...` after each form fix: ok.
- `TZ=UTC go test -count=1 -p 1 ./core/field/... ./core/blocks/... ./core/table/... ./core/form/...` after FLD-7 and SC-1: ok.
- `TZ=UTC go test -count=1 -p 1 ./core/page/... ./core/widget/... ./core/panel/... ./core/resource/...` after PGS-9 and RV-9: ok.
- `TZ=UTC go test -count=1 -p 1 ./core/form/` (under the shared lock) after RV-1, SC-3, SC-2, c9dafe6 and FLD-10: ok.
- `go test ./view/root/page/ ./network/middleware/ ./bootstrap/...` after PGS-10: ok.
- At 96c8e89: `go build ./...`, `go vet ./core/... ./view/... ./i18n/...` and `TZ=UTC go test -count=1 -p 1 ./core ./core/formstate/... ./core/field/... ./i18n/... ./core/page/... ./core/widget/... ./core/table/... ./view/root/page/`: ok.
