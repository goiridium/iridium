# Iridium-core Hardening Audit

Branch: `audit/hardening` (worktree `.worktrees/iridium-core-audit-hardening`, based on `main` @ 962ee879).
Dirty changes on `main` were intentionally **not** included.

Goal: harden iridium-core ahead of its first production deployments (phase 1). Phase 2 audits all of Iridium to
the same bar — see [Continuing the audit](#continuing-the-audit).

Phase 1 scope: panics, missing guards, obvious edge cases and broken behaviour on the most-used paths.
Out of scope: new features, architecture/refactors, security (known gaps are tracked elsewhere).

Phase 1 priority: slice driver, tables (filters/sort/pagination/actions/inline columns), forms + formstate,
pages/panels, actions, notifications, SSE. The GORM driver and less-used features got a lighter pass.

Legend — Status: `FIXED` (commit on this branch) · `INPUT` (needs owner decision, skipped) ·
`FLAG` (noted, not changed) · `OPEN` (not yet handled) · `ACCEPTED` (owner reviewed and accepted)
Severity: `P0` crash reachable from normal use · `P1` wrong behaviour likely in prod · `P2` edge case / robustness · `P3` hygiene

Every `FIXED` finding has a regression test that fails on `main` and passes on this branch.

---

## Executive summary

All changes are on `audit/hardening` (`git log 962ee879..audit/hardening`). Fixes are narrow: no architecture changes, and the only API addition is `driver.ErrNotFound`. Every `FIXED` row has a
regression test that was confirmed to fail on `main` @ 962ee879 and pass here (see Verification).

Most important, in order:

1. **F1 — process crash (P0).** A table filter configured with static `Attributes(...)` shared one map across
   requests and wrote into it while rendering → Go's fatal `concurrent map writes` on concurrent first renders.
   A fatal map error is not a panic: `RecoveryMiddleware` cannot catch it and the whole server exits.
2. **FM6 — process crash (P0), same class as F1, found by the cross-cutting sweep.** Every form field starts
   with one shared attribute map, and `Broadcast()` wrote into it on every render: two concurrent renders of a
   broadcasting field → fatal `concurrent map writes`.
3. **FM10 / FM11 / FM12 — repeaters deleted rows on save (P1, data loss).** Found in the layouts section. Saving
   any change to a record deleted repeater rows when (a) a row's values were all empty — it and every row after
   it (a list of comments with one blank entry lost the rest on the next save), (b) there were more than `MaxCount` rows (default 100), or (c) the repeater was disabled, hidden or had
   read-only fields — the whole list was saved empty.
4. **D1 — sort panic (P0).** Sorting a nested column through a pointer (`Owner.Rank`) panicked as soon as one
   row had a nil relation — recovered as a 500, but the table could not render with that sort (and a persisted
   sort would bring it back on every visit).
5. **T1 — "no records" on a page that no longer exists (P1).** After a bulk delete / live refresh shrank the
   data, or a stale page came back from URL/localStorage, the table showed empty with Prev appearing stuck.
6. **T2 / T3 / T4 — table actions (P1/P2).** Actions attached before `Driver`/`DriverFn` had no driver; a row
   removed between render and click produced an assert panic (500) instead of a 404 whenever `AppEnv` is not
   production; bulk selections with a vanished row returned 500 (they now run on the rows that still exist and
   warn about the rest).
7. **D3 — pointer columns (P1).** `*int` / `any` columns were filtered, searched and sorted by memory address.
8. **S1 — the UI library ended the host process (P1).** `Serve` called `os.Exit` when it could not bind (for
   example the network interface not up yet at boot), skipping the host's recovery and cleanup. It now returns
   an error (see S1 for the migration).
9. **D7 — slice driver gave every new row ID 0 (P1).** Plain models with an integer `ID` never got IDs assigned,
   so all created rows shared ID 0. Affects any iridium app creating records through the slice driver.

10. **PG3 / PG4 — page widgets (P2).** A widget whose content failed to resolve (e.g. a form widget whose store
   is down) crashed any page with a widget grid (500), and `SetHidden`/`SetHiddenFn` on widgets did nothing.
11. **FM7 — tabs (P2).** Hidden tabs still showed their tab button; an unknown default tab panicked.
12. **T5 — numeric columns (P2).** In Arabic, a numeric cell showed a different number (`1234567.50` →
    `١٬٢٣٤٬٥٦٧١٫٥50`).
13. **FM13 / FM15 — stuck forms (P2).** A repeater card's remove button at `MinCount` (or duplicate at
    `MaxCount`) sent a command the server rejects, and the client re-sends a rejected command with every later
    request, so the form failed until reloaded; a wizard hid validation errors on earlier steps.

Decisions: Q1 and Q2 were delegated and are implemented (see Decisions). Q3 is a deployment note: an app running
with any `AppEnv` other than `"production"` keeps internal asserts on, so every remaining `logger.Assert` panics
at runtime (turned into a 500 by `RecoveryMiddleware` on request paths).

What was *not* found: no panics or 5xx from malformed form submissions, forged repeater commands, or ~3.3M
fuzzed state/meta payloads; request parsing (pagination/sort/filter/search) is already bounded; the race
detector is clean.

---

## Progress log

- [x] Worktree created, baseline `go build` / `go vet` / `go test ./...` — all clean (run with `GOWORK=off`)
- [x] Mapped the most-used paths (slice driver, tables, forms) to prioritise phase 1
- [x] `core/driver` + `core/driver/slicedriver`
- [x] `network/request` + `network/helpers` (table/form request parsing) — no findings; bounds/clamps already in place
- [x] `core/table` (resolvers, pagination, state, rows, infinite scroll)
- [x] `core/table/filter`
- [x] `core/table/column` + `components` — no findings beyond T/F rows
- [x] `core/table/action`, `core/action/actions`
- [x] `core/table/column` inline select column (`HandleInlineUpdate`) — no findings
- [x] `core/form` — HTTP-level probes of fill/action/live routes with malformed values and forged repeater commands; no panics, no 5xx on fill/action
- [x] `core/formstate` — added fuzz targets (checkpoint payload/header decoders, submission meta, submitted values); ~3.3M execs, no crashes
- [x] `core/field` common components (Input, Switch, Select, Time, TextArea, Color, Range, Repeater incl. `FixedCount` over Go arrays) — covered by the probes above
- [x] `core/field` remaining layouts (tabs, wizard) — light pass; step/tab selection is client-side, no server index handling
- [x] `core/routes` — reviewed; `core/page`, `core/page/panel`, `core/panel` — light pass (record lookups, page resolvers, `CanAccess`, persisted-notification handlers); `core/resource` not reviewed
- [x] `core/notification/slicestore` + panel notification handlers — NT1
- [x] `network/sse` — non-blocking dispatch, self-restarting broker; no findings
- [x] `network/middleware` — recovery, auth, compression reviewed (MW1); csrf/cors/spa/error_pages skimmed; `network/wrapper` not reviewed (thin)
- [x] `core/widget` (stats, table, chart) — light pass, no findings (table widget with failing driver → N1)
- [x] `core/collections` (OrderedMap, CowMap), `core/tools` (FastToString → D2, contrast), `core/context` (User, Reload) — partial; `core/types` not reviewed
- [x] `core/files` — light; only the shared upload handler (`core/form/file_net.go`) was reviewed in depth
- [x] `core/rules` — numeric rules (FM4); regex rules compile with error handling
- [x] `bootstrap` registry (`Must*` fallbacks, lazy resolver registration → R1), gates (G1), `config` (asserts / cookie defaults → Q3) — partial
- [x] `core/driver/gormdriver` — light pass (query building, identifier checks); no findings
- [x] `go test -race ./...` — clean (see Verification)

- [x] `core/iridium` (server lifecycle: startup, bind, timeouts, graceful shutdown) — S1–S5
- [x] `core/layout` (menu, navigation) — read in full; L1–L3
- [x] `core/asset` — read in full; A1–A4
- [x] Per-file coverage ledger: [AUDIT_COVERAGE.md](AUDIT_COVERAGE.md) (`python3 scripts/audit_coverage.py`)
- [x] 2026-09-25: full `go test -race ./...` re-run at 32ab9471 — clean (79 packages)
- [x] 2026-09-25: cross-cutting sweeps X1–X18 (X19 added later) — every pattern behind an earlier finding searched across all
  non-test Go (and templ where relevant); see [Cross-cutting sweeps](#cross-cutting-sweeps). New: FM6 (P0), FM7,
  FM8, T5, T6, PG3, PG4, R2, D8 fixed; PG5, WG1, LG1, FM9 flagged
- [x] 2026-09-25: `core/field/layout` (repeater, tabs, wizard, card, fieldset, grid) and their views/JS read in
  full, with the repeater's save path in `core/form` (`currentFormModel`) and the client command queue
  (`form_state.js` failure handling). FM10–FM16 fixed (FM16 decided by the owner); FM17–FM19 flagged

Not reviewed: see [AUDIT_COVERAGE.md](AUDIT_COVERAGE.md) for the file-level list. Largest unread areas: `core/field/components` (field resolvers; generated builders excluded), `core/form` lifecycle internals, `core/formstate/state.go`, `core/blocks`, `core/page/panel`, `core/table/column/components`, `bootstrap/views`, `i18n`, templ views
(grepped for unguarded indexing only; layout views read), JavaScript other than the table pagination handler, the layout components and the form-state command queue.

---

## Findings

### Drivers (`core/driver`, `core/driver/slicedriver`)

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| D1 | P0 | slicedriver/driver.go `compareReflectValues` | Sorting a declared nested column through a pointer (e.g. `Owner.Rank`) panicked with `reflect.Value.Int on string Value` whenever one row had a nil relation: the missing side was compared as `""` against an int. Mixed kinds now fall back to string compare (missing sorts as empty, i.e. first ascending). | FIXED 0a764c3b |
| D2 | P2 | slicedriver/driver.go `getFieldIndices`, tools/strings.go `FastToString` | A column/filter key naming an unexported field (or a path through one) panicked in `reflect.Value.Interface`. Unexported non-embedded fields are now not queryable; `FastToString` returns `""` for invalid / non-interfaceable values. | FIXED 0a764c3b |
| D3 | P1 | slicedriver/driver.go `safeFieldByIndex` | `*int` / `any` columns were stringified with `%v` → filtered, searched, and sorted by **pointer address**. The field itself is now dereferenced (struct pointers kept so pointer-receiver `String()` still applies); a nil value is empty and never matches a filter. | FIXED 0a764c3b |
| D4 | P2 | slicedriver/driver.go `Create` | Create with an explicit ID that already exists appended a duplicate row (GORM rejects it with a unique-key error); FindByID/Update then hit the first match and Delete removed both. Create now rejects an ID that exists or repeats within the call, before changing the store. | FIXED f4b290ec |
| D7 | **P1** | slicedriver/driver.go `Create`/`Upsert`; core/interfaces.go | A plain model with an integer ID (no `GetID`/`SetID` methods) reports a zero ID as `"0"`, which Create treated as an explicit ID: **every created row got ID 0**, so selections, updates and deletes hit the wrong row. The shared driver suite missed it because its `TestModel` implements `GetID()` returning `""` for zero. Zero integer IDs are now "not yet assigned", as in GORM (`core.HasNumericID`). | FIXED f4b290ec |
| D5 | P3 | slicedriver/driver.go `nextID` | `uint(n)+1` wraps to 0 if an ID of `MaxUint64` is stored. Unreachable in practice. | ACCEPTED (no change) |
| D8 | P3 | core/interfaces.go `GetID` / `SetID` | A model whose ID is promoted through an embedded **pointer** (`type M struct{ *Base }`) panicked in `FieldByIndex` while the pointer was nil (`reflect: indirection through nil pointer to embedded struct`). `GetID` runs for every table row, so one such row broke the table. `GetID` now returns `""` and `SetID` an error. (Sweep X7.) | FIXED a5b10c6d |
| D6 | P3 | slicedriver/driver.go `applyPagination` / gormdriver | `Limit <= 0` is treated as 1 (not "all") in both drivers. Consistent; now documented on `driver.Query`. | DOCUMENTED f4b290ec |

### Tables (`core/table`)

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| T1 | P1 | table_resolvers.go list resolver; paginator.templ; table.js `handlePaginationKeydown` | A paginated table on a page that no longer exists (rows removed by a bulk delete or a live refresh, or a stale page restored from the URL / localStorage) rendered **"no records"** while the footer showed the clamped last page; Prev then went to `page - 1` of the stale client page, so it looked stuck. The server now re-queries the last page with rows (not infinite tables — an empty page past the end is their end-of-data signal), and prev/next buttons and the arrow-key shortcut go to absolute rendered pages. | FIXED d350f7d2 |
| T2 | P1 | table_definition.go `actionModelDriver` | Row / bulk / header / grouped / click actions copied the table driver **when attached**. `NewTable(nil).RowActions(...).DriverFn(...)` (or `.Driver(...)` after actions) left every action with a nil driver → "row action requires a driver" (assert panic in development). The action driver now reads the table driver at request time. | FIXED f0ccf82b |
| T3 | P1 | action_resolvers.go, row_grouped_actions_resolvers.go | Record lookup failures in row / menu / click / header-record actions were `logger.Assert`, which **panics whenever `AppEnv` isn't production**. A row removed between render and click (another user, live refresh, auto-remove) gave a 500 + stack trace instead of 404. Now a debug log + the existing 404. | FIXED f0ccf82b |
| T4 | P2 | action_resolvers.go bulk factory; slicedriver / gormdriver `FindByID` | A bulk selection containing a row that no longer exists failed the whole action (**500** on `main`). **Decided (Q1):** rows the driver reports as missing — deleted, auto-removed, or moved out of the table's scope (e.g. a row that no longer matches the table's filter scope) — are skipped; the action runs on the rest and the user gets a warning toast ("Some selected rows were skipped" / "No longer available: N. The action ran on the rest of the selection.", translated in all 9 locales). If every selected row is gone → 404 and the callback does not run. Any other lookup error still fails the whole action. Both built-in drivers now wrap the new `driver.ErrNotFound`, so a missing row can be told apart from a driver failure (asserted in the shared driver suite). Custom drivers that don't wrap it keep the conservative whole-action failure. The toast is sent as an `HX-Trigger` `notify` event (checked in the response header; htmx 4 dispatches it on `document` if the bulk button was swapped out) — not clicked through in a browser. | FIXED f0ccf82b, aefab00f |

