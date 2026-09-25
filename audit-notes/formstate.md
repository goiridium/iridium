# Form state audit notes (round 1)

## Files read
| File | Status | Note |
|---|---|---|
| core/formstate/checkpoint.go | Full | |
| core/formstate/checkpoint_payload.go | Full | |
| core/formstate/json.go | Full | |
| core/formstate/limits.go | Full | |
| core/formstate/state.go | Full | |
| core/formstate/submission_values.go | Full | |
| core/formstate/submission_meta.go | Full | Already Full in the ledger; re-read for the command rules. |
| core/context/ctxForm/field.go | Full | |
| core/context/ctxForm/form_submit.go | Full | |
| core/context/ctxForm/select_search.go | Full | |
| core/types/value.go | Full | |
| static/js/components/form_state.js | Full | |
| static/js/components/form.js | Full | |
| static/js/utils/live_request.js | Full | |
| static/js/utils/field_values.js | Full | |
| static/js/utils/htmx_config.js | Full | Read for the e2e assignment (FST-2). |
| static/js/utils/htmx_alpine.js | Full | Read for the e2e assignment. |
| static/js/components/layouts/repeater.js | Full | Command producer for the queue. |
| view/core/field/layout/repeater.templ, repeater_card.templ | Partial | Card and trigger markup only (FST-2, FST-3). |
| core/form/form_state_transport.go | Partial | Checkpoint open/seal, `prepareStatefulSubmission`, structural policy and command application (callers of my area; not audited). |

