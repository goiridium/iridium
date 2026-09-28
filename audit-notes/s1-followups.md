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
| view/blocks/fields/switch.templ, text_area.templ, select_native.templ | Full | |
| view/core/field/components/file_upload.templ; static/js/components/file_upload.js | Full | |
| view/core/field/layout/wizard.templ, wizard_step.templ; core/field/layout/wizard/wizard_concrete.go | Full | |
| core/field/components/input_concrete.go, range_concrete.go, custom_concrete.go, text_area_concrete.go | Full | |
| core/field/components/nested/file_upload_config_resolvable.go | Full | |
| core/field/layout/repeater/repeater_concrete.go | Partial | Component, capabilities |
| core/rules/files.go, numbers.go (Step), strings.go (In) | Partial | file rules, step, In |
| core/files/local_file_upload.go, metadata.go | Partial | process, listing, owner directories, metadata |
| core/form/node.go | Full | |
| core/context/ctxForm/field.go | Full | |
| core/table/table.go | Full | |
| core/formstate/checkpoint.go (Failure), submission_meta.go | Partial | failure kinds, command validation |
| core/internal/recordlookup | Full | |
| i18n/translator.go | Partial | Locale, format |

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
| SC-4 | P2 | view/blocks/fields/switch.templ | Browsers ignore `readonly` on a checkbox, so a read-only switch or checkbox could be flipped; the next save answered 400 "This form can no longer be continued" and a live switch failed its request. A read-only switch now renders its checkbox disabled, with its current value in the hidden input, so it cannot be toggled and submits what it shows. | FIXED 7da4259 |
| SC-8 | P2 | field/components file_upload_concrete.go `Validate`; rules/files.go | Upload size, type and extension limits (built-in and `FileRules`) ran on every file in the shared storage and temporary directories plus the new one, and failed if any file failed: one stored file that did not match (another field's image, a file stored before a limit was tightened, another user's pending upload) refused every upload for every record. Per-file limits now judge the new upload only (`FileRule.PerFile`, set by the built-in per-file rules); counts and directory sizes keep their sets. | FIXED 5401f63 |
| SC-7 | P3 | view/blocks/fields/text_area.templ | The HTML parser drops one newline right after `<textarea>`, so a value starting with a newline lost it: a writable textarea saved it without the newline, a read-only one failed every save with 400. The view always writes a newline after the start tag. | FIXED 1e14bc3 |
| S1-5 | P2 | form/form_state_transport.go (SC-7 note) | Every form posts multipart/form-data, which sends a textarea's line breaks as CRLF, while stored values usually have LF: an unchanged multi-line read-only textarea failed every save (400), a writable one rewrote its line breaks. A textarea's submitted and rendered values are compared with LF line breaks (sealed contract parameter `line_breaks=lf`). | FIXED 4189bdd |
| SC-5 | P2 | view/blocks/fields/select_native.templ; form_state_transport.go `nativeSelectBrowserValues` | A native select had no empty option: for an empty or retired value the browser showed and submitted the first option while the server kept the stored value (picking that option stored nothing; a retired value answered 422 until another pick). The server's model of the markup was also wrong for a selected disabled option (never submitted, so the value was silently cleared) and for a read-only select (a text input: an empty value failed every save with 400). The select now starts with an empty option (the field's placeholder) when optional or when its value is not an option, and the server's projection follows the markup. | FIXED c8966b6 |
| SC-11 | P2 | form/form_state_transport.go | A textarea's `MaxLength` counted the posted CRLF as two characters, refusing a multi-line value the browser's `maxlength` allowed. A changed textarea value is now stored with LF line breaks, as the browser showed it. | FIXED c1db044 |
| S1-6 | P1 | field/components file_upload_resolvers.go | Found while fixing SC-9. The upload field's resolver never validated the field's value, so `Required`, `Rules` and `ValidateFn` on an upload field never ran: a required document could be left out, and count rules were ignored. The field is now validated like every other field. | FIXED 2e93b5d |
| SC-9 | P2 | file_upload_concrete.go `Validate`; lifecycle.go `RunFileUploadLifecycle` | The upload limits listed the path's shared temporary directory while uploads wait in the draft's own directory, so `TempMaxFileCount`, `TempMaxDirSize` and `StorageMaxFileCount` never counted what the form had uploaded: one draft could store any number of files. The temporary limits now count the draft's pending uploads, the storage count counts the stored and pending files the field's value references plus the new one, and it is checked again on the saved value. a406c7f first counted every pending upload in the draft folder (shared by fields with the same Path) against each field, so two single-file fields on one path refused the second upload; 5e48890 counts only the files the field's value references. | FIXED a406c7f, 5e48890 |
| SC-10 | P2 | field/components/nested/file_upload_config_resolvable.go | Every upload field had a 100 MB storage directory limit, measured over the directory every record and field with the same Path shares: once reached, every upload to that path was refused for everyone. Owner decision (b): no default; `StorageMaxDirSize` is an opt-in per-path quota, and a size or count limit of 0 is off. The per-draft temporary limit keeps its 100 MB default. | FIXED 8054ccd |
| SC-6 | P2 | view/core/field/components/file_upload.templ; static/js/components/file_upload.js | A disabled or read-only upload field rendered a working FilePond: added files were refused by the upload route, and removing the record's file made the next save answer 400. The view renders `data-locked`, the pond is created disabled with browsing, dropping, pasting, removing, reverting and replacing off, and a later render that locks or unlocks the field updates the preserved pond. The dead `data-min-files` read is gone. JS unit-tested; not browser-tested. | FIXED 63cf631 |
| RV-45 (c) | P3 | file_upload_concrete.go | An upload field's `MaxFilenameLength` (250 by default) was only passed to FilePond; the upload route never checked it. | FIXED 33c01d2 |
| SC-12 | P3 | files/local_file_upload.go; rules/files.go; form/file_net.go | The local driver writes `<uuid>_<name>`, so a name over 218 bytes (within the 250 limit) exceeded the 255-byte file name limit and failed; `MaxFilenameLength` counted bytes while FilePond counts characters; every refused upload answered "Bad request". The stored name is shortened (extension and whole characters kept), the rule counts characters, and a limit's refusal (`UploadRefusedError`) answers the rule's message. | FIXED f95363d |
| FLD-15 | P2 | field/components custom_concrete.go; field/layout/repeater repeater_concrete.go; view wizard_step.templ | A hidden custom field or repeater inside a wizard step was rendered with its content: neither concrete checked `Hidden`, and the step view did not skip hidden children like the other layouts. Both render nothing when hidden, and the step skips hidden children. | FIXED 606a75f |
| RV-56 note | P3 | field/layout/wizard `GetSteps` | A hidden wizard step stayed in the step list (label, marker, step count, navigable while empty). `GetSteps` leaves hidden steps out. | FIXED 358df8f |
| FLD-13 | P1 | rules/numbers.go; input_concrete.go, range_concrete.go | The step rule counted from 0 while browsers count from `min`: `Range().Min(5).Max(100).Step(10)` refused every value the browser offers (15) and accepted 20; same for a number input with `MinValue`. New `rules.StepFrom`; the range and number input's implicit rules start from the rendered minimum (a number input without one counts from 0), with `validation.step_from` in all locales. | FIXED f908d17 |
| SC-13 | P2 | input_concrete.go | The number input's `Decimals` precision came from the step alone, so a minimum with more decimals (`MinValue(0.5).NumericStep(1)`) refused every browser value (1.5). Precision now covers the step's and the minimum's decimals. | FIXED 05e115e |
| TBL-6 | P3 | core/table/table.go `HandleTable` | `GET <slug>/table` resolved a `templ.Component` while the resolver produces a table instance: always 500. It resolves `*TableInstance[T]` like the data and rows routes. | FIXED aca7c11 |
| FORM-7 | P2 | form/form_state_transport.go `restoreFormRecord` | A record deleted while its edit form was open made refresh, live and action answer 500 with the raw lookup error; the form route answers 404. The failed lookup is now a `driver.RecordLookupError` (404), logged like the action resolvers (2b1f3f5: missing at debug, driver failures as errors with their cause). | FIXED da241d3, 2b1f3f5 |
| FST-12 | P2 | ctxForm/form_submit.go `Save` | Saving a model without an ID stored it, then failed moving the draft to an empty record ID: 500 for a stored record, and a retry stored it twice. Save keeps a create form when the saved model has no ID. | FIXED 0dde2ba |
| FORM-8 | P1 | form/file_net.go DELETE; form_resolvers.go; lifecycle.go | Confirmed: removing the record's stored file in the uploader deleted it at once, before the save; leaving the form (or a failed save) left the record pointing at a missing file. The upload route now only drops a stored file from the draft (a pending upload is still removed at once); when an action completes, the files the submission dropped are deleted if the record the action leaves no longer references them. | FIXED 429b91a |
| FORM-9 | P1 | form/form_state_transport.go `fileReferenceOwnedByRecord` | Confirmed: a stored file in a repeater row was accepted only at its exact loaded index, so moved rows (reorder, a row removed above) made the save answer 400 for the record's own files (the preview and remove routes too). A stored file now belongs to the record at any row of the same repeater field; other records' files are still refused. | FIXED 1b2bcbd |
| FST-7 | P3 | formstate/state.go `Initialize` | Panicked on a zero `State` (nil map); now creates the map like `Set`/`Touch`. | FIXED a407342 |
| FST-6 | P3 | ctxForm/field.go | A `Field` context built outside a lifecycle panicked on `Get`/`GetArr`/`GetRaw`/`GetRawArr`/`Set`/`SetArr`; they now return "field context is not attached to a form lifecycle". | FIXED 0bee983 |
| FM9 | P3 | form/node.go `navigateTree`; lifecycle.go Get/Set | Get or Set on a path through a missing repeater row ("Lines/[2]/Text") asserted (a panic with internal asserts on). A missing row segment now returns an error without the assert; a mistyped path still asserts. The parked test moved into core/form and `audit-notes/pending/` is gone. | FIXED debd48f |
| FORM-10 | P2 | field/components/select_resolvers.go | Confirmed: a select dropping a value it no longer offers set itself by its data path, which inside a repeater ("Lines[0].Status") is not a tree path: the Set asserted and rendering the form panicked. It now sets "." (itself). 021107b broke the inline select column, whose own field context uses data paths; a485cef makes that context read "." as its column path. | FIXED 021107b, a485cef |
| FM19 wiring (FST-5) | P3 | form/form_state_transport.go structural commands; form_net.go `writeFormError` | A well-formed repeater change the form does not allow (a row that is no longer there, a capability that is off, a count limit, a hidden or disabled repeater) answered "This form can no longer be continued. Reload it to continue."; it now answers `FailureRefused` ("That change could not be applied."), and only a malformed command or one naming no repeater gets the reload message. Form state failures are written with their translation key instead of English. This also softens S1-3. | FIXED f7586cf |
| FST-11 = FORM-11 | P2 | form_resolvers.go action success; ctxForm `Save` | Confirmed with an HTTP probe: a create form on a route without a record parameter that re-renders after saving (`RerenderAfterSubmit` or `DisableReloadAfterSubmit`) answers its next request with 400 "This form can no longer be continued": `Save` moves the draft to the new record while the form still posts to the create route. The default (reload after submit) is not affected. A UX contract: see INPUT. | INPUT |
| S1-1 | P3 | widget/chart `ChartWidgetResolvable.RegisterRoutes` | The chart widget registers `"/widget/" + Slug`; under a page that is `/widget//reportssales` (page slug joined to a slug without a leading `/`, then a doubled `/`). net/http cleans that path and redirects before routing, so the route cannot be reached, and no client code calls it. Dead or broken route; for the Widget API work (section 3): remove it or normalise the slug like table/form widgets. | FLAG |
| S1-2 | P3 | form/decoder.go `[]*time.Time` decoder (RV-20 note) | Returns an empty slice when the first value is "" (dropping later values) and turns an empty middle element into a pointer to year 1. The picker never sends empty repeated values; only a typed hook or `Set` with a nil element reaches it. Fix sketch: decode each "" as a nil element. | FLAG |
| S1-3 | P3 | form/lifecycle.go `rebaseRecordItemIDs` (RV-36 note 1) | Since 950b883 a save re-mints the item IDs of rows whose stored position changed (added, reordered, after a removed row), so each row keeps finding its stored row on the next save. A structural command the user queues while that save is in flight still carries the old ID (form_state.js never remaps queued commands); the server refuses the unknown ID and answers 400 "This form can no longer be continued" (a reload recovers). Before, item IDs survived saves. Fix sketch: keep item IDs stable and store each ID's origin beside it in the sealed collection state, updated on save; that changes the checkpoint payload format, so it belongs with the form-state work, not a follow-up patch. | FLAG |
| S1-4 | — | form/record_overlay.go `restoreRow` (RV-36 note 4) | A repeater that shows an editable row key field takes the row's key from the draft, as before. See INPUT. | INPUT |
| S1-7 | P3 | form_resolvers.go FORM-8 commit (RV-66 note) | An action that stores the record through its own code (FormModel + a service, the FORM-4 case) leaves `ctx.Record()` as loaded, which still references a file the submission dropped, so the file is kept and orphaned (the safe direction). Fix sketch: re-read the record before deciding, or sweep unreferenced stored files periodically. | FLAG |
| S1-8 | P3 | static/js wizard.js (RV-63 note) | A wizard step shown or hidden by a live update changes `stepCount` in `x-data`, but Alpine keeps the old `active`/`stepCount` across the morph, so a wizard on its last step can point past the new last one. Check if steps use `HiddenFn` on live fields; fix sketch: read the step count from the DOM and clamp `active` after a morph. | FLAG |
| S1-9 | P3 | field/components select_resolvers.go | The custom select silently drops a stored value that is no longer among its options, while the owner decided (RV-48 a) that a native select keeps it and fails validation until the user changes it (as Filament does). The two selects now differ; for the fields work: make the custom select keep and fail it too. | FLAG |
| S1-10 | P3 | input number / range step base (RV-57 note) | Without `min`, a browser takes a number input's step base from its `value` attribute, so a stored value off the steps from 0 is refused by the server on its next save. Rare; worth a line in the docs. The absolute step epsilon (`Step(0.01)` refusing `1234567.89`) is section 3's SC-5. | FLAG |
| S1-11 | P3 | form textarea values (RV-49 note) | A custom action that reads `r.FormValue` directly still gets CRLF line breaks from a textarea (the multipart body); only the form state normalises them. Docs line. | FLAG |
| S1-12 | P3 | field/components `UploadRefusedError`; rules/types.go (RV-72 note) | Since f95363d the upload route answers a limit's refusal with the rule's message. A developer's own `FileRule` callback returns any error, so its raw text (which may be an internal error rather than a message for the user) reaches the client too. Fix sketch: make `rules.NewValidationError` return a typed error and surface only that type, answering "Bad request" for anything else. | FLAG |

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
| SC-4 | view/blocks/fields `TestReadOnlySwitchCannotBeToggled` | all 4 read-only cases: `a read-only switch can be toggled: <input type="checkbox" … readonly role="switch">`; checked ones also `submits ["true" "false"], want ["true"]` |
| SC-8 | core/form `TestUploadRulesJudgeTheNewFileOnly` | the 4 accepting cases: `report.pdf: status 400 "Bad request", processed []; want the upload accepted` (the 3 guards pass on both) |
| SC-7 | view/blocks/fields `TestTextAreaShowsItsValueExactly` | `the browser shows "notes" for "\nnotes"`, `"\ntwo blank lines" for "\n\ntwo blank lines"` |
| S1-5 | core/form `TestTextAreaLineBreaksFromTheBrowser` | read-only unchanged and lone CR: `status 400 "This form can no longer be continued…"`; writable unchanged: `Notes "line one\r\nline two"` |
| SC-5 | core/form `TestNativeSelectSubmitsWhatItShows` (11), `TestRequiredNativeSelectHasNoEmptyOption` | 9 of 11: `the browser shows "Canada", want "Choose a country"`, `posted ["ca"]: status 200, stored ""`, read-only empty `status 400`, disabled option `status 200, stored ""; want 422, stored "fr"` |
| SC-11 | core/form `TestTextAreaLengthCountsLineBreaksAsTheBrowserDoes` | `status 422, Notes "old"; want status 200, Notes "a\nb\nc\nd\ne"` |
| S1-6 | core/form `TestUploadFieldRunsItsRules` | `posted []: status 200, action ran true; want a validation failure`; two files past `ArrayMaxCount(1)` the same |
| SC-9 | core/form `TestUploadLimitsCountTheDraftsUploads`, `TestUploadStorageCountIsCheckedOnSave`, `TestUploadFieldsSharingAPathCountTheirOwnFiles` | `statuses [200 200 200 200]; want the first 2 uploads accepted`; save `posted 3 files: status 200`; on a406c7f: `Front status 200, Back status 400` |
| SC-10 | core/form `TestUploadStorageDirectoryLimitIsOptIn` | `status 400, processed []; want accepted true` (no limit, 200 MB stored) |
| SC-6 | view/core/field/components `TestLockedFileUploadIsRenderedLocked`; test/js/file_upload.test.js | `expected data-locked="true" on the uploader`; JS: `does not provide an export named 'fileUploadLockOptions'` |
| RV-45 (c) | core/form `TestUploadFieldEnforcesItsFilenameLength` | `a-much-longer-name.pdf: status 200, processed [a-much-longer-name.pdf]` |
| SC-12 | core/form `TestUploadFilenamesWithinTheLimitAreStored` | all 3: `status 400 "Bad request"` |
| FLD-15 | view/core/field/layout `TestWizardStepSkipsHiddenFields` | `a wizard step rendered "secret-content…shown-content"` |
| RV-56 note | view/core/field/layout `TestWizardLeavesHiddenStepsOut` | `the hidden step is still in the wizard: … stepCount: 3` |
| FLD-13 | core/form `TestStepsCountFromTheMinimum`; core/rules `TestStepFrom_CountsFromTheBase` | `Level=15: status 422; want 200`, `Level=20: status 200; want 422`, `Count=25: status 422`, `Count=30: status 200` |
| SC-13 | core/form `TestStepsCountFromTheMinimum` (decimal minimum cases) | `Amount=1.5: status 422; want 200`, `Amount=0.75: status 422` |
| TBL-6 | core/table `TestFullTableRouteRendersTheTable` | `status = 500, want 200; body Something went wrong` |
| FORM-7 | core/form `TestRecordDeletedWhileFormIsOpenAnswersNotFound` | refresh, live, action: `status 500, body "Something went wrong"` |
| FST-12 | core/form `TestSavingAModelWithoutAnIDSucceeds` | `status 500 "Something went wrong", rows [{Message:started}]` |
| FORM-8 | core/form `TestRemovingAStoredUploadWaitsForTheSave` | `the record still references stored-1 but the file is gone (deleted [stored-1])` |
| FORM-9 | core/form `TestRepeaterRowsKeepTheirStoredFilesWhenMoved` | rows swapped: `status 400 "This form can no longer be continued…"` |
| FST-7 | core/formstate `TestInitializeOnAZeroState` | `panic: assignment to entry in nil map` |
| FST-6 | core/context/ctxForm `TestDetachedFieldContextReturnsErrors` | all 6: `panicked: runtime error: invalid memory address or nil pointer dereference` |
| FM9 | core/form `TestGetAndSetOnAMissingRepeaterRowReturnAnError` | `live request panicked: [ASSERT FAILED] Get: no field found at path "Lines/[2]/Text"` |
| FORM-10 | core/form `TestSelectInARepeaterDropsAValueNotInItsOptions`; core/table inline select tests (a485cef) | `rendering the form panicked: [ASSERT FAILED] Set: no field found at path "Lines[0].Status"`; at 021107b the inline tests failed |
| FM19 | core/form `TestRefusedRepeaterChangesSaySo`, `TestFormStateFailuresAreTranslated` | 3 refused cases: `body "This form can no longer be continued…"; want "That change could not be applied."`; fr: English body |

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
| RV-41..RV-44, RV-46, RV-50, RV-52..RV-55, RV-58, RV-60..RV-62, RV-64, RV-65, RV-67, RV-69 | OK, nothing to do |
| RV-45 | OK; (a) listed with the breaking changes (a custom per-file `FileRule` sets `PerFile`); (b) perf note: `listFiles` still opens and MIME-sniffs every stored and temporary file per upload, now only for counts and sizes (not changed); (c) FIXED 33c01d2 |
| RV-47 | OK; SC-11 FIXED c1db044 |
| RV-48 | OK; (a) owner decision (Decided); (b) the nil-options panic in select_native.templ is pre-existing, noted for the fields work |
| RV-49 | OK; the r.FormValue CRLF note is S1-11 |
| RV-51 | the a406c7f shared-Path regression, FIXED 5e48890 |
| RV-56 | OK; note FIXED 358df8f |
| RV-57 | OK; SC-13 FIXED 05e115e; notes are S1-10 |
| RV-59 | OK; note FIXED 2b1f3f5 |
| RV-63 | OK; note is S1-8 |
| RV-66 | OK; note is S1-7 |
| RV-68 | OK; its regression FIXED a485cef |
| SC-4 | FIXED 7da4259 |
| SC-5 | FIXED c8966b6 |
| SC-6 | FIXED 63cf631 |
| SC-7 | FIXED 1e14bc3 (and its CRLF note as S1-5, 4189bdd) |
| SC-8 | FIXED 5401f63 |
| SC-9 | FIXED a406c7f, 5e48890 |
| SC-10 | owner decision (b), FIXED 8054ccd |
| SC-11 | FIXED c1db044 |
| SC-12 | FIXED f95363d |
| SC-13 | FIXED 05e115e |
| RV-70, RV-71, RV-73 | OK, nothing to do |
| RV-72 | OK; its note is S1-12 (FLAG) |