| T5 | P2 | column/components/text_column_instance.go `formatNumber` | Numeric text columns found the decimal separator by trimming `"1"` and `"5"` off a localised `1.5`, which only works for Latin digits. In **Arabic** (one of the 9 shipped locales) `1234567.50` rendered as `١٬٢٣٤٬٥٦٧١٫٥50` — the localised "1.5" spliced in, reading as a different number. The separator is now whatever sits between the digits, and the fraction uses the locale's digits. The test checks that every shipped locale reads back as the same number. | FIXED cce1da00 |
| T6 | P3 | action_resolvers.go, row_grouped_actions_resolvers.go, bootstrap/registry.go `RegisterAction` | After T3 removed the assert, every failed action record lookup was logged at **debug** — including real driver failures (a database outage looked like stale rows) — while the action handler logged every context-factory error, a routine stale row included, as an **error** without its cause (`RecordLookupError` keeps the driver error out of its public message). Stale rows are now debug, other lookup errors are logged as errors with the driver's cause (`core/internal/recordlookup`), and the handler logs 4xx rejections as warnings. The response is unchanged (404 for any lookup failure). (Sweep X9.) | FIXED 0d51f359 |

### Table filters (`core/table/filter`)

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| F1 | **P0** | filter_field_resolvable.go `Resolve`; select/switch/text/time `*_filter_concrete.go` `Component()` | A filter configured with static `Attributes(map)` passed that **same map** to every request's concrete filter, and `Component()` wrote its Alpine bindings (`x-model`, `@change`, `:checked`, `data-table-filter-broadcast`) into it. Concurrent first renders of the same table could hit Go's **fatal `concurrent map writes`** (not recoverable: the process exits). Each request now gets its own copy. | FIXED f11ce5f8 |

### Forms (`core/form`, `core/formstate`, `core/field`)

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| FM1 | P3 | lifecycle.go `RunLiveLifecycleBatch`; form_resolvers.go live route | A live request whose trigger is no longer live (its `LiveFn` now returns false — e.g. it depends on a non-live field the user just changed), or whose changed path no longer exists (a removed repeater item), returned a generic **500**. (Fields that became disabled / read-only were already rejected with a 400 by `validateCurrentSubmissionPolicy`.) **Decided (Q2):** the live route keeps the submitted values, skips that callback and re-renders (200) — no forced reload. The exported `RunLiveLifecycleBatch` keeps its strict contract; only the HTTP live route is tolerant. | FIXED 8efc6466 |
| FM2 | P3 | select_resolvers.go | A select whose `SearchResultsCallback` failed hit `logger.Assert` (panics outside production), taking the whole form down; a callback returning `(nil, nil)` with a selected value nil-dereferenced. The field now renders its current value (labelled via `OptionLabelFromValue`) and the error is logged; the remote-search endpoint returns the error instead of asserting. | FIXED 32ab9471 |
| FM5 | P2 | select_resolvable.go `SearchResultsUsing` | Inverted check `err != nil && pairs != nil`: a callback that failed the usual way (`return nil, err`) had its error swallowed and showed as "no results", never logged. | FIXED 32ab9471 |
| FM4 | P3 | rules/numbers.go, rules/helpers.go | `strconv.ParseFloat` accepts `NaN`/`Inf`. `NumberBetween` accepted `NaN` (every comparison is false), and `Numeric`/`Decimals`/`Step`/`GreaterThan`/`LessThanOrEqual` accepted `NaN`/`±Inf` as numbers. Typed numeric fields were already protected end-to-end (the float/int value codec rejects them → 422, verified), so this only bit string-backed fields or direct rule use. Rules now reject non-finite values. Hex floats (`0x1p4`) are still accepted by `Numeric` — left as-is. | FIXED 32694b6c |
| FM6 | **P0** | field/base_field_resolvers.go | Same class as F1, found by sweep X1. The base field resolver wrote `data-broadcast` into `AttributesMap.Get(ctx)` — the **field's static attribute map**, shared by every request (every field starts with one shared empty map from its constructor; a static `Attributes(map)` is shared too). Any field with `Broadcast()` therefore wrote into shared state on every render, and two concurrent renders are Go's **fatal `concurrent map writes`** (process exit; not recoverable). Each render now copies the attributes. The test checks the configured and default maps are untouched after concurrent renders; on the old code it fails and `-race` reports 13 races. | FIXED b1492830 |
| FM7 | P2 | field/layout/tabs `TabContainerConcrete.GetDefaultTabKey`, tab_container.templ | A tab hidden with `Hidden`/`HiddenFn`/`VisibleFn` still rendered its **tab button** (clicking it showed an empty panel) and could be picked as the default tab. A default tab key matching no tab (a typo, or a `DefaultTabFn` returning a stale key) **asserted and then dereferenced the missing tab**: a panic in development and a nil-pointer panic in production. Hidden tabs now get no button or panel; an unknown or hidden default falls back to the first visible enabled tab (an unknown key is logged as a warning). (Sweep X2.) | FIXED 70104a39 |
| FM8 | P3 | field/components/select_concrete.go `DefaultValue` | After `Options(nil)` (an app passing on a lookup that returned no map) `DefaultValue` asserted and then read the nil map anyway — a nil-pointer panic when internal asserts are off, which is the production setting. It now labels the value with itself. (Sweep X2, "assert then continue".) | FIXED a5b10c6d |
| FM9 | P3 | form/lifecycle.go `createFieldLevelContext` Get/Set | `ctx.Get`/`ctx.Set` with a path that doesn't resolve asserts (panic in development). Right for typos, but a path addressing a repeater row by index (`items/3/name`) resolves only while that row exists, so it can depend on data. Relative paths within a row are unaffected. | FLAG |
| FM10 | **P1** | field/layout/repeater `repeaterStateCount`; form/lifecycle.go `currentFormModel` | **Data loss.** The card count came from the draft's value keys (`len` of the indexes seen), and the first render's draft **leaves out empty values even on edit forms** (`initialValuesToState` keeps only non-empty strings). A row whose values were all empty — or all nil pointers, which the encoder skips — had no key: `[a, "", c, ""]` rendered 2 cards, the next pass kept only those cards' values and rendered 1, and saving any change deleted `""`, `"c"` and `""`. A trailing empty row was also lost at save: the decoder sizes a slice by its highest key. A `FillModel` settings form whose action stores `ctx.FormModel()` turned `[a, "", c]` into `[a]`. Fixed: the first render also counts the model's rows (`fieldUtil.ModelCollectionLen`, resolving `form` tags and embedded structs like the decoder), draft-only counts use the highest index, and `FormModel` pads each repeater slice to its row count. Tests include that settings-form shape. | FIXED 5fe2dc13 |
| FM11 | **P1** | field/layout/repeater `repeaterStateCount` | **Data loss.** `MaxCount` (default **100**) also cut the rows that already existed: a record with 120 rows rendered 100 cards, and saving any change deleted the other 20. The cap now only limits adding (add/duplicate are still rejected at the cap; a warning is logged when data exceeds it). | FIXED 5fe2dc13 |
| FM12 | **P1** | form/lifecycle.go `currentFormModel` | **Data loss.** The saved model is built from the fields the user may change, overlaid on the record — but every repeater's rows are first removed from the record (so a deleted row cannot come back). A **disabled or hidden repeater, or one whose fields are read-only**, contributed no fields, so saving any other change saved that list **empty**. Fields inside a repeater that the user may not change now take their server-owned draft value (loaded from the record, moved with its row by structural commands). | FIXED 5fe2dc13 |
| FM13 | P2 | field/layout/repeater `RepeaterConcrete.SetFields`; repeater_card.templ | Each card rendered its remove button at `MinCount` and its duplicate button at `MaxCount`. The server rejects both (400, "This form can no longer be continued"), and the client re-queues a rejected command onto every later request (FM16), so one click left the form failing until reloaded. The repeater now hides the controls its count would reject. | FIXED cdbdd000 |
| FM14 | P3 | view/core/field/layout/card.templ | Since 4461d3ba the card's initial state came from "collapsible" instead of `StartCollapsed`: every collapsible card started closed and `StartCollapsed()` did nothing. A collapsible card now starts open unless `StartCollapsed`. | FIXED f1697f67 |
| FM15 | P2 | view/core/field/layout/wizard.templ, static/js/components/wizard.js | Submit only shows on a wizard's last step, so a validation error on an earlier step stayed hidden: the submit appeared to do nothing, and the browser's own required-field check could not focus the hidden field. Tabs and cards already listen for `iridium:validation-error-visible`; wizard steps now do too, opening the earliest step with an error. Frontend assets rebuilt. | FIXED 67506337 |
| FM16 | P2 | static/js/components/form_state.js `finishFailure`, `onAfterRequest` | On a failed request the client put its structural commands back in the queue — right for a network failure, but a command the server **refused** (4xx: a row already removed in another tab, a stale limit) then rode along with every later request, which failed again, until the page was reloaded. FM13 closed the normal-use way to get there. **Decided (owner, 2026-09-25):** a refusal (any 4xx except 408/429) drops the request's commands; network errors, 408/429 and 5xx still re-queue them. The user still sees the error toast; its text ("Reload it to continue") is now more pessimistic than needed for this case — see FM19. | FIXED 699936ad |
| FM19 | P3 | formstate `Failure` messages | A refused structural command answers with the generic `FailureInvalid` text "This form can no longer be continued. Reload it to continue.", although after FM16 the form keeps working. Fix sketch: a distinct failure kind/message for refused structural commands ("That change could not be applied."). | FLAG |
| FM17 | P3 | field/layout/wizard `WizardResolvable.Schema` | Non-step children are accepted and then silently left out of the render (`GetSteps` filters them), though `WizardConcrete`'s comment says the resolvable rejects them. `TabContainerResolvable.Schema` panics at boot with a clear message for the same mistake; do the same here. | FLAG |
| FM18 | P3 | field/layout `CardConcrete` / `FieldSetConcrete` `GetGridClasses`, `GetSpanClasses` | Unused (the views use `fieldUtil.BuildGridColsClass`), and they build classes from map iteration order. Dead code; remove. | FLAG |
| FM3 | P3 | form decoder (`go-playground/form`) | Verified: out-of-range / negative / huge indexes into fixed Go arrays (`[2]T`, as behind a `FixedCount(2)` repeater) are ignored or error, never panic. | ACCEPTED (no change) |

### Reviewed, no change needed (regression guards added)