## Findings
| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| FST-1 | **P1** | formstate/state.go `collectionIndexInPath` | **Data loss.** Structural commands move a repeater's rows by rewriting the row index in data paths, and the match accepted the collection path anywhere after a dot. With two repeaters `Items` and `Archive.Items` on one form, removing the first `Items` row also deleted the first `Archive.Items` row's values and shifted the rest down; saving stored `Archive.Items` as `[archived b, ""]`. Duplicate, reorder and the touched-path rebase had the same mix-up. Keys and collection paths are both full data paths (nested repeaters are rejected at boot), so a row now matches only when the key starts with `path[`. | FIXED e845d86 |
| FST-2 | **P1** | static/js/utils/htmx_config.js (htmx 4 morph + Alpine `@` attributes) | Lead's e2e assignment: `repeater.spec.ts:157`, `:54` and `live_latency.spec.ts:255` failed on the container's Chromium. Root cause (not a flaky test, not a server bug): htmx 4's morph copies every changed attribute with `setAttribute`, and browsers without relaxed DOM name validation reject Alpine shorthand names there (`setAttribute('@click', …)` → `InvalidCharacterError`; probed in the container's Chromium 141.0.7390.37, rev 1194; the project's pinned Playwright Chromium 147 accepts it, which is why the suite passes on the owner's machine). Removing the first card morphs it into the next card, whose remove button has a different `@click`; the morph threw halfway (`htmx:error`, "Request failed" toast), leaving `[item-b, item-b, item-c]` on screen although the server had removed item-a. Any user on such a browser (older Chrome/Edge, and whichever Firefox/Safari versions lack the relaxed names) could not remove rows reliably, and later edits landed on the wrong rows. Any morph that changes a dynamic `@click` fails the same way (other templates have them: paginator, table column menu, wizard). Fix: an htmx extension (`htmx_before_morph_node`) copies attributes the browser cannot set as imported `Attr` nodes before htmx compares them (importing does not re-validate the name). All three specs pass, as do the full `repeater.spec.ts` and `live_latency.spec.ts` (18/18), with a local build. | FIXED 17ca55a |
| FST-3 | P2 | static/js/components/form_state.js `finishAccepted`, `transferTo` | **Lost structural commands.** A request claims (removes) its commands from the queue at dispatch. When the server accepted it, the coordinator removed the same commands from the queue again, so an identical command queued while the request was in flight was dropped: clicking "Add item" twice while the first add was in flight added one row; duplicating the same row twice made one copy. The outcome depended on network latency. After a claimed request, only a repeated `remove` of the same row or the same `reorder` (which could no longer apply) is dropped; a repeated `add`/`duplicate` is sent. Unclaimed requests keep the old behaviour (covered by the existing "recreated by a morph" test). | FIXED b49c54c |
| FST-4 | P2 | types/value.go `parseSingleReflect` | **Silent wrong value.** `types.Parse` parsed every integer as 64 bits and converted it to the target type, wrapping out-of-range values: 300 as an `int8` became 44 (also `uint8` 256 → 0, `float32` 1e39 → +Inf). Typed field hooks (`MutateStateBeforeValidate`, `AfterStateUpdated`, `FormatStateUsing`, `MutateStateBeforeFill`) and typed `Get` read state through `Parse`, so an `Input[int8]` with such a hook saved 300 as 44 with a 200. Parsing now uses the target's bit size, so the value is an error. | FIXED 5fc59d9 |
| FST-5 | P3 | formstate/checkpoint.go `Failure` (FM19) | Every form-state failure reached the browser as English text in all locales (`writeFormError` writes `failure.Error()`), and a refused structural command could only say "This form can no longer be continued. Reload it to continue." although the client drops it and the form keeps working (FM16). Added `FailureRefused` ("That change could not be applied.", 400, unwraps to new `ErrRefused`), `Failure.Kind()`, and `Failure.TranslationKey()` with `errors.form_state.*` keys in all nine locales. The server answer is produced in `core/form`, which still has to use them (see Out of area); until then the visible text is unchanged. | FIXED 4085ef7 (formstate + translations; core/form wiring pending) |
| FST-6 | P3 | ctxForm/field.go `Get`/`GetArr`/`Set`/`SetArr` | A `Field` context built outside the lifecycle (e.g. an app unit-testing a callback) has nil `GetFn`/`SetFn`, so `Get`/`Set` panic with a nil function call, while `Fail` and `Halt` are documented as safe there. Fix sketch: return an error ("field context is not attached to a form lifecycle") when the function is nil. | FLAG |
| FST-7 | P3 | formstate/state.go `Initialize` | `Initialize` writes into `s.values` without the nil-map guard `Set`/`Touch` have, so on a zero `formstate.State{}` (not created with `New`) it panics. Every internal caller uses `New`/`NewWithIdentity`. Fix sketch: the same `if s.values == nil` guard. | FLAG |
| FST-11 | P1? | ctxForm/form_submit.go `Save` → formstate `TransitionRecord`; core/form binding | **Seen in a scratch HTTP probe, not fixed.** A create form on a route without `{id}` (non-modal, so it re-renders after save): the first submit saves (200) and `Save` moves the draft to the new record ID, so the re-rendered checkpoint is bound to `RecordID=1`. The next live or submit request on the same create route binds `RecordID=""` (`r.PathValue`), the identity no longer matches, and the server answers 400 "This form can no longer be continued. Reload it to continue." The user cannot continue editing (or save again) without reloading. Check: whether a re-rendered create form is meant to switch to the record's edit route (action/live slugs from `ctx.TargetID`) or to stay a create form with a fresh draft; then either re-render with record-bound routes or keep the create identity. Owned by core/form. | FLAG |
| FST-12 | P2? | ctxForm/form_submit.go `Save` | **Not confirmed (test written, not run before the stop).** For a model without an ID field and a driver that accepts it (GORM table without a primary key, an append-only custom driver), `Save` creates the record, then `TransitionRecord("")` fails ("record identity cannot be empty"), so the user gets an error for a record that was stored and a retry stores it twice. Check with a custom `IDriver` whose `Create` appends and returns the models; fix sketch: skip the record transition (and the ID state write) when `core.GetID` of the saved model is empty. | FLAG |
| FST-8 | — | formstate/checkpoint.go (security review) | Checked, no change: XChaCha20-Poly1305 with a fresh 24-byte random nonce per seal (no reuse risk), key derived with HKDF-SHA256 and a versioned info string (separate from the session-cookie use of the same secret), ≤ 2 read-only rotation keys, key ID ≤ 64 bytes; the header (magic, version, key ID, operation, FEID, nonce) and a length-prefixed binding (form, route family, panel, tenant, user, session, operation, record, FEID, draft) are the AEAD's associated data, so a token from another form, record, user or session fails to open (400, same message, no oracle). Expiry (8 h sliding, 24 h absolute), a 2-minute future-issuance skew, 1 MiB token / 768 KiB plaintext caps and per-section count/length limits are checked before allocation; decoding rejects trailing bytes, duplicates and unknown kinds. Tampering always ends in a `Failure` (4xx), never a panic (fuzzed in phase 1, re-read here). Replaying an older checkpoint within the same session, user and record is possible by design (stateless); every request re-runs the server-side policy, so it grants nothing. | ACCEPTED |
| FST-9 | — | formstate/checkpoint_payload.go `sortStrings` | Insertion sort over up to `MaxFields` (2000) paths per seal: quadratic, but bounded by the form's own field count (the browser cannot add state paths), about a million string compares at the limit. | ACCEPTED |
| FST-10 | — | static/js/utils/live_request.js, field_values.js, form.js | Checked the lock policy (config/before/finally pairing, release after morph via `refreshRoots`), the unsaved-changes baseline (kept on the form node across Alpine re-init, cleared by `iridium:form-saved` only when the accepted checkpoint is clean) and listener teardown in `destroy()`. No finding. | ACCEPTED |