## Breaking changes
| Change | Migration |
|---|---|
| A remote-search select (`SearchResultsUsing`) only accepts keys among its empty-search results, keys `OptionLabelFromValue` finds, or keys `ValidateKey` accepts; the default label lookup that accepted every key is gone (`OptionLabelFromValueCallback` is nil unless set). | Add `OptionLabelFromValue` that looks the key up (returning an error for keys the user may not pick), or `ValidateKey`. |
| A widget hidden with `SetHidden`/`SetHiddenFn` now refuses its routes with 403 for the requests it is hidden from. | None unless something called a hidden widget's routes on purpose; use `CanAccess` or a visible widget for that. |
| An upload field's `FileRules` now apply: an upload that breaks them is refused (400). | Check the rules on existing upload fields and drop any that were never meant to refuse. |
| A page's own route now runs its middleware and access checks first listed first, as the routes beneath it already did. | Reverse the list if a page relied on the old order on its own route. |
| A value that does not fit its field's Go type is now a field validation failure (422, `validation.invalid_value`), not an error from the action/live lifecycle; a typed state hook's parse failure no longer fails the request. `FieldStateTypeConverter` errors are now `*fieldUtil.StateParseError`. | Read the field's error instead of the request error; use `errors.As` (or `errors.Unwrap`) where code compared the converter's error directly. |
| An edit form saves into the ID of the record it loaded (or `FillModel` returned) instead of the route ID parsed again; `core.SetID` tries `encoding.TextUnmarshaler` before its built-in kinds. | None for route-loaded records; a custom `FillModel` must return the record the form edits. |
| A read-only switch renders its checkbox `disabled`, with its value in the hidden input. | None; CSS or scripts that expected an enabled read-only checkbox should use `[readonly]`, which it keeps. |
| Upload size, type, extension and name limits judge only the new upload; `rules.FileRule` has `PerFile`, which the built-in per-file rules set. | A custom per-file `FileRule` should set `PerFile: true`; without it, it sees the field's stored files plus the new one, as before. |
| A native select starts with an empty option (labelled with its placeholder) when it is optional or its value is not an option; `bfield.ISelectNativeBlock` gains `HasOption`, `ShowsEmptyOption` and `GetPlaceholder`. | Custom implementations of the interface embed `bfield.SelectNativeBlock`. Set `Required()` on a select that must not be cleared. |
| An edited textarea value is stored with LF line breaks (browsers post CRLF in the multipart body). | None unless code expects CRLF in stored values; code reading `r.FormValue` itself still gets CRLF. |
| Upload fields run their `Required`, `Rules` and `ValidateFn`, and `StorageMaxFileCount` is also checked on the saved value. | Check the rules on existing upload fields; a record holding more files than its limit fails validation until files are removed. |
| `FileUploadConcrete.Validate` takes the draft owner: `Validate(ctx, files, owner)`; temporary limits apply per draft. | Pass the draft ID (`State.Identity().DraftID`) if you call it yourself. |
| Upload fields have no default storage directory size limit (was 100 MB per path); a size or count limit of 0 is off. | Set `StorageMaxDirSize(n)` to keep a per-path quota. |
| A range's and a number input's step is counted from their minimum (new `rules.StepFrom`, message key `validation.step_from`); a number input's decimals rule allows the minimum's decimals. | None for forms whose minimum is a multiple of the step; others now accept the values the browser offers. |
| Removing a stored file in the uploader no longer deletes it; it is deleted after a completed action if the record no longer references it. | None; an action that stores through its own code keeps the file (S1-7). |
| A refused repeater change answers "That change could not be applied." (`errors.form_state.change_refused`), and form state failures are written in the request's language. | Tests or scripts matching the English reload message for refused changes should match the new key's text. |
| `MaxFilenameLength` counts characters; the local driver shortens stored names past 255 bytes; a refused upload answers the limit's message. | None. |
| A hidden custom field or repeater renders nothing, and a hidden wizard step is left out of the step list. | None. |