| ID | Area | Note |
|---|---|---|
| N1 | table page / table widget with a failing driver | A `DriverFn` error (e.g. rejecting a bad route parameter) yields a nil `TableInstance`; the view registry already renders the inline "error rendering this component" instead of panicking. Guarded by `TestTableRenderWithFailingDriverShowsRenderingError`. |
| N3 | form submissions | `TestMalformedFormSubmissionsAreRejectedWithoutServerErrors`: real edit form over HTTP with Input(string/int), Switch, Select (single/multi), Time, TextArea, Color, Range; 14 malformed payloads × fill/action routes → always 4xx, never persisted. |
| N4 | repeater structural commands | `TestRepeaterStructuralCommandsRejectForgedIntent`: forged add/remove/duplicate/reorder commands against a Deletable+Reorderable slice repeater and a `FixedCount(2)` array repeater → 4xx on live/action/fill, nothing persisted; a valid remove still saves. |
| N2 | formstate parsers | Fuzz targets in `core/formstate/fuzz_test.go`; seeds run with `go test`. Run longer with `go test ./core/formstate -run '^$' -fuzz FuzzParseSubmissionMeta`. |

### Server lifecycle (`core/iridium`)

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| S1 | P1 | iridium.go `Serve`, app.go `IridiumApp.Serve` | `Serve` called `os.Exit(1)` when the port was invalid, when no port in the fallback range could be bound, or when the server stopped with an error — a library ending the host process, skipping its recovery and every `defer` (realistic trigger: the service starts before the network interface has the configured host address). First fixed as a panic (1aa6f1fb); **revised** to the idiomatic framework contract (398a7384): `Serve` returns an `error` for failures to start or unexpected stops, and `nil` after a signal-initiated shutdown (even if the drain times out, so `log.Fatal(app.Serve(mux))` does not fail on a normal stop). **Migration:** callers that ignore the result now exit 0 instead of 1 on a startup failure — use `if err := app.Serve(mux); err != nil { log.Fatal(err) }`. Apps that run `Serve` in a goroutine and recover UI failures can `panic(err)` on the returned error to keep that recover path. `docs/assets.md` updated. | FIXED 1aa6f1fb, 398a7384 |
| S2 | P3 | iridium.go `Serve` | The listen address was built with `"%s:%d"`, so an IPv6 `AppHost` (e.g. `::1`) produced `::1:3333`, which never binds. Now `net.JoinHostPort`. | FIXED 1aa6f1fb |
| S3 | P2 | iridium.go `Serve` shutdown | On SIGINT/SIGTERM, `server.Shutdown` waits for active requests, and an open SSE stream never finishes — so any open browser tab makes shutdown wait the full 30 s drain and then log "graceful shutdown failed". Under Docker's default 10 s stop timeout the process is SIGKILLed. Fix sketch: `server.RegisterOnShutdown` to close SSE streams via the broker. | FLAG |
| S4 | P2 | iridium.go `Serve` port fallback | If the configured port is busy, the UI silently binds the next free port (up to +9). Behind a firewall that allows only the configured port, the UI is then unreachable with no error. Failing instead of moving (at least in production) would be a config option — owner decision. | FLAG |
| S5 | P3 | iridium.go `Serve` timeouts | `ReadTimeout: 30s` covers the whole request body, so a large upload over a slow link is cut off. | FLAG |

### Layout (`core/layout/menu`, `core/layout/navigation`)

Read in full. No panics found: nil nav elements and nil/hidden menu actions are guarded, and nav resolvers never return nil.

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| L1 | P3 | nav_bar.go / nav_link_group.go `Sort` | Entries with the same order and name used `sort.Slice` (not stable), so their relative position could change between requests. Now stable with the key as a final tie-breaker. | FIXED 2ac6445c |
| L2 | P3 | nav_link.go / nav_link_group.go | Sidebar URLs are the element's raw slug, so a nav-visible page with route parameters (e.g. `/teams/{team}/members`) renders a literal `{team}` href, and a resource whose first accessible sub-page is a record page (`{id}/edit`) links there. Record pages default to hidden, so it is a developer footgun rather than a common failure. Fix sketch: skip children whose pattern still contains `{` when choosing a resource's link, and resolve or reject patterned slugs for nav-visible pages. | FLAG |
| L3 | P3 | nav_link_group.go `newNavLinkGroupWithConcrete` | The nav tree recursion has no cycle guard; a page listed as its own descendant would overflow the stack (fatal) on first render. Programmer error, caught immediately in development. | FLAG |

### Assets (`core/asset`)

Read in full.

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| A1 | P2 | registry.go `HeadTags` | `RegisterCSSVariables` values were HTML-escaped inside `<style>`, a raw-text element where entities are not decoded: quoted values (font stacks, `url("...")`) and `&` rendered as `&#34;` / `&amp;` and broke the rule. Values are now written verbatim with `<` rewritten as the CSS escape `\3c` (so a value cannot close the element); invalid property names are skipped with a warning. | FIXED 0c4f8ed4 |
| A2 | P3 | registry.go `streamFile` | A file asset registered to a directory answered 200 with an empty body, hiding the mistake. Now 404. | FIXED 2ac6445c |
| A3 | P3 | asset.go `FileAsset.ContentType`/`Header` | Options are mutated after the asset is stored in the registry, without the lock, and read by the handler at request time; calling them after `Serve` starts is a data race. Boot-time API in practice. Fix sketch: copy options into the handler at `RegisterRoutes` time, or lock. | FLAG |
| A4 | P3 | registry.go `streamFile` caching | Outside production every registered asset is `Cache-Control: no-cache`, and `embed.FS` files have a zero modification time, so there is no `Last-Modified`/`ETag` to revalidate against: every full page load re-downloads every registered asset (an app deployed with a non-production `AppEnv` gets this in production too). Fix sketch: send an `ETag` from a content hash computed once per file. | FLAG |