## Regression verification
| ID | Test | Old-code failure (observed by reverting only the fix) |
|---|---|---|
| FST-1 | core/form `TestRemovingARepeaterRowLeavesASameNamedNestedRepeaterAlone` (HTTP action route) | `removing an Items row changed Archive.Items: [{Note:archived b} {Note:}]` |
| FST-2 | test/js `morphing an Alpine shorthand attribute does not abort the swap`; e2e `repeater.spec.ts:157`, `:54`, `live_latency.spec.ts:255` | JS: `'@click' is not a valid attribute name.`; e2e (committed bundle, Chromium 141): cards `[item-b, item-b, item-c]`, `htmx:error ... '@click' is not a valid attribute name` |
| FST-3 | test/js `a structural command repeated during a request is still sent` | queue `undefined`, expected `[add, duplicate]` |
| FST-4 | core/form `TestTypedStateHookRefusesAValueOutsideItsType` (HTTP action route); core/types `TestParse_RejectsValuesOutsideTheTargetType` | `an out-of-range int8 was saved as 44 (status 200)`; types: `An error is expected but got nil` ×4 |
| FST-5 | core/formstate `TestRefusedChangeIsADistinctFailure`, `TestEveryFailureMessageIsTranslatedInEveryLocale` | Without the change the tests do not compile (`FailureRefused`, `Kind`, `TranslationKey` undefined); with only the translations reverted: `English catalogue "errors.form_state.invalid" = ""`, `es has no "errors.form_state.invalid"`, … |

## Breaking changes
| Change | Migration (one line) |
|---|---|

(None. FST-5 only adds `FailureRefused`, `ErrRefused`, `Failure.Kind` and `Failure.TranslationKey`.)

## INPUT (owner decisions)
None.

## Out of area
- core/form/form_state_transport.go `validateCurrentStructuralPolicy`, `applyStructuralCommands` — a structural command the form refuses (unknown/removed item, capability off, count limit, repeater hidden or disabled) answers `formstate.NewFailure(formstate.FailureInvalid)` → "Reload it to continue" (FM19) — return `formstate.NewFailure(formstate.FailureRefused)` for these refusals (keep `FailureInvalid` for a command whose path is not a repeater or whose shape is malformed, which only a forged request sends).
- core/form/form_net.go `writeFormError` — writes `failure.Error()` (English) for every locale — use `i18n.Error(r.Context(), w, failure.TranslationKey(), failure.HTTPStatus())`; `core/form/file_net.go` goes through the same function.
- core/field/fieldUtil/typed.go `FieldStateTypeConverter` + core/form lifecycle — a typed hook whose input does not parse (now including an out-of-range number, FST-4; before, e.g. "abc" in an `Input[int]` with a typed hook) fails the whole request with a 500 "Something went wrong" (`form action resolve failed: failed to parse state: ...`) — report it as a validation message on the field (422) instead.
- view templ files with dynamic Alpine shorthand attributes (`repeater_card.templ` `@click`, `paginator.templ` `@click`, `table.templ` `@click`/`@keydown`/`@dblclick`, `wizard.templ` `@click`) — covered at runtime by FST-2; no change needed, but new templates should not rely on `setAttribute` accepting `@` names.

## Left to do
- FST-11 (create form re-render then continue → 400) and FST-12 (ID-less model `Save`): confirm with HTTP tests and fix (FST-11 is core/form's; FST-12 is in ctxForm).
- FM19 wiring in core/form (see Out of area): refused commands → `FailureRefused`, `writeFormError` → translation key. Then the e2e checks for `/can no longer be continued/` stay valid and a refused remove shows "That change could not be applied."
- FST-6 / FST-7 (P3 nil guards) if wanted.
- Not re-run after the stop: the full `go test` of core/form (only targeted tests ran) and the full e2e suite. The e2e bundle must be rebuilt (`npm run build`) for FST-2/FST-3 to reach the browser; the lead rebuilds after merging.
- Not looked at in depth: whether an `htmx:after:swap`/`htmx:finally:request` fired on a source element that the morph detached can leave the coordinator's `active` request set (htmx 4 triggers them on `ctx.sourceElement`; a detached element does not bubble to `document.body`, where the coordinator listens). Would only happen when a live field's own response removes that field.

## Checks run
- `go test -p 2 ./core/formstate/... ./core/context/... ./core/types/... ./i18n/...` — ok
- `go test -p 1 -gcflags=-c=1 ./core/form/` (targeted: repeater, structural, the two new tests) — ok
- `go build ./...`, `go vet ./...` — ok (after the stop)
- `npm run test:js` — ok
- e2e (Chromium 141, local `npm run build:js`, assets restored afterwards): `repeater.spec.ts` + `live_latency.spec.ts` — 18 passed