## INPUT
- S1-4 (RV-36 note 4): a repeater that shows an editable row key field (the row's ID) takes that key from the draft,
  so a user can give a stored row another row's key. Whether that matters depends on how the app saves rows: one that
  upserts rows by key would write over that row, possibly one belonging to another record. Options: (a) pin the stored
  key on rows that came from the record, as FORM-12 pins the record ID (a shown key field becomes read-only on stored
  rows, editable on new ones); (b) leave it to the app and document that a shown row key is user input. Recommendation:
  (a); each row's origin is known since 950b883, and an editable key on a stored row is almost always a mistake. Low
  priority: repeaters rarely show their key.

- FST-11 = FORM-11: a create form on a route without a record parameter that re-renders after saving
  (`RerenderAfterSubmit`/`DisableReloadAfterSubmit`) answers its next request with 400, since `Save` moved the draft to
  the new record while the form still posts to the create route (confirmed over HTTP; the default reload after submit
  is not affected). Options: (a) after a create's save, re-render a fresh create draft (a "create another" form with a
  success notification); (b) continue as the edit form of the created record, which needs a checkpoint the create route
  can open for that record (a checkpoint format change); (c) keep the create identity, so a second submit creates a
  second record. Recommendation: (a) now, since it needs no format change and never duplicates; apps that want to keep
  editing redirect to the edit page from the action. Documented behaviour to pick: "RerenderAfterSubmit keeps the
  submitted form state in the response" reads as (b) for edit forms and says nothing about create forms.