### Other areas (pages, widgets, bootstrap, auth, misc.)

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| G1 | P3 | bootstrap/auth/gate/gates.go typed gates | Typed gates asserted (panic outside production) when the request had no authenticated user; they now deny. Also `DefineSimpleTypedGate` was built on `DefineTypedGate` and asserted "Target not provided" whenever it was checked — as designed — without a target, so simple typed gates were unusable in development; it no longer requires a target. Type mismatches still assert (configuration errors). First tests for the package. | FIXED 32ab9471 |
| R1 | P3 | 18× `dynamic_resolvers.go` `register*Once` | Lazy resolver registration marks a type as registered *before* registering it. A second request racing the very first use of a type can resolve before registration finishes and get a one-off rendering error. Not changed: the obvious `sync.Once` conversion deadlocks any registration that re-enters itself. Only matters if resolvables are first constructed during requests (apps usually build them at boot). | FLAG |
| NT1 | P3 | notification/slicestore `List` | Returns the shared record pointers; rendering reads `ReadAt` after the lock is released while `MarkRead` may write it. A word-sized pointer, so no torn reads, but the race detector would flag it. | FLAG |
| SSE1 | P3 | network/sse Notifier buffer (10) / client buffer (20) | Bursts beyond the buffers drop events (logged as a warning). Debounced table refreshes rarely hit it; the exposure is edge-triggered events (sent only on change) — a dropped one leaves the UI stale until the next change. | FLAG |
| MW1 | P3 | network/middleware/compression.go | If a handler panics after >512 bytes were written, the gzip stream has started and `RecoveryMiddleware` then writes its plain-text error into the same response → garbled output. Only on a panic path. | FLAG |
| P1 | P3 | page/panel/panel_form_record_page.go `CanAccess` | A missing record (or a failed driver) was answered with `http.Redirect(..., 500)`; now the normal 404 / mapped status, and the log call has its format verb. The denial response is the project-wide `Redirect(403)` convention — see PG1. | FIXED 32ab9471 |
| PG1 | P3 | page/panel `CanAccess` (all six page types) | A denied request is answered with `http.Redirect(w, r, "/", http.StatusForbidden)`: a 403 with a `Location` header and a bare "Forbidden" link body (browsers don't follow non-3xx redirects; HTMX shows an error toast). Consistent across page types, so left for a deliberate change: render the 403 error page, or redirect with 303 for full page loads. | FLAG |
| PG3 | P2 | page/panel/resolvers.go `resolveBasePanelPage`; core/widget/unavailable.go | A widget whose content could not be resolved (e.g. a **form widget** whose `FillModel`/record store fails) came back from `ResolveViaRequest` as a typed-nil concrete. On a page with a widget grid (`HeaderColumns`/`FooterColumns`) the page then called `GetColumnSpan` on it: **nil-pointer panic → the whole page was a 500** for one failing widget. It now keeps its slot and renders the inline rendering error, as a failing table already did (N1). | FIXED 3e434d62 |
| PG4 | P2 | core/widget `SetHidden` / `SetHiddenFn` | Resolved onto the widget concrete and **never read**: "hidden" widgets rendered anyway (e.g. a widget meant only for administrators). Pages now leave hidden widgets out. | FIXED 3e434d62 |
| PG5 | P3 | page/panel `buildPageTabs` + page resolvers | A visible page tab whose slug needs a route parameter the current request lacks (e.g. a list page sharing tabs with `/{id}` sub-pages) makes `resolveBasePanelPage` fail; the page resolvers use `PanelPageResolvable.Resolve` (a `Must*` that returns nil on error), so the view then panics on the nil page concrete → 500 with a stack trace instead of a clean error. Deterministic per page (a configuration mistake), so flagged. Fix sketch: call `resolveBasePanelPage` directly in the four page resolvers and return its error. | FLAG |
| R2 | P3 | bootstrap/registry.go | `MustResolveComponentFromResolvableWithRequest` (behind the public `Widget.Component(w, r)`) **asserted** on a resolve failure — a request-time error such as a failing form widget — where its `WithContext` twin logs; it now logs and renders the inline error. `RegisterStaticView`/`RegisterNamedView` stored a nil component / nil view func after the assert when asserts are off, so every later render using it panicked; bad registrations are no longer stored. (Sweep X2.) | FIXED 3e434d62 |
| WG1 | P3 | core/widget `SetLazyLoad` / `SetLazyLoadFn` | Resolved onto the concrete and never read: lazy loading is not implemented. A missing feature rather than a bug; document it or remove the builders. | FLAG |
| LG1 | P3 | core/logger | Every logger call is formatted with `Printf`, and 27 call sites concatenate error text into the format string (`logger.Error("…: " + err.Error())`), so a `%` in the error (URL-encoded paths) prints as `%!x(MISSING)`. Cosmetic. Fix sketch: pass the error as an argument (`"…: %v", err`). | FLAG |
| PG2 | P3 | page/base_page.go `AuthMiddleware` | `AuthMiddleware` replaces the page's list and every `CanAccess` is built on it, so calling `CanAccess` twice keeps only the last check. Documented as internal, but worth composing (or asserting on a second call). | FLAG |

### Still to fix (consolidated)

Everything found and not yet fixed, with a fix sketch, so a later pass can finish it:

| ID | Sev | What | Fix sketch |
|---|---|---|---|
| S3 | P2 | Shutdown waits the full 30 s drain whenever an SSE stream is open, then logs an error; Docker's default 10 s stop timeout SIGKILLs first. | `server.RegisterOnShutdown` → a new `Broker.Close()` that closes a channel `ServeHTTP` selects on, so SSE handlers return and the drain completes. |
| S4 | P2 | If the configured port is busy the UI silently moves to port+1…+9; behind a firewall it becomes unreachable. | Config option to disable the fallback (default off in production), or fail with a clear error. Owner decision. |
| S5 | P3 | `ReadTimeout: 30s` covers whole uploads. | Per-route timeouts via `http.ResponseController.SetReadDeadline` on upload routes, or a configurable `ReadTimeout`. |
| SSE1 | P3 | Notifier buffer 10 / client buffer 20 drop events on bursts; edge-triggered events then stay stale. | Coalesce per event type, or re-send current state on reconnect / periodically. |
| R1 | P3 | Lazy resolver registration: a concurrent first use can resolve before registration finishes (18 `register*Once` copies). | Register eagerly at construction, or a per-type once that tolerates re-entrant registration. |
| NT1 | P3 | Notification slice store returns shared record pointers; `MarkRead` writes `ReadAt` while a render reads it. | Return copies (needs a clone method on the model) or read under the store lock. |
| MW1 | P3 | Compression + panic after 512 bytes: gzip stream started, then plain-text error → garbled response. | Buffer until the handler returns, or have `RecoveryMiddleware` run inside compression. |
| L2, L3 | P3 | Patterned slugs in nav hrefs; no nav cycle guard. | See Layout. |
| A3, A4 | P3 | Asset option race; no validators for embedded assets. | See Assets. |
| PG1, PG2 | P3 | `Redirect(403)` denial convention; `CanAccess` replaces instead of composing. | See Other flags. |
| FM19 | P3 | Refused structural commands answer "Reload it to continue" though the form keeps working. | Distinct failure message for refused commands. |
| FM17 | P3 | Wizard accepts non-step children and silently drops them. | Panic at boot like `TabContainerResolvable.Schema`. |
| FM18 | P3 | Dead `GetGridClasses`/`GetSpanClasses` on card and fieldset. | Remove. |
| PG5 | P3 | A page tab needing a missing route parameter → nil page concrete → 500 with a panic. | Call `resolveBasePanelPage` directly in the page resolvers and return its error. |
| WG1 | P3 | Widget lazy loading builders do nothing. | Implement, or remove/document the builders. |
| LG1 | P3 | Error text concatenated into printf format strings. | Pass errors as `%v` arguments. |
| FM9 | P3 | Form `Get`/`Set` asserts on unresolvable paths, which can be data-dependent for absolute repeater-row paths. | Return the error without asserting when the path goes through a repeater index. |
| FM1 note | — | `Numeric()` still accepts hex floats (`0x1p4`). | Reject non-decimal syntax if that matters. |
| Q3 | — | Apps deployed with a non-production `AppEnv` keep internal asserts on (panics) and dev asset caching. | Document: set `EnableInternalAsserts = false` for production deployments. |

---

## Cross-cutting sweeps

Recorded 2026-09-25. Each earlier finding was a pattern, so each pattern was searched across **every non-test Go
file** (templ views where relevant), and every hit was classified. A sweep row with no finding means every hit
was checked and is safe; it does not mean the surrounding code was reviewed (see the coverage ledger for that).

| ID | Pattern (from) | Search | Result |
|---|---|---|---|
| X1 | Shared map written during a request (F1) | Writes into attribute/option maps (`…Attributes…[k] =`, `maps.Copy(dst, …)`, `.Set(` on option maps), consumers of every map-typed `tools.Resolvable`, `{{ }}` blocks in templ | **FM6** (form field attributes + `Broadcast`). Everything else copies first: `csp.WithHTMXNonce`, `GenerateLive*Attributes`, cell attributes, action attributes, datetime config, persisted-notification buttons. `SearchResultsUsing` always builds a fresh options map; column-span maps are replaced, never mutated; tab-filter maps are read-only. |
| X2 | `logger.Assert` on request-time conditions (T3, FM2, G1), and "assert, then continue into a crash" when asserts are off | All 39 `logger.Assert` calls classified | Request-time: **FM7** (default tab), **R2** (`Widget.Component(w, r)`). Assert-then-crash: **FM7**, **FM8**, **R2** (view registration). The rest are configuration/boot errors that return or degrade after the assert: gate type mismatches, asset registration, `SetFieldValue` type mismatch, record page without `{id}`, "Driver not set" (a `DriverFn` returning `(nil, nil)`), panel missing from context, typed-default serialization. Form `Get`/`Set` on an unresolvable path → **FM9** (flag). |
| X3 | Goroutine without `recover` (a panic there exits the process) | `go func`, `go f()` | 4 sites: SSE broker (self-restarting), `Serve`, file janitor (walk + remove only), example rate limiter. No finding. |
| X4 | Package-level map written at runtime without a lock | package-level `map` vars | Gates, policies, register-once registry: locked. i18n catalogs: read-only. No finding. |
| X5 | Non-stable ordering of visible lists (L1) | `sort.Slice`, `sort.Sort`, `slices.Sort*` | 2 left, both over unique keys (form array indexes, state-contract paths). No finding. |
| X6 | NaN/Inf accepted as numbers (FM4) | `ParseFloat` | Rules fixed earlier; form transport only compares with 0; slice driver only compares. `types.Parse[float64]` (typed `ctx.Get`) accepts NaN but reads state that already passed field validation. No finding. |
| X7 | Reflection panics (D1–D3) | `.Interface()`, `FieldByName`/`FieldByIndex`, `.Elem()` outside the slice driver | **D8** (`GetID`/`SetID` through a nil embedded pointer). GORM's nested-field walk guards nil pointers; policy results and value conversions are type-checked. |
| X8 | Swallowed or inverted error checks (FM5) | `err != nil &&`, `err == nil \|\|` | 4 hits, all correct (EOF handling, empty error message). No finding. |
| X9 | Record lookups mapped to the right status (P1, T3, T4) | `FindByID(`, `GetModelFromRequest` | All callers answer 404 through `RecordLookupError` (any driver error, deliberately). Logging hid driver failures → **T6**. |
| X10 | New record decided from the ID string (D7) | `GetID(` callers, `== ""` / `"0"` checks | Create vs edit comes from the form operation, not the ID. No finding. |
| X11 | Library ending the process (S1) | `os.Exit`, `log.Fatal`, `panic(` | Only `cmd/`, `tools/`, test servers, plus deliberate builder-time panics with clear messages (invalid timezone, tab-container schema, duplicate form data paths, nested page segment). No finding. |
| X12 | `host:port` built by hand (S2) | `"%s:%d"` | None left. |
| X13 | Escaping inside raw-text elements (A1) | `<script>` / `<style>` with `{ }` interpolation in templ | None. |
| X14 | Unguarded indexing | `[0]`, `[1]` in non-test Go (templ views were grepped earlier) | All guarded by length checks. No finding. |
| X15 | Unchecked type assertions | single-value `x.(T)` | All safe by construction (generic type switches, codecs gated by `SupportsStateType`, rule context always `*ctxForm.Field[T]`). No finding. |
| X16 | Integer request values used unchecked | `Atoi`, `ParseInt`, `ParseUint` | Bounded everywhere: route params min/max, table page/per-page ≥ 1, repeater indexes ≥ 0 and checked against length, `go-playground/form` max array size. No finding. |
| X17 | Log arguments that don't match the format | printf-style `logger.*` calls | One slog-style call (`rules.Same`, fixed with T6); concatenated error text → **LG1** (flag). |
| X18 | Nil concrete from a `Must*` resolver used by the caller (found while checking X2) | callers of `MustResolveConcrete*` that dereference or call the result | **PG3** (page widgets). The one dereferenced result (`base_form_field_layout_resolvers.go`) comes from a resolver that never errors. Page resolvers taking `PanelPageResolvable.Resolve` → **PG5** (flag). Table instance: already handled (N1). |

| X19 | Structure inferred from draft keys, which omit empty values (FM10, found in the layouts section) | every iteration over `State().Values()` / `View().Values()` / `FormValues()` | Only the repeater count inferred structure (FM10). The other loops prune or retain values by declared path (contract building, `syncDisplayValues`, `pruneNonRetainedState`, FillState tracking). No further finding. |

Also verified in passing: the numeric column formatter across all shipped locales (**T5**, found while checking
X16), and widget `SetHidden` (**PG4**, found while checking X18).

---

## Continuing the audit

For the agents finishing the audit (added 2026-09-25). This phase audits **Iridium as a standalone framework**,
and is the **last review before its first public alpha**: work as if it ships publicly the moment the run ends.
It is not for any particular app, so nothing is prioritised by one app's usage — every feature, driver (GORM
included) and configuration gets the same bar.

Goal: **100% read coverage** with the same hardening bar as above — panics, data loss, wrong behaviour on realistic
paths, concurrency, error handling, edge cases, and APIs that invite misuse. Not new features or refactors for
taste. Security is not the main goal (known gaps are tracked separately), but a public alpha must not ship an
obvious hole: fix or flag any vulnerability you come across. The CSP work below is in scope at the owner's request.

**Setup** (fresh checkout of branch `audit/hardening`): Go 1.27 (`GOTOOLCHAIN=auto` fetches it), `npm ci`.
`GOWORK=off` is harmless outside the forge workspace. Templ is pinned in `go.mod`: `go tool templ generate -f <file>`.

**Checks**: `go build ./... && go vet ./... && go test ./...`; `go test -race ./...` (on a small machine:
`-p 2 -gcflags='-c=1'`); `npm run test:js`; `npm run test:e2e` (Playwright; the e2e server runs with `CSPMode = true`).
Rebuild the embedded frontend with `npm run build` after JS/CSS changes.

**Rules**
- Every fix gets a regression test that **fails on the old code** — verify by reverting only the fix — and passes
  with it. Test real paths (HTTP, lifecycle, rendering), not implementation trivia.
- **Breaking changes are allowed when genuinely required**: to fix a bug, remove an API that invites misuse, or
  make an API consistent with the rest (see Widget API below). Make them now, before launch: no deprecated
  wrappers; update every caller, test, doc (`docs/`) and example; and list each under a **Breaking changes**
  section in this file (create it) with a one-line migration. Don't break APIs for taste.
- Product decisions with no clear right answer (defaults, visible UX, conventions) stay with the owner: record them
  as `INPUT` with the options and your recommendation instead of changing them.
- Commit small, one fix per commit; subject `Area: what changed`, body = failure and fix. Commit `_templ.go` with
  its `.templ`. Don't commit rebuilt `static/assets` from parallel branches (chunk names collide); the lead rebuilds
  once after merging.
- Record what you read in `scripts/audit_coverage.py` (Full = every hand-written line; generated builder sections are
  covered by reviewing `tools/generate_builders` once). Extend the script to track `.templ` and `static/js` files too.

**Coverage left**: every file marked Partial / Grep only / Not read in [AUDIT_COVERAGE.md](AUDIT_COVERAGE.md). The
largest: `core/field/components`, `core/form` + `core/formstate` internals, `core/page/panel`, `core/panel`,
`core/table` (+ `column/components`, `filter`), `core/blocks`, `core/action`, `core/notification`, `bootstrap`
(+ `views`, `auth`), `network`, `i18n`, `config`, `cmd` + `tools` (the generator), all templ views, all of
`static/js`. Also fix the `FLAG` rows in "Still to fix" whose fix sketch is unambiguous; the rest stay `INPUT`.

**Order** (riskiest first, so the most valuable work lands first): `core/form` + `core/formstate` internals,
`core/field/components`, `static/js` (`form_state.js` and `table.js` first), `core/page/panel` + `core/panel`,
`core/table/column/components` + `filter`, the CSP work, then everything else. Translation catalogs, `cmd`/`tools`,
example pages and test servers last.

**Also requested by the owner**
1. **CSP (templ):** with `config.CSPMode = true` every view must work under a strict policy: no inline
   `<script>`/`<style>` without the request nonce, no inline event-handler or `style=` attributes the policy would
   block, Alpine directives valid for Alpine's CSP build (registered `Alpine.data` components; only expressions its
   parser supports — check object literals such as `x-sort:config` and calls with arguments), no evaluated HTMX
   attributes (`hx-on`, `js:` values, trigger filters) outside the nonce-backed evaluator. Check every `.templ`
   file; confirm in the browser with the e2e server (CSP violations in the console).