## Decided
- PGS-9 (owner, 2026-09-25): "Hidden means prevent the routes." A hidden widget's routes are refused, evaluated per
  request (`HiddenFn` may depend on the user), with the same response a failed action `Can` check gives (403,
  `errors.forbidden`). No reason found to prefer 404: the page itself is open to the user, so the widget's existence is
  no secret worth hiding behind a 404. Implemented in e213fd2.
- SC-10 (owner, 2026-09-28): option (b). No default upload directory size limit; apps opt in with
  `StorageMaxDirSize`, documented as a per-path quota. Implemented in 8054ccd.
- RV-48 (a) (owner, 2026-09-28): keep the strict behaviour. A stored select value that is no longer an enabled option
  fails validation until the user changes it, as Filament's Select does. No code change (c8966b6 already behaves so);
  the custom select's silent drop is S1-9.

## Left to do
- Nothing open in the scope or review.md at f95363d; the FLAG and INPUT items above are for later sections or the owner.
- Since f7586cf, S1-3's stale item ID after a save answers "That change could not be applied." (the page drops the
  change and keeps working) instead of the reload message; the stable-ID fix it sketches is still open.
- The e2e suite was not run (no browser in this container); SC-4, SC-5, SC-6 and SC-7 change markup and FilePond
  options and are covered by render and JS unit tests only. The JS bundle needs `npm run build` for SC-6.

## Checks run
- `TZ=UTC go test -count=1 -p 2 ./core/form/...` after each form fix: ok.
- `TZ=UTC go test -count=1 -p 1 ./core/field/... ./core/blocks/... ./core/table/... ./core/form/...` after FLD-7 and SC-1: ok.
- `TZ=UTC go test -count=1 -p 1 ./core/page/... ./core/widget/... ./core/panel/... ./core/resource/...` after PGS-9 and RV-9: ok.
- `TZ=UTC go test -count=1 -p 1 ./core/form/` (under the shared lock) after RV-1, SC-3, SC-2, c9dafe6 and FLD-10: ok.
- `go test ./view/root/page/ ./network/middleware/ ./bootstrap/...` after PGS-10: ok.
- At 96c8e89: `go build ./...`, `go vet ./core/... ./view/... ./i18n/...` and `TZ=UTC go test -count=1 -p 1 ./core ./core/formstate/... ./core/field/... ./i18n/... ./core/page/... ./core/widget/... ./core/table/... ./view/root/page/`: ok.
- At f95363d: `go build ./...` and `go vet ./...`: ok; `TZ=UTC go test -count=1 -p 2` on every package except core/form and
  test/e2e: ok (77 packages with tests); `./core/form/...` under the shared lock with `TZ=UTC` and `TZ=America/Toronto`:
  ok; `node --test test/js/*.test.js`: 370 passed.