2. **HTMX 4 CSP mode:** read the current HTMX 4 docs (https://four.htmx.org) on CSP and security, and check
   Iridium's setup against them: `configureHtmx` in `static/js/iridium.core.js`, the CSP bundle's evaluator, and the
   nonce attributes from `core/security/csp`. Fix gaps or document them.
3. **Widget API style:** widget builders use `SetName`, `SetHidden`/`SetHiddenFn`, `SetLazyLoad` while fields and
   pages use `Label`/`LabelFn`, `Hidden`/`HiddenFn`/`Visible`/`VisibleFn` and generated builders. Align them with
   the rest of the API — a breaking change is fine here: replace the old names rather than wrapping them — and
   remove builders that do nothing (WG1: lazy loading) unless making them work is small and clearly intended.

**Done when**: the ledger shows every Go file Full and every templ/JS file read; every `FIXED` row is verified
against the old code; build, vet, tests, race, JS and e2e are green; the executive summary, "Still to fix" (only
`INPUT` items left, each with options) and "Breaking changes" (each with a migration) are current.

---

## Phase 2 run log (2026-09-25) and handoff

The first phase 2 run was stopped early when its budget ran out, partway through round 1. Everything it
produced is on `audit/hardening`. **Start here when picking the audit back up.**

### Where it stopped

Round 1 ran five auditors in parallel on the riskiest areas, each in its own worktree and branch. The swap review
(step 3 of the plan) was skipped for budget: each fix was verified by its author against the old code, but no
second auditor has reviewed these branches. Each auditor's findings, files read and "left to do" are in
`audit-notes/<area>.md`. They are **not yet folded** into the findings tables above and have only temporary IDs:

| Area | Notes | Scope |
|---|---|---|
| Forms | `audit-notes/form.md` | `core/form` (lifecycle, transport, resolvers, definition); `REBASE_REVIEW.md` follow-ups; FM9 |
| Form state + client | `audit-notes/formstate.md` | `core/formstate`, `core/context/ctxForm`, `core/types`, `form_state.js`, `form.js`, `live_request.js`, `field_values.js`; FM19; the failing repeater e2e tests |
| Fields | `audit-notes/fields.md` | `core/field/**` incl. every component; the timezone bug below; FM17, FM18 |
| Tables | `audit-notes/tables.md` | `core/table/**` (definition, instance, columns, filters), `table.js`, `table_sort.js`, `table_row_check.js` |
| Pages, panels, widgets | `audit-notes/pages.md` | `core/page`, `core/page/panel`, `core/panel`, `core/resource`, `core/widget/**`; owner request 3 (Widget API); PG1, PG2, PG5, WG1, L2, L3 |

Files an auditor marked Partial or did not reach are listed in its notes; `AUDIT_COVERAGE.md` has **not** been
updated from the notes yet.

**Round 1 result** (merged into `audit/hardening` at the commits after `5a662e4`): 23 fixes, each with a regression
test its author ran against the old code; the frontend bundle rebuilt once (`dfb71fc`).

| Area | Fixed | Most important | Open (see notes) |
|---|---|---|---|
| Forms | 1 | FORM-1 (P1, data loss): every edit save rebuilt the model from form values, so fields the form doesn't show changed (nil `*time.Time` → year 1, `form:"-"` fields and decimals zeroed, timestamps truncated) | 5 fixes written but **never run** (FORM-2…6, four of them P1: cleared optional date saves year 1; a committed save revalidated and answered 422, risking a duplicate create; a custom action's promoted uploads deleted; a locked upload field makes every save 400; form disabled while open → 500) are kept as `audit-notes/pending/form-unverified.patch`, **not applied**. FORM-7 and FM9 have fix sketches (FM9's test is in `audit-notes/pending/`). FORM-8 and FORM-9 (P1, uploads) are unconfirmed. |
| Form state + client | 5 | FST-1 (P1, data loss): a command on repeater `Items` also changed a nested `Archive.Items`. FST-2 (P1): the failing repeater e2e tests were real: htmx morph's `setAttribute` throws on Alpine's `@click` in older Chromium (141), leaving a half-applied swap; an extension now copies those attributes safely | FST-11 (P1?, create form: the next request after a re-render answers 400) and FST-12 (P2?, `ctx.Save()` stores a model without an ID and then errors) are unconfirmed; FM19's wiring in `core/form` is still to do |
| Fields | 4 | FLD-1 (P1): the timezone bug below. FLD-2 (P1): time-only values drifted on every save and reload | 13 FLAG, among them FLD-7 (**security**: remote-search selects accept any submitted key), FLD-10 (`FileRules` never applied), FLD-13 (step counted from 0, not from min), FLD-15; 4 INPUT |
| Tables | 5 | TBL-5 (P2, **security**): the inline-update route let a user edit a column `Exclude`/`ExcludeFn` hides from them. TBL-2/TBL-4: one table's page size or filter clear changed other tables and a same-named form date field | 8 FLAG (TBL-6: `GET <slug>/table` always 500), 2 INPUT |
| Pages, widgets | 8 | PG5, PG1 (403 page), PG2 (`CanAccess` composes), sub-route middleware order, `CustomRoutes` method patterns, a root page answering every unknown URL, `Slugify` rewriting route parameter names, stats widget without icon | **Security**: a hidden widget's routes are still reachable (a hidden table widget serves its rows). The 401 error page panics. **Widget API (owner request 3) not started**: the rename plan is in the notes. L2, L3, WG1 still FLAG |

The swap review was skipped, so none of these commits has had a second reader yet.

Checks after merging (2026-09-25): `go build ./...` and `go vet ./...` clean; `TZ=UTC go test -count=1 ./...` clean;
`TZ=America/Toronto go test -count=1 ./core/form/ ./core/field/...` clean; `npm run test:js` 368 passing. **Not run
after round 1:** `go test -race ./...` and the full e2e suite (the auditors ran only the targeted repeater specs).

### Section 1 finished (2026-09-28) — review guide

Section 1 ("finish round 1") is merged into `audit/hardening` and frozen as branch **`audit/s1-complete`** at **`6f927e7`** (the commit that added this guide;
recorded below). Merge that branch to take everything up to the end of section 1; `audit/hardening` keeps moving.

**How it was done:** a pair. The implementer proved each bug with a regression test on a real path, fixed it (one commit
per fix) and recorded the old-code failure; the reviewer then re-verified every commit against the old code, read the
changed code and its callers, and searched ahead. Their files: `audit-notes/s1-followups.md` (findings, regression
verification, breaking changes, INPUT, decided, left to do), `audit-notes/pair/s1-review.md` (RV-1 to RV-74 and the
reviewer's SC items), `audit-notes/pair/s1-commits.md` (every fix commit with its test and observed failure).

**What's in it (43 fixes; 7 security):**
- **P1 (15):** FORM-2 (cleared optional date saved year 1), FORM-3 (committed save revalidated → 422, duplicate-create
  risk), FORM-4 (custom action's promoted uploads deleted), FORM-5 (locked upload field made every save 400),
  **FORM-12 (security: an edit form could save into another record)**, **FLD-7 (security: remote-search selects
  accepted any key)**, **SC-1 (security: inline select column saved any value)**, **FLD-10 (`FileRules` never
  enforced)**, RV-1 (repeater rows lost the fields the repeater doesn't show on every edit save), SC-3 (UUID-keyed edit
  forms answered 500, a regression from FORM-12 caught in review), SC-2 (a value that doesn't fit its field's type
  answered 500), S1-6 (upload fields never ran `Required`/`Rules`), FLD-13 (steps counted from 0, so `Min(5).Step(10)`
  refused every browser value), FORM-8 (removing a stored upload deleted it before the save), FORM-9 (reordered
  repeater rows with uploads failed the ownership check).
- **P2 (18):** **PGS-9 (security, owner decision: hidden widgets refuse their routes)**, PGS-10 (401 page panic), RV-2,
  RV-9 (middleware order), SC-4 (read-only switch could be flipped), SC-5 (native select with an empty/stale value),
  SC-6 (locked upload field rendered a working uploader), SC-8/SC-9 (upload limits judged other records' files and
  missed the draft's own), SC-10 (owner decision: no default storage limit), SC-11/S1-5 (textarea CRLF and leading
  newline), SC-13, FLD-15 (hidden custom fields rendered in wizard steps), FORM-7 (deleted record → 404, not 500),
  FST-12 (ID-less model save errored after storing), FORM-10.
- **P3 (10):** RV-36(2), SC-7, SC-12 (filename length), RV-45(c), RV-56, TBL-6 (full table route always 500), FST-6,
  FST-7, FM9, FM19 (refused changes get their own translated message).
- Two regressions introduced during the section were caught before merging: `a406c7f` (fields sharing a `Path` counted
  each other's uploads; fixed in `5e48890`) and `021107b` (inline select column; fixed in `a485cef`).

**Breaking changes:** 18, listed in the Breaking changes section below with migrations.

**Still open from section 1:** INPUT S1-4 (editable repeater row keys) and FST-11 (a create form that re-renders after
saving answers 400 on its next submit), both with options and recommendations in the notes; FLAG S1-1 to S1-3 and
S1-7 to S1-12 (P3, fix sketches in the notes).

**Checks at the merge:** `go build ./...`, `go vet ./...`; `TZ=UTC go test -count=1 ./...` clean;
`TZ=America/Toronto go test -count=1 ./core/form/... ./core/field/...` clean; `npm run test:js` 370 passing; bundle
rebuilt (`7b65033`). Chromium e2e (`playwright.local.config.ts`): **192 passed, 1 failed**: the failure is
`form.spec.ts:114` (CSP form after reload and back navigation), which fails on main too and belongs to the CSP section.
The baseline was 189/4; the three repeater failures are fixed (FST-2). Firefox and WebKit were not run (not installed).

### Section 2 finished (2026-09-28) — network, sessions, auth, notifications

Merged into `audit/hardening` and frozen as branch **`audit/s2-complete`** (it includes section 1). Same pair method as
section 1. Files: `audit-notes/s2-network.md` (findings S2-1 to S2-29, regression verification, breaking changes, owner
decisions, INPUT), `audit-notes/pair/sec2/review.md` (RV-1 to RV-41, all OK; the reviewer's SC items).

**What's in it (29 fixes):**
- **P1 (4):** S2-1 **(security)** an action's `Can` guarded only its callback route; modal form routes skipped it, and
  `Hidden`/`Disabled` were visual only (now refused on every route per Q5); S2-2 **(data loss)** a GORM `Delete` with
  no key on a `WithGlobalQuery`-scoped driver deleted every row in the scope (also: bulk actions refuse an empty
  selection); S2-8 `ErrorPages` broke SSE in the scaffold's middleware order; S2-27 a create form that stays after
  saving answered its next request with 400 (Q8: it now shows a fresh create draft).
- **P2 (8):** S2-3 expired sessions still resolved to their user (and kept receiving SSE events); S2-4 a user lookup
  returning no user passed `RequireUserAccount`; S2-5 `AppKey` accepted at any length (forgeable sessions); S2-6 open
  redirect in `RemoveTrailingSlash`; S2-9 record-change broadcasts reached every panel; S2-10 the scaffold named a
  middleware that doesn't exist; S2-12 no way to send the security headers without the CSP (`SecurityHeaders`);
  S2-17 shutdown waited out the drain with an SSE stream open (AUDIT S3).
- **P3 (16):** CSRF cookie path/domain (S2-7), HSTS default without `preload`/`includeSubDomains` (S2-11), recovery
  after a started or compressed response (S2-14, AUDIT MW1), Spa and dotted panel paths, static assets `Vary` and no
  directory listings, notification store copies (AUDIT NT1), `Reload` panel prefix, `HX-Trigger` merging, oversized
  notification actions, `PersistAll` pings, recipient locale, temporary action token key, uploads served as
  attachments unless safe inline, CORS refuses `null`, stored repeater keys pinned (Q9), configurable `ReadTimeout`
  (AUDIT S5).
- Q11 (owner): sessions stay stateless; `docs/sessions.md` says logout doesn't revoke a copied cookie and lists the
  storage-free mitigations.

**Still open from section 2:** INPUT S2-13 (login throttling and bcrypt cost) and SC-8 (what a new panel mounts by
default), both with options in the notes; FLAG SC-12 (typed context keys, an API break) and SSE1 (burst events dropped).

**Checks at the merge (`20ab77ce`):** `go build ./...`, `go vet ./...`; `TZ=UTC go test -count=1 -cover ./...` clean
(`core/form` run on its own with `-gcflags=-c=1`: its coverage build is killed for memory in a parallel run);
`TZ=America/Toronto` over form, field, notification and context clean; `npm run test:js` 370 passing; Chromium e2e
192 passed, 1 failed (the known CSP test `form.spec.ts:114`). No JS or view changes, so no bundle rebuild.

**Statement coverage per package (own tests only; `-cover` at `20ab77ce`):** highest `core/attributes/shortcuts` 98.6%,
`core/tools` 93.8%, `core/types` 91.1%, `core/driver/slicedriver` 86.5%, `core/notification` 84.9%, `network/middleware`
79.8%, `core/form` 78.3%, `core/formstate` 75.6%, `network/sse` 76.1%, `core/driver/gormdriver` 66.4% (SQLite only),
`core/table` 64.5%, `core/rules` 63.5%; lowest `core/field/components` 10.8%, `core/field/layout/tabs` 13.6%,
`core/blocks` 15.7%, `core/field/layout` 17.4%, `core/table/column/components` 25.1%, `core/files` 27.0%. Field and
column packages are mostly exercised through `core/form` and `core/table` tests, which per-package `-cover` doesn't
credit; a `-coverpkg=./...` run in the final checks will give the cross-package figure.

### Section 3 finished (2026-09-29) — rules, actions, blocks

Merged into `audit/hardening` and frozen as branch **`audit/s3-complete`** (includes sections 1 and 2). Files:
`audit-notes/s3-rules-actions.md`, `audit-notes/pair/sec3/review.md` (RV-1 to RV-33, all OK). The action `Can`
bypass and the hidden/disabled action decision from this area were already fixed in section 2 (S2-1).

**What's in it (23 fixes):**
- **P2 (10):** keyboard shortcuts fired while typing in fields and behind modals (SC-8); modifiers a shortcut doesn't
  name were ignored, so Ctrl+C clicked a "C" button (S3-1); a row action's shortcut clicked every row (S3-2); with
  `CSPMode` on, no shortcut ever fired (S3-8, found by a new browser test); `Step(0.01)`, every number input's default,
  refused about 4% of amounts in the millions (SC-5); whitespace-only values passed the length and count rules
  (SC-1); bulk actions looked up any number of posted IDs before their permission checks (SC-13; new
  `config.BulkActionMaxSelection`, default 1000); a hidden `Required` field blocked every save with an invisible 422
  (S3-3).
- **P3 (13):** a custom `FileRule`'s raw error reached the client (S1-12), `Email` display-name and dotless forms,
  numeric rules and hex floats / non-ASCII digits, anchored `Regex`/`Pattern`, `Accepted`/`Declined` on empty values,
  `CustomRule`'s unchecked type assertion, `ButtonConcrete.Copy`, rule message formatting (`Digits`, date bounds), a
  panel menu action over a model panicked (S3-4), and review follow-ups.
- One regression was introduced and caught in review before merging (RV-15: skipping a hidden field's rules let a
  hidden repeater row field save a value its rules refused; fixed in `ac2fa263`).

**Still open from section 3:** INPUT RV-8 (a custom rule's error text is shown to the user as is), SC-9 (`Input.URL()`
adds no server rule, so `javascript:` URLs are stored) and SC-11 second half (the button of an action `Can` refuses
still shows); FLAG S3-6 (disabled or read-only repeater row fields save their draft value without their rules; to
section 4), SC-13b/c, SC-14b, S3-7.

**Checks at the merge (`97fdbb25`):** `go build ./...`, `go vet ./...`; `TZ=UTC go test -count=1 ./...` clean except
`core/form`, whose test compile is now killed for memory in a parallel run on this 15 GB machine; `core/form` alone with
`-gcflags=-c=1` passes under UTC and America/Toronto (note for CI: give the `core/form` test job enough memory or
compile it with `-c=1`); `npm run test:js` 380 passing; bundle rebuilt (`d1276a8e`); Chromium e2e **196 passed, 1
failed** (the known CSP test `form.spec.ts:114`; the new `shortcuts.spec.ts` passes).

### Section 4 finished (2026-09-29) — Widget API (owner request 3) and pages leftovers

Merged into `audit/hardening` and frozen as branch **`audit/s4-complete`** (includes sections 1–3). Files:
`audit-notes/s4-widgets-pages.md`, `audit-notes/pair/sec4/review.md` (RV-1 to RV-20, all OK).

**Owner request 3 — Widget API (breaking, `24a28d03`):** chart, stats, table and form widgets have generated
`Label`/`LabelFn` and `Hidden`/`HiddenFn`/`Visible`/`VisibleFn` in the field style, returning the widget's own type;
callbacks receive the chart's `Context` or `*ctxWidget.Widget`. Removed: `SetName`/`SetNameFn`,
`SetHidden`/`SetHiddenFn`, `SetLazyLoad`/`SetLazyLoadFn`, the chart's `WidgetName`/`WidgetNameFn`, the base type's
`Span` builders and lazy loading (WG1, never implemented). The reviewer confirmed no old name remains in code, docs,
examples, test servers or the CLI.

**Fixes (14):**
- **P2 (4):** S4-1 widgets added with `Panel.Widgets` skipped the hidden check (Q4) and never registered their actions
  (pages and panels now share `widget.Register`); S4-2 a page loaded a hidden widget's content before dropping it and
  showed a hidden failing widget's error box; PGS-14 `Component(w, r)` ignored `Hidden`, and stats rendered nothing;
  S3-6 **(validation bypass)** a disabled or read-only repeater row field saved a draft value its rules had refused.
- **P3 (10):** S1-1 (chart's unreachable route removed), PGS-11 (middleware order docs, with a test), PGS-12
  (`SkipAuth`/`SkipPanel` inside resources and nav groups), PGS-13 (a page registered in two panels doubled its
  routes), L2 (sidebar links fill route parameters), L3 (nav cycles and runaway depth crashed the process), PGS-15
  (dead `chart2.templ` removed), sec6 SC-10 (the `ViewPage` helper disabled a form shared with `EditPage`), S4-4
  (form state copied the whole draft to list repeaters).

**Still open from section 4:** INPUT S4-I1 (show `Label` in the default stats, table and form views), S4-I2 (remove
`Panel.Widgets`, whose widgets are never displayed), S4-I3 (after S3-6, a locked row field whose stored value breaks
today's rule makes its record unsaveable; recommendation: check a locked row field only when its value differs from
the stored one); FLAG L2-b (patterned sidebar links are filled only on full loads) and S4-3 (one definition used by
two pages posts both pages' actions to the last-registered route).

**Checks at the merge (`0e9b8882`):** `go build ./...`, `go vet ./...`; `TZ=UTC go test -count=1 -gcflags=-c=1
./...` clean; `TZ=America/Toronto` over form, widget and page clean; `npm run test:js` 380 passing; CSS rebuilt
(`aba565c2`, the classes only `chart2.templ` used); Chromium e2e **196 passed, 1 failed** (the known CSP test).

### Section 5 finished (2026-09-29) — bootstrap, config, drivers, support

Merged into `audit/hardening` and frozen as branch **`audit/s5-complete`** (includes sections 1–4). Files:
`audit-notes/s5-bootstrap.md`, `audit-notes/pair/sec5/review.md` (RV-1 to RV-25, all OK). The GORM scoped delete
(SC-1) and the short `AppKey` (SC-5) from this area were already fixed in section 2.

**What's in it:**
- **Q10 — secure by default (owner decision, breaking):** only an explicit development `AppEnv` relaxes the safety
  defaults; unset means production (`Secure` cookies, asserts off, uploads under `./storage`), with a startup warning in
  development. Every app runner in the repo now sets `AppEnv`. Follow-up RV-4 **(security)**: behind a same-machine
  reverse proxy (`Host: 127.0.0.1`), production dropped `Secure` from the session cookie; fixed.
- **Drivers:** SC-2 (P2) GORM's default filters and search used the Go field name as the SQL column, so any multi-word
  field answered 500; SC-7 (P2) the slice driver matched filters as case-insensitive substrings while GORM matched
  exactly (now they agree, with parity cases in the shared driver suite; round 1 TBL-14); **S5-3 (P2 security)** a
  tenant-scoped `Upsert` could overwrite, and with a soft-deleted row undelete, another tenant's row (RV-22 caught the
  soft-delete gap in review); SC-3 LIKE wildcards in search; SC-4 the first GORM driver ever built fixed the database
  for all later ones; S5-2 `driver.ErrNotFound` wrapping.
- **Support:** SC-8 app translation catalogues were replaced at startup; SC-9 registry lookups panicked before any
  registration; SC-10 the value parser's fast and slow paths disagreed; LG1 error text used as a printf format; A3 asset
  option race; A4 embedded assets had no `Last-Modified`/`ETag` (now content-hashed ETags); R1 the lazy
  `register*Once` race.

**Still open from section 5:** INPUT S5-I1 (how text and time filters should match), S5-I2 (`gormdriver.Get[T]` hands
every caller one shared, mutable driver; recommendation: a fresh driver per call); FLAG S5-1 (Iridium's own
`/static/assets` bundle has no cache validator). GORM was tested on SQLite only; the Postgres run needs Docker.

**Checks at the merge (`8e2a1d81`):** `go build ./...`, `go vet ./...`; `TZ=UTC go test -count=1 -gcflags=-c=1 ./...`
clean; `TZ=America/Toronto` over form, config, drivers, i18n and the server clean; `npm run test:js` 380 passing; no JS
or view changes (a CSS rebuild picked up class-like strings from the reviewer's probe scripts under `audit-notes/`
and was discarded); Chromium e2e **196 passed, 1 failed** (the known CSP test).

### Section 6 finished (2026-09-29) — generator, CLI, translations, examples, test servers

Merged into `audit/hardening` and frozen as branch **`audit/s6-complete`** (includes sections 1–5; **every Go section
is done**). Files: `audit-notes/s6-tools.md`, `audit-notes/pair/sec6/review.md` (RV-1 to RV-28, all OK).

**What's in it (25 commits):**
- **Scaffold quick update (owner decisions; the full rework is the owner's planned follow-up):** SC-1 `iridium init`
  wrote a panel that didn't compile; it now compiles and mounts `RecoveryMiddleware`, `SecurityHeaders` and the CSRF
  middleware (Q12), with a commented auth block (login page and `RequireUserAccount`) that its test enables. SC-2
  `make:resource` output didn't compile, silently overwrote hand-edited files (now needs `--force`), panicked without
  arguments, and wrote outside the resources directory for names like `../../x`. Both tests generate into a temporary
  module and build and serve the result. `iridium init` still writes only the panel package; a runnable project layout
  is part of the rework.
- **Example login limiter** (fixed as bugs; framework-level throttling stays the owner's decision S2-13): it counted
  every request (now failed sign-ins only, through `Begin`, which reserves the attempt before the password check, so
  parallel sign-ins can't pass the limit: RV-7), never expired attempts while an address kept visiting, let fresh
  addresses evict an active block, shared one bucket behind a proxy (new `TrustedProxies`), counted IPv6 per address
  (now per /64) and crashed on zero config values.
- **S6-5 (P2 security, found reviewing the generator):** the panel and page middleware setters kept the caller's
  slice, so a list reused with spare capacity made every tier, panel or page run whichever middleware was appended
  last; a panel could run another panel's access check. The setters now copy.
- SC-5 `Rules(...)` replaced every rule set earlier on a field (now appends); SC-6 the hour-increment message said
  "minutes" in all 9 locales; SC-7 the builder generator ignored template errors and left a stray directory; SC-8 the
  e2e server listened on all interfaces with a user signed in (now loopback only) and the integration app mounted no
  security middleware; SC-3 alias generator flags; SC-9 the leftover `short` command.
- **Builder generator review:** the generator was reviewed once for all `GENERATED METHODS` sections (spot-checked
  against generated code in several packages); `go generate` leaves no drift and the generator's `-check` passes.

**Still open from section 6:** FLAG S6-6 (a dead actions template in `tools/generate_builders`; delete it).

**Checks at the merge (`57e98963`):** `go build ./...`, `go vet ./...`; `TZ=UTC go test -count=1 -gcflags=-c=1 ./...`
clean; `TZ=America/Toronto` over form, CLI, pages and i18n clean; `npm run test:js` 380 passing; no JS or view
changes (the CSS rebuild again picked up class-like words from `audit-notes/` and was discarded); Chromium e2e **196
passed, 1 failed** (`form.spec.ts:114`, which the reviewer found is a timing race in the test, not a CSP problem: see the
browser-side plan).

### Proposed test audit (owner: hold for a later, separate audit)

Recorded 2026-09-28 at the owner's request; not part of this run.
1. **Security test matrix:** one table-driven test that walks every route type (page, action, modal form, widget,
   table data, inline edit, upload, SSE, notification action) with refused, hidden and disabled users. Today each fixed
   route has its own "refused user is refused" test, but a new route type could still ship without its check.
2. **Full shared driver suite:** filters, search, sort, scoped updates and deletes for both drivers (section 5 adds
   parity cases for the bugs it fixes), and a GORM run against Postgres (`scripts/test-all.sh` with
   `docker-compose.test.yml`), which hasn't been run in this audit.
3. **CI matrix:** the repo has no CI config. A workflow running build, vet, tests under `TZ=UTC` and a non-UTC zone,
   `-race`, JS tests, e2e on Chromium, Firefox and WebKit, and Postgres as a service.
4. **More fuzzing:** only the form-state parsers have fuzz targets; add the table request and filter parsers and upload
   file names.

### Next steps, in order (owner direction 2026-09-28: finish the whole run to full coverage, Go sections first)

1. ~~Finish section 1 and merge it.~~ Done (above).
2. ~~Section 2.~~ Done (above).
3. ~~Section 3.~~ Done (above).
4. ~~Section 4 (Widget API + pages).~~ Done (above).
5. ~~Section 5.~~ Done (above).
6. ~~Section 6.~~ Done (above). All Go sections are done.
2. **Section 2 — network, sessions, auth, notifications** (scope and file list in `audit-notes/pair/sec2/`, ~5,000
   lines): middleware (CSRF, CORS, error pages, headers, SPA), routes/wrappers, `core/context/**` (not `ctxForm`),
   `bootstrap/auth`, `core/auth`, `core/notification/**`, `core/files/**`, `core/net`; flags S3, S5, SSE1, MW1, NT1.
3. **Section 3 — rules, actions, blocks:** `core/rules`, `core/action/**`, `core/blocks/**` + `bfield`,
   `core/attributes`.
4. **Section 4 — Widget API (owner request 3) + pages leftovers:** the rename plan is in `audit-notes/pages.md`;
   L2, L3, WG1, `SkipAuth` on resource/nav-group pages, action routes doubled across panels, the stats widget's
   `Component(w, r)`, dead `chart2.templ`.
5. **Section 5 — bootstrap, config, drivers, support:** `bootstrap/**` (+ `views`), `config`, `i18n/translator.go`,
   `core/collections`, `core/tools`, `core/iridium/id`, `core/driver/gormdriver`, `core/driver/drivertest`,
   `core/enum`, `view/theme`, `view/utils`; flags R1, LG1, A3, A4.
6. **Section 6 — generator, CLI, translations, examples:** `tools/generate_builders` (covers every generated builder
   section), `cmd`, `i18n/translations` (key and placeholder parity across the 9 locales), `test/e2e/server`,
   `test/integration`, `core/page/example`.
7. **Final:** fold `audit-notes/*.md` into the findings tables with final IDs, the Breaking changes and Decisions
   sections, `scripts/audit_coverage.py` and the ledger; delete `audit-notes/`; run build, vet, `TZ=UTC` tests,
   race, JS and the Chromium e2e suite; push.

**After the Go sections** (deferred earlier, now back in scope for full coverage): CSP (owner requests 1 and 2; the inventory is in
`audit-notes/pair/deferred-csp-inventory.md`: nothing in the framework mounts the security headers, so `CSPMode`
alone blocks every htmx interaction, and `docs/assets.md` overclaims), and the JS files not yet read.

**Machine notes:** a `core/form` test compile needs 4–6.5 GB, so serialize those runs (the pair used
`flock <scratchpad>/pair/core-form.lock go test …`); on 4 cores / 15 GB, two agents is the practical maximum.

### Baseline found by this run (not caused by the audit)

- **Timezone-dependent test = real bug.** `go test ./core/form -run TestTimeFieldTimezone` passes only when the
  process runs in America/Toronto (the owner's machine) and fails under `TZ=UTC`, `Europe/Berlin` or
  `America/Vancouver`: a time field's datetime default with a `Location`/`Timezone` renders shifted by the
  server's own UTC offset (for example 06:30 instead of 10:30 on a UTC server). Most servers run UTC, so this is
  P1. Fixed in round 1 (FLD-1, `149e92c`). **Run the Go suite under
  `TZ=UTC` (use `-count=1`: TZ changes don't invalidate Go's test cache)**, since earlier "clean" runs were all on
  a Toronto machine.
- **E2E was never part of the earlier verification.** On Chromium, main @ 962ee879 and this branch both fail 4 of
  193 tests: `repeater.spec.ts:54` and `:157` (a repeater remove answers 200 but the cards don't change),
  `live_latency.spec.ts:255` (an extra card plus a "Request failed" toast), and `form.spec.ts:114` (CSP form after
  reload and back navigation). The repeater ones were real on older Chromium builds and are fixed in round 1 (FST-2,
  `17ca55a`); the full e2e suite has not been re-run since. `form.spec.ts:114` is still open (round 2, CSP).
- **Running e2e in a container.** The project's Playwright expects Chromium build 1217. Where only another build
  is installed, use a local, uncommitted config that spreads `playwright.config.ts` and sets
  `launchOptions.executablePath` on the chromium project. Firefox and WebKit were not run.

### INPUT: repository hygiene before the public release

- `playwright.tmp.config.ts` points `testDir` at a path on the owner's machine (`/Users/...`). Recommendation:
  delete it.
- `REBASE_REVIEW.md` and `todo.txt` are internal working notes in the repository root. Recommendation: move
  what's still open into issues and delete them before the alpha is public.

---

## Breaking changes

Made in phase 2 round 1 (each also in its area's `audit-notes/*.md`). No deprecated wrappers were kept.

| Change | Migration |
|---|---|
| `WizardResolvable.Schema` panics at boot on a child that is not a wizard step (FM17). | Wrap the fields in a `WizardStep(...)`; they were never rendered before. |
| Removed `GetGridClasses`/`GetSpanClasses` from `CardConcrete` and `FieldSetConcrete` (FM18). | Use `fieldUtil.BuildGridColsClass` / `fieldUtil.BuildColumnSpanAttrs`. |
| Calling `CanAccess` (or `BasePage.AuthMiddleware`) more than once requires every check to pass instead of keeping only the last (PG2). | Remove the earlier `CanAccess` you meant to override, or combine the predicates yourself. |
| Page route parameter names keep their case and underscores (`{teamID}` no longer becomes `{teamid}`). | Read route params by the name declared in the route. |
| A page at `/` no longer answers unknown URLs beneath the panel. | Register an explicit catch-all route if one was relied on. |
| A denied page request answers with the translated 403 error page instead of `Redirect(403)` (PG1). | None, unless a client parsed the old `Location` header. |
| `Serve` returns an `error` instead of calling `os.Exit` (S1, phase 1). | `if err := app.Serve(mux); err != nil { log.Fatal(err) }` |

**Section 1 (pair run, 2026-09-28):**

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


**Section 2 (pair run, 2026-09-28):**

| Change | Migration |
|---|---|
| An action's `Hidden`/`HiddenFn`/`Disabled`/`DisabledFn` now refuse its routes (callback, modal form and the form's field actions) with 403 for the requests they apply to, and `Can` now guards the modal form's routes too (owner decision Q5). | None unless something posted to a hidden or disabled action on purpose (a script, or a shortcut on a hidden button): keep the action visible and guard it with `Can`, or give that logic its own route. |
| `IDriver.Delete` returns an error, deleting nothing, when a model has no ID or when it is given no (non-nil) model; the slice driver used to skip keyless models and accept an empty list. | Skip the call when there is nothing to delete; check the error. |
| A bulk action's callback route answers 400 (`errors.bad_request`) when the request selects no row. | None; the table only offers bulk actions for a selection. |
| `ctx.User()`, `ctx.UserPtr()` and `session.FromCtx(ctx).User()` return no user for a session past its expiry, or whose lookup returns no user or another user. | None for sessions made by `LoginUser`; a session an app builds itself needs `user_id` and an `expires_at` (Unix seconds, int64). |
| The app refuses to start unless `AppKey` decodes to at least 32 bytes and `AppEncryptionKey` to exactly 32. | Generate new keys (`openssl rand -base64 64` and `openssl rand -base64 32`); a new `AppKey` signs every user out once. |
| `CookiePath` and `CookieDomain` now apply to every Iridium cookie (auth session, CSRF token, anonymous ID), not only the CSRF cookie. | None unless they were set for the CSRF cookie alone. After the upgrade, a session cookie written with `Path=/` survives the first logout: rotate `AppKey` or wait out `SessionMaxAge`. |
| `ErrorPages` answers an HTMX request's error in the response body (the client's error toast shows it) instead of a notification over SSE with an empty body. | None; code that watched SSE for these notifications should read the response. |
| Production HSTS is `max-age=31536000` instead of `max-age=31536000; includeSubDomains; preload`. | Set `config.StrictTransportSecurity` to the old value to keep it. |
| `RecoveryMiddleware` aborts the connection when a panic comes after part of the response was sent, instead of appending its message to it. Its 500 no longer carries the HX-* and Content-Disposition headers the handler had set. | None. |
| A panel path with a dot in it is a page: on a full navigation it is wrapped in the panel shell (HTML) and gets `Cache-Control: no-store` and `Vary: HX-Request`. An app's own dotted non-HTML panel route (`/admin/reports/export.csv`) is now buffered whole like other non-HTML panel routes. | Set `Cache-Control` on such a response if it should be cached, or serve large downloads outside the panel. |
| `/static/assets/` no longer lists directories. | None. |
| An action payload over 8 KiB leaves the action off the notification (logged as an error) instead of panicking. | Put an ID in the payload and load the rest in the action. |
| `PersistAll` pings only its recipients' streams, not every client. | None. |
| Temporary notification action tokens are signed with a derived key: buttons sent before the upgrade (valid 24 hours by default) answer `ErrNotificationActionInvalid` afterwards. | None; send the notification again if it matters. |
| `LocalFileUploader.Load` serves only raster images, PDFs and plain text inline; other files download (`Content-Disposition: attachment`), all with `X-Content-Type-Options: nosniff`. | Serve a file that must open in the browser from your own handler with your own headers. |
| CORS never allows the `"null"` origin or an empty one, even when listed. | Serve the local tool from a real origin and list that. |
| A create form on a route without a record parameter that stays after saving shows a fresh create form, not the saved values (owner decision Q8). | To show the new record, redirect to its page from the form's action. |
| On repeater rows loaded from the record, a shown key field (`ID`/`Id`, or what `GetID` reads) is read-only; a submission changing it is refused (owner decision Q9). | To give a stored row a new key, remove it and add a new row. |


**Section 3 (pair run, 2026-09-29):**

| Change | Migration |
|---|---|
| A keyboard shortcut without Ctrl, Cmd or Alt no longer fires while the focus is in a field, and no shortcut outside the topmost open modal fires while one is open. | Give a shortcut that must work while typing a Ctrl/Cmd or Alt modifier. |
| A shortcut no longer fires when Ctrl, Cmd or Alt is held and it does not name that modifier (`Shortcut("C")` ignores Ctrl+C). | Name the modifier: `Shortcut("Ctrl+C")`. |
| A row action's shortcut acts only on the row that has focus (clicked or reached with the arrow keys), not on every row; on that row it takes its key before the table's type-to-search. | None. |
| Length rules (`MaxLength`, `MinLength`, `ExactLength`, `LengthBetween`) and maximum counts count a value of only whitespace; only `""` is skipped. | None, unless an optional field relied on spaces passing `MinLength`: clear the field instead. |
| `rules.NewValidationError` returns `*rules.ValidationError` (still an `error` with the same text). An upload refused by a `FileRule` shows the rule's message only when it is a `ValidationError` (wrapped or not); any other error answers "Bad request". | Return `rules.NewValidationError(message)` from a `FileRule` for a message the user should see. |
| A bulk action selecting more than `config.BulkActionMaxSelection` rows (1000 by default) answers 400 without running. | Raise `BulkActionMaxSelection` if users act on larger selections. |
| Date rule messages name their bound as the field's wall-clock time (`2026-03-01 09:30`, or `2026-03-01` at midnight) instead of Go's default format. | Tests matching the old message text need the new format. |
| A hidden field, or one under a hidden or disabled layout, no longer fails a save (outside repeaters). | None; a check that must hold whatever is shown belongs in the form's action or a visible field. |
| `Accepted` and `Declined` fail an empty or missing value. | None for switches; make the rule conditional (`AcceptedFn`) where an empty answer is allowed. |
| `Email` refuses a display name, angle brackets or a comment around the address. | None. |
| Number rules refuse hexadecimal floats; `Decimals` counts the places an exponent adds (and accepts `1.5e1`); `Digits` accepts 0-9 only. | None. |
| `Input.Pattern`/`PatternFn` match the whole value on the server, as the browser does, and a later call replaces the earlier rule. | A pattern meant to match part of the value needs `.*` around it (the browser already required that; only a non-browser client relying on the old server match notices). |
| A shortcut without a key (`ShortcutFn` returning `""`) renders no hint and no binding. | None. |
| With `CSPMode`, keyboard shortcuts now fire (they never did). | None; check that each shortcut is wanted. |


**Section 4 (pair run, 2026-09-29; includes the Widget API rename):**

| Change | Migration |
|---|---|
| Widget `SetName(name)` / `SetNameFn(fn)` and the chart's `WidgetName` / `WidgetNameFn` removed. | Use `Label(name)` / `LabelFn(fn)` on the widget. |
| Widget `SetHidden(true)` / `SetHidden(false)` removed. | Use `Hidden()` / `Visible()` (or `Visible(cond)` for a flag). |
| Widget `SetHiddenFn(fn)` removed. | Use `HiddenFn(fn)`, or `VisibleFn(fn)` with the inverse predicate. |
| Widget `SetLazyLoad` / `SetLazyLoadFn` removed (lazy loading was never implemented). | Delete the call; it had no effect. |
| `WidgetResolvable` fields `Name`/`Hidden` renamed `LabelStr`/`HiddenBool` (the unexported lazy-load field is gone); `GetName(ctx)` is `GetLabel(ctx)`; `IsLazyLoad` removed. | Rename field and getter uses; a custom widget embedding `WidgetResolvable` sets them with `tools.SetFieldValue(&w.LabelStr, …)`. |
| `WidgetResolvable.Span`/`SpanFixed`/`SpanFull` on the embedded base type removed (every widget type has its own). | Call them on the widget itself; a custom widget embedding the base sets `ColumnSpanMap` with `tools.SetFieldValue` or defines its own builder. |
| `WidgetConcrete` fields `Name`/`Hidden` renamed `LabelStr`/`HiddenBool`; `LazyLoad`, `GetName`, `IsLazyLoad`, `SetName`, `SetLazyLoad`, `SetHidden` removed. | Read `GetLabel()` / `IsHidden()`. |
| The chart widget registers no route (`/widget/<slug>` was unreachable). | None. |
| A widget's `Component(w, r)` renders nothing for a request it is hidden from. | None; use a visible widget where it must always render. |
| `Panel.Widgets` widgets refuse their routes for the requests they are hidden from and register their actions. | None. |
| A page no longer loads a hidden widget's content; a widget whose context cannot be built is left off the page (logged). | None. |
| A page with `SkipAuth` (or `SkipAuth().SkipPanel()`) inside a resource or navigation group is served without the panel's auth (and panel) middleware, as a top-level page is. | Remove `SkipAuth` from such a page if it must stay behind the login. |
| Registering a page again (e.g. the same resource in a second panel) keeps its action and widget routes; a widget listed twice on one page has one set of routes. | None. |
| Sidebar entries with route parameters link with the request's values filled in; one the request cannot fill is left out (a leaf) or not linked. | Mark such pages `NavigationHidden` if they should not show at all. |
| The sidebar stops at 32 levels, and leaves out an element that repeats one of its ancestors (both logged). | None. |
| The generated `ViewPage`, `CreatePage` and `EditPage` no longer change the form they are given. | Regenerate `*_iridium.go` (`go generate`). Code that relied on `ViewPage(f)` disabling `f` should disable its own form. |
| A disabled or read-only field in a repeater row runs its rules on save, and a failure refuses the save (422) as for an editable field. | A row field that must never block a save should not carry rules its stored value can break (or keep it editable). |

**Section 5 (pair run, 2026-09-29):**

| Change | Migration |
|---|---|
| The GORM driver's default filter, search and sort refuse a field through a relation (`User.Name`) with an error naming the custom query to register. | Register `WithFilter`/`WithSearch`/`WithSort` for that field (these failed with a database error before). |
| The slice driver's default filter matches whole values in the field's type instead of case-insensitive substrings. | Register `WithFilter` with `strings.Contains`/`EqualFold` where a partial or case-insensitive match was wanted (text filters). |
| Both drivers refuse a default filter on a field they can't compare (no such field, unexported, a time) with an error; the slice driver used to ignore it. A custom slice-driver filter no longer runs for a filter without values. | Register `WithFilter` for filters that aren't plain model fields, and for time filters. |
| The GORM driver compares a default filter's values in the field's type (a switch filter now matches a `bool` column; a value that isn't a number matches no row of a number column). | None. |
| The slice driver filters, searches and sorts a `driver.Valuer` field (`sql.NullString`, `sql.NullInt64`, ...) by the value it stores; both drivers refuse a default filter on `sql.NullTime` and types defined on it (`gorm.DeletedAt`). | None for filters (they matched nothing before); register `WithFilter` for a nullable time filter. |
| An unset `AppEnv`, or any value but `development`, `dev`, `local` or `test`, runs with production settings: `Secure` session cookies, internal asserts off, HSTS, cached assets. `NewIridiumConfig` no longer sets `AppEnv`, and `IsProduction()` is true for every other value (new `IsDevelopment()`). | Set `AppEnv` to `"development"` for local work (and in tests that rely on development behaviour). A deployment that set `AppEnv` to something like `"staging"` and relied on the relaxed settings must now set `CookieSecure`/`EnableInternalAsserts` explicitly. |
| The default upload paths are `./storage/files` and `./storage/tmp` (were `./test_files/storage` and `./test_files/tmp`). | Set `RootFileStoragePath`/`RootFileTempStoragePath` to the old paths, or move the stored files. |
| Cookies are `Secure` outside development whatever the request's Host: plain HTTP to `localhost` or a loopback address no longer drops it. | Set `AppEnv` to `"development"` for local work over plain HTTP (Chromium and Firefox accept the `Secure` cookie from `http://localhost` anyway; Safari doesn't), or set `CookieSecure` explicitly. |
| `NewGormDriver` no longer sets the database `gormdriver.Get` uses; `SetGlobalDB` called again with another database replaces it (and the drivers `Get` built). | Call `gormdriver.SetGlobalDB(db)` before `Get` (it panicked without a database before too, unless some `NewGormDriver` had run first). |
| `i18n.SetDefaultLocale` (and so `Initialize`) keeps the translator's catalogue instead of resetting it to the built-in one, and the supported locales are the catalogue's. | None, unless an app relied on `Initialize` discarding its `SetTranslator` catalogue. |
| `types.Parse[time.Time]` also accepts RFC 3339; float parses refuse NaN and the infinities. | None. |
| The GORM driver's `Update` wraps `driver.ErrNotFound` for a record outside the scope; a scoped `Upsert` refuses a key that exists outside the scope (soft-deleted rows included) with `driver.ErrNotFound` instead of overwriting it, and refuses a model without a single primary key. | Check `errors.Is(err, driver.ErrNotFound)`; an app that meant to move records between scopes with `Upsert`, or to upsert composite-key models through a scoped driver, must use an unscoped driver. |
| A logger message without arguments is passed to an `ILogger` as `"%s"` and the message. | A custom `ILogger` must format `msg` with `args` (as the built-in one does). |
| The GORM driver's default search is `LOWER(col) LIKE LOWER(?) ESCAPE '!'`: `%` and `_` in the typed text match themselves, and non-text columns are cast to text. | None; a search meant to use LIKE wildcards needs a custom `WithSearch`. |

**Section 6 (pair run, 2026-09-29):**

| Change | Migration |
|---|---|
| `Rules(...)` on form fields, the custom field and the inline select column adds to the field's rules instead of replacing them | Code that called `Rules` to discard rules set earlier in the chain: build the chain without them. |
| `core/page/example`: `IPRateLimiter.BasicIPRateLimiter` no longer counts requests; failures are reserved with the new `Begin(r)` and its `done(failed)` (the example login form does this) | A copied limiter used as plain middleware: call `Begin` before checking the password and `done(errors.Is(err, ErrInvalidCredentials))` after. |
| `make:resource` generates `<Model>Resource(d driver.IDriver[M])` and `List/View/Create/Edit(d)` pages (the old output never compiled) | Pass the resource's driver, for example `gormdriver.Get[M]()`. |
| The alias generator's `-type` is required, `-group` and `-templates` are exclusive, and unknown names are errors | `go:generate` lines passing a nonexistent group or template name fix the name. |
| `iridium short` removed | None (it printed "short called"). |


---

## Decisions

Recorded 2026-09-24. The owner delegated Q1 and Q2 ("do what you think is best"); Q3 is an application setting.

- **Q1 (T4) — bulk actions with a vanished row → skip and warn.** Rejecting the whole selection meant a user's
  bulk action also failed for every row that still existed. The action now runs on
  the rows that still exist. A warning toast says rows were skipped, so a row that silently left the table (for
  example one that no longer matches its filter scope) is not mistaken for one that was acted on. Real driver errors still
  fail the whole action.
- **Q2 (FM1) — live request from a field that is no longer live → re-render.** The request is authenticated and
  its values are valid; only the field's live wiring is stale. Forcing a "reload this form" would throw away the
  user's edits for what is usually a timing race, so the live route keeps the values and re-renders.
- **Q4 (PGS-9) — hidden widgets → their routes are refused.** Owner, 2026-09-26: "Hidden means prevent the
  routes." `Hidden`/`HiddenFn` can be per user, so the check runs per request on every route the widget registers
  and answers like a failed action `Can`.
- **Q5 (actions) — hidden and disabled actions refuse their routes.** Owner, 2026-09-28: `HiddenFn` acts like
  middleware on the action's routes; keep it consistent with Q4. Filament does the same (an action's `isDisabled()` is
  true when disabled, hidden or unauthorized, and it refuses to mount or call it). To be implemented with the action
  `Can` fix in the next section.
- **Q6 (SC-10) — no default upload storage directory limit.** Owner, 2026-09-28: apps opt in with `StorageMaxDirSize`.
- **Q7 (RV-48) — a stored select value that is no longer an enabled option fails validation** until the user changes
  it. Owner, 2026-09-28, matching Filament's Select.
- **Q8 (FST-11) — a create form that stays after saving shows a fresh create draft.** Owner, 2026-09-28.
- **Q9 (S1-4) — stored repeater row keys are pinned** (read-only on rows from the record). Owner, 2026-09-28.
- **Q10 (sec5 SC-6) — secure by default:** only an explicit development `AppEnv` (`development`, `dev`, `local`,
  `test`) relaxes the safety defaults; unset means production settings, with a startup warning in development. Owner,
  2026-09-28; to be implemented in section 5.
- **Q11 (session revocation) — keep stateless cookie sessions and document them.** Owner, 2026-09-28: Iridium needs no
  files or services to run; a revocation store may be revisited later.
- **Q3 — internal asserts in production → an application setting.** An app that sets `config.AppEnv` to
  anything other than `"production"` keeps `EnableInternalAsserts` `true`, so every remaining `logger.Assert`
  panics (for example G1 and FM2 above, and developer-error asserts such as "Driver not set for Row Action").
  Recommendation: set `config.EnableInternalAsserts = false` for production. Do **not** switch `AppEnv` to
  `"production"` without also setting `CookieSecure`: production defaults session cookies to `Secure`, which
  breaks login over plain HTTP.

---

## Verification

The full runs below (all packages, race detector, JS) were first done at 8efc6466. Commits
1aa6f1fb → 32ab9471 were verified per package at the time; the full
`go test -race ./...` was re-run at 32ab9471 (2026-09-25): clean, 79 packages. Regression tests for D7/D4, L1, A1
and A2 were confirmed to fail on the previous code; for G1, FM2/FM5 and P1 the old-code failure follows from the
code (assert panic, swallowed error, 500) but was not re-run.

Sweep fixes (b1492830 → 0d51f359) and layouts fixes (5fe2dc13 → cdbdd000): every regression test was run
against the old code by reverting only the fix, and failed there with the documented symptom (FM6 also under
`-race`: 13 data races; FM10 with the settings-form shape: 3 comments → 1), then passed with the fix. The JS
suite (360 tests) passes with the wizard change, and the bundle diff is only the rebuilt chunk.

Final full run at cdbdd000 (2026-09-25): `go test -race ./...` clean (79 packages).

Note: on a machine short of memory the `core/form` test binary's compile can be killed;
`go test -p 1 -gcflags='-c=1' ./core/form/` builds it reliably.

Run with `GOWORK=off` when inside a Go workspace that does not include this module.

| Check | Result |
|---|---|
| `go build ./...`, `go vet ./...` | clean |
| `go test ./...` | clean |
| `go test -race ./...` | clean (last full run at cdbdd000; `-p 2 -gcflags=-c=1` to fit in memory) |
| `npm run test:js` (362 tests) | clean (run `npm ci` first). |
| Frontend assets | rebuilt with `npm run build` for T1's `table.js` change (f594eed6). Rebuilding the base commit reproduces the committed bundle byte-for-byte, so the diff is only this change. CSS is unchanged. |

