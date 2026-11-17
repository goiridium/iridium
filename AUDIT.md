# Iridium-core Hardening Audit

Branch: `audit/hardening` (worktree `.worktrees/iridium-core-audit-hardening`, based on `main` @ 962ee879).
Dirty changes on `main` were intentionally **not** included.

**Complete (2026-10-03).** Apps should target **`audit/complete`**, frozen from the final tip of `audit/hardening`
after the final checks; `audit/alpha-candidate` is updated to the same tip. Branches and the final checks are in [Run
complete](#run-complete-2026-10-03-branches-and-the-pause-list).

The working notes this file cites (`audit-notes/`: each section's findings, regression runs, review verdicts and
checks) are not on the final branch; read them at `073a2fb3` on `audit/hardening`, or on the section branches.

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

### Phase 2

Phase 2 (round 1 solo auditors, then a pair per section) took the audit from iridium-core's most-used paths to
**every hand-written Go file, every `.templ` view and every hand-written `static/js` file read in full** (see
[AUDIT_COVERAGE.md](AUDIT_COVERAGE.md)), at the same hardening bar as phase 1: panics, data loss, wrong behaviour,
concurrency, error handling, edge cases and APIs that invite misuse, plus the security holes that turned up along the
way. It covers `core/form` + `core/formstate` + `core/field` in depth, `core/table` + filters + columns,
pages/panels/widgets and the Widget API rename (owner request 3), sessions/auth/network/middleware/notifications,
rules and actions, bootstrap/config/both drivers, the CLI/generator/scaffold/i18n/test servers, and (section 7, owner
requests 1 and 2) the browser side: Alpine's CSP build, htmx 4 under the policy, the policy itself, history and
navigation, and accessibility. Section 8 closed the open list with the owner's decisions Q16–Q34 and took in the
owner's own fixes from the alpha candidate; section 9 fixed what the owner reported after the pause. Sections 10 and 11
fixed what the final checks found (two flaky e2e tests that hid real bugs, and a data-loss regression in section 8's
date fields), and section 12 took in the owner's upload fix with its follow-ups.

Round 1, sections 1–12 and the owner's fixes added **281 finding rows**: **258 fixed** (25 P1, 91 P2, 133 P3, and 9
unrated: the owner's eight and the Widget API rename; 38 of them security fixes), 7 documented, 11 accepted after
checking, and 4 `FLAG` and 1 `INPUT` left open, all closed since by the security audit's follow-up (see
[Still to fix](#still-to-fix-consolidated)). They also fixed all
20 rows phase 1 had left as `FLAG`. No P0 was found in phase 2. They came with **132 breaking changes** (each with a
one-line migration under [Breaking changes](#breaking-changes)) and owner decisions Q1–Q35 (under
[Decisions](#decisions); Q13–Q15 were taken for section 7, Q16–Q34 for the open list after section 6, carried out in
section 8, and Q35 for an owner fix after the pause).

Most important, in order:

1. **FM31 / FM20 (P1, security + data loss) — an edit form could save over another record, and lost every field it
   doesn't show, on every save.** The saved model round-tripped through form values (zeroing `form:"-"` fields,
   nil pointers and unexported decimals) and pinned the route's record ID under the wrong struct field name, so a
   form field on a tagged/`IDAware` ID could overwrite a different record. The model now starts from a copy of the
   loaded record.
2. **FM62 / FM34 (P1, data loss) — repeater rows lost every field they don't show, and a same-named nested
   repeater corrupted another repeater's rows, on every edit save.** Rows now carry their record origin and start
   from the stored row.
3. **AC1 / D9 / D15 (P1/P2, security) — an action's `Can`/`Hidden`/`Disabled` only guarded its callback route, not
   its modal form's routes; a scoped `GormDriver.Delete`/`Upsert` with no key condition could delete or overwrite
   an entire tenant's data.** All three are fixed with regression tests over the shared driver suite.
4. **FM50 / T21 (P1, security) — a remote-search select and an inline table column accepted any submitted value,
   not just the options offered,** letting a forged key point at another tenant's record or store a value a role
   should not be able to pick.
5. **T22 (P1) — Back after any table search, filter, sort or page showed the wrong page.** The table rewrote the URL
   with an empty history state, and htmx restores only the entries whose state says it wrote them, so opening another
   page and pressing Back left that page on screen under the table's address. Every admin user hit it; the table now
   keeps the entry's state.
6. **AU3 / AU6 / AU7 (P2, security) — `AppKey` was accepted at any length (forgeable session cookies), and every
   safety default (secure cookies, internal asserts, HSTS) keyed off an `AppEnv` that defaulted to development.**
   Owner decision Q10: only an explicit development `AppEnv` relaxes the defaults now; the app refuses to start with
   a short key.
7. **D16 / T20 (P2; T20 security) — one resource's tenant scope reached every other user of `gormdriver.Get[T]`, and
   a disabled table filter meant to keep a user to one scope was bypassed by editing the URL.** `Get` now builds a new
   driver on every call (Q16), and every table route applies a disabled filter's default instead of the request's
   value (Q18; hidden filters still take request values, and filters are documented as not access control).
8. **WG4 / WG8 (P2, security) — a widget hidden from a user still served its routes** (a hidden table widget's
   rows were still fetchable); owner decision Q4 now refuses them like a failed action `Can`.
9. **AU8 / CL7 / CL9 (P2, security) — the framework had no login throttling, and the example login page's limiter
   could be bypassed with parallel requests and its blocks evicted by an attacker's own fresh addresses.** Section 6
   fixed the example's limiter; section 8 replaced it with throttling inside `LoginUser` (failures per identifier and
   address, per identifier and per address, reserved before the account lookup), a cap on concurrent password checks
   and cost-12 hashes (Q27).
10. **CL23 / S6-5 (P2, security) — panel and page middleware setters kept the caller's slice**, so a list reused
    with spare capacity could make one panel run another panel's access check instead of its own.

See [Phase 2 run log and handoff](#phase-2-run-log-2026-09-25-and-handoff) for the section-by-section records (files
read, findings, regression verification, breaking changes and checks at each merge), the [Temporary ID
map](#temporary-id-map) from the working notes' IDs to the final ones above, and [Still to
fix](#still-to-fix-consolidated) for what remains `FLAG`/`INPUT`.

### Phase 1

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

Decisions: Q1 and Q2 were delegated and are implemented (see Decisions). Q3 was a deployment note (an app running
with any `AppEnv` other than `"production"` kept internal asserts on, so every remaining `logger.Assert` panicked);
phase 2's Q10 superseded it: asserts are off for every `AppEnv` that isn't a development value.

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
- [x] 2026-11-09: security audit of the whole repository (the owner's security-audit skill; its report is kept
  outside the repository). Fixed D22–D24, T56–T58, FM169, FM170, AC19, AU21, NW19, NW20 and A7; flagged FM173–FM175,
  BR38, BR39 and BR41; INPUT D25, FM171, FM172, NW21, PG39 and BR40
- [x] 2026-11-10: NW21 and PG39 fixed with their recommended options, on the owner's go-ahead
- [x] 2026-11-10: the rest of "Still to fix" closed: F4, FM101, BR16, FM118, FM173–FM175, BR38, BR39 and BR41 fixed
  as sketched; D25, FM171, FM172, BR40 and T53 fixed with the owner's chosen options; AU11 kept and documented. A
  rebuild with the locked Tailwind CLI showed that `npx --no` ate the tools' flags (fixed with `--`) and that the
  committed stylesheet had come from an older Tailwind theme (the shipped font stack is now declared in the source)
- [x] 2026-11-10: the security audit's deferred areas reviewed on the owner's go-ahead (notification inbox and
  actions, the SSE stream and its cost, view-only forms, checkpoint reuse, the repeater's duplicate command). Fixed
  NT22, NT23, NW22–NW24, AU22, FM176 and FM178; documented FM177. The inbox, the SSE cost and checkpoint replay held
  up (notes in the security audit's report). The dependency check it could not run offline: DEP1–DEP3, no
  reachable advisory
- [x] 2026-11-10: DEP1–DEP3 upgrades applied on the owner's go-ahead (DOMPurify 3.4.17 with a rebuilt bundle, Vite
  6.4.6, source-map-js 1.2.2, `x/net` 0.62.0, brotli 1.2.7), merged into `main` and released as v0.1.0-alpha.22
- [x] 2026-11-10: DEP3's `go` line: `go.mod` requires Go 1.27.2 (owner's decision)
- [x] 2026-11-10: the pre-beta re-check's open items, on the owner's go-ahead. Its list (2026-11-04) was never
  committed and its IDs were reused since, so its findings have new ones: FM179–FM189, T59, T60, PG40, PG41,
  AU23, AU24, S9, NW25, WG20, BR42 and CL31 fixed.
- [x] 2026-11-11: the module path moved to `github.com/goiridium/iridium` on the owner's go-ahead (DEP4): the
  repository's old organization name, `iridiumgo`, is held by nobody. The icons module's path is still in it (DEP5,
  flagged).
- [x] 2026-11-15: owner-reported fixes: T62 (rounded corners of a table without header bars), T63 (sort icons
  change in place), T64 (a shorter result keeps the reader's place), T65 (one-row table top bar) and BR43 (tab
  strips scroll on one row)
- [x] 2026-11-16: T66 (a multiple filter whose values add up to more than `MaxLength`), on the owner's go-ahead
- [x] 2026-11-17: FM190–FM194 (a select's keyboard use: focus on opening, typeahead, the first key typed, keys
  typed in the open list, choosing the chosen option again), reported by the owner; FM195 (the arrow keys in a
  select's search box moved two options), found while fixing them
- [x] 2026-11-17: T77 and T78, two e2e specs that failed on every Chromium run: one clicked a page number that T61
  hides at its width, the other hit-tested corners that Chromium 147 paints rounded but hit-tests square. No product
  change. (T67–T76 are taken on the unmerged `claude/iridium-improvement-ideas-f5439e`.)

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
| D9 | **P1** (data loss) | gormdriver/driver.go `Delete` | `Delete` with no models, or only models with a zero ID, on a `WithGlobalQuery`-scoped driver (a tenant scope) built no key condition: GORM's own WHERE-required guard was satisfied by the scope's own WHERE, so the whole scope was deleted. A nil model panicked. `Delete` now builds its own key condition and refuses (error, nothing deleted) a keyless model or an empty call; bulk actions also refuse an empty selection (400) before reaching the driver. | FIXED 8bf94191, 8982a65b |
| D10 | P2 | gormdriver/driver.go default filter, `DefaultSearchQuery` | The default filter and search used the Go field name as the SQL column (only sort mapped it through the schema): a multi-word field (`CountryCode`) failed every filter/search with "no such column", and on Postgres every default filter failed (quoted names are case-sensitive there). Fields now resolve through the schema; a relation path (`User.Name`) is refused with an error naming the custom query to register. | FIXED 66230e8c |
| D11 | P2 | slicedriver/driver.go `applyFilters`; gormdriver default filter; core/driver/drivertest | (Round 1 TBL-14, driver half.) The two drivers disagreed on default-filter matching: the slice driver matched as a case-insensitive substring (`Status=active` also returned `inactive`), the GORM driver compared raw text with `IN` (a switch filter's `"true"` never matched a SQLite boolean column), and neither handled a `driver.Valuer` field (`sql.NullString` etc.) or a time filter consistently. Both drivers now match a field equal to one of the values, compared in the field's type; an unreadable field or a `sql.NullTime`-based field is a refused default filter; a filter without values is skipped. Shared suite cases hold both drivers to it. Remaining text/time matching is INPUT (see D17). | FIXED 8ffa038a, 6cc4db32 |
| D12 | P3 (P2 on Postgres) | gormdriver/driver.go `DefaultSearchQuery` | The search value went into the LIKE pattern unescaped (`%`/`_` acted as wildcards), and case-folding was SQLite's ASCII behaviour rather than a documented rule; a number column has no LIKE on Postgres. Now `LOWER(col) LIKE LOWER(pattern) ESCAPE '!'` with `%`, `_` and `!` escaped, and a non-text column cast to text. | FIXED 8490fcc1 |
| D13 | P2 | gormdriver/registry.go `NewGormDriver`, `SetGlobalDB`, `Get` | `NewGormDriver` set the registry's database behind a `sync.Once`, so the first GORM driver ever built fixed every `Get[T]`'s database and a later `SetGlobalDB` (a real app database after an audit-log or replica driver) was silently ignored. `NewGormDriver` no longer touches the registry; `SetGlobalDB` sets it and a later call replaces it for drivers not yet handed out. | FIXED 9a5be4e2 |
| D14 | P3 | gormdriver/driver.go `Update` | `Update` on a record outside the scope (or missing) returned a plain error instead of wrapping `driver.ErrNotFound` as the slice driver does, so `errors.Is` checks differed by driver. Both now wrap it. | FIXED b070a8b9 |
| D15 | **P2** (security) | gormdriver/driver.go `Upsert` | A scoped (`WithGlobalQuery`) `Upsert` ran `INSERT ... ON CONFLICT DO UPDATE` with no WHERE: a key belonging to a record outside the scope (tenant B) was overwritten and moved into the scope (tenant A), including undeleting a soft-deleted row. `Upsert` now checks the key inside and outside the scope (unscoped, so soft-deleted rows are seen) in the write's transaction and refuses one that exists only outside it; a composite-key model is refused. | FIXED 14f25eb0, c7595a9e |
| D16 | P2 | gormdriver/registry.go `Get[T]` | `Get[T]` hands every caller the same driver, so `WithGlobalQuery`/`WithFilter`/`WithSearch`/`WithSort`/`WithAfterSave` configured by one resource applies to every other `Get[T]` user, and a second `WithGlobalQuery` replaces the first. Section 8 (Q16): `Get` builds a new driver on the `SetGlobalDB` database on every call. Breaking change. | FIXED d4923957 |
| D17 | P2 | driver.Filter contract (slicedriver + gormdriver) | (Round 1 TBL-14, remainder.) The driver sees only a filter's name and values, not its type, so every default filter matches by equality — right for option filters (select/tab/switch, fixed in D11) but a text filter still matches only the exact value and a time filter is refused until it has a custom query. Section 8 (Q17): documented in docs/table-filters.md (filters match exactly, a time filter needs `WithFilter`, match modes are later work; disabled vs hidden filters; filters are not access control). | DOCUMENTED cd069771 |
| D18 | P2 | core/driver/gormdriver/driver.go `query` (id tie-breaker) | (Docs rewrite P13.) The driver breaks sort ties by the record's id, written as a bare `id`, so a `WithGlobalQuery` that joins a relation (`Joins("Customer")`) failed every query with "ambiguous column name: id". The tie-breaker is qualified with the model's table. | FIXED 094050015 |
| D19 | P3 | core/driver/slicedriver/driver.go `Create`, `Upsert` | (Docs rewrite P16.) The slice driver computed its next ID once, when it was built, so a record appended to the slice outside the driver had its ID handed out again by the next `Create` or `Upsert`. Both move the next ID past every numeric ID in the store, under the write lock, before assigning one. | FIXED 0b410e19c |
| D20 | P3 | core/driver/slicedriver/driver.go `NewPtrSliceDriver` | (Docs rewrite P17, comment only.) The pointer slice driver stores the pointers `Create`, `Update` and `Upsert` are given, so a model changed afterwards changes the stored record outside the lock. Copying would break the stable identity the driver exists for, so its doc comment says it. | FIXED 144e60bf2 |
| D21 | P3 (build time, binary size) | core/driver/slicedriver/driver.go | (Compile-time work, 2026-10-22.) A slice driver's filtering, searching and sorting were methods of the generic driver, so every model a slice driver served compiled and linked its own copy. They are now functions that read a row through reflection and call the driver's `WithFilter`, `WithSearch` and `WithSort` queries through adapters made when they are registered, so they are compiled once; the driver's API is unchanged. `test/linkcheck` `TestSliceDriverQueriesLinkOnce` fails if a model links them (6 functions before). On a target application: binary 81.2 → 81.0 MB (61.2 → 61.1 MB stripped). | FIXED (`perf/lazy-table-views`) |
| D22 | **P2** (security) | gormdriver/driver.go `applyScope`, `applyGrouped` | (Security audit, 2026-11.) GORM keeps a statement's `Where` and `Or` calls in one flat list and joins a lone `Or` to whatever comes before it, so a `WithGlobalQuery` scope or a `WithFilter` query written as `Where(a).Or(b)` combined as "scope AND a OR b" or "a OR (b AND key)": a filtered table listed another tenant's rows, and `FindByID`, `Update` and `Delete` under such a scope reached every row matching `a`. The conditions each scope, filter and sort callback adds are now one parenthesised group. Breaking change. | FIXED ea74a05c9 |
| D23 | **P2** (security) | gormdriver/driver.go `checkUpsertScope` | (Security audit, 2026-11.) D15's check refused a model without a single primary key by testing for a missing prioritised key, but GORM prioritises a field named `ID` within a composite key such as `(TenantID, ID)`: the check looked keys up by `ID` alone and `INSERT ... ON CONFLICT` overwrote another tenant's row with the same `ID`. A scoped `Upsert` now requires exactly one primary key field. Breaking change. | FIXED bb03e64c2 |
| D24 | P3 (security) | slicedriver/driver.go `Update`, `Upsert`, `Delete` | (Security audit, 2026-11.) A scoped slice driver checked visibility by ID and then wrote to, or removed, the first row in the store with that ID, so a row outside the scope that shared an ID with a visible one, and came first, was replaced or deleted instead. Writes go to the visible row's index, and `Delete` removes only visible rows. | FIXED 1f63f9d6e |
| D25 | **P2** (security) | gormdriver/driver.go `Create`, `Upsert` | (Security audit, 2026-11.) GORM saves associations by default, and the scope is only a WHERE on the parent statement: a scoped `Create` or `Upsert` given a model whose has-one or has-many rows carried primary keys upserted those rows by key (moving rows outside the scope under the new parent) and inserted many2many join rows. The owner chose option (a): a driver with a global query omits `clause.Associations` from `Create` and `Upsert` unless it opts in with `WithAssociations()`. Breaking change (a scoped write no longer saves relations). | FIXED 994c24991 |

### Tables (`core/table`)

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| T1 | P1 | table_resolvers.go list resolver; paginator.templ; table.js `handlePaginationKeydown` | A paginated table on a page that no longer exists (rows removed by a bulk delete or a live refresh, or a stale page restored from the URL / localStorage) rendered **"no records"** while the footer showed the clamped last page; Prev then went to `page - 1` of the stale client page, so it looked stuck. The server now re-queries the last page with rows (not infinite tables — an empty page past the end is their end-of-data signal), and prev/next buttons and the arrow-key shortcut go to absolute rendered pages. | FIXED d350f7d2 |
| T2 | P1 | table_definition.go `actionModelDriver` | Row / bulk / header / grouped / click actions copied the table driver **when attached**. `NewTable(nil).RowActions(...).DriverFn(...)` (or `.Driver(...)` after actions) left every action with a nil driver → "row action requires a driver" (assert panic in development). The action driver now reads the table driver at request time. | FIXED f0ccf82b |
| T3 | P1 | action_resolvers.go, row_grouped_actions_resolvers.go | Record lookup failures in row / menu / click / header-record actions were `logger.Assert`, which **panics whenever `AppEnv` isn't production**. A row removed between render and click (another user, live refresh, auto-remove) gave a 500 + stack trace instead of 404. Now a debug log + the existing 404. | FIXED f0ccf82b |
| T4 | P2 | action_resolvers.go bulk factory; slicedriver / gormdriver `FindByID` | A bulk selection containing a row that no longer exists failed the whole action (**500** on `main`). **Decided (Q1):** rows the driver reports as missing — deleted, auto-removed, or moved out of the table's scope (e.g. a row that no longer matches the table's filter scope) — are skipped; the action runs on the rest and the user gets a warning toast ("Some selected rows were skipped" / "No longer available: N. The action ran on the rest of the selection.", translated in all 9 locales). If every selected row is gone → 404 and the callback does not run. Any other lookup error still fails the whole action. Both built-in drivers now wrap the new `driver.ErrNotFound`, so a missing row can be told apart from a driver failure (asserted in the shared driver suite). Custom drivers that don't wrap it keep the conservative whole-action failure. The toast is sent as an `HX-Trigger` `notify` event (checked in the response header; htmx 4 dispatches it on `document` if the bulk button was swapped out) — not clicked through in a browser. | FIXED f0ccf82b, aefab00f |
| T29 | P2 | core/action/actions/action_resolvers.go `registerTableHeaderAction`; core/attributes/action.go | (Docs rewrite D16, owner decision 2026-10-11.) A table header action's callback saw an empty `TableRequest` and no `TableFEID`: its button posted a plain URL (no attribute strategy), while a row action's wraps the URL in the table's current state, so an export could not honour the user's search or filters, though the generated `HeaderAction` alias promised "the current table's state". Header actions now post that state too, and their context reads the search, filters, sort, page and front-end id from it. | FIXED 50b6802cb |
| T30 | P3 | core/action/actions/action_resolvers.go (row and menu action context factories); core/attributes/action.go; network/request/table_request.go | (Docs rewrite D17.) `RowIndex` is promised to row and grouped-menu action callbacks, but only the render set it, so every callback saw 0. Each row's action buttons now post their row's index (`hx-vals`), and the context reads it as a hint: a malformed or negative index is 0, and the record is still the action's `Model`. | FIXED 9c691f180 |
| T31 | P3 | view/core/field/layout/menu_action.templ; static/iridium.css; core/action/actions/menu_action_resolvable.go | (Docs rewrite D18.) A grouped or context menu item rendered a hard-coded `<button class="ir-menu-item">`: `Destructive()` looked like any other item, and a link action (`IsHTMLLink`) was a button. The item now carries its style as `data-style` (a destructive item is coloured as a danger) and a link action renders an `<a>`. A menu item has one size, and styles other than Destructive look the same in a menu; the setters' doc comments say so rather than being removed. | FIXED 2d073aa91 |
| T32 | P3 | core/context/ctxTable/table_bulk_action.go | (Docs rewrite D36/T3.) A bulk action's context had no `RefreshTable()`, unlike a header action's (`ctxTable.Table`) and a row action's, so a bulk action that changed rows had to build the `refresh-table` trigger itself. It has one, which keeps the response's other triggers. | FIXED 9ac0fe13b |
| T33 | P3 | core/table/table_definition.go `Columns` | (Docs rewrite D36/T7.) Two columns of the same name in one `Columns` call collapsed silently into the first's position with the last's definition, losing the first. It asserts (a development panic, logged in production). A later `Columns` call still replaces a column of the same name, as documented. | FIXED cb462a4a7 |
| T34 | P3 | core/table/column/column_concrete.go `NewColumn`; column_resolvers.go; interfaces.go | (Docs rewrite D36/T8.) `NewColumn` made a sortable column with `WidthStr: "w-4"`, while a resolved column is sortable only after `Sortable()` and no view read `WidthStr`. `NewColumn` takes a resolved column's defaults, and `WidthStr`/`GetWidth` are removed from the column concrete and `IColumnConcrete`. Breaking change (for code reading the width, which did nothing). | FIXED 4577fc530 |
| T35 | P3 | tools/generate_builders/templates/resolvable_column_fields.go `Relationship` | (Docs rewrite D36/T9.) A column's `RelationshipNameStr` reached the driver's query (the GORM driver preloads it) but had no setter, so a column whose key isn't a path through the relation, such as a custom column reading the relation in its `StateFn`, couldn't load it. Each column has a generated `Relationship(name)`; a dotted key still loads its first part. AGENTS.md says when to use which. | FIXED 2117d20f9 |
| T36 | P3 | view/core/table/columns/icon_column.templ | (Docs rewrite D36/T10.) An icon column's `ComponentAttributes` replaced the icon's own attributes (`icon.Attributes` replaces the map), so a class set on the icon, such as its size or colour, was lost. They are merged over a copy of the icon's attributes, and a class is added to the icon's own. | FIXED fe2a13d6b |
| T37 | P3 | view/core/table/columns/image_column.templ, custom_column.templ; view/blocks/class.go; static/iridium.css | (Docs rewrite D36/T11.) An image or custom column rendered its own class and then the class given in `ComponentAttributes` as a second `class` attribute, which browsers ignore, so an image couldn't be enlarged; and `.ir-image-column` was outside the components layer (it beat any size utility) with preflight's `max-width: 100%` squashing it in a narrow column. The classes are merged (`blocks.MergeClass`), and the rule is in the components layer, crops the image (object fit cover), and neither shrinks nor is capped at the column width. The general case (inputs, buttons, the table root) is Q22, INPUT. | FIXED 0d257fc0e |
| T38 | P3 | core/table/table_definition.go; i18n/translations/*.go | (Docs rewrite D36/T14.) An empty table's default message was the select field's "no options" text (`fields.select.no_options`, "No results found"). It has its own key, `ui.table.empty` ("No records found"), in all 9 locales. | FIXED 99243d67f |
| T39 | P3 | core/table/column/components/custom_column_resolvable.go; tools/generate_builders/templates/resolvable_column_fields.go | (Docs rewrite D36/T12, comment only.) A custom column has no `ClickToCopy` or `MaxTextWidth`, on purpose, since it renders a component, not a text value; nothing said why. The type's doc comment and the template say so. | FIXED 932d51805 |
| T40 | P3 | core/table/table_definition.go `Reorderable` | (Docs rewrite D36/T13, comment only.) `Reorderable`'s comment read "enables (default) or disables", but a table is not reorderable until it is set. The comment says so; turning it on by default is left to the owner. | FIXED 3be0a9b68 |
| T41 | P3 | core/table/table_definition.go `LoadTableStateUsing`, `SaveTableStateUsing` | (Docs rewrite D36/T15, comments only.) Their comments said they opt into server-backed persistence, but they run only when the table persists (`Persist` or a true `PersistFn`). Turning `Persist` on from them would override a conditional `PersistFn`, so the comments say what they do. | FIXED 27eaf688e |
| T42 | P3 | core/table/column/column_cell.go; core/table/config/table.go; cmd/alias/templates/table.go; docs/table-pagination.md | (Docs rewrite, doc/comment mismatches.) `CellAttributes` said they go on the `<tr>` (they go on each `<td>`); the `IconColumn` alias was described as `BadgeColumn`; `ActiveFilterFooter` and `BulkActionsFooter` said "above the table" (they render below it); docs/table-pagination.md told custom drivers to call `ctx.PaginationBounds()` (a driver gets the page as the `Offset` and `Limit` of its `driver.Query`). Comments and docs only. | FIXED c682c9cef |

| T5 | P2 | column/components/text_column_instance.go `formatNumber` | Numeric text columns found the decimal separator by trimming `"1"` and `"5"` off a localised `1.5`, which only works for Latin digits. In **Arabic** (one of the 9 shipped locales) `1234567.50` rendered as `١٬٢٣٤٬٥٦٧١٫٥50` — the localised "1.5" spliced in, reading as a different number. The separator is now whatever sits between the digits, and the fraction uses the locale's digits. The test checks that every shipped locale reads back as the same number. | FIXED cce1da00 |
| T6 | P3 | action_resolvers.go, row_grouped_actions_resolvers.go, bootstrap/registry.go `RegisterAction` | After T3 removed the assert, every failed action record lookup was logged at **debug** — including real driver failures (a database outage looked like stale rows) — while the action handler logged every context-factory error, a routine stale row included, as an **error** without its cause (`RecordLookupError` keeps the driver error out of its public message). Stale rows are now debug, other lookup errors are logged as errors with the driver's cause (`core/internal/recordlookup`), and the handler logs 4xx rejections as warnings. The response is unchanged (404 for any lookup failure). (Sweep X9.) | FIXED 0d51f359 |
| T7 | P2 | column/components/badge_column_resolvers.go, badge_cell.go | Badge `Variant(Fn)`, `CustomColor(Fn)`, `PrefixIcon`, `PostfixIcon` were never resolved into the cell, so every badge rendered as the default primary badge with no colour or icon. Now resolved per cell. | FIXED f2bd2ad |
| T8 | P2 | static/js/components/table.js | The footer page-size select dispatched `table-pagination:change` on the window, so changing one table's page size changed and reloaded every table on the page. Now a root listener scoped to the table. | FIXED daae0c9 |
| T9 | P2 | table_state.go, network/request/table_request.go, table.js | `PerPage` documents its first option as the default, but a request without `per_page` always used 10, and the client omitted `per_page` when it was 10 (so a user could not pick 10 again once away from it). New `TableRequest.PerPageSet`; the table falls back to its first option and the client always sends `per_page`. | FIXED 08e145b |
| T10 | P2 | table.js, select.js, date_picker.js | `table-filter:clear` carried only the filter name, so a same-named select filter in another table reset its display, and any date picker with that name reset too — including a form's own date field on the same page (saved empty afterwards). The event now carries the table id. | FIXED c85b1d6 |
| T11 | **P2** (security) | table.go `HandleInlineTableUpdate` | The inline update route ignored the column's `Exclude`/`ExcludeFn`/`IncludeFn`: a user the column is hidden from could still update it by posting directly when `AuthorizeUsing` passed. Now 404. | FIXED 868003f |
| T12 | P3 | table.go `HandleTable` | `GET <slug>/table` asked the resolver for a `templ.Component` but the resolver produces `*TableInstance[T]`: every request answered 500. Fixed to resolve the table instance like the data/rows routes. | FIXED aca7c11 |
| T13 | P3 | table_definition.go `PerPageFn`, `PaginationStyleFn` | Take `func(*ctxDriver.TableRow[T])` but store into a `Resolvable[*ctxDriver.Column]`: `SetFieldValue` asserts (panic in development) or silently ignores the callback (production). Section 8 (Q34): `func(*ctxDriver.Column)`. Breaking change. | FIXED e072be25 |
| T14 | P3 | column/column_resolvable.go `CellAttributesFn` | Same class as T13: takes `func(*ctxDriver.TypedColumn[T])` for a `TableCell` resolvable, shadowed by every component column's generated builder (only reachable via `.ColumnResolvable`). Section 8 (Q34): `func(*ctxDriver.TableCell[T])`. Breaking change. | FIXED e072be25 |
| T15 | P3 | view/core/table/table.templ `ActiveFilters` | Active filter chips show the raw filter key (`status_id: Active`), not the filter's translated label; sort chips already use column labels. Section 7: the table config names each filter and the chips show its label; a render test reads the names from the rendered config (RV-58 note). | FIXED eeab2306, 54ac1d98 |
| T16 | P3 | table.templ initial state, table_state.go | Filters/sorts from the URL or `LoadTableStateUsing` for filters/columns that no longer exist (renamed/removed) go into the client state as chips the server ignores (localStorage restore already filters them). Section 7: the initial state holds only the table's own filters and sortable columns. | FIXED 937536bd |
| T17 | P3 | table_resolvers.go `ResolveBulkActions`; row/header action resolve | `resolved == nil` never catches a typed-nil `*ActionConcrete` from a failed resolve (a slug that can't resolve), so the next line dereferences it. Rare, needs a misconfigured slug. Section 8: `Resolve`/`ResolveRaw` return a nil interface for an action whose route can't resolve, and every caller leaves a nil action out (table header, row and bulk actions; page header, menu and navigation actions). Follow-up (RV-11): the panel's own header actions were still appended unchecked and panicked the navigation (every page's layout and the sidebar refresh); left out too. | FIXED 057b20fd, a248249d |
| T18 | P3 | column components image view | `<img src>` from data is attribute-escaped but not URL-sanitised; `javascript:` in an `<img src>` does not execute in current browsers. | ACCEPTED |
| T19 | P3 | table.js `updateBrowserURL` | Writes `{feid}_selected` into the URL but nothing reads it back, and it goes stale (selection changes don't update the URL). Hygiene. Section 7: no longer written; a stale one is removed from the URL. | FIXED e67817cb |
| T20 | **P2** (security) | filters: Disabled/Hidden; core/table/table_state.go `applyTableRequestLifecycle` | (Round 1 TBL-13.) Request values for a disabled or hidden filter are applied like any other, so a filter that "locks" a non-admin to a scope is bypassed by editing the URL. Section 8 (Q18): every table route replaces a disabled filter's request values (URL, the data and row routes' query, a `LoadTableStateUsing` state) with its default, or none, before `OnTableRequest`, the driver and the query; the disabled filter's chip keeps its default and a `Multiple` one is seeded as a list (RV-2). Hidden filters keep taking request values: a hidden filter is how a field's `Broadcast()` drives a table it doesn't show (the owner is to confirm this). The `Filters`, `Hidden` and `Disabled` docs say filters are not access control (S8-1 is the remaining gap, F4). Breaking change. | FIXED 164fc38e, 5bf26886, 7f50949d |
| T21 | **P1** (security) | table/column/components/select_column_resolvable.go `HandleInlineUpdate` | (Section 1, SC-1.) An inline select column stored a posted value outside its `Options`/`OptionsFn` (how an app limits which values a role may pick): the select dropped the value before validating it, so the implicit `In` rule passed on the filtered value and the handler stored the unfiltered one. The handler now answers 422 unless the field kept the posted value. | FIXED cbbab7d |
| T22 | **P1** | static/js/components/table.js `updateBrowserURL` | (Section 7, S7-1, found while fixing BR1.) The table wrote its state into the URL with `replaceState({}, ...)`, which wiped the state htmx stores on the history entry; htmx restores on Back only entries whose state says it wrote them. So after searching, filtering, sorting or paging any table, opening another page and pressing Back showed the table's URL in the address bar with the other page still on screen. Every admin user hits this. The table now keeps the entry's state. | FIXED b8d2912d |
| T23 | P2 | view/core/table/table_row.templ; static/js/components/table_row_action_menu.js | (Section 7, plan B1.) The row actions menu (`GroupedActions`) was positioned by a `:style` template literal, which Alpine's CSP build can't parse. Both ways of opening the menu (right-click and its trigger) use that element, so with `CSPMode` on every row actions menu opened at the page's top left corner. The view binds `menuPositionStyle()`, an object applied through the CSSOM; a new e2e page (`/test/city/row-menu`, left out of the sidebar) covers right-click and a resized column. | FIXED 755a4cfd |
| T24 | P3 | view/core/table/table.templ; static/js/components/table.js | (Section 7, plan B2.) The reset column widths control bound `Object.keys(columnWidths)`; `Object` isn't in the CSP build's scope, so the control never got its disabled state and every render raised an error. A `hasNoColumnWidths` getter replaces it. The same commit adds the guard test test/js/csp_directives.test.js: every static Alpine directive in the templ views is parsed with the installed CSP parser, and template literals, globals and `x-model` on a property are refused. | FIXED e03f4814 |
| T25 | P3 | view/core/table/table_row.templ, table.templ; i18n | (Section 7, plan F3 (b), templ SC-2.) Every row's selection switch had the id `select` and no name, the select-all box had none, and the search box had no name. Row boxes get their own ids, which include the table's id so two tables showing the same record don't share one (RV-37 note, 7f910b69), and names ("Select row", "Select all rows", "Search", 9 locales). | FIXED d15dfc9b, 7f910b69 |
| T26 | — (owner report) | static/js/components/table_row_action_menu.js, view/core/table/table_row.templ | (Owner report, 2026-09-30.) The row actions menu closed on every htmx swap on the page: a stored notification arriving over SSE refreshes the bell's count with a swap, so it closed a context menu the user was reading. The menu now closes only when a swap replaces its row or the menu itself (a table refresh, a page change), and still closes when a swap's targets can't be read. | FIXED edcff850 |
| T27 | P2 | static/js/components/table.js (infinite scroll boundaries) | (Section 10, found by the final checks' flaky "upward flick" e2e test; predates the audit.) After a fast scroll back to the top of an infinite table with a full window (ten pages), the table never settled: the forward boundary loaded page 11, which trimmed page 1, the upper boundary loaded page 1 again, which trimmed page 11, and so on, about 60 requests a second for as long as the page stayed open. The forward boundary already stayed idle while the user scrolled up, but only until page 1 was loaded. It now also stays idle while scrolling up with a full window; scrolling down re-arms it, and a window with room still grows forward. | FIXED fe332bb6 |
| T28 | P3 | core/page/panel/table_page.go `NewTablePage`; bootstrap/registry.go | (After the run, owner report.) A table renders through views registered per model type, and only an explicit `batch.RegisterUserType[Model]()` registered them. An app that skipped it (`make:resource` never wrote it) got a table page without its table, and the rows route answered 500 ("no named view registered for type *table.TableInstance[...]"). `core/table` can't register the views without an import cycle, so `NewTablePage` does; table pages and resource lists work without the call, and apps that make it are unaffected. A table widget for a model with no table page still needs it; the missing-view error for a generic payload now says so. | FIXED f5dacf76 |
| T43 | P2 | static/js/components/table_row_check.js | After a bulk delete refreshed a table with a morph, row checkbox components kept the deleted records' IDs. Selecting all again updated the count and bulk-action payload correctly, but Alpine unchecked the visible boxes; clicking one could also toggle a deleted ID. Each checkbox now reads its current `data-row-id`. The regression covers selecting all, deleting the visible rows, selecting the refreshed rows, deselecting one, verifying the exact IDs received by a second bulk action, and deleting the remaining rows. | FIXED d5ed3899 |
| T44 | P3 | view/core/table/table_footer.templ; static/iridium.css `.ir-table-footer-center` | (Owner decision.) The page-size select had moved beside the record total on the left of the footer (1d6477dd). It is back in the footer's centre, after the centre hooks. | FIXED (this commit) |
| T45 | P3 (build time, binary size) | core/table/table_instance.go, table_row.go, table_resolvers.go; core/table/column/column_instance.go, interfaces.go, components/*_column_instance.go; core/table/filter; core/widget/table; view/core/table, view/core/widgets; bootstrap/views/defaults | (Compile-time work, 2026-10-22.) A table's views (the table, its rows, cells and tab filter, and a table widget) were generic in the model, so every model with a table compiled and linked its own copy (266 functions for a small table) and had to register them: PG35 made that registration explicit, so a table widget built from `table.NewTable` for a model without a table page rendered the missing-view error until the app called `batch.RegisterTableViews`. The views now take non-generic payloads: `table.TableInstance` and `table.TableRowInstance` (columns and filters as the non-generic `column.IColumnHeader`, `column.IColumnCell` and `filter.ITableFilterView`), a column's `Cell` with its kind's data (`components.TextCell`, ...), `filter.ITabFilterView` and `widget/table.TableWidgetInstance`. They register once with the default views, and `batch.RegisterTableViews` is removed again (`bootstrap/views/typed` stays, see T46); the generated `Table` and `TableWidget` helpers are as before PG35. `test/linkcheck` `TestTableViewsLinkOnce` fails if a model links table view code (266 functions before), and `core/widget` `TestTableWidgetOfAModelNothingRegisteredRenders` renders a table widget for a model nothing registered (the error before). Breaking change (see Breaking changes). | FIXED (`perf/lazy-table-views`) |
| T46 | P2 | core/table/column/components/*_column_instance.go `Component`, *_column_resolvers.go; core/table/filter/tab_filter_concrete.go `Component`; bootstrap/views/typed | (Review of T45.) A column's and a tab filter's views took the model-free cell and `filter.ITabFilterView`, so the view registered for a model's own `*components.TextColumnInstance[Model]` (or another kind's) or `*filter.TabFilterConcrete[Model]` was never asked: an app's `OverrideView` for one model's column or tab filter still compiled but was ignored, and `ViewFor` for those types found nothing to wrap. Each column instance and tab filter again renders through a view of its own type, registered once when it is built, which renders the shared one; an override for the type replaces it as before. `bootstrap/views/typed`, removed by T45, is back: `ColumnViews` and `FilterViews` register those views for a model, and `TableViews` and `WidgetViews` register nothing, since those views register once. A model with a table links a few small functions more (8, 1.9 KB, for a text and a badge column and a tab filter). `core/table` `TestColumnAndTabFilterViewsOverriddenForTheirModelRender` fails on T45 (the overrides were ignored) and passes on main. | FIXED (this commit) |
| T47 | P3 | view/core/table, view/core/widgets; core/table/table_instance.go, table_row.go; core/widget/table | (Review of T45.) The table, row and table widget views take `*table.TableInstance`, `*table.TableRowInstance` and `*widgetTable.TableWidgetInstance`, the same for every model, so an override of one of them applies to every table and none can be made for one model; an override for the old generic types no longer compiles. Options: (a) keep it, as the breaking change documents (current); (b) make the payloads generic again, which undoes most of T45 (a small table's model linked 266 functions of view code, a target application's binary 85.0 → 98.0 MB); (c) a per-model forwarding view as T46 does for columns, which needs the generic type back under its old name and so also breaks code written against T45. Recommendation: (a); the compile error names the type, and overriding a whole table view is rare. | INPUT |
| T48 | P3 | static/js/components/table.js `updateInfiniteTableHeight` | (Owner report, 2026-10-28.) An infinite table painted once at full height, every server-rendered row, then snapped to its capped height: on most reloads and on rapid sidebar navigation. The height is measured from the rendered rows, and the measurement waited for Alpine's `$nextTick`, a timer, so the browser painted the uncapped table first. `init` now measures in a microtask, before that paint; a table still hidden waits one tick for layout as before. `table_infinite_refresh.test.js` checks the measurement needs no timer, and the e2e test `never paints taller than its capped height while the page loads` records every frame of three reloads and three navigations (the old code painted a 595px frame before 412px). | FIXED (this commit) |
| T49 | P3 | static/iridium.css `.ir-table-body` | (Owner decision, 2026-10-28.) Every table's rows faded in from transparent over 180ms whenever its body was rendered: on each page load, navigation and full refresh. The fade is removed; the skeleton and loading overlay keep theirs. The e2e test `rows appear at full opacity rather than fading in` checks every frame of a load and a navigation to a paginated and an infinite table. | FIXED (this commit) |
| T50 | P2 | view/core/table/table_footer.templ; static/iridium.css `.ir-table-footer`, `@container table-footer` | (Demo review, 2026-11-03.) Since T44 the footer is three columns (`1fr auto 1fr`) with the page-size select in the middle, but the page numbers still appear once the whole footer is 640px wide. The paginator then gets less than half the footer: in a 750px table widget with 14 pages the select covers the previous-page button, and on a phone the select covers "Total: N records". Clipping the right cell doesn't help, because the select's centred column overlaps it. The footer now flows (total, select, then the paginator in the room left, wrapping rather than overlapping) and centres the select only once the table is 1080px wide, room for a full paginator on either side. The paginator shows its page numbers by the width of its own cell (`container: table-paginator`, 480px), not the footer's. `test/e2e/tests/table_footer_layout.spec.ts` checks that the parts never overlap from 360 to 1400px and that a wide footer centres the select; on the old CSS the select covers a page button at 760 and 1000px. | FIXED (this commit) |
| T51 | P2 | core/tools/contrast.go `ContrastTextColor`; core/table/table_row.go `Attributes`; core/table/column/components/badge_column_instance.go `badgeCustomStyle` | (Demo review, 2026-11-03.) `RowBackgroundColor(Fn)` always adds a text colour, and `ContrastTextColor` returns black for any colour it can't parse as hex. So a `color-mix(...)`, `rgb(... / 10%)`, `oklch(...)` or `var(--x)` row tint gets `color: #000000`, which can't be read in dark mode. The same happens with a bare non-hex `CustomColor` on a badge. A translucent `#RRGGBBAA` is treated as opaque. The doc comments promise a "contrasting text colour" for any CSS colour. The demo's tinted order and bench rows were unreadable in dark mode. A text colour is now added only for an opaque hex colour (`tools.OpaqueContrastTextColor`); any other row tint or badge colour keeps the theme's or the badge's own text colour. `TestRowBackgroundColourSetsTextColourOnlyForOpaqueHex` (`core/table`) and the new `badgeCustomStyle` cases fail on the old code. | FIXED (this commit) |
| T52 | P3 | i18n/translations `ui.table.total_records` | (Demo review, 2026-11-03.) The footer reads "Total: 1 records" for one record: the key takes the count as `%s` and has no singular. A new `ui.table.total_records_one` key, translated in the nine locales, is used for one record. `TestFooterRecordTotalIsSingularForOneRecord` (`view/core/table`) checks English and French. | FIXED (this commit) |
| T53 | P3 | core/table/column/components/config/badge_variant.go; static/iridium.css `.ir-badge` | (Demo review, 2026-11-03.) `BadgeDefault` and `BadgePrimary` are the same class, so code that used Default as a neutral fallback next to Primary got two identical badges, and there was no neutral, success or warning variant. The owner chose options (b) and (c): `BadgeDefault` stays Primary and says so, and `BadgeSuccess`, `BadgeWarning` and `BadgeInfo` use the theme's `--success`, `--warning` and `--info` tokens, for badge columns and display badges. | FIXED 18a2effb6 |
| T54 | P3 | view/core/table (top bar); static/iridium.css `.ir-table-topbar` | (Demo review, 2026-11-03.) A live table with no search, filters or toolbar actions still renders a full top bar, about 52px tall, that holds only the live indicator dot. On the dashboard, control room and fulfilment floor, each live table widget opens with an empty-looking row. The pause toggle no longer earns a top bar on its own: it sits after the title in the title header, or at the start of the footer when there is no title (`LiveToggleInTitle`, `LiveToggleInFooter`); a top bar with other controls keeps it as before. `TestLiveToggleAloneLeavesNoTopBar` (`view/core/table`) fails on the old view. | FIXED (this commit) |
| T55 | P3 | static/iridium.css `.ir-table-title-header` | (Demo review, 2026-11-03.) The title header is a three-column grid (`1fr auto 1fr`) with no narrow fallback. With a `TitleDescription` in a narrow widget, or on a phone, the description becomes a tall column about four words wide next to the title. A table narrower than 560px (its `ir-table` container) stacks the title, centre and description, left-aligned, hiding an empty cell; wider tables keep the three columns. `test/e2e/tests/table_title_header.spec.ts` fails on the old CSS for a 340px table. | FIXED (this commit) |
| T56 | **P2** (security) | core/table/table_state.go `applyTableRequestLifecycle`, network/request/table_request.go `BoundTableRequest` | (Security audit, 2026-11.) A request may carry twenty filters, and any `filter[NAME]` key counts. The disabled-filter lock was appended after the request's filters, and with an `OnTableRequest` hook the result was cut to twenty again, so twenty keys naming no filter pushed out the lock (data and row routes) and any filter the hook set (every route): a user held to their own rows by a disabled filter saw everyone's. The cap applies only to client and stored state; the hook's result is bounded without dropping filters, and locked filters go first. | FIXED 353f3c6b7 |
| T57 | P3 (security) | core/table/table_definition.go `RowActions`, `BulkActions`, `HeaderActions`, `GroupedActions` | (Security audit, 2026-11.) The setters replace their actions, but each call appended its actions' routes and kept the earlier ones: an action replaced away was no longer rendered, yet a POST to its route ran its callback, guarded only by its own `Can`, `Hidden` and `Disabled`. A setter now drops the routes its previous call added (with AC19). Breaking change. | FIXED 871fe103a |
| T58 | P3 (security, XSS) | core/table/table_resolvers.go (row click URL) | (Security audit, 2026-11.) A row's `ClickURL`/`ClickURLFn` value went into its `hx-get` unchecked, and htmx runs a `js:` or `javascript:` request URL as script (in `CSPMode` too: the row carries the page nonce). A `ClickURLFn` returning a value from the record let whoever set it run script as whoever clicked the row. A URL `templ.URL` would refuse now leaves the row unclickable. | FIXED e056d09ac |
| T59 | P3 (docs) | core/table/column/components/select_column_resolvable.go | (Pre-beta re-check, docs N4.) A select column is editable only with `UpdateUsing`, and its default authorization asks the model's "update" gate or policy; the comments didn't say so, so a column without either was read-only for no visible reason. The constructor, `UpdateUsing` and `AuthorizeUsing` comments say so. | FIXED 59ae4ffa0 |
| T60 | P3 (DX) | core/table/table.go `HandleTableRows` | (Pre-beta re-check, docs N5.) The rows route, which serves infinite scroll's next pages, answered the generic error even in development, where the data route answers with the cause. It answers as the data route does. | FIXED d70203311 |
| T61 | P3 | static/iridium.css `@container ir-table`; `test/e2e/tests/table_footer_layout.spec.ts` | (Owner decision.) Since T50 the page-size select was centred only once the table was 1080px wide, so in most tables it sat beside the record total. It is now centred from 560px; the paginator fits the cell it is left (prev/next only until that cell is 480px wide, then page numbers), and narrower tables still flow. The layout spec checks the select is centred at 760, 1000 and 1600px. | FIXED (this commit) |
| T62 | P3 | view/core/table/table.templ; static/iridium.css `.ir-table-container[data-no-header-bars]`; `test/e2e/tests/table_corners.spec.ts` | (Owner report, 2026-11-15.) A table container's rounded corners don't clip its rows, so that popovers can leave it. Without a title or top bar, the column header's square, tinted corners covered the rounded top of the border, and so did the active filters when they opened above it. The container now says when no title, top bar or before-content hook sits above its rows, and the first row that paints a background rounds its own corners: the active filters, or else the column header, through the scroll wrapper, so a sideways scroll stays clipped. `view/core/table` `TestTheContainerSaysWhenNoHeaderBarSitsAboveItsRows` checks the markers; the spec hit-tests the container's top corners (the column header, or the active filters, before); since T78 it reads the colours painted there. | FIXED 9b4d33e56 |
| T63 | P3 | view/core/table/table.templ (sort indicator); static/js/components/table_sort.js; static/iridium.css `.ir-table-sort-indicator`; `test/e2e/tests/table_sort_indicator.spec.ts`, `test/js/table_sort.test.js` | (Owner report, 2026-11-15.) A sortable column showed one of three icons, each faded with x-show. While a sort changed, the icon leaving and the icon arriving were both displayed, and as block SVGs they stacked: the indicator grew to two icons tall and each icon jumped by half its height. The reload then replaced the header, cutting the fade short. The indicator now holds the two-way chevrons and one chevron in one grid cell; its `data-sort` (rendered by the server, bound by Alpine) picks which shows, they cross-fade in place and the chevron turns for the direction. A replacement header carries the transition on with a negative delay (full motion only). The spec records the indicator every frame across three clicks (it grew to two icons before). | FIXED f2cdcec47 |
| T64 | P3 | static/js/utils/held_height.js; static/js/components/table.js `triggerTableUpdate`; static/iridium.css `[data-held-height]`; docs/table-pagination.md; `test/e2e/tests/table_scroll_position.spec.ts`, `test/js/held_height.test.js` | (Owner report, 2026-11-15.) A search, filter, sort or page change replaces a table's data region. When the new result was shorter, the page shortened under the reader and the browser pulled the scroll position up, to the top of a page that had become short, away from the table they had scrolled to. Before such a reload the table root holds its height (`data-held-height`, a `min-height`) and gives the space back on the first scroll or resize that leaves all of it below the visible area, or when the table leaves the page. Live refreshes and infinite pages are unchanged. The spec searches the city table for one city while scrolled to its search box: the scroll position moved before. | FIXED 18eaddf36 |
| T65 | P3 | view/core/table/table.templ (top bar, `.ir-table-search`); static/iridium.css `.ir-table-topbar`; `test/e2e/tests/table_topbar_layout.spec.ts` | (Owner report, 2026-11-15.) A table under 640px wide stacked its top bar: filter, column and live buttons on one line, header actions and search on the next, even beside a lone filter button; the empty header-actions slot pushed the search in by a gap; a pinned filter too wide to share a line left the live toggle alone above it. The controls, header actions and search now share one wrapping row (their groups are `display: contents`); the header actions and search keep to its end, the search grows into the rest of the line up to 20rem and moves to its own line below 10rem; an empty slot is hidden; in a narrow table a pinned filter fills its line. Wide tables look as before. The spec checks narrow and wide top bars (the narrow cases failed before). | FIXED 6095f42b8 |
| T66 | P2 | network/request/table_request.go `parseFilterValues`; docs/table-filters.md | (Found 2026-11-16 while answering how long a table's URL can get.) A table request cut each filter's raw value to `MaxLength` (255 bytes) before parsing it. A multiple filter sends its values as one JSON array, so once they added up to more than 255 bytes (about twenty IDs like `supplier-00`) the cut array no longer parsed and its text became one value: the filter silently matched nothing while its chips showed every value picked. The array is now parsed whole, up to a size that keeps parsing cheap, then each value is cut to `MaxLength` and the first 100 are kept; the doc states the limits. `TestNewTableRequest_Filters` sends thirty IDs (one value holding the cut JSON before) and checks the cut and the cap. | FIXED 1589defbb |
| T77 | P3 (tests) | `test/e2e/tests/pagination.spec.ts` "restores selected rows after returning to a previous page" | (Found 2026-11-17 in a full Chromium run; it failed on every run.) The spec went to page two with the page-number button "2". Since T61 the paginator shows page numbers only once its footer cell is 480px wide, which takes a table about 1070px wide, and at Playwright's default viewport the city table is 984px: the button was never shown, and the test timed out waiting for the reload. It passed on T61's parent and failed from T61 (ffa8db90a) on. It now goes by Next. No product change: T61 decided the paginator's width. | FIXED 81f188136 |
| T78 | P3 (tests) | `test/e2e/tests/table_corners.spec.ts` | (Found 2026-11-17 in a full Chromium run; it failed on every run.) The spec checked T62's rounded corners with `elementFromPoint`. Chromium 147, the build Playwright 1.59.1 runs, hit-tests the sticky header cells as if their scroll wrapper's corners were square, though it paints them clipped, so the bare-table case found the column header in both corners at T62's own commit and at every commit since. On Chromium 156 it passes at T62 and now: the rounding works, and T63–T66 didn't break it. The spec now paints the column header and the active filters in colours of their own and reads the colour at each point from a one-pixel screenshot. The code before T62 fails it (the header, then the filters, in the corners); main passes it on Chromium 147 and 156; its square-header checks can now fail too (on 147 a hit test found the header cell even at a rounded corner). On Chromium 147 (not 156), a click in the sliver a corner's rounding cuts off still lands on the header cell, and sorts a sortable column; left as is. | FIXED f3d4b707b |

### Table filters (`core/table/filter`)

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| F1 | **P0** | filter_field_resolvable.go `Resolve`; select/switch/text/time `*_filter_concrete.go` `Component()` | A filter configured with static `Attributes(map)` passed that **same map** to every request's concrete filter, and `Component()` wrote its Alpine bindings (`x-model`, `@change`, `:checked`, `data-table-filter-broadcast`) into it. Concurrent first renders of the same table could hit Go's **fatal `concurrent map writes`** (not recoverable: the process exits). Each request now gets its own copy. | FIXED f11ce5f8 |
| F2 | P3 | filter/select/text/switch `Component()` | (Round 1 TBL-11.) Alpine expressions are built as `filters.` + key: a key with a dot (a nested `Owner.Name` filter, which the slice driver supports) breaks `x-model`/`:checked`. Also, under Alpine's CSP build, `x-model` on a member expression throws on every keystroke (the filter still applies via `@input`/`@change`). Section 7 (with S7-3: a quote or backslash in a filter or column key also ended the hand-quoted string): filter and column keys are quoted with `csp.AlpineJSON` in the bracket form; the `x-model` half is F3. | FIXED 75a8e7fb |
| F3 | P3 | core/table/filter/text_filter_concrete.go, select_filter_concrete.go; static/js/components/input.js | (Section 7, plan B3.) A text filter's default `x-model.debounce` on `filters.<Key>` assigns a property, which the CSP build refuses: every change raised "Property assignments are prohibited in the CSP build" (filtering still worked through `@input`). `setFilter` is now the only writer and the field follows the table state through a one-way `:value` binding in the bracket form (so a dotted key works too); the clearable wrapper watches that binding as it watched `x-model`. The single-select filter's default `x-model` is dropped: its hidden input never gets an input event and the select follows the table's filters itself. An `x-model` set through `Attributes` still wins. | FIXED 1c0956e6 |
| F5 | P3 | static/iridium.css toolbar filters | Bottom alignment placed compact inline switches below neighbouring inputs and selects. Inline control rows now share the input minimum height, keeping labels above controls aligned. | FIXED |
| F6 | P3 | core/table/filter (generated filter builders, time_filter_resolvable.go) | A filter's default and a time filter's date bounds could only be static, fixed when the table was built: a "today" default or a "days with data" whitelist went stale in a long-running server. Filters now have `DefaultValueFn` and `DefaultValueArrFn`, and time filters `MinDateFn`, `MaxDateFn` and `WhitelistDatesFn`, resolved for each request on a copy of the shared picker block. | FIXED (this commit) |
| F7 | P3 | core/table/table_resolvers.go | A table's `DriverFn` ran before filter defaults were applied on the first load, so a driver chosen by a filter (a date picking which day of a log to load) loaded nothing while the filter showed its default, until the user touched it. The driver now resolves after the defaults. | FIXED (this commit) |
| F8 | P3 | core/table/filter/time_filter_resolvable.go | A time filter never showed the table's current value: its field's value was never filled from the table request, so the picker read "Select date" while the rows were filtered by a default or by a date in a shared link. The resolved filter now carries the request's value, a range split into its two dates. | FIXED (this commit) |
| F4 | P3 (security-adjacent) | core/table/table_resolvers.go `buildDriverQuery` | (Section 8, S8-1, reviewer SC-2.) A select or tab filter's value went to the driver whether or not it was among the filter's (per-request) options or disabled options, so an app that limits a filter's options per user didn't limit what `filter[team]=<other>` returned. Select and tab filters now report the values they offer (`filter.IOfferedValues`), and the table's listing drops any other value, a disabled option included, as if the filter weren't set; a filter without options (a hidden one a field broadcast sets) takes any value, and a disabled filter's server-set values pass as before. Filters are still not access control (a request can leave one out), as the docs say. Behaviour change (a value outside the options no longer filters). | FIXED 56eee7488 |
| F9 | P2 | core/table/table_resolvers.go `applyFilterDefaults`, `filterDefaultValues`; core/table/table_instance.go `DefaultFilters` | (Docs rewrite D19.) A filter's `DefaultValueArr` applied only its first value: a `Multiple()` select filter defaulting to shipped and pending showed the shipped rows alone, and the client was seeded with "shipped". Defaults are now read as a list (shared with the disabled-filter lock): every value is applied, the request marks a multiple filter as such, and `DefaultFilters` gives a multiple filter's default as a list (`map[string]any`). Breaking change. | FIXED 9a096f7f3 |
| F10 | P2 | static/js/components/date_picker.js `dispatchChange`; core/driver/interfaces.go `Filter.Range`; core/table/filter/time_filter_resolvable.go | (Docs rewrite D21.) A range time filter sent its input's text, which flatpickr joins with the locale's word for "to" (" to ", " bis ", " au "), so every `WithFilter` parsed it itself and a `strings.Cut(v, " to ")` broke outside English; the picker's own value (F8) split on the English word only. A range now goes out as its two dates, `driver.Filter.Range()` reads them (and still splits the " to " text older links carry), and the picker shows the request's range through it. docs/table-filters.md shows a range query. Breaking change. | FIXED 0fee83cda |
| F11 | P3 (developer experience) | core/table/table.go `RegisterRoutes`, table routes; core/driver (`IFilterChecker`; slicedriver and gormdriver `CheckFilter`) | (Docs rewrite D22.) A filter naming no model field, or a time filter without `WithFilter`, loaded fine until a user applied it; then the table answered a generic error, even in development, and the driver's "register a custom filter with WithFilter" reached only the log. A table with a fixed driver now asks it, when its routes are registered, whether it can apply each filter (an assert: it stops the app in development and is logged in production), and in development a failed table request answers with the cause. The GORM driver can't tell a missing column without the database, so it reports time fields, relation paths and unsafe names only. | FIXED 07f56c549 |
| F12 | P3 | view/blocks/fields/select.templ; core/blocks/bfield/select_*.go; core/table/filter/select_filter_resolvable.go | (Docs rewrite D37/F4.) The select popover always rendered `data-scrollable`, so `Scrollable()`, `ScrollableFn` and a select filter's `NoScroll()` did nothing (`IsScrollable` was never read). The popover follows the setting, which defaults to scrolling in the form select, the select column and the select filter, and the form select and the select column gain `NoScroll()`. | FIXED 9d26d14ea |
| F13 | P3 | core/table/filter/text_filter_resolvable.go `Clearable` | (Docs rewrite D37/F7.) A text filter's clear button is on by default and `Clearable()` could only turn it on. `Clearable(enabled ...bool)` takes an optional value: `Clearable(false)` removes the button; `Clearable()` still turns it on. | FIXED aefcb7090 |
| F14 | P3 | view/core/table/filters/tab_filters.templ; core/table/filter/tab_filter_*.go | (Docs rewrite D37/F6.) A tab filter rendered only its tabs: `Label`, `Description`, `Tooltip` and `Inline` did nothing (the label showed only in the chip), and it had no `Disabled` or `Attributes`. It renders in the shared field wrapper (description, tooltip, inline, a disabled state), with a label only when one is set (the default, its name, still labels only the chip) that the tablist is labelled by, and gains `Disabled`/`DisabledFn` (disabled tabs, default applied) and `Attributes`/`AttributesFn` (on the tab strip). `DefaultValue` is not added: `DefaultTab` sets the default. Breaking change. | FIXED 27a6fa5a5 |
| F15 | P3 | core/table/table_resolvers.go `applyFilterDefaults` | (Docs rewrite D37/F8, comment only.) The comment said an explicit empty filter value is honoured, but the request parser drops `filter[X]=` and the client leaves empty filters out of the URL, so a cleared filter gets its default back on a reload or from a shared link. The comment says so; carrying a cleared filter through the URL is left to the owner. | FIXED 22be24e19 |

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
| FM9 | P3 | form/lifecycle.go `createFieldLevelContext` Get/Set; form/node.go `navigateTree` | `ctx.Get`/`ctx.Set` with a path that doesn't resolve asserts (panic in development). Right for typos, but a path addressing a repeater row by index (`items/3/name`) resolves only while that row exists, so it can depend on data. A missing `[n]` row segment now returns an error without the assert (section 1, `TestGetAndSetOnAMissingRepeaterRowReturnAnError`); a mistyped field name still asserts. | FIXED debd48f |
| FM10 | **P1** | field/layout/repeater `repeaterStateCount`; form/lifecycle.go `currentFormModel` | **Data loss.** The card count came from the draft's value keys (`len` of the indexes seen), and the first render's draft **leaves out empty values even on edit forms** (`initialValuesToState` keeps only non-empty strings). A row whose values were all empty — or all nil pointers, which the encoder skips — had no key: `[a, "", c, ""]` rendered 2 cards, the next pass kept only those cards' values and rendered 1, and saving any change deleted `""`, `"c"` and `""`. A trailing empty row was also lost at save: the decoder sizes a slice by its highest key. A `FillModel` settings form whose action stores `ctx.FormModel()` turned `[a, "", c]` into `[a]`. Fixed: the first render also counts the model's rows (`fieldUtil.ModelCollectionLen`, resolving `form` tags and embedded structs like the decoder), draft-only counts use the highest index, and `FormModel` pads each repeater slice to its row count. Tests include that settings-form shape. | FIXED 5fe2dc13 |
| FM11 | **P1** | field/layout/repeater `repeaterStateCount` | **Data loss.** `MaxCount` (default **100**) also cut the rows that already existed: a record with 120 rows rendered 100 cards, and saving any change deleted the other 20. The cap now only limits adding (add/duplicate are still rejected at the cap; a warning is logged when data exceeds it). | FIXED 5fe2dc13 |
| FM12 | **P1** | form/lifecycle.go `currentFormModel` | **Data loss.** The saved model is built from the fields the user may change, overlaid on the record — but every repeater's rows are first removed from the record (so a deleted row cannot come back). A **disabled or hidden repeater, or one whose fields are read-only**, contributed no fields, so saving any other change saved that list **empty**. Fields inside a repeater that the user may not change now take their server-owned draft value (loaded from the record, moved with its row by structural commands). | FIXED 5fe2dc13 |
| FM13 | P2 | field/layout/repeater `RepeaterConcrete.SetFields`; repeater_card.templ | Each card rendered its remove button at `MinCount` and its duplicate button at `MaxCount`. The server rejects both (400, "This form can no longer be continued"), and the client re-queues a rejected command onto every later request (FM16), so one click left the form failing until reloaded. The repeater now hides the controls its count would reject. | FIXED cdbdd000 |
| FM14 | P3 | view/core/field/layout/card.templ | Since 4461d3ba the card's initial state came from "collapsible" instead of `StartCollapsed`: every collapsible card started closed and `StartCollapsed()` did nothing. A collapsible card now starts open unless `StartCollapsed`. | FIXED f1697f67 |
| FM15 | P2 | view/core/field/layout/wizard.templ, static/js/components/wizard.js | Submit only shows on a wizard's last step, so a validation error on an earlier step stayed hidden: the submit appeared to do nothing, and the browser's own required-field check could not focus the hidden field. Tabs and cards already listen for `iridium:validation-error-visible`; wizard steps now do too, opening the earliest step with an error. Frontend assets rebuilt. | FIXED 67506337 |
| FM16 | P2 | static/js/components/form_state.js `finishFailure`, `onAfterRequest` | On a failed request the client put its structural commands back in the queue — right for a network failure, but a command the server **refused** (4xx: a row already removed in another tab, a stale limit) then rode along with every later request, which failed again, until the page was reloaded. FM13 closed the normal-use way to get there. **Decided (owner, 2026-09-25):** a refusal (any 4xx except 408/429) drops the request's commands; network errors, 408/429 and 5xx still re-queue them. The user still sees the error toast; its text ("Reload it to continue") is now more pessimistic than needed for this case — see FM19. | FIXED 699936ad |
| FM19 | P3 | formstate `Failure` messages; form/form_state_transport.go structural commands; form_net.go `writeFormError` | A refused structural command answered with the generic `FailureInvalid` text "This form can no longer be continued. Reload it to continue.", although after FM16 the form keeps working; every form-state failure also reached the browser as English text in every locale. Added `FailureRefused` ("That change could not be applied.", section 1 round: 4085ef7) and wired it through core/form (section 1: a well-formed but disallowed repeater change now answers `FailureRefused`; malformed/unknown commands still get the reload message); form-state failures are now written with their translation key in all 9 locales. | FIXED 4085ef7, f7586cf |
| FM17 | P3 | field/layout/wizard `WizardResolvable.Schema` | Non-step children are accepted and then silently left out of the render (`GetSteps` filters them), though `WizardConcrete`'s comment says the resolvable rejects them. Now panics at boot with a clear message, like `TabContainerResolvable.Schema`. Breaking change. | FIXED a2d34bd |
| FM18 | P3 | field/layout `CardConcrete` / `FieldSetConcrete` `GetGridClasses`, `GetSpanClasses` | Unused (the views use `fieldUtil.BuildGridColsClass`), and they built classes from map iteration order. Dead code, removed. Breaking change. | FIXED 39391fe |
| FM3 | P3 | form decoder (`go-playground/form`) | Verified: out-of-range / negative / huge indexes into fixed Go arrays (`[2]T`, as behind a `FixedCount(2)` repeater) are ignored or error, never panic. | ACCEPTED (no change) |
| FM20 | **P1** | form/lifecycle.go `currentFormModel` | (Round 1 FORM-1.) **Data loss on every edit save.** The saved model was rebuilt from the record encoded to form values and decoded again, so every field the form does not show made the round trip: a nil `*time.Time` became year 1, `form:"-"` fields and unexported-field values (decimals) zeroed, timestamps truncated. The model now starts from a copy of the record; only the paths the form writes come from the decoded values. | FIXED 08efb3a |
| FM21 | P1 | form/decoder.go `*time.Time` decoder | (Round 1 FORM-2.) Clearing an optional date on an edit form saved `0001-01-01` instead of nil. `""` now decodes to a nil pointer, like the typed state API. | FIXED 5a8ea9b |
| FM22 | P1 | form/lifecycle.go `runPreparedActionLifecycle`, `reconcileSavedModel` | (Round 1 FORM-3.) After a save, every later read of the form re-ran every field rule: a rule that checks the store ("slot already booked") passed before a create and failed right after it, so a committed save answered 422 with no success message (looked failed); reading `ctx.FormModel()` after `ctx.Save()` answered 500. Rules now stop once the model is stored and the action has completed. | FIXED ee7e105 |
| FM23 | P1 | form/lifecycle.go `runPreparedActionLifecycle` | (Round 1 FORM-4.) An action that stores the model through its own code (no `ctx.Save`/`MarkStateClean`) succeeded and then had its promoted uploads deleted by the rollback, leaving the record pointing at missing files. A completed action now keeps its promoted uploads; the rollback runs only when the action fails or halts. | FIXED c6a965b, 1e17d6f |
| FM24 | P1 | form/form_resolvers.go `prepareActionFileReferences` | (Round 1 FORM-5.) A disabled, read-only or hidden upload field holding the record's stored file made every save answer 400 ("This form can no longer be continued"): locked fields were refused whenever they had a value. Stored files on a locked field now go through the record-ownership check like an editable one. | FIXED 9e17fc0, 1e17d6f |
| FM25 | P2 | form/form_resolvers.go refresh/live/action | (Round 1 FORM-6.) A form whose `DisabledFn` turned true while open answered refresh, live and action with a 500 ("Form is disabled"). Refresh now re-renders the form disabled; live and action answer 400 like any stale form. | FIXED 590b72b |
| FM26 | P2 | form/form_state_transport.go `restoreFormRecord` | (Round 1 FORM-7.) A record deleted while its edit form is open made refresh, live and action answer 500 with the raw driver error; the fill route answered 404. The lookup error is now a `driver.RecordLookupError` everywhere (404), logged with its cause. | FIXED da241d3, 2b1f3f5 |
| FM27 | **P1** | form/file_net.go DELETE; form_resolvers.go; lifecycle.go | (Round 1 FORM-8.) Removing the record's stored file in the uploader deleted it from storage immediately, before the save; abandoning the edit (or a failed save) left the record pointing at a missing file. The upload route now only drops the stored file from the draft; it is deleted after a completed action only if the record no longer references it. | FIXED 429b91a |
| FM28 | **P1** | form/form_state_transport.go `fileReferenceOwnedByRecord` | (Round 1 FORM-9.) A stored file in a repeater row was accepted only at its exact loaded index, so reordering (or removing a row above it) made the save answer 400 for the record's own files. A stored file now belongs to the record at any row of the same repeater field. | FIXED 1b2bcbd |
| FM29 | P2 | field/components/select_resolvers.go | (Round 1 FORM-10.) A select dropping a value it no longer offers set itself by its data path, which inside a repeater ("Lines[0].Status") is not a tree path: the `Set` asserted and rendering panicked. It now sets "." (itself); the inline select column's own field context was taught to read "." as its column path (a regression this introduced was fixed in the same pass). | FIXED 021107b, a485cef |
| FM30 | P1 / **DECIDED Q8** | form/form_resolvers.go action success; ctxForm `Save` | (Round 1 FORM-11 = FST-11.) A create form on a route without a record parameter that re-renders after saving (`RerenderAfterSubmit`/`DisableReloadAfterSubmit`) had `Save` move the draft to the new record while the form still posted to the create route: the next live update or save answered 400. Owner decision Q8: it now re-renders a fresh create draft with the success notification. | FIXED 5ddf86c4 |
| FM31 | **P1** (security) | form/lifecycle.go `currentFormModel` | (Round 1 FORM-12.) An edit form pinned the route's record ID under the ID field's struct name before decoding, but a tagged/`IDAware` ID has no field by that name; with a form field on the ID (left editable on edit), a submitted ID from another record overwrote it (status 200). The saved model now copies the loaded record's own ID (`core.CopyID`, any key type) after the overlay; the route ID is parsed only when there is no record. | FIXED 4c7e66e, b9e0707 |
| FM32 | — | form_definition_resolvable.go `Driver`/`DriverFn` | (Round 1 RB-P1.) `REBASE_REVIEW.md`'s "changing the driver discards hooks" no longer holds: they only set `ModelDriver`. | ACCEPTED |
| FM33 | — | form_resolvers.go action success | (Round 1 RB-P2.) `REBASE_REVIEW.md`'s "RerenderAfterSubmit closes modals" no longer holds server-side: `iridium:modal-close` is sent only when the form isn't re-rendered. | ACCEPTED |
| FM34 | **P1** | formstate/state.go `collectionIndexInPath` | (Round 1 FST-1.) **Data loss.** Structural commands rewrite a repeater row's index in data paths, matching the collection path anywhere after a dot; with two repeaters `Items` and `Archive.Items`, removing an `Items` row also deleted an `Archive.Items` row's values. A row now matches only when the key starts with `path[`. | FIXED e845d86 |
| FM35 | **P1** | static/js/utils/htmx_config.js (htmx 4 morph + Alpine `@` attributes) | (Round 1 FST-2.) htmx 4's morph copies every changed attribute with `setAttribute`; browsers without relaxed DOM name validation reject Alpine shorthand names there (`@click`), aborting the morph halfway. Any repeater/paginator/table/wizard element with a dynamic `@`-attribute could leave stale rows on such a browser. An htmx extension now imports those attributes as `Attr` nodes instead. | FIXED 17ca55a |
| FM36 | P2 | static/js/components/form_state.js `finishAccepted`, `transferTo` | (Round 1 FST-3.) A request claims its queued commands at dispatch and the coordinator removed them again once accepted, dropping an identical command queued while the first was in flight (clicking "Add item" twice while the first add was in flight added only one row). | FIXED b49c54c |
| FM37 | P2 | types/value.go `parseSingleReflect` | (Round 1 FST-4.) `types.Parse` parsed every integer as 64 bits and converted it to the target type, wrapping out-of-range values (300 as `int8` became 44). Typed field hooks and typed `Get` read state through `Parse`, so an out-of-range value saved silently with a 200. Parsing now uses the target's bit size. | FIXED 5fc59d9 |
| FM38 | P3 | ctxForm/field.go `Get`/`GetArr`/`Set`/`SetArr` | (Round 1 FST-6.) A `Field` context built outside the lifecycle (e.g. a unit-tested callback) had nil `GetFn`/`SetFn`, so `Get`/`Set` panicked with a nil function call. They now return "field context is not attached to a form lifecycle". | FIXED 0bee983 |
| FM39 | P3 | formstate/state.go `Initialize` | (Round 1 FST-7.) `Initialize` wrote into `s.values` without the nil-map guard `Set`/`Touch` have, panicking on a zero `formstate.State{}`. Now guarded like `Set`. | FIXED a407342 |
| FM40 | — | formstate/checkpoint.go (security review) | (Round 1 FST-8.) Reviewed: XChaCha20-Poly1305 with a fresh nonce per seal, HKDF-derived key, binding includes form/route/panel/tenant/user/session/record/FEID/draft, so a token from another context fails to open; tampering always ends in a 4xx `Failure`, never a panic. | ACCEPTED |
| FM41 | — | formstate/checkpoint_payload.go `sortStrings` | (Round 1 FST-9.) Insertion sort over up to `MaxFields` (2000) paths per seal is quadratic but bounded by the form's own field count. | ACCEPTED |
| FM42 | — | static/js/utils/live_request.js, field_values.js, form.js | (Round 1 FST-10.) Reviewed: the request lock policy, the unsaved-changes baseline and listener teardown in `destroy()`. | ACCEPTED |
| FM43 | P2 | ctxForm/form_submit.go `Save` | (Round 1 FST-12.) Saving a model without an ID field stored it, then failed moving the draft to an empty record ID (500 for a stored record; a retry stored it twice). `Save` now keeps a create form when the saved model has no ID. | FIXED 0dde2ba |
| FM44 | P1 | components/time_resolvable.go `StateForDisplay` | (Round 1 FLD-1.) A time field default with a `Location`/`Timezone` entered the draft as a wall clock in the field's zone, but the display projection re-converted any non-RFC 3339 draft value in the *application* zone: 14:30 UTC showed 06:30 instead of 10:30 in Toronto on a UTC server. The display now reads a bare wall clock in the field's own zone. | FIXED 149e92c |
| FM45 | P1 | components/time_resolvable.go codec | (Round 1 FLD-2.) Time-only fields (`HideCalendar`) send a year-1 wall clock, which the codec converted through the field's zone using year-1 local mean time (Toronto -05:17:32) and RFC 3339's dropped offset seconds; the clock drifted on every save. A time-only value now stays a bare wall clock through every step. | FIXED 7f961ec |
| FM46 | P3 | components/time_resolvable.go (canonical format) | (Round 1 FLD-3.) Date/datetime values before a zone adopted standard time (Toronto before 1895, etc.) also lose the offset's seconds in RFC 3339, shifting a date-only value to the previous day. Section 8: an instant whose offset has seconds is written in UTC where it enters the form state (`StateFromBrowser`, `StateFromModel`, `StateForModel`): noon in Toronto before 1895 had been saved as 11:58:56. Date-only values are calendar dates since FM48. | FIXED 9d5001cc |
| FM47 | P2 | time-only fields, decoder.go encoder | (Round 1 FLD-4.) On a UTC-zoned server, a time-only midnight decodes to `time.Time{}` and reloads empty. Section 8 (Q19): a time-only value takes year 0 when it enters the state (browser, draft or crafted post), is stored on 0000-01-01 in the field's location and is shown to the picker on 0001-01-01, as it writes it; `MinDate`/`MaxDate` on a time-only field compare clocks. Round trips checked through both drivers, app zones UTC and Toronto. Breaking change. | FIXED 4a157bb1 |
| FM48 | P2 | date-only mode (time_resolvable + decoder) | (Round 1 FLD-5.) A date-only field showing a DB DATE loaded as UTC midnight displays the previous day when the app or picker zone is west of UTC. Section 8 (Q20): a date-only value is a calendar date: the picked date is stored at midnight UTC and shown as that date whatever the app's, field's or process's zone; a stored time that isn't midnight UTC reads as its date in the field's location; `MinDate`/`MaxDate` compare written dates. docs/forms.md says what each kind of time field holds (3fab2cca). Breaking change. | FIXED bb3e0416 |
| FM49 | P3 | core/blocks/bfield/time_concrete.go `GetCustomConfig`; time_resolvers.go | (Round 1 FLD-6.) flatpickr `minDate`/`maxDate`/`enable` are formatted in the bound's own location, not the field's, while server rules compare instants: client and server can disagree about the boundary day. Section 8: bounds use the field's location, or the app's when it has none (no nil-location panic; table time filters never set one); a date-only field keeps each bound's written date, as its rule does since FM48. | FIXED 19278a57 |
| FM50 | **P1** (security) | components/select_concrete.go `GenerateImplicitRules`, select_resolvers.go | (Round 1 FLD-7.) A remote-search select had no server-side key validation: any submitted key was accepted and saved (the resolver even added it to the options via a default label lookup), letting a forged key point at another tenant's record. A remote-search select now keeps its options rule; only empty-search results, an `OptionLabelFromValue` lookup, or `ValidateKey` accept a key. Breaking (see Breaking changes). | FIXED 2537700 |
| FM51 | P2 | select_resolvable.go `Multiple`, `Copy`, `SearchResultsUsing` | (Round 1 FLD-8.) `SearchResultsUsing` registers its search route on the resolvable's `Actionable`; `Copy()`/`cloneSelectResolvable` (behind `Multiple()`) build a fresh `Actionable`, so `SearchResultsUsing(...).Multiple()` (and repeater copies) may lose the route while keeping `SearchesRemoteBool`. Confirmed in section 8 (SC-9): the search URL answered 404, in a repeater's rows too; `Multiple().SearchResultsUsing(...)` already worked. The copy registers the route again for a remote-search select. | FIXED a671eef7 |
| FM52 | P3 | select/native select/radio `GenerateImplicitRules`, views | (Round 1 FLD-9.) A nil options map (`OptionsOrderedMap(nil)`, `SelectConcrete.Options(nil)`) panics on every render. Section 8: `collections.OrEmpty` at every entry point (select, native select, radio, tab buttons, select filter options, a resolver returning nil, a nil `*OrderedMap` in the interface). Follow-up (RV-15): a tab filter's `TabsOrderedMap(nil)` and a nil tab map still panicked; covered too. | FIXED 7ed48ce3, 191f1703 |
| FM53 | **P1** | components/file_upload_resolvable.go `FileRules` | (Round 1 FLD-10.) `FileRules(...)` stored rules in `RulesArr`, which nothing read: developer file rules (types, sizes) were silently not enforced. Now resolved onto `FileUploadConcrete` and run in `Validate`. | FIXED 28d8c7c |
| FM54 | P2 | components/file_upload_concrete.go `Validate`, `GenerateImplicitRules` | (Round 1 FLD-11, remainder.) A non-`Multiple` upload accepts several files in one request with no `Single` rule on its value. `MaxFilenameLength` was also never enforced server-side (fixed separately, FM55). Section 8: the built-in local driver already refused a second file, but a custom driver stored them all; the field's `Validate` now refuses several files for a field without `Multiple` (`validation.single`, 400). A submission giving one field two references was already refused by the form state; a guard test keeps it so. | FIXED 8913c231 |
| FM55 | P3 | components/file_upload_concrete.go `Validate` | (Round 1 RV-45(c).) `MaxFilenameLength` (default 250) was only passed to FilePond; the upload route never checked it server-side. | FIXED 33c01d2 |
| FM56 | P2 | components/color_* | (Round 1 FLD-12.) No server-side validation of the colour value: any string is saved, though the picker only produces `#rrggbb`. Section 8: new `rules.HexColor` (`#` and six hex digits, either case, no trailing newline), an implicit rule of the colour field (`NoImplicitRules` drops it for an input given `alpha` or `colorspace`). Breaking change. | FIXED 69c45456 |
| FM57 | **P1** | range_concrete.go, input_concrete.go `GenerateImplicitRules` | (Round 1 FLD-13.) `rules.Step` counted steps from 0, the browser from `min`: `Range().Min(5).Max(100).Step(10)` refused every browser-offered value. New `rules.StepFrom`; the range and number input's implicit rules now start from the rendered minimum. | FIXED f908d17 |
| FM58 | P2 | text_area_concrete.go `GenerateImplicitRules`; form_state_transport.go | (Round 1 FLD-14 = section 1 SC-11.) `MaxLength`/`MinLength` counted runes of the submitted value, but browsers submit line breaks as CRLF while `maxlength` counts them as one character: a textarea at its limit with line breaks failed server validation. A changed textarea value is now stored with LF line breaks. | FIXED c1db044 |
| FM59 | P2 | custom_concrete.go `Component`; view/core/field/layout/wizard_step.templ | (Round 1 FLD-15.) `CustomConcrete.Component()` ignored `Hidden`/`HiddenFn`, and the wizard step view rendered children without an `IsHidden` check: a hidden custom field or repeater inside a wizard step rendered its content. | FIXED 606a75f |
| FM60 | P2 / **DECIDED Q7** | select_resolvers.go (static options); select_native_concrete.go | (Round 1 FLD-16.) A submitted or stored value not in the current options was silently cleared rather than rejected. Owner decision Q7: a stored value that is no longer an enabled option fails validation until changed. Implemented for the native select; the custom select's silent-drop gap is tracked separately (S1-9, FLAG). | FIXED c8966b6 |
| FM61 | P3 | core/blocks/bfield/constants (text input) | (Round 1 FLD-17.) Every text `Input` defaults to a maximum length of 100, rejecting ordinary long values (URLs, titles). Section 8 (Q21): no default; the view renders `maxlength`/`minlength` only above 0 (table text filters share it) and the implicit rule checks only the limits set. Breaking change. | FIXED f985880e |
| FM62 | **P1** | form/lifecycle.go `currentFormModel`, `reconcileSavedModel`; form_state_transport.go; record_overlay.go | (Section 1 RV-1, one level down from FM20/FORM-1.) Repeater rows were rebuilt only from the draft, so every row field the repeater does not show (row ID, timestamps, `form:"-"` fields) was zeroed on **every** edit save, even editing only another field. Rows loaded from the record now carry their origin in their sealed item IDs and start from the stored row, overlaying only the repeater's own fields from the draft. | FIXED 950b883 |
| FM63 | P2 | field/layout/repeater `extractRepeaterIndex` | (Section 1 RV-2, one level down from FM34/FST-1.) The first-render card count matched any key containing `Items[`, so a nested same-named repeater (`Archive.Items`) inflated another repeater's card count and added blank rows on save. Now reads only keys starting with the repeater's own path. | FIXED 331321a |
| FM64 | P3 (security) | formstate `NewRecordItemID`; form/record_overlay.go `rowKeyFingerprint` | (Section 1 RV-36 note 2.) The item IDs FM62 introduced carried a plain SHA-256 prefix of each row's key, so small integer row IDs the repeater doesn't show could be recovered from the page markup. Now an HMAC under a secret derived from `AppEncryptionKey`. | FIXED c9dafe6 |
| FM65 | P1 | form/lifecycle.go; field/fieldUtil typed.go | (Section 1 SC-2.) A value that does not fit a field's Go type (`abc`, `12.5`, an `int8` overflow) answered 500 with no field message, with or without a typed hook. Now a field validation failure (422, `validation.invalid_value`); decode and typed-hook parse failures are mapped to their field. | FIXED 4c1c0c3 |
| FM66 | P1 | form/lifecycle.go `currentFormModel`; core/interfaces.go `SetID`, `CopyID` | (Section 1 SC-3, same commit as FM31/FORM-12.) Edit forms over a UUID- or array-keyed model (`uuid.UUID`) always answered 500: the route ID string was decoded into `[16]byte`. The saved model now copies the loaded record's own ID via `core.CopyID` (any key type); `core.SetID` also tries `encoding.TextUnmarshaler`. | FIXED b9e0707 |
| FM67 | P2 | view/blocks/fields/switch.templ | (Section 1 SC-4.) Browsers ignore `readonly` on a checkbox, so a read-only switch could be flipped, then failed the save with a generic 400. It now renders `disabled` with its value in the hidden input, so it cannot be toggled. | FIXED 7da4259 |
| FM68 | P2 | view/core/field/components/file_upload.templ; static/js/components/file_upload.js | (Section 1 SC-6.) A disabled or read-only upload field rendered a fully working FilePond: files could be added (refused server-side, 400) or the record's stored file removed (next save answered 400). The view now renders `data-locked` and the pond is built disabled. | FIXED 63cf631 |
| FM69 | P3 | view/blocks/fields/text_area.templ | (Section 1 SC-7.) The HTML parser drops one newline right after `<textarea>`, so a value starting with a newline lost it on save (a read-only textarea failed every save with 400). The view now always writes a newline after the start tag. | FIXED 1e14bc3 |
| FM70 | P2 | field/components/file_upload_concrete.go `Validate`; rules/files.go | (Section 1 SC-8.) Built-in per-file rules (type, size, extension) ran on every file already in the shared storage/temp directories plus the new one, so one non-matching stored file refused every future upload for every record. Per-file rules now judge only the new upload (`FileRule.PerFile`). | FIXED 5401f63 |
| FM71 | P2 | field/components/file_upload_concrete.go `Validate`; core/files/local_file_upload.go | (Section 1 SC-9.) Temporary-upload limits (`TempMaxFileCount`, `TempMaxDirSize`) never counted the draft's own pending uploads (wrong directory listed), so one draft could stage unlimited files. Now counts the draft's pending uploads; a shared-path regression this introduced (two fields on one `Path` counting each other's files) was fixed in the same pass. | FIXED a406c7f, 5e48890 |
| FM72 | P2 / **DECIDED Q6** | field/components/nested/file_upload_config_resolvable.go | (Section 1 SC-10.) Every upload field had a 100 MB storage-directory limit shared by every record/field/form on that `Path`: once reached, every upload to that path was refused for everyone, with no documentation that the default is app-wide. Owner decision Q6: no default; `StorageMaxDirSize` is opt-in. | FIXED 8054ccd |
| FM73 | P3 | files/local_file_upload.go; rules/files.go; form/file_net.go | (Section 1 SC-12.) The local driver writes `<uuid>_<name>`, so a name within the 250-byte limit could exceed the 255-byte filesystem limit and fail; `MaxFilenameLength` counted bytes while FilePond counts characters; every refusal answered generic "Bad request". Stored names are now shortened keeping the extension, the rule counts characters, and refusals answer the rule's message. | FIXED f95363d |
| FM74 | P2 | input_concrete.go | (Section 1 SC-13.) The number input's `Decimals` precision came from the step alone, so a minimum with more decimal places (`MinValue(0.5).NumericStep(1)`) refused every browser value (1.5). Precision now covers both the step's and the minimum's decimals. | FIXED 05e115e |
| FM75 | P2 | form/form_state_transport.go | (Section 1 S1-5.) Every form posts multipart/form-data, which sends a textarea's line breaks as CRLF while stored values usually have LF: an unchanged multi-line read-only textarea failed every save with 400. Submitted and rendered values are now compared with LF line breaks. | FIXED 4189bdd |
| FM76 | **P1** | field/components/file_upload_resolvers.go | (Section 1 S1-6, found fixing SC-9.) The upload field's resolver never validated the field's value: `Required`, `Rules` and `ValidateFn` on an upload field never ran, so a required document could be left out. The field is now validated like every other field. | FIXED 2e93b5d |
| FM77 | P3 | form/decoder.go `[]*time.Time` decoder | (Section 1 S1-2.) Returns an empty slice when the first value is `""` (dropping later values) and turns an empty middle element into a pointer to year 1. Only reachable through a typed hook or `Set`, not the picker. Section 8: in `[]time.Time` and `[]*time.Time` an empty value keeps its place (zero time or nil); a lone empty value is still no times. | FIXED 499d1a4c |
| FM78 | P3 | form/lifecycle.go `rebaseRecordItemIDs` | (Section 1 S1-3.) Since FM62, a save re-mints the item IDs of rows whose stored position changed. A structural command queued by the client while that save is in flight still carries the old ID; the server refuses it with a 400 "reload" message. Section 8: rows keep their IDs across a save. Each row loaded from the record has its origin (stored index and key fingerprint) sealed beside its ID (`formstate.RecordOrigin`), set at load and after each save; added and duplicated rows have none, so they never take a stored row's key. The checkpoint payload is version 2 (version 1 still read); `formstate.NewRecordItemID` is deprecated. Follow-up (RV-40): an ID in two collections had its origin sealed once per collection and the checkpoint never reopened; each origin is sealed once. Breaking change. | FIXED 1185fe10, 57ed548d |
| FM79 | P3 (security) / **DECIDED Q9** | form/record_overlay.go `restoreRow`; lifecycle.go; form_state_transport.go | (Section 1 S1-4, section 2 S2-28.) A repeater that shows an editable row-key field took the key from the draft, so a submission could give a stored row another row's key and overwrite it. Owner decision Q9: on rows loaded from the record, the key field (`ID`/`Id`, or what `GetID` reads) is now read-only; a browser change to it is refused. | FIXED eed4ca70 |
| FM80 | P3 | form_resolvers.go (FM27/FORM-8's area) | (Section 1 S1-7.) An action that stores the record through its own code (the FM23/FORM-4 case) leaves `ctx.Record()` as loaded, so it still references a file the submission dropped: the file is kept and orphaned (the safe direction, not reclaimed). Section 8: the record is read again, once, before the removed files are judged; a file the stored record still references is kept, as is every removed file when the record can't be read again or the action fails. | FIXED 9a66708e |
| FM81 | P3 | static/js/components/wizard.js | (Section 1 S1-8.) A wizard step shown/hidden by a live update changes `stepCount` in Alpine's `x-data`, but a morph can keep the old `active`/`stepCount`, so a wizard on its last step can point past the new last one. Section 7: the step count and step names are rendered; the wizard keeps the same step active by name and stays in range. | FIXED fe3c66e5 |
| FM82 | P3 | field/components select_resolvers.go | (Section 1 S1-9.) The custom select silently drops a stored value no longer among its options, while the native select (FM60/Q7) keeps it and fails validation until changed. Section 7 (decided Q7): it keeps and shows the stored value, and the options rule refuses it on save, like the native select. Breaking change. | FIXED 268a2cee |
| FM83 | P3 | input number / range step base | (Section 1 S1-10.) Without `min`, a browser takes a number input's step base from its `value` attribute, so a stored value off the steps from 0 is refused by the server on its next save. Rare. Section 8: documented in docs/forms.md (a number input with a step needs a minimum). | DOCUMENTED 9c18efd6 |
| FM84 | P3 | form textarea values | (Section 1 S1-11.) A custom action reading `r.FormValue` directly still gets CRLF line breaks from a textarea (the multipart body); only the form state normalises them. Section 8: documented in docs/forms.md. | DOCUMENTED 9c18efd6 |
| FM85 | P3 (security) | field/components `UploadRefusedError`; rules/types.go | (Section 1 S1-12, fixed section 3.) Since FM73/SC-12 the upload route answered a limit's refusal with the rule's message, but a developer's own `FileRule` callback can return any error, so its raw text (an internal error) could reach the client. `rules.NewValidationError` now returns a typed error; only that type becomes an `UploadRefusedError`, anything else answers "Bad request". | FIXED 974a7b1d |
| FM86 | P2 | core/form/lifecycle.go `resolveNodes` | (Section 3 S3-3.) Every field's rules ran on save, hidden ones included; a hidden `Required` field with no stored value, or a hidden value breaking a newly tightened rule, refused every save with an invisible 422. A hidden field, or one under a hidden/disabled layout, no longer fails the form (outside repeaters, whose rows are rebuilt whole from the draft; a regression this introduced for hidden repeater-row fields, RV-15, was fixed in the same pass). | FIXED e577d856, ac2fa263 |
| FM87 | **P2** (validation bypass) | core/field/base_field_concrete.go `Validate`; core/form/lifecycle.go `currentFormModel` | (Section 3 S3-6, fixed section 4.) A repeater row is saved whole from the draft, and a locked (disabled/read-only) field skips its rules, so a row field refused while editable and then locked by a `DisabledFn`/`ReadOnlyFn` saved its refused value. A field saved from the draft now runs its rules even when disabled or read-only. | FIXED feea677b |
| FM88 | P3 (performance) | core/formstate `State.Collections` | (Section 4 S4-4.) Listing the draft's repeaters copied every value in the whole draft; a large repeater form did work proportional to fields × values on every request. `Collections` now copies only the repeaters. | FIXED 5c29fae2 |
| FM89 | P2 | tools/generate_builders/templates/rules/general.go; core/field/components/custom_resolvable.go | (Section 6 SC-5.) `Rules(...)` replaced a field's rules while every other rule builder appended, so `.Email().Rules(rules.MaxLength(40))` silently dropped the `Email` rule. `Rules` now appends. | FIXED 63bf1301 |
| FM90 | P2 | core/form/lifecycle.go `currentFormModel`, `record_overlay.go` | (Section 4, S4-I3 — the fuller option FM87/S3-6 left open.) A repeater row is still saved whole from the draft, so a locked (disabled/read-only) row field now validates its draft value (FM87) even when that value is untouched legacy data that breaks a rule tightened since, making the record unsaveable over a field nobody can edit. Section 8 (Q22, keep): docs/forms.md says a locked row field with a legacy value that breaks a newer rule blocks the save until the app fixes its data. | DOCUMENTED 9c18efd6 |
| FM91 | P3 | core/types/value.go `Parse` (fast path), `parseSingleReflect` | (Section 5, SC-10.) The fast and slow paths disagreed: `Parse[time.Time]` accepted only the state layout while `Parse[*time.Time]` (reflection) also accepted RFC 3339, so a typed hook over `time.Time` refused a value its pointer twin accepted; floats accepted `NaN`/`Inf`/hex floats. One parse table now covers both paths; non-finite floats are refused. | FIXED 63450e35 |
| FM92 | P3 | view/core/form/form.templ, view/blocks/fields/color.templ; core/security/csp `AlpineJSON` | (Section 7, plan B4.) JSON from `json.Marshal` in the form's and the colour field's `x-data` wrote `&`, `<` and `>` as unicode escapes, which the CSP parser doesn't decode: a record ID `R&D` arrived as `Ru0026D` and the form ignored change warnings for its own record. New `csp.AlpineJSON` writes JSON without HTML escaping (templ escapes the attribute) and with raw line and paragraph separators. | FIXED 865fa10d |
| FM93 | P3 (security) | static/js/components/confirm_dialog.js | (Section 7, plan C4.) A record deletion or invalidation advisory navigated to the URL in the SSE payload as it came: a `javascript:` URL would run, an off-site URL would navigate away. Only a same-origin http(s) URL is followed; otherwise the dialog acts as if none was sent. | FIXED 068824a0 |
| FM94 | P2 | view/blocks/fields/*.templ, validation_attrs.go (new); static/js/components/validation_message.js, iridium.core.js | (Section 7, plan D1, templ SC-1.) Validation messages weren't tied to their control or announced, focus fell to the page body after a refused save, and a field's list of several messages opened only on mouse hover. The messages' element gets the field's id plus `-error` (several messages: a visually hidden list of all of them) and every control the field views render carries `aria-invalid` and names it in `aria-describedby`, after any id the app's attributes give (ea0f5720); after a refused save focus moves to the first shown invalid control once tabs, cards and wizard steps have opened (546b712b); the count badge opens the list on focus or click and closes on blur or Escape, with `aria-expanded` and a name (a9dccb25). The file upload's label is FM98. Breaking change (`ValidationMessages` takes the field id). | FIXED ea0f5720, 546b712b, a9dccb25 |
| FM95 | P2 | static/js/iridium.core.js, validation_message.js | (Section 7, D1 follow-ups, RV-20.) The live and refresh routes also answer a form with errors as a 422 validation response, so FM94's focus move after each one pulled focus out of the field being typed in. Focus now moves only for the form's submit event and not when focus is already on an invalid control (b89aef9f); the submit button's shake follows the same rule (it shook after every live request with an invalid field, 8d733b40). | FIXED b89aef9f, 8d733b40 |
| FM96 | P2 | static/js/components/file_upload.js | (Section 7, S7-5, exposed by BR5; latent on forms with one upload.) The upload writes a stored file's id into a stand-in hidden input right after creating FilePond, so a save before FilePond has loaded it keeps the file; the stand-in stayed after FilePond wrote its own, so the stored id was posted twice, and a live re-render no longer dropped a stored file deleted from disk. Stand-ins are marked and removed once FilePond has its input. | FIXED 1d036631 |
| FM97 | P3 | core/field/base_field_resolvers.go | (Section 7, plan F3 (a), templ SC-2.) A field's id was its bare name, so each repeater row rendered the same ids and every row's label focused the first row. A resolved field's default id now comes from its data path (`Items_1_Name`); top-level ids are unchanged and ids a component set itself are kept. | FIXED 721c0174 |
| FM98 | P3 | view/blocks/fields/labels.go (new), field_wrapper.templ, select.templ; repeater.templ, file_upload.templ; select.js, file_upload.js, table.js | (Section 7, plan F4, templ SC-3.) A label's `for` named a hidden input (custom select: a click did nothing, and the trigger was announced by its placeholder), an id nothing had (file upload) or a div (repeater). Labels have an id and keep `for` only on a labelable target; the select trigger is a combobox named by the label (a label click focuses it); the upload points the label at FilePond's input once FilePond builds it; the repeater is a group named by its label. | FIXED 52f67075 |
| FM99 | P3 | core/form/form_concrete.go, view/core/form/form.templ | (Section 7, templ SC-11.) `FormConcrete.FooterActions` was never set or rendered; its only effect was an empty footer when the submit button was hidden. Removed. Breaking change. | FIXED 18a75726 |
| FM100 | P3 | view/blocks/fields radio and checkbox groups | (Section 7, RV-19 note.) FM94 puts `aria-invalid` on the radio and checkbox fieldset (role `group`), where it isn't an ARIA 1.2 state; browsers still expose it, and `aria-describedby` carries the messages. | ACCEPTED |
| FM101 | P3 | FilePond (third party) on a disabled upload; static/js/components/file_upload.js `labelFileInput` | (Section 7, open review note.) On a disabled upload (a view page) FilePond removes its file input but keeps its drop label's `for`, which then named a missing id. `labelFileInput` now drops that `for` when there is no file input, at init and two frames after a later render locks or unlocks the field. | FIXED 69ed1b78e |
| FM102 | P3 | every layout's `Attributes`/`AttributesFn` (builder template and 8 generated layouts) | (Section 8, S8-2, reviewer SC-15; the T13/T14 class.) `Attributes(map[string]any)` and `AttributesFn(func(...) map[string]any)` stored into a `templ.Attributes` resolvable: an assert panic in development and the attributes dropped in production, for cards, field sets, grids, repeaters, tab containers, tabs, wizards and wizard steps. They take `templ.Attributes` now. Breaking change. | FIXED c8740c42 |
| FM103 | P2 | core/form/form_resolvers.go (the stay-on-page rerender after a save) | (Section 8, S8-3; predates the audit.) A form that stays on the page after saving answered with the contract sealed before the save, so a row the save's own queued change had added or duplicated was rendered but not declared, and the next save from that page was refused ("This form can no longer be continued"). The rerendered form now seals a contract built from the fields it renders. The ordinary browser flow (add a row with the button, whose live request declares it, then save twice) was not affected; a Chromium test keeps it working. | FIXED 78f2a5b0 |
| FM104 | — (owner) | core/form/lifecycle.go `currentFormModel`, `AutoBindArrays` | (Owner, OWNER-2, from `audit/alpha-candidate`.) A save from indexed controls (`Names[0]`, `Names[1]`) prefixed a same-named layout's base value and dropped unedited positions (saved `[old a old b new a new b]`); unedited positions now come from the sealed base and the indexed controls own the collection. | FIXED aaa9895b (owner) |
| FM105 | — (owner) | core/form/form_resolvers.go, form_state_transport.go | (Owner, OWNER-3, from `audit/alpha-candidate`.) A repeater inside tabs renders its trigger under its tree path, which the sealed contract didn't know, so a live add or remove from it was refused (400). The contract seals the rendered trigger path beside the repeater (`trigger_path`), and only that path resolves to the repeater; an invented one is still refused. With FM103 the rerender after a save carries it too. | FIXED 6f1ead42 (owner) |
| FM106 | — (owner) | core/form/lifecycle.go `currentFormModel`, `AutoBindArrays` | (Owner, OWNER-4, from `audit/alpha-candidate`.) A save from indexed controls dropped the positions without a control, hidden or undeclared ones (`[new a, server update, new c, undeclared]` was saved as `[new a, new c]`); each submitted index now replaces only its own position, and the rest come from the current record or the sealed fill model. Follow-up (section 8 reviewer, P3): `TestAutoBindArrays` still expected sparse indices compacted; the test and the doc comment follow the kept positions, and the doc says the existing values must come from the server: the sealed form state's value for the key (wording fixed in the compliance sweep, RV-49). Breaking change. | FIXED 48bbe7c6 (owner), b142a386, 64d11fe1, 8c2760e5 |
| FM107 | — (owner report) | core/form/form_definition_resolvable.go, form_resolvers.go | (Owner report, 2026-09-30; decision Q35.) A form without a record route runs as a create form, and a create form treated every zero in its model as not filled in, including the model `FillModel` supplied: a settings page storing `Mode = 0` showed no option selected although "0" is one of the select's options, and only `Operation("edit")` worked around it. A model from `FillModel` now shows as it is, whatever the operation; only a create form without `FillModel` (the zero struct) skips zero values. Breaking change (Q35). | FIXED a666c4fb |
| FM108 | — (owner report) | core/form/lifecycle.go | (Owner report, 2026-09-30.) The load lifecycle resolves the form once before the fields' `MutateStateBeforeFill` mutators run, so field defaults reach them, but that resolve also dropped values a field can't hold, such as a stored value that isn't one of a select's options: a mutator translating exactly such a value (a stored 80 into option 0) received "" and the select showed nothing. A field that loaded a value now hands the mutator that value; an empty field still gets its default, and the final resolve still drops whatever the mutator leaves invalid. | FIXED 31e1fc41 |
| FM109 | P3 | view/blocks/fields/text_input.templ | (Section 9, S9-3; S9-RV-1 note 1.) A text input's wrapper was `x-data="{ show: false }"` without a clear control and `global_input` with one, so a live update that enabled a clearable input morphed the kept wrapper from one component to the other, which Alpine doesn't set up again: one uncaught "Undefined variable: hasValue". The wrapper is always `global_input`. | FIXED 15b9f948 |
| FM110 | P3 | view/blocks/fields/text_input.templ | (Section 9, S9-5; S9-RV-3 note.) A clearable input that held a value while disabled showed no clear control after a live update enabled it, until the user typed: the wrapper's component had been set up without the control and never read the value. The control reads it when Alpine sets it up (`x-init="syncValue()"`). | FIXED e9f3bb0e |
| FM111 | **P2** (data loss; regression from FM47 and FM48) | core/field/components/time_resolvable.go (`StateFromModel`, `StateForModel`, `readDateState`, `readClockState`, `keepInstant`) | (Section 11, S11-1, found by the final checks.) FM48 read a stored value into a date-only field's state as its calendar date, and FM47 into a time-only field's as its clock on year 0, so every save of the form wrote that back: a stored 2026-09-22 13:05:56 in a date-only field became midnight UTC, and a timestamp in a time-only field lost its date, although nobody touched the field (a disabled field kept its value). A stored value that isn't in the field's own form (date-only: not midnight UTC; time-only: not year 0) now stays in the state as its instant, with its exact offset; the field shows its date in the field's location, or its clock in the app's zone, and a save that leaves it alone stores it unchanged. Picking the date or clock already shown is no change; another one is stored in the field's own form, as before. Follow-up (S11-RV-4): a client posting a value in the kept layout with a seconds offset ("…-05:17:32") got a 500; the browser codec now reads that layout too, so it and validation agree (200 or 422). docs/forms.md says so. | FIXED 902f302e, 5a4e104f |
| FM112 | P3 | core/form/form_resolvers.go (the refresh resolver) | (Section 11, S11-5; reviewer suspect SC-26; predates the audit.) The refresh route renders a form from its draft when its event stream comes back (a hidden tab shown again) or when the user reloads a form whose record changed. It resolved the fields without their display values, unlike every other route, so time fields showed their raw state ("2026-09-22T09:05:56-04:00"); in Chromium the date-only picker then sent "2026-09-22T13:05:56.000" back as a changed date, and the next save stored midnight UTC, losing the stored time. The refresh renders the display values first; the other field types render exactly as on the fill route. | FIXED 2ec46f44 |
| FM113 | — (owner) | static/js/components/file_upload.js | (Owner, OWNER-5, from `audit/alpha-candidate`, `a227f6a3`.) FilePond's selections follow the accepted form state: stored and acknowledged temporary uploads are matched with the rendered form IDs, stale submission controls are cleared, server cleanup sends no storage or live-validation requests, and uploads still awaiting acknowledgement are kept. Section 12's follow-ups: a stored file that left storage stayed in the uploader after a re-render (`upload.spec.ts:399`); the commit's own test could not fail; a refused replacement posted the field's empty input, so the next save cleared the stored file and deleted it from disk (P2 data loss the commit introduced, S12-RV-1); `Object.hasOwn` raised the browser floor. | FIXED a227f6a3, afd12a46, c9939e1a, 84ccb0e3, addcad1b |
| FM114 | **P2** | static/js/components/file_upload.js, form_state.js | (Section 12.) Removing a stored file in the uploader and saving kept the file on a form without live fields: nothing rebuilt the field's hidden inputs after the removal, and the empty input was left out like any empty repeated control (an omitted upload field keeps its files). A removal by the user now rebuilds the inputs, and while the server still holds files the empty input is marked as a clear, which the form sends. Only the user's own removals in this edit clear: one is forgotten once the server has applied it, and a refused file left listed doesn't stop it (S12-RV-7). A file that never loaded, a refused upload or a file a re-render dropped is left out and kept. | FIXED cdc0db23, 97fba5bc, 66999dd7 |
| FM115 | **P2** | core/form/form_resolvers.go `prepareActionFileReferences`, file_net.go | (Section 12.) A record whose stored file was deleted from storage could never be saved again: every save answered 400, with the reference posted or left out. The record's own reference is kept when its file is missing (matched by field, in any row), and the uploader's removal of it answers 200 without deleting anything, so the save then clears it. Another record's or another field's id, a forged id, and any change to a disabled, read-only or hidden field are still refused, deleting nothing. | FIXED 699b1512, 11da4220 |
| FM116 | **P2** | core/field/components/file_upload_concrete.go `Validate` | (Section 12, S12-RV-1; predates the audit.) Dropping a new file on a single-file upload that held a stored file was refused with "Maximum file count exceeded (1)": the upload-time count included the stored file the upload replaces. A single-file field's upload now counts alone. The per-draft temporary limits, the directory size limit and the save-time count of the saved value still apply, and multi-file fields still count their stored files. | FIXED cfaa3d5d |
| FM117 | P3 | static/js/components/file_upload.js | (Section 12; predates the audit.) After a refused upload (too big or the wrong type) was removed, the form could not be saved: FilePond 4.32 leaves "Field contains invalid files" on its input and clears it only with its `checkValidity` option, which is off. A removal clears the mark once no refused file is listed. | FIXED 6508a010 |
| FM118 | P3 | static/js/components/file_upload.js `handleRemoveFile` | (Section 12; S12-RV-12 note.) A single-file uploader emptied without the user removing its stored file (a replacement, or a refused file, removed again before saving) showed empty until the save, which kept the stored file. Such a removal now syncs the pond from the server, which shows the stored file again; a multiple field, and a stored file the user removed, are left as they were. | FIXED 4629f6da5 |
| FM119 | **P2** | static/js/components/file_upload.js, form_state.js | (Section 12, S12-RV-13; predates the audit.) A save waited for an upload only once FilePond had started sending it, but FilePond adds a picked file 250 ms after the input changes and then queues it for about a second, so a Save in that window went out at once and the new file was lost (and, after the user had removed the stored file, the record ended with none). A pick or drop now counts as a pending upload at once, and a listed file until its upload is answered, refused, aborted or removed; a pick FilePond never lists releases after 3 s, and a locked field holds nothing. The review timed every way an upload can end, and none leaves a save waiting. | FIXED 6adbebd1, 2b61accf |
| FM120 | **P2** | core/form/lifecycle.go, form_resolvers.go, halt.go (a `ctx.Halt` returned from an action hook) | (Found by a lockdown audit of a target application; predates the audit.) A Halt returned from BeforeAction, Action or AfterAction made the prepared action lifecycle return no results, so the action route answered with a generic 500 and dropped the submitted draft; only a Halt raised without being returned re-rendered the form. A returned Halt now renders a 422 validation response that keeps the draft and its checkpoint and never navigates as a success; ordinary errors still return a 500. An AfterAction halt still reports failure after the save completed (the test asserts it). An Action halt still runs the upload undo first, so a new upload a stock uploader promoted is deleted and the kept draft's resubmit is refused, as before. | FIXED 9b703a16a |
| FM121 | **P0** | core/form/lifecycle.go `createFieldLevelContext` (`getArrFn`, `LabelFn`), `ResolveTargetNoValidation` | (Docs rewrite D2.) A field callback that read its own value without validating (`ctx.GetRaw` or `GetRawArr`, the alias `GetRaw[T]`, or a label lookup), such as a custom field's `ComponentFn` or an input's `LabelFn`, resolved the field again, which ran the same callback again: `fatal error: stack overflow`, which can't be recovered, so the server went down when the page rendered. Two fields reading each other's raw values did the same. Only validating reads had a re-entry guard. Every field being resolved for a read is now tracked; reading one answers with its current value, and a chain of more than 64 fields reading each other returns an error. | FIXED ced83e839 |
| FM122 | P1 | core/field/layout/repeater/repeater_resolvable.go `GetFieldRelationship`; core/driver/gormdriver/driver.go `scopedQuery` | (Docs rewrite D7.) An edit form preloads the relationships its fields read, but a repeater added none: it never named its own rows and dropped its fields' relationships, so with the GORM driver a has-many repeater (`Lines`) loaded no rows on an edit form (an explicit `Relationship` on a field inside it was dropped too). The repeater now names the relationship its rows come from (its name, or a new `Relationship(...)`) and nests its fields' relationships beneath it (`Lines.Product`; a dotted field inside it used to ask for `Product` on the root model). The GORM driver preloads only names that are relationships at every step, since a repeater over a serialized slice, or an embedded struct's dotted field, made GORM refuse the whole lookup. | FIXED 60443e796 |
| FM123 | P1 (data loss) | core/field/components/select_resolvable.go, radio_resolvable.go `MultipleFn` | (Docs rewrite D4.) `Multiple()` gives a select or radio group a `[]string` value, but `MultipleFn` only set the flag and kept the field's single-value type. A typed `AfterStateUpdated` on such a field saw only the first selection (`a` of `a,b`) and returned it alone, so a live change dropped the other selections; typed `DefaultValue` and `Get[T]` also saw one value. `MultipleFn` now returns the `[]string`-typed field, as `Multiple()` does. Breaking change. | FIXED 4e3b8601d |
| FM124 | P2 | core/field/components/file_upload_resolvable.go `Deletable`, `DeletableFn`; view/core/field/components/file_upload.templ; static/js/components/file_upload.js; core/form/form_resolvers.go, file_net.go | (Docs rewrite D5, deletable.) An upload field's `Deletable` and `DeletableFn` were stored but never resolved or read: the uploader always offered to remove a stored file, and a save could drop any. The field now resolves them (deletable unless `DeletableFn` says otherwise, which keeps every existing field as it behaved). A field that isn't deletable renders `data-deletable="false"`, so FilePond offers no remove or replace; the upload route's removal of a stored file and a save that drops one answer 400, and the record keeps the file. Files uploaded since the form opened can still be taken back, and a reference to a file that left storage can still be cleared. | FIXED ce20da705 |
| FM125 | P2 (security) | core/field/components/file_upload_resolvable.go `Visibility`; core/form/file_net.go upload route (GET) | (Docs rewrite D5, visibility.) `Visibility` promised that a user who fails it can't open or download a file, but the callback was only copied, never called: the upload route served every stored file the record referenced. The resolved field now carries the check (`FileVisible`), and the route answers 403 for a file it turns down. Whether such a file should also be left out of the field's list is INPUT: the browser posts only the files it lists, so hiding one needs the server to keep it on save, and a single-file field holding one would have to be read-only for that user. Until decided it stays listed by name and a save keeps it. | FIXED 2b6a0d15e; listing INPUT |
| FM126 | P3 | core/field/components/file_upload_resolvable.go `Capture`; view/core/field/components/file_upload.templ | (Docs rewrite D5, capture.) `Capture()` rendered a bare `capture` on the upload's input, but FilePond copies that attribute onto its own file input and reads a bare one as off, so the camera never opened; `config.UserCapture` and `EnvironmentCapture` existed with no builder. The input now carries `capture="capture"` (FilePond's "on", the browser picks the camera) or the mode set with the new `CaptureMode`/`CaptureModeFn`. | FIXED 4075ab645 |
| FM127 | P2 | core/form/lifecycle.go `runLiveLifecycleBatch` | (Docs rewrite D8; the action half was FM120.) `ctx.Halt` returned from a live field's `AfterStateUpdated`, or recorded during the live batch, made the lifecycle return no resolved form, so the live route answered a generic 500 ("Something went wrong"): the halt's toast was followed by the request-error toast and the form was not re-rendered. A halted live request now re-renders the form with the user's change (200), as a halted action does, and the halt's toast is the only feedback. | FIXED c5da6ffb8 |
| FM128 | P3 | core/field/components/input_resolvable.go (`Email`, `Number`, `Integer`, `NullableInteger`, `Float`, `NullableFloat`, `Pattern`, `PatternFn`), input_concrete.go `GenerateImplicitRules` | (Docs rewrite D10.) These builders added their rules to the field's own rules as they were called, while `NoImplicitRules` only cleared the flag `GenerateImplicitRules` reads, so it removed them only when it came first: `.Email().NoImplicitRules()` still refused "notanemail", as did a pattern or integer field. The rules are now implicit, added when the field resolves (an email or number type, an integer field, the pattern), so `NoImplicitRules` works wherever it is called; number fields also lose a duplicate `Numeric` rule. | FIXED 1309e874d |
| FM129 | P3 | core/field/components/input_resolvers.go; core/field/fieldUtil/model_path.go `ModelFieldType` | (Docs rewrite D11.) A number input holding an integer model field (`Number()` on an `int` field, say) kept the default 0.01 step, so the browser let the user enter 1.5, the step and decimals rules accepted it, and storing it then failed with the generic "Please enter a valid value". The fix DOCS_ISSUES suggested, making `Number()` always step by 1 and refuse fractions, broke `Number()` on float fields (it sets the callbacks' type, not the stored one), so the resolver now looks at the model field instead: a number input on an integer field steps by 1 unless a step was set, and refuses a fraction with "Must be an integer". `Number()`'s doc comment says what it does. | FIXED e6932cf25 |
| FM130 | P3 | core/field/layout/tabs/tab_container_concrete.go `GetDefaultTabKey`, `hasTab` | (Docs rewrite D14.) A tab's id is its name with spaces and dots turned into underscores, and `DefaultTab` was compared with the id: `DefaultTab("My Tab")` logged "does not match any tab" and opened the first tab, while `DefaultTab("My_Tab")` worked. The default is sanitised the same way before comparing, so the declared name works (the id still does); `DefaultTab` and `DefaultTabFn` have doc comments. | FIXED 8a778deb1 |
| FM131 | P2 | view/core/field/layout/grid.templ, card.templ, fieldset.templ, wizard.templ; tools/generate_builders/templates/resolvable_layouts.go | (Docs rewrite D12; FM102 only fixed the setters' type.) `Attributes` and `AttributesFn` resolved onto the grid, card, fieldset and wizard step layouts, but their views never spread them, so the attributes were silently dropped (the tab container, repeater, wizard and tab already rendered theirs). Each view now puts them on its root element, a wizard step on its section. The generated doc comment ("your layout's <div/> element", with a stray quote) says where they go. | FIXED 6dfb2d612 |
| FM132 | P3 | view/core/field/layout/repeater_card.templ; i18n | (Docs rewrite D13.) `Collapsible()` promised "a chevron toggle on each card", but no view or script read it: the markup was the same with and without it. A collapsible repeater card now gets a toggle in its toolbar ("Collapse or expand item", 9 locales) bound to `aria-expanded`, and folds its content with `x-collapse`, using the collapsible card layout's `global_form_card` component (which also reopens a card when one of its fields shows a validation error). | FIXED d829e9239 |
| FM133 | P2 | core/field/components/file_upload_resolvable.go `NewFileUploadResolvable`, `GetFilePondDriver` | (Docs rewrite P14.) The default upload driver copied `config.Config`'s storage paths when the field was built, which in the usual `main.go` order is before `NewIridiumApp(cfg)`: the field kept `./storage/tmp` and `./storage/files` and ignored the configured paths. Without a driver of its own, the field now builds the local uploader from the paths configured when it is used. Breaking change. | FIXED cacae15bd |
| FM134 | P2 | core/field/base_field_concrete.go `NewBaseFieldConcrete`; view/blocks/button.templ | (Docs rewrite Q10.) A field concrete built on its own (`NewInputConcrete("email")`, the select and switch ones, as a custom view or standalone form might) set only its name, while it posts under its data path, which stayed empty: it rendered `name=""` and its value was never sent. A field's data and tree paths now start as its name (a form's resolution still sets the full paths). A button block with no name no longer renders an empty `name` attribute (`blocks.NewButton(name)` takes its argument as the label). | FIXED 733d8c747 |
| FM135 | P2 | core/form/lifecycle.go `AutoBindArrays` | (Docs rewrite D24.) Fields on the positions of a slice (`EnabledServices[0]` to `[2]`) saved a slice sized by the last position that had a value. A switch submitted as the `false` it showed is not written to the draft, so three switches on a `[]bool` with only the first on saved `[true]`, with only the second on `[false true]`, and all off nothing. Every declared position now gets an element, empty (the zero value) when the field has none, documented in docs/forms.md. Breaking change. | FIXED f81b968b3 |
| FM136 | P2 | core/form/lifecycle.go `setArrFn`; core/context/ctxForm/field.go `SetTyped`; cmd/alias/templates/form.go `Set` | (Docs rewrite D23.) `Set` stored whatever it was given: `Set(ctx, "Age", "abc")` on an `Integer()` input returned nil and re-rendered a number input the browser shows blank, and the alias `Set[T]` wrote a time as its own wall clock, so 14:00 UTC set on a Toronto field became 14:00 in Toronto. `Set`, `SetArr` and the alias now refuse, with an error and no change, a value the target can't hold: one that isn't its value type (`CheckValueState`, generated on each field), that the model field it saves to would refuse on save (the form decoder), or that a time field can't read. The alias `Set[T]` writes a typed value through the target's codec (`ctxForm.SetTyped`). The suggested fix (a `SerializeTargetFn` alone) covered only the time half. Doc comments and AGENTS.md say `Set` runs the target's `AfterStateUpdated` but not its rules. Breaking change. | FIXED a1ca2c8fc |
| FM137 | P3 | view/blocks/fields/text_area.templ; core/blocks/bfield/text_area_concrete.go; core/tools/resolver.go | (Docs rewrite D28.) The textarea rendered `spellcheck?={ IsSpellChecked() }`, so `SpellCheckFn` returning false left the attribute out and the browser checked spelling anyway (it does by default). Whether spell checking was set now reaches the view (`tools.Resolvable.IsSet`, `TextAreaBlock.SpellCheckSetBool`): set, it renders `spellcheck="true"` or `"false"`; unset, the attribute is still left out. Breaking change. | FIXED 8a2a9c686 |
| FM138 | P3 | core/field/base_form_field_resolver.go; core/field/components/select_resolvers.go; core/table/table_resolvers.go; core/table/filter/text_filter_resolvable.go | (Docs rewrite D31.) Live fields, a select's remote search, a table's search and text filters copied the app's `InputDebounceMs` when they were built, which in the usual `main.go` order (a package-level variable, or a form built before `NewIridiumApp(cfg)`) kept the default 500ms. Without a debounce of their own they now read the configured value when they resolve (`tools.Resolvable.IsSet`); their own `DebounceMs` still wins. Concretes are built per request and keep reading the config then. Same class as FM133. | FIXED b8d87b8fc |
| FM139 | P3 | core/blocks/bfield/time_concrete.go `pickerBound` | (Docs rewrite D33.) A date and time field's `MinDate` and `MaxDate` reached the picker as a day, so `ShowTime().MinDate(time.Now())` offered 00:01 today and the server refused it. The picker now gets the bound's wall clock in the field's location, in its own format, rounded inward to the minute (the second when it shows seconds); flatpickr limits the times on the bound's day. Date-only and time-only bounds are unchanged. | FIXED eedca450a |
| FM140 | P3 | view/core/field/layout/repeater.templ | (Docs rewrite D35.) Each repeater rendered its live trigger as a hidden input named after the repeater. `form_state.js` leaves it out of every request, but a client that submits a form's named controls as rendered (without the JavaScript) sent it, and `applyCompleteSubmission` refused the undeclared control with a 400. The input has no name now (the scripts find it by its data attributes), so every control a form renders with a name is one it declares; the server stays strict about undeclared controls. | FIXED 6bb4f3b28 |
| FM141 | P3 | view/core/field/layout/tab_container.templ | (Docs rewrite D26.) `FormTabs(...).Label("Settings")` promised a title beside the tab strip, but the view rendered only each tab's label (the stylesheet already had `.ir-tabs-title` for it). The title is rendered, and the tablist is labelled by it (`aria-labelledby`). Without a label nothing changes. Breaking change. | FIXED fb2fd4c0a |
| FM142 | P3 | view/core/field/layout/tab_container.templ | (Docs rewrite D27.) A tab panel's id and its button's `aria-controls` were the tab's id as JSON (`tabpanel-"Profile"`), which `querySelector` refuses, and weren't scoped to the container, so two containers, or repeater rows, with the same tab names repeated ids; buttons had no id and panels no `aria-labelledby`. Ids are now plain and start with the container's tree path (unique within its form), and each button and panel name the other. `data-tab-id` keeps the JSON the scripts parse. Breaking change. | FIXED b7debe6c9 |
| FM143 | P3 | core/field/components/time_resolvable.go `timeOnlyClock`, `StateForModel` | (Docs rewrite D32, residue of the year-0 fix.) A time-only value was a clock on 0000-01-01 in the field's (model: the app's) zone, where year 0 is the zone's local mean time: 14:45 in Toronto was saved as 14:45 -0517 LMT, and converting it to UTC, as drivers and JSON encoders do, gave 20:02:32. Time-only values, typed callbacks' and bounds' included, are now clocks on 0000-01-01 in UTC, and the model gets them written with their zone so the decoder doesn't read them in the app's; a stored value in a zone still loads as its clock. docs/forms.md and AGENTS.md say so. Breaking change. | FIXED 9b82a7a9c |
| FM144 | P3 | tools/generate_builders/templates/resolvable_layouts.go | (Docs rewrite, doc/comment mismatches: naming.) Fields set a fixed column span with `ColumnSpanFixed` and layouts with `ColumnsFixed`, though both share `ColumnSpan`, `ColumnSpanFn` and `ColumnSpanFull`. Every layout (grid, card, fieldset, tabs, repeater, wizard) gains `ColumnSpanFixed`/`ColumnSpanFixedFn`; `ColumnsFixed`/`ColumnsFixedFn` stay as deprecated aliases. | FIXED f4af4e974 |
| FM145 | P3 | tools/generate_builders/templates/resolvable_form_fields.go `Attributes`; core/action/actions/action_resolvable.go `Attributes` | (Docs rewrite Q23, comments only.) A field's `Attributes` win over the live attributes Iridium adds, while an action's lose to the attributes that run it; neither comment said so. Both do now; making them consistent is left to the owner. The owner chose the field's rule for actions too (AC18). | FIXED 76de2613c |
| FM146 | P2 | view/blocks/fields/text_input.templ; static/js/components/form_state.js `snapshotFormState` | (Docs rewrite Q17, first half.) The server never keeps or renders a password (`RetainsState` is false), so the snapshot of a response's form held it empty, and form state restored that after a live update's morph: typing a password and then editing a live field wiped it. A password input carries `data-iridium-unretained`, and form state leaves such a control out of its snapshots, so a response never writes over it; it is still sent with every request. | FIXED b2694698e |
| FM147 | P3 | core/form/form_resolvers.go (live trigger) | (Docs rewrite Q37.) A live request names the field that changed in `X-Iridium-Field`; one without the header, or with one longer than a field name can be, answered 500 ("Something went wrong") although the request was malformed, while a field the form doesn't have answered 400. All three answer 400 with the form-state failure the diagnostic already recorded. | FIXED 1a95f1c19 |
| FM148 | P2 | static/js/components/wizard.js `handleEnter`; view/core/field/layout/wizard.templ | (Docs rewrite Q28.) The wizard's Submit only shows on the last step, but it is in the DOM from the start and is the form's default button, so Enter in a field of any step posted the whole, half-filled form; the template's comment said showing it only on the last step prevented that. Before the last step, Enter in a field moves to the next step; a text area, a button and a component that handled the key keep it. | FIXED d0058d5b0 |
| FM149 | P3 | view/core/field/layout/wizard.templ `stepMarker`; static/js/components/wizard.js; static/iridium.css | (Docs rewrite Q29.) A guided wizard's markers had no click handler, though `go()` lets a marker reopen a step already reached; a skippable wizard's markers were `role="button"` with no Enter or Space handler; and a disabled step's marker looked like the others while Next, Back and its marker still opened it. Every marker is a button for the mouse and the keyboard, `markerLocked` says in `aria-disabled` when it can't open its step, and a step disabled inside an enabled wizard is marked, styled and passed over (Submit shows on the last step that can be visited). In a disabled form, as on a view page, every step can still be read. | FIXED 5f91602e2 |
| FM150 | P3 | view/core/field/layout/wizard.templ; view/core/form/form.templ; view/blocks/form_submit.go | (Docs rewrite Q30.) The wizard's Submit fell back to "Submit", not to the form's `SubmitLabel` as `SubmitLabel`'s doc comment says, and rendered in a disabled form (a record's view page) and in a disabled wizard. The form tells the layouts it renders its submit's label and whether it shows one (`blocks.WithFormSubmit`); the wizard takes its own label, else the form's, and renders no Submit where the form shows none or the wizard is disabled. | FIXED 6b675844c |
| FM151 | P2 | core/blocks/bfield/color_concrete.go `BrowserColour`; view/blocks/fields/color.templ; core/form/form_state_transport.go (colour browser value) | (Docs rewrite Q34, first half.) The browser keeps a colour input's value only as `#rrggbb` in lower case (anything else becomes black), but the colour field rendered and compared its stored text: a default or value of `#FF8800` showed "#FF8800" beside a swatch that submitted `#ff8800`, and a read-only colour holding it refused every live update and submit of its form as a changed value ("This form can no longer be continued"). `BrowserColour` gives the value as the browser keeps it (`#rgb` expanded, anything invalid the default's, else black); the field renders it and the form compares submissions with it. | FIXED 9a624095a |
| FM152 | P3 | tools/generate_builders/main.go (Color); core/field/components/color_resolvable.go | (Docs rewrite Q36.) The colour field's builder offered every string rule, most of which can't tell colours apart: on a colour, always `#rrggbb` in lower case, `Alpha` (easy to read as "alpha channel"), `AlphaNumeric`, `AlphaDash`, `IPAddress`, `IPAddressWithPort`, `JSON` and `Uppercase` always fail, `Lowercase` and `Ascii` always pass, and `ExactLength`/`LengthBetween` always see 7. They and their `Fn` forms are no longer generated for it; `Regex` and the starts/ends-with rules stay. Breaking change. | FIXED d4ee1db48 |
| FM153 | P2 | core/form/form_state_transport.go (custom fields); core/field/components/custom_resolvable.go `ClearWhenOmitted` | (Docs rewrite D3, owner decision: keep the value.) A custom field whose component sends nothing under its name (display-only markup, radios with nothing picked, an unchecked checkbox) made every submit of its form fail with "This form can no longer be continued": the submission contract had no rule for an omitted custom control. Its stored value is now kept, and `ClearWhenOmitted()` empties it instead; a checkbox can also post `false` from a hidden input of the same name. | FIXED b26b58f35 |
| FM154 | P3 | tools/generate_builders/templates/resolvable_form_fields.go `LiveOnBlur`, `LiveOnBlurFn`; core/attributes/live.go `LiveFieldAttributes`; core/field/base_form_field_*.go | (Docs rewrite API gaps, owner decision.) A live text field always sent its value while the user typed (`input changed` with a debounce), so a field that should update the form only once the user is done had no way to say so. `LiveOnBlur()` makes a field live on the input's `change` event, which fires once when the user leaves a field they changed; toggles, selects and pickers send each change as it is made either way. | FIXED 31074d8a3 |
| FM155 | P3 | tools/generate_builders/templates/resolvable_form_fields.go, resolvable_layouts.go `ColumnSpanFullFn`; core/field/components/custom_resolvable.go; core/field/fieldUtil/columns.go `ColumnSpanFullWhen` | (Docs rewrite API gaps, owner decision.) `ColumnSpanFull` had no callback form, unlike the other span setters. `ColumnSpanFullFn` spans the whole grid when its callback returns true and one column otherwise, on every field and layout. | FIXED 31074d8a3 |
| FM156 | P3 | view/core/field/layout/wizard_step.templ; static/iridium.css (wizard) | (Docs rewrite Q31, owner decision: lay a step out as a grid does.) A wizard step rendered its fields one under another, so `SchemaColumns` on a step and `ColumnSpan` on its fields did nothing, and the CSS rule for a grid-shaped step never matched. A step renders its fields in a grid, as a tab does, and the dead rule is removed. A wizard's own `SchemaColumns` still don't reach its steps: each step sets its own, as tabs do. | FIXED b355ddd46 |
| FM157 | P3 | view/blocks/fields/color.templ; static/js/components/color.js; static/iridium.css (colour); core/blocks/bfield/color_concrete.go `BrowserColour`; core/form/form_state_transport.go (colour) | (Docs rewrite Q34, second half; owner decision: allow it to be empty.) A colour input always holds a colour, so an empty colour field showed black (or its default) as if it held one, and a colour once set could not be emptied. An empty field now shows no colour, and its input has no name, so it posts nothing, which the form reads as empty; picking a colour names the input, and a clear button (not on a Required, Disabled or ReadOnly field) empties it, which a live field sends at once. `BrowserColour` gives "" for no colour instead of the default's or black. | FIXED a63ea8b65 |
| FM158 | P3 | view/core/field/layout/repeater_card.templ; static/iridium.css (repeater card) | (Owner report.) A collapsible repeater card ran `x-collapse` on its padded content grid, so closing stalled at the padding and then snapped shut, and the divider under the toolbar stayed below a closed card. The collapse runs on a plain wrapper around the content, the divider sits on top of the content so a closing card clips it away, and a closed card rounds its toolbar's bottom corners. | FIXED (this commit) |
| FM159 | P3 | view/core/field/layout/wizard.templ | (Owner report.) The wizard's footer buttons faded in and out, so on the last step Next was still fading out beside Submit and the row jumped into place; each step also slid in. The buttons and steps show and hide at once, with no transition. | FIXED (this commit) |
| FM160 | P3 | view/core/field/layout/tab_container.templ | (Owner decision.) A tab panel faded in and rose into place when its tab was picked. It now shows at once, as a wizard step does (FM159). | FIXED (this commit) |
| FM161 | P3 | view/blocks/fields/color.templ; static/iridium.css (colour) | (Owner report.) The colour field showed the browser's native picker unstyled: a grey frame around an inset square that matched no other input. It keeps the native picker, framed like the other inputs (border, focus ring, invalid state) around a rounded swatch, and the empty field's strike-through lines up with the swatch. | FIXED (this commit) |

| FM162 | P2 | core/form/form_state_transport.go (non-retained fields) | An untouched empty password was fingerprinted as an absent value while the browser posts an empty string, so typing another live field showed its required error. The contract now derives the empty browser projection after clearing the secret, and a no-swap acknowledgement keeps that projection. The small password-validation integration regression fails on the old code and checks untouched/live, explicitly cleared and submitted passwords, correction, and non-retention. | FIXED (this commit) |
| FM163 | P3 (build time, binary size) | core/form/lifecycle.go, form_resolvers.go, form_state_transport.go, node.go, root.go, form_definition_concrete.go, form_resolvable.go; core/context/ctxForm/erased.go, submit_state.go; core/field/erased.go; core/interfaces.go | (Compile-time work, 2026-10-22.) The form lifecycle (the request's draft, the field tree, validation, the state contract and its transport) was generic in the model, so Go compiled and linked a copy of it for every model with a form: about 140 KB of code per model. It is now one non-generic core that reaches the typed request context through `ctxForm.Erase` and fields through `field.EraseFormField`; models travel as `any` holding a `*M`, read with reflection (`core.GetIDOf`, `SetIDOf`, `CopyIDOf`, `IDFieldNameOf`). The draft half of `FormSubmit` moved into the embedded, non-generic `ctxForm.SubmitState`, so the core calls it directly. Typed builders, callbacks and contexts are unchanged. `test/linkcheck` `TestFormLifecycleLinksOnce` checks a model's form code stays under 48 KB (139 KB before, 35 KB after, 31 KB once the form routes' handlers and hook adapters were shared too). A form definition's settings live in `definitionOptions[FS]`, keyed by its context pointer like a field's, so copying and resolving them is shared as well. On a target application, after PG34/PG35: binary 116.5 → 106.2 MB (85.7 → 79.7 MB stripped), `__text` 18.4 → 14.4 MB, functions 57,342 → 54,934. Breaking change for code that used the form tree types (see Breaking changes). | FIXED (`perf/lazy-table-views`) |
| FM164 | P3 (build time, binary size) | core/field/node.go, interfaces.go, base_field_resolvable.go, base_form_field_resolvable.go, base_form_field_layout_resolvable.go, erased.go; core/field/layout/repeater; core/form | (Compile-time work, 2026-10-22.) Go matches interface methods by name and signature, and keeps a method of a type stored in an interface whenever an interface anywhere calls a method of that name: every field type linked about twenty methods for every model it was used with (`GetID`, `GetName`, `GetTreePath`, `SetParentLayout`, the hook getters, `GetSlug` from the embedded action route...), most of them about a field's name and place. Those now live in a non-generic `field.FieldNode` that every field embeds (its fields still read as the field's own, `f.Name`), and `IFormFieldResolvable[T]` is `FieldNode`, `Resolve` and `Copy`. The form lifecycle keeps a field as a non-generic `field.AnyFormField`, whose model-typed operations are one set per model rather than an adapter type per model. `test/linkcheck` `TestFieldsLinkFewMethodsPerModel` allows a field type 8 methods per model (20 to 25 before). On a target application: binary 106.2 → 98.0 MB (79.7 → 74.7 MB stripped), functions 54,934 → 43,187. Breaking change (see Breaking changes). | FIXED (`perf/lazy-table-views`) |
| FM165 | P3 (build time, binary size) | core/field/options.go, base_field_resolvable.go, base_form_field_resolvable.go, base_field_resolvers.go, base_form_field_resolver.go, erased.go; core/field/components/*_resolvers.go; core/field/attributes/live.go | (Compile-time work, 2026-10-22.) A field's resolver, its copy and the operations the form lifecycle runs on it read settings typed by the model, so each field type compiled them again for every model it was used with. A field's settings and state hooks now live in `fieldOptions[C]` and `formFieldOptions[C]`, keyed by the field's context type C (`*ctxForm.Field[T]`) and embedded in the base field types, so they read as before (`f.LabelStr`). C is a pointer, so Go compiles the code that reads them once for every model: the base and component resolvers forward to such shared functions, the lifecycle's field operations are shared but for a layout's fields, and a copy copies the settings in one piece. `attributes.GenerateLiveFieldAttributes` and its siblings take a `context.CustomContext` instead of a type parameter. `test/linkcheck` `TestFieldsLinkFewMethodsPerModel` allows a model 28 KB of field code (41.7 KB before, 23.1 KB after). On a target application: binary 85.0 → 83.1 MB (63.5 → 62.3 MB stripped), functions 39,359 → 38,305. | FIXED (`perf/lazy-table-views`) |
| FM166 | P3 | core/field/interfaces.go, node.go, base_field_resolvable.go, base_form_field_resolvable.go; core/form/node.go, root.go, lifecycle.go | (Review of FM163 and FM164.) The compile-time work changes code an app can write against: field builders lost their getters and setters (`GetName`, `GetID`, `GetDataPath`, `Disable`, `SetFormRoute`, the hook getters, ...), `IFormFieldResolvable[T]` and the form tree types changed shape, and a field type of the app's own that overrode one of those methods is no longer asked, without a compile error. Options: (a) keep it, documented in AUDIT_MIGRATION.md (current; FM164's commit says the owner approved removing the internal getters); (b) restore the methods: Go links a type's method for every model once any interface calls a method of that name, so each comes back for every field type and model (FM164: a target application's binary 98.0 → 106.2 MB); (c) restore them as functions (`field.NameOf(f)`), which still breaks the callers. Recommendation: (a), with the override caveat in the migration notes, which list every method Iridium no longer calls (X20). | INPUT |
| FM167 | P2 (accessibility) | view/blocks/fields/radio.templ | (Demo review, 2026-11-03.) The radio field doesn't use the shared field wrapper. Its `Description` and `Tooltip` are dropped: the demo's Appearance picker sets a description that never shows. Its label is a bare `<legend>` with no styles, so the gap to the options is about 2px, against 6px on other fields. When the field is required, the legend sits inside a `<span>` next to the required icon. It is then no longer the fieldset's first child, so the group has no accessible name: `getByRole('group', { name: 'Theme' })` finds nothing. The radio now renders through the shared `FieldWrapper`: the label row carries its tooltip, required icon and description, and the fieldset names that label with `aria-labelledby` (no legend). The fieldset's extra top padding is gone, so the gap matches other fields. New `TestFormRadio` cases (`Description`, `Tooltip`, `RequiredLabelNamesGroup`, `NoLabelNoName`) fail on the old view. | FIXED (this commit) |
| FM168 | P3 | core/form/lifecycle.go `currentFormModel`; core/field/fieldUtil/model_path.go | (Display fields review, 2026-11-05.) A save rebuilds each repeater's list from the form's values, and a list with no rows has none, so a record's empty list came back nil: a JSON column then stored null instead of `[]`. It happened on every save of a form holding an empty repeater, a `DisplayRepeater` or `DisplayKeyValue` included, whether or not anyone touched it. A list saved with no rows now keeps the record's empty list; a nil list stays nil, and a list whose rows were all removed is saved as before. | FIXED (this commit) |
| FM169 | P3 (security) | core/field/components/select_resolvable.go, core/form/select_search_net.go | (Security audit, 2026-11.) A remote-search select answered on its own action route, which ran `SearchResultsUsing` for anyone who could open the page without loading the record or resolving the form, so a select hidden from a user (or disabled or read-only for them) still returned its options. It searches through the form's search route (POST `.../form/search?field=<path>`) with the form's checkpoint; the route opens it, loads the record, resolves the form and refuses (403) a field that is hidden, disabled or read-only. The select's own route no longer answers a select in a form. Breaking change. | FIXED 24bdb9836 |
| FM170 | P3 | core/form/form_state_transport.go `validateCurrentStructuralPolicy` | (Security audit, 2026-11.) Each structural command in a request was checked against the row count from before the request's first command (a duplicate not at all), then counted against the bounds sealed at the last render, so one request with several adds could pass a maximum that had gone down since (a `MaxCountFn` reading the account's plan) and several removes a minimum that had gone up. Each command is now held to the current bounds, counting the rows the request's earlier commands added or removed. Rows already above a lowered maximum are kept, as decided for records with more rows than the cap. | FIXED 6fb135cab |
| FM171 | P3 | core/form/form_state_transport.go; repeater `MaxCount`, `FixedCount`; key-value `MaxCount` | (Security audit, 2026-11.) A maximum of 0 meant "no limit" for adds and duplicates, so `FixedCount(0)`, `MaxCount(0)` or a callback returning 0 accepted any number of rows, while the first-render clamp treated 0 as a cap. The owner chose option (a): 0 allows no rows everywhere (`CanAdd`, the current and sealed bounds, the first render), and `repeater.NoMaxCount` (-1) sets no limit. Breaking change (a maximum of 0 now allows none). | FIXED 779f0333a |
| FM172 | **P2** (security) | core/form/form_state_transport.go `openFormState`, `finalizeFormState` | (Security audit, 2026-11.) A checkpoint bound the route pattern and the leaf record ID only (`Binding.Tenant` was empty), while the record and its driver come from the whole request: a draft sealed under `/campuses/1/rooms/5` opened, rendered and saved under `/campuses/2/rooms/5`, a different record with the same ID. The owner chose option (a): the checkpoint's tenant is the values of the form route's parameters, sealed at render and compared at every open, as FM40's binding meant. A scope that doesn't come from the route (the host, the user) isn't visible to Iridium; the user and session are bound already. Checkpoints sealed before the change fail to open once. | FIXED 7688d7d8f |
| FM173 | **P2** (security) | core/form/lifecycle.go `currentFormModel`; record_overlay.go `restoreRecordRows` | (Security audit, 2026-11.) A repeater row field locked at save time (disabled, read-only, hidden) still saved a draft value the browser sent while it was editable: every draft key under a collection was admitted, and each row loaded from the record took every declared row field from the draft. Each such row now takes from the draft only its fields the user may change at save (those a field outside a repeater would save) and keeps the stored row's value for the rest; rows added in the draft are unchanged. | FIXED 689b36cf3 |
| FM174 | P3 (security) | core/field/base_field_concrete.go `Validate` | (Security audit, 2026-11.) A read-only `Dehydrated` select saved a draft key outside its options after its `ReadOnlyFn` turned on: a read-only field's rules were skipped at save, but its draft value was still projected. A read-only field that writes its value into the model now runs its rules, the options rule included; a disabled field, and a read-only one that isn't Dehydrated, still skip them. Behaviour change (a Dehydrated read-only field whose rule fails now fails validation). | FIXED 455c14d19 |
| FM175 | P3 (DoS) | core/form/form_resolvers.go `prepareActionFileReferences`; core/files/janitor.go | (Security audit, 2026-11.) Upload limits counted the stored files and the new upload only: every fill mints a new draft, and promotion didn't check `StorageMaxDirSize` again, so drafts uploading side by side filled the directory past its limit. A save now checks each field's limit with the directory as it is and every file the save promotes, before promoting any, and stops with the size message (a halt). Pending files of abandoned drafts still need the opt-in janitor, which AGENTS.md now describes. | FIXED 47e59f775 |
| FM176 | **P2** (security) | core/form/form_resolvers.go `resolveFormAction`, `resolveFormLive` | (Security audit, 2026-11, deferred areas.) A form with the view operation renders every field disabled and no submit button, and `Operation`'s doc invites passing the edit page's form to the view page. Its action route still ran the whole save, `BeforeAction`, the `Action` (`ctx.Save()` unless the app gives another, so a no-op save with its hooks, broadcasts and toast, and any side effect a custom `Action` has) and `AfterAction`, for anyone who could open the view page and post the checkpoint it gave them; its live route accepted updates too. Both refuse a view form now, as they refuse a disabled one (uploads already refused its disabled fields). `HideFooter` stays visual only, and its doc says so. Breaking change. | FIXED 240b32c9c |
| FM177 | P3 (docs) | core/formstate/checkpoint.go token lifetime; docs/forms.md | (Security audit, 2026-11, deferred areas: checkpoint reuse after a policy change.) A checkpoint stays valid for `FormStateTokenLifetime` (8 hours) with no revision. Everything a save depends on is checked as it runs (page access, the form's `Disabled` and view operation, each field's state and rules, select options, the record owning each stored file), so a replayed checkpoint can't get past a change of permissions or record state, and a replayed create can't reuse a file the first save stored. Two things come from the draft as it was: a read-only `Dehydrated` field's value, set when the form rendered, and a create, which creates another record when submitted again. docs/forms.md says both and where to handle them. | DOCUMENTED 7d4523b8c |
| FM178 | **P2** (security) | core/formstate/state.go `DuplicateCollectionItem`; core/form/form_state_transport.go | (Security audit, 2026-11, deferred areas.) The duplicate command copied every draft value of a row into the new row, and a new row is saved from the draft whole, so the copy kept the row's hidden, disabled and read-only values: a user could make a new approved row (or one with an internal cost, or another person as approver) by duplicating one someone allowed to set those had saved. A row loaded from the record restores such fields on save (FM173); a new row has nothing to restore from. A duplicate now copies what a save takes from the draft for a loaded row (the fields the user may change, and read-only `Dehydrated` ones, which the server computes from the row); the others start as in an added row. New `formstate.State.DuplicateCollectionItemCopying`. Behaviour change. | FIXED 3cdf76ace |
| FM179 | P2 (security) | core/form/form_resolvers.go `prepareActionFileReferences`; core/field/components/file_upload_concrete.go `ValidateSave` | (Pre-beta re-check, 2026-11-04.) A save never ran the per-file upload rules again (size, type, extensions, name length, per-file `FileRules`): only the upload route did, and a save took any upload of the draft at the field's `Path`. A file uploaded through a looser field sharing the `Path`, or while a rule's controlling field held a looser value, was saved into the stricter field. The save now checks each upload it brings in against the field's rules as resolved for the submitted form, and the refusal shows on the field before anything is promoted. L 5. | FIXED f53ed53f5 |
| FM180 | P2 | core/field/components/file_upload_concrete.go `ValidateSave`; save path as FM179 | (Pre-beta re-check, 2026-11-04.) Count and total-size `FileRules` (`MaxFileCount(3)`) were judged on the upload route against the checkpoint's value plus the one new file, so files uploaded together each passed and a user choosing ten files beat `MaxFileCount(3)`. A save now runs them on every file the saved value references. L 6. | FIXED eb80c5a3d |
| FM181 | P2 (data loss) | core/files/local_file_upload.go `moveProcessed`; core/form/form_resolvers.go promotion | (Pre-beta re-check, 2026-11-04.) Two submits of one draft in flight together: the second found the new upload already stored, skipped the move but still counted it as promoted, and when its action failed its undo deleted the file the first submit had saved with its record. Moving a stored file reports `files.ErrAlreadyStored`, and a save keeps a file it didn't move. L 3. | FIXED 6f68f7cd5 |
| FM182 | P3 (API) | core/form/form_resolvers.go `markHaltResponse` | (Pre-beta re-check, docs Q44.) A halted submit answered exactly like a validation failure (422 with `X-Iridium-Validation`), so a test or a client that isn't htmx couldn't tell them apart. It adds `X-Iridium-Halt: true`, as a halted live update does; the client still needs the validation header to swap the form back in. | FIXED 31ca3e36e |
| FM183 | P3 | core/form/lifecycle.go `haltNotification` | (Pre-beta re-check, docs N6.) A Halt in a live update, a fill or an upload showed a toast titled "Action failed", though no action ran. A halted submit still says its action failed (now through i18n); any other Halt's toast is titled with its message. | FIXED 011ed4498 |
| FM184 | P3 (DX) | core/form/unbound_fields.go `warnUnboundFields` | (Pre-beta re-check, docs Q39.) A field whose name matched no model field (the wrong case, an unexported field, a struct field with another `form` tag) saved without an error and its value never reached the model. In development a save warns once about each such field. | FIXED 4bfd25215 |
| FM185 | P3 | core/form/root.go `populateNode` | (Pre-beta re-check, docs Q42.) Two fields with one name side by side: siblings are keyed by name, so the second replaced the first in the tree before the duplicate data paths check could see it, and the first vanished. It panics with that check's message now. | FIXED 1edd58668 |
| FM186 | P3 (API) | core/field/components/file_upload_resolvable.go `Multiple`, `MultipleFn` | (Pre-beta re-check, docs N12, GitHub #51.) A multiple upload's value stayed string-typed, so a typed `AfterStateUpdated`, `DefaultValue` or `Get` saw only its first file. `Multiple` and `MultipleFn` return the `[]string`-typed field, as select and radio do. | FIXED f05de3337 |
| FM187 | P3 (API) | core/field/components/file_upload_resolvable.go `Deletable` | (Pre-beta re-check, docs N8.) An upload field could be made non-deletable only with a callback: `Deletable()` only turned it on, and it is on by default. `Deletable(false)` turns it off. | FIXED 820e137fc |
| FM188 | P3 (hygiene) | core/context/ctxForm/erased.go | (Pre-beta re-check, sweep.) `Erased.Save` and `HasDriver` were built for every model and never called. Removed. | FIXED 97b832e24 |
| FM189 | P3 (docs) | core/field/layout/repeater/repeater_resolvable.go `Collapsible` | (Pre-beta re-check, docs N10.) The comment promised a folded card shows a header summary; it shows its toolbar. The comment says so. | FIXED 941e54978 |
| FM190 | P3 | static/js/components/select_option.js `init`; `test/js/select_keyboard.test.js` | (Owner report, 2026-11-17, from a plugin's Playwright tests.) The options a select renders from its own config had no `data-option-key` or `data-option-value`, which the select reads; only server-rendered options (remote search results) carried them. Opening the list always focused the first option instead of the chosen one, typeahead on a select without a search box never matched, and choosing an option from a key press read `undefined`. Every option now writes both attributes when it starts. The unit test focuses an open select's chosen option and types "r": focus went to the first option and stayed there before. | FIXED 82739829c |
| FM191 | P3 | static/js/components/select.js `whenListShown`, `focusSelectedOrFirstOption`, `focusOption`, `matchOptionByTypeahead`; `test/js/select_keyboard.test.js`, `test/e2e/tests/select.spec.ts` | (Same report.) Enter or Space on a closed select opened its list but left focus on the trigger, so a keyboard user needed an extra ArrowDown; the arrow keys and typeahead missed on a closed select the same way. The list mounts hidden, opens on the next tick and shows on a later animation frame, and focus was given before it could take it. Focus now waits for the list to show (up to 30 frames), and closing or reopening the list drops the wait. The unit tests show the list a frame after it opens, as Alpine's transition does; the spec presses Enter, Space and the arrow keys on a closed select. | FIXED 82739829c |
| FM192 | P3 | static/js/components/select.js `typeIntoList`, `typeIntoSearch`; view/blocks/fields/select.templ (`searchable` in the config); `test/integration/rendering/form/fields/select_test.go` | (Same report.) The first key typed on a closed searchable select was lost: right after asking the list to open, the select looked for its search box, which is rendered only with the list, so the key went to typeahead (which never matched, FM190). The config now says whether a select is searchable; a key that opens the list starts a new search, and the search box takes focus once the list shows. A remote select's keys go into its search box only, never into the client-side filter, and a key typed on an open remote select's trigger no longer replaces the text already in its search box. | FIXED 82739829c |
| FM193 | P3 | static/js/components/select.js `handlePopoverKeydown` | (Follows FM191.) Once opening the list moved focus to an option, a key typed there did nothing: a searchable select's search box, and typeahead after its first key, were reached only from the trigger, so Enter and then typing no longer searched. A printable key on an option now goes to the search box, or adds to the typeahead. | FIXED 82739829c |
| FM194 | P3 | static/js/components/select.js `selectOption`, `closeAfterChoice` | (Same report.) A single select that can't be cleared (neither `Nullable` nor `Multiple`) stayed open when its chosen option was clicked or chosen with Enter. It now closes as a native select does, keeps its value, and gives focus back to the trigger after a keyboard choice. | FIXED 82739829c |
| FM195 | P3 | static/js/components/select.js `handleSearchKeydown`; `test/js/select_keyboard.test.js`, `test/e2e/tests/select.spec.ts` | (Found 2026-11-17 while fixing FM190–FM194.) ArrowDown or ArrowUp in a select's search box moved focus two options, so ArrowDown skipped the first match: `handleSearchKeydown` handed every key but Enter to `handlePopoverKeydown`, and the same keydown then bubbled to the popover's own handler. The search box now takes only Enter and leaves the rest to the popover. The spec filters a select by "a" and presses ArrowDown in its search box: focus went to the second match before. | FIXED 6b911efed |

### Reviewed, no change needed (regression guards added)

| ID | Area | Note |
|---|---|---|
| N1 | table page / table widget with a failing driver | A `DriverFn` error (e.g. rejecting a bad route parameter) yields a nil `TableInstance`; the view registry already renders the inline "error rendering this component" instead of panicking. Guarded by `TestTableRenderWithFailingDriverShowsRenderingError`. |
| N3 | form submissions | `TestMalformedFormSubmissionsAreRejectedWithoutServerErrors`: real edit form over HTTP with Input(string/int), Switch, Select (single/multi), Time, TextArea, Color, Range; 14 malformed payloads × fill/action routes → always 4xx, never persisted. |
| N4 | repeater structural commands | `TestRepeaterStructuralCommandsRejectForgedIntent`: forged add/remove/duplicate/reorder commands against a Deletable+Reorderable slice repeater and a `FixedCount(2)` array repeater → 4xx on live/action/fill, nothing persisted; a valid remove still saves. |
| N2 | formstate parsers | Fuzz targets in `core/formstate/fuzz_test.go`; seeds run with `go test`. Run longer with `go test ./core/formstate -run '^$' -fuzz FuzzParseSubmissionMeta`. |
| N5 | e2e page errors and CSP violations | (Section 7, plan G3; covers RV-6.) Specs passed through uncaught page errors and CSP violations unless a spec listened for them. A shared auto fixture (test/e2e/fixtures.ts) fails a test on either, from any page in its browser context; a test that causes one on purpose lists it (`allowedPageProblems`), and a test that already failed gets them attached (e16548a3). It found NT15. From the same review: thirteen `page.waitForFunction` calls passed `{ timeout }` as the function's argument and waited the whole test timeout; the timeout is now passed as the option (3cfb01a7). |
| N6 | custom select with a stored value that is now a disabled option | (Compliance sweep, decision Q7.) No test covered a stored value that is now a disabled option of a custom select. `TestCustomSelectRefusesAStoredValueThatIsNowDisabled` (core/form) stores "fr", disables it and saves through the rendered custom select: the untouched save is refused (422) with the value kept, and another option saves; with "fr" not disabled the untouched save goes through, so the test checks the disabled option. Q7 holds, no fix (43e43b17). |

### Server lifecycle (`core/iridium`)

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| S1 | P1 | iridium.go `Serve`, app.go `IridiumApp.Serve` | `Serve` called `os.Exit(1)` when the port was invalid, when no port in the fallback range could be bound, or when the server stopped with an error — a library ending the host process, skipping its recovery and every `defer` (realistic trigger: the service starts before the network interface has the configured host address). First fixed as a panic (1aa6f1fb); **revised** to the idiomatic framework contract (398a7384): `Serve` returns an `error` for failures to start or unexpected stops, and `nil` after a signal-initiated shutdown (even if the drain times out, so `log.Fatal(app.Serve(mux))` does not fail on a normal stop). **Migration:** callers that ignore the result now exit 0 instead of 1 on a startup failure — use `if err := app.Serve(mux); err != nil { log.Fatal(err) }`. Apps that run `Serve` in a goroutine and recover UI failures can `panic(err)` on the returned error to keep that recover path. `docs/assets.md` updated. | FIXED 1aa6f1fb, 398a7384 |
| S2 | P3 | iridium.go `Serve` | The listen address was built with `"%s:%d"`, so an IPv6 `AppHost` (e.g. `::1`) produced `::1:3333`, which never binds. Now `net.JoinHostPort`. | FIXED 1aa6f1fb |
| S3 | P2 | iridium.go `Serve` shutdown; network/sse/sse.go | On SIGINT/SIGTERM, `server.Shutdown` waits for active requests, and an open SSE stream never finishes — so any open browser tab made shutdown wait the full 30 s drain and then log "graceful shutdown failed" (Docker's default 10 s stop timeout SIGKILLs first). `Broker.Close` now ends every stream and refuses new ones; `Serve` calls it through `RegisterOnShutdown` (section 2, S2-17). | FIXED c589befc |
| S4 | P2 | iridium.go `Serve` port fallback | If the configured port is busy, the UI silently binds the next free port (up to +9). Behind a firewall that allows only the configured port, the UI is then unreachable with no error. Section 8 (Q23): production fails naming host:port; development falls back only when the port is in use, and other listen failures are reported as they are (they were retried and reported as "no available ports"); the bound port is read back (port 0). Breaking change. | FIXED ef835029 |
| S5 | P3 | iridium.go `Serve` timeouts | `ReadTimeout: 30s` covered the whole request body, so a large upload over a slow link was cut off, and it could not be changed. `config.ReadTimeout` now sets it (30 s when unset); section 2, S2-29. | FIXED 5a3657a3 |
| S6 | P3 | core/iridium/iridium.go `Serve` | (Section 8, S8-4; the test race from the pause.) `Serve` registered its SIGINT/SIGTERM handler only after listening and printing the banner, so a SIGTERM in that window took the default action and killed the process without a graceful shutdown (the port tests stop `Serve` as soon as it answers: "signal: terminated" once in a full run). `signal.NotifyContext` now runs before listening. | FIXED 5df3ad97 |
| S7 | P3 | core/iridium/iridium.go `newServer` | (Final checks, `-race`.) The shutdown hook that closes the SSE broker (S3) read `sse.GlobalBroker` on the goroutine `Shutdown` starts for it and never waits for, so a panel registered after an earlier `Serve` shut down raced with that read: `go test -race -count=3 ./core/iridium` failed in two tests. The server reads the broker once when it is built; panels create it before `Serve`, so an app's shutdown is unchanged. | FIXED 491d7197 |
| S8 | P1 | core/iridium/iridium.go `InitRoutes` | (Docs rewrite P18.) `RegisterExternalPages` stored its pages, but the loop that registered their routes went in a route-registration refactor (2d137366), so every page outside a panel (a public feedback form, a landing page) answered 404. `InitRoutes` registers them again, after the panels. | FIXED d623dea9b |
| S9 | P3 | core/iridium/iridium.go `startupBanner`; main.go `Version`; core/version | (Pre-beta re-check, docs Q41.) The start-up banner printed a hard-coded v0.0.1 and `Version()` returned 0.1.0, both out of date. Both read the Iridium version Go records in the build info, so no release has to update them. | FIXED 3b6c43972 |

### Layout (`core/layout/menu`, `core/layout/navigation`)

Read in full. No panics found: nil nav elements and nil/hidden menu actions are guarded, and nav resolvers never return nil.

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| L1 | P3 | nav_bar.go / nav_link_group.go `Sort` | Entries with the same order and name used `sort.Slice` (not stable), so their relative position could change between requests. Now stable with the key as a final tie-breaker. | FIXED 2ac6445c |
| L2 | P3 | nav_link.go / nav_link_group.go `newNavLinkWithConcrete`, `newNavLinkGroupWithConcrete` | Sidebar URLs were the element's raw slug, so a nav-visible page with route parameters (e.g. `/teams/{team}/members`) rendered a literal `{team}` href, and a resource whose first accessible sub-page is a record page (`{id}/edit`) linked there. Links now fill route parameters from the nav's request (`routes.Resolve`, values escaped); an entry the request cannot fill is left unlinked (section 4). Follow-up L4: route values are only available on a full page load. | FIXED 97397e9c |
| L3 | **P3** (fatal crash) | nav_link_group.go `newNavLinkGroupWithConcrete` | The nav tree recursion had no cycle guard; a custom `IPanelNavElement` whose children lead back to an ancestor (or itself) recursed until `fatal error: stack overflow`, ending the process on first render (built-in cycles already fail at boot). The builder now keeps an ancestor set and leaves a repeating child out with a warning, plus a depth cap of 32 for an element that returns fresh child objects on every call. | FIXED e3b95743, a9fb8867 |
| L4 | P3 | core/panel `navFragment`, panel_nav_route.go (new); sidebar refresh (nav.js, navbar.templ) | (Section 4, L2-b.) L2's route values come from the request the nav is built for: a full page load has them, but the nav-refresh fragment (`GET <panel>/ir/nav`) has none, so a refresh on a team page drops the team links, and HTMX navigation (which swaps only `#content`) keeps the sidebar's last full-load values (arriving at team 7 from team 5 still links Members to team 5). Section 7: a page response that passed the page's own checks (200 HTML, full load or content navigation) carries a signed copy of its route values (`Iridium-Nav-Route`; key derived from `app_key`; one panel, one user, one hour); the sidebar's refresh element keeps it and sends it back, the refresh fills the values from it (handing back the same copy, so it never extends), and the browser rebuilds the sidebar when a value its visible links use changes. Not the `HX-Current-URL` sketch: the page's checks never ran for that URL, so the sidebar's labels, badges and `CanAccess` callbacks would have run with values the user may not see. The token was first good for 24 hours; the reviewer's RV-76 note cut it to an hour (307ca035), and docs/nested-pages.md says callbacks that show data for route values check access themselves. | FIXED 65c68ab3, 307ca035 |
| L5 | P3 | static/js/components/sidebar.js, table.js | (Section 7, plan F1, JS SC-1.) Escape anywhere resized and saved the desktop sidebar size, including an Escape that closed a select or date picker, left a text field or ended table row navigation. It now resizes only for an Escape no handler marked used (checked after dispatch) with focus on the page or in the sidebar; the table marks its row-navigation Escape used. | FIXED 1d1464cc |
| L6 | P3 | static/iridium.css (sidebar) | (Section 7, S7-6, owner report.) A sidebar entry with sub-pages is a box holding its label link and the chevron toggle; the link was only as tall as its text and inside the padding, so a click near the box's upper or lower edge or in its left padding did nothing (full and mini sidebar). The link now covers the box through a positioned pseudo-element, and the chevron sits above it with its own area. | FIXED aebfcecc |
| L7 | P3 | view/core/navigation/navbar.templ | (Section 7, plan F7, templ SC-6.) Every sidebar group named the same heading id. Each group has its own; a group without a heading has no `aria-labelledby`. | FIXED 92aa29da |
| L8 | P3 | view/core/navigation/nav_top_menu.templ | (Section 7, plan F9, templ SC-8.) The top menu's link always said it was the current page; dropped (the sidebar links mark the current page). | FIXED 824bc185 |
| L9 | P3 | static/js/components/sidebar.js; core/panel (`HideSidebarSwitcher` on the concrete); view/root/app/app_content.templ | (Section 7, plan E4, JS SC-2.) One saved sidebar layout applied to every panel, even with the switcher hidden. It is saved per panel path, and the saved side is ignored when the panel hides the switcher. Each user's saved layout resets once (the old key isn't read). Breaking change. | FIXED 3c7be7e2 |
| L10 | P3 | core/logger/logging.go; core/iridium/app.go | (Docs rewrite Q12.) Level filtering lived inside `StdLogger`, so a logger installed with `SetLogger` got every level whatever `InternalLogLevel` said; and `LevelFromString` read only exact lower-case names, taking `"warning"` or `"WARN"` as debug. The package functions filter by the configured level before calling the installed logger (documented on `SetLogger`), level names are read in any case with `warning` for warn (`ParseLevel`), the app warns about an unknown `InternalLogLevel`, and `GetLevel` reports the current level. Breaking change. | FIXED 1a760a593 |
| L11 | P3 | static/iridium.css `.ir-menu-button-text` (user menu) | (Owner report, 2026-11-05.) The user menu button stacks the name over an optional description in a column as tall as the button, with nothing centring it vertically. Without a description the name sat at the top, 8px above the avatar's centre line. The column is now centred, so the name alone sits level with the avatar; a name with a description is unchanged. `test/e2e/tests/user_menu_layout.spec.ts` fails on the old CSS: the name is 8px off the avatar's centre. | FIXED (this commit) |
| L12 | P3 | static/js/components/sidebar.js `recomputeLayout` | (Owner report, 2026-11-11, on an iPhone.) On a phone the sidebar is a drawer, and `recomputeLayout` set it to hidden whenever the layout was mobile. It runs after every htmx swap and every window resize, so a live table refresh, a poll or an SSE update closed the open drawer under the user, and so would iOS Safari's toolbar collapsing as they scroll. The drawer now starts closed and closes when the layout becomes mobile; after that it stays as the user left it, and nav links still close it. `test/js/sidebar.test.js` and `test/e2e/tests/nav.spec.ts` ("a live table refresh leaves the open phone drawer open") fail on the old code: the drawer is hidden after the refresh. | FIXED (this commit) |

### Assets (`core/asset`)

Read in full.

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| A1 | P2 | registry.go `HeadTags` | `RegisterCSSVariables` values were HTML-escaped inside `<style>`, a raw-text element where entities are not decoded: quoted values (font stacks, `url("...")`) and `&` rendered as `&#34;` / `&amp;` and broke the rule. Values are now written verbatim with `<` rewritten as the CSS escape `\3c` (so a value cannot close the element); invalid property names are skipped with a warning. | FIXED 0c4f8ed4 |
| A2 | P3 | registry.go `streamFile` | A file asset registered to a directory answered 200 with an empty body, hiding the mistake. Now 404. | FIXED 2ac6445c |
| A3 | P3 | asset.go `FileAsset.ContentType`/`Header`; registry.go `RegisterRoutes` | Options were mutated after the asset was stored in the registry, without the lock, while the handler read them and ranged over the header map per request: a data race after `Serve` started. Options are now set under the registry lock; the handler reads the content type and a header copy under it (section 5). | FIXED c0408b09 |
| A4 | P3 (performance) | registry.go `streamFile` caching | Outside production every registered asset was `Cache-Control: no-cache`, and `embed.FS` files have a zero modification time, so there was no `Last-Modified`/`ETag` to revalidate against: every full page load re-downloaded every registered asset. A file without a modification time now gets an `ETag` from a content hash (cached only for `embed.FS`, hashed per request otherwise); a matching `If-None-Match` gets 304 (section 5). | FIXED 643ee574, fa4c3034 |
| A5 | P3 (performance) | network/http.go `GeneralRoutes` (`/static/assets/`) | Same class as A4 for Iridium's own bundle (iridium.js, iridium.css, charts, date picker): served from `embed.FS` with a zero modification time and no `Cache-Control`, so every full page load re-downloads it. Section 8: each copy sent (plain, brotli, gzip) has a content ETag computed once per embedded file and `Cache-Control: no-cache`; a revalidation gets 304. | FIXED b2102e32 |
| A6 | P2 | static/assets.go (`//go:embed`) | (Section 7, reviewer coverage SC-1.) `go:embed` of a directory leaves out names starting with `_`, so Vite's shared chunk `_commonjsHelpers-<hash>.js` answered 404, every flatpickr locale chunk failed to import and the date picker showed English in every locale. Embedded with `all:`; a test checks that every built asset is served from the embedded files. | FIXED e976c657 |
| A7 | **P2** (security, supply chain) | package.json `build:css`, package-lock.json | (Security audit, 2026-11.) The CSS build ran `npx @tailwindcss/cli`, which was in neither package.json nor the lockfile, so each rebuild ran whatever release the registry offered that day with the builder's rights, and its output is committed under `static/assets`. `@tailwindcss/cli` and `tailwindcss` are dev dependencies pinned to 4.3.4 (the CLI release named in the committed stylesheet), locked with integrity hashes, and every `npx` passes `--no --` (without the `--`, npm took the tools' own flags, fixed in a later commit); `test/js/locked_build_tools.test.js` holds package.json, the workflows and `scripts/*.sh` to it. The lockfile was resolved from registry metadata on 2026-11-09, when enhanced-resolve 5.26.1 and magic-string 1.4.5 were under two weeks old. The first rebuild with the locked packages showed that the committed stylesheet had come from an older Tailwind theme: the font stack it shipped is now declared in static/iridium.css. | FIXED 9548f0242 |

### Other areas (pages, widgets, bootstrap, auth, misc.)

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| G1 | P3 | bootstrap/auth/gate/gates.go typed gates | Typed gates asserted (panic outside production) when the request had no authenticated user; they now deny. Also `DefineSimpleTypedGate` was built on `DefineTypedGate` and asserted "Target not provided" whenever it was checked — as designed — without a target, so simple typed gates were unusable in development; it no longer requires a target. Type mismatches still assert (configuration errors). First tests for the package. | FIXED 32ab9471 |
| R1 | P3 | 19× `dynamic_resolvers.go` `register*Once`, `core/notification/action_resolver.go` | Lazy resolver registration marked a type as registered *before* registering it. A second request racing the very first use of a type could resolve before registration finished and get a one-off rendering error. All 19 copies now use `bootstrap.Registrations`: the first caller registers, any other waits (bounded 5 s, logged) until it finishes. An instrumented run of 60 packages found no registration that re-enters its own key, so the feared `sync.Once` deadlock does not occur in practice (section 5). | FIXED 344c424f |
| NT1 | P3 | notification/slicestore `List` | Returned the shared record pointers; rendering read `ReadAt` after the lock was released while `MarkRead` could write it — a data race the tests now catch under `-race`. `List`/`Get` now return shallow copies (section 2, S2-18). | FIXED 18377eb2, 5f6612bc |
| SSE1 | P3 | network/sse Notifier buffer (10) / client buffer (20) | Bursts beyond the buffers drop events (logged as a warning). Debounced table refreshes rarely hit it; the exposure is edge-triggered events (sent only on change) — a dropped one leaves the UI stale until the next change. Rechecked in section 2 and left as a behaviour-change decision. Section 7 (decisions Q15 and Q24, with NW12): the broker coalesces refresh signals per stream (latest wins, other events kept, bounded at 128 then one resync message; a message the broker's queue had no room for makes every stream resync), and a reconnecting page refreshes its live components. A coalesced message moves to the end of the queue, so changed, deleted, changed for one record no longer arrives as changed then deleted (RV-52 note 1, 856a73c8). The resync's limit is NW16. | FIXED f55be59c, 856a73c8 |
| MW1 | **P2** | network/middleware/compression.go, panic_catch.go, spa.go, error_pages.go | If a handler panicked after >512 bytes were written, the gzip stream had started and `RecoveryMiddleware` wrote its plain-text error into the same response (garbled output); the 500 also carried whatever headers (HX-Trigger, HX-Redirect, Content-Disposition) the handler had already set, which htmx acted on as if the request had succeeded. `RecoveryMiddleware` now aborts the connection once part of the response is out instead of appending to it, and Compression/Spa/ErrorPages no longer flush a panicking handler's unsent buffer (section 2, S2-14). | FIXED 423de542, 4286f9c4, 01b006fa, bb4b700d |
| P1 | P3 | page/panel/panel_form_record_page.go `CanAccess` | A missing record (or a failed driver) was answered with `http.Redirect(..., 500)`; now the normal 404 / mapped status, and the log call has its format verb. The denial response is the project-wide `Redirect(403)` convention — see PG1. | FIXED 32ab9471 |
| PG1 | P3 | page/panel `CanAccess` (all six page types) | A denied request was answered with `http.Redirect(w, r, "/", http.StatusForbidden)`: a 403 with a `Location` header and a bare "Forbidden" link body (browsers don't follow non-3xx redirects; HTMX showed an error toast with no text). Now answers the translated 403 error page (`errors.forbidden`), like actions and CSRF (section 1, PGS-2). Breaking change. | FIXED b473259 |
| PG3 | P2 | page/panel/resolvers.go `resolveBasePanelPage`; core/widget/unavailable.go | A widget whose content could not be resolved (e.g. a **form widget** whose `FillModel`/record store fails) came back from `ResolveViaRequest` as a typed-nil concrete. On a page with a widget grid (`HeaderColumns`/`FooterColumns`) the page then called `GetColumnSpan` on it: **nil-pointer panic → the whole page was a 500** for one failing widget. It now keeps its slot and renders the inline rendering error, as a failing table already did (N1). | FIXED 3e434d62 |
| PG4 | P2 | core/widget `SetHidden` / `SetHiddenFn` | Resolved onto the widget concrete and **never read**: "hidden" widgets rendered anyway (e.g. a widget meant only for administrators). Pages now leave hidden widgets out. | FIXED 3e434d62 |
| PG5 | P3 | page/panel `buildPageTabs` + page resolvers | A visible page tab whose slug needs a route parameter the current request lacks (e.g. a list page sharing tabs with `/{id}` sub-pages) made `resolveBasePanelPage` fail; the page resolvers used `PanelPageResolvable.Resolve` (a `Must*` that returns nil on error), so the view panicked on the nil page concrete — 500 with a stack trace instead of a clean error. The four page resolvers now resolve the chrome with its error (500, logged, tab named) (section 1, PGS-1). | FIXED 2f7bdf6 |
| R2 | P3 | bootstrap/registry.go | `MustResolveComponentFromResolvableWithRequest` (behind the public `Widget.Component(w, r)`) **asserted** on a resolve failure — a request-time error such as a failing form widget — where its `WithContext` twin logs; it now logs and renders the inline error. `RegisterStaticView`/`RegisterNamedView` stored a nil component / nil view func after the assert when asserts are off, so every later render using it panicked; bad registrations are no longer stored. (Sweep X2.) | FIXED 3e434d62 |
| R3 | P3 | bootstrap/registry.go `ResolveStaticView`, `ResolveContextFromRequest`; core/field/base_form_field_layout_resolvers.go | (Section 5, SC-9.) The two resolvers didn't call `ensureInitialized`, so a call before any registration dereferenced a nil map holder (panic instead of an error); a layout resolver also dereferenced a failing `MustResolveConcreteWithContext` result. Both entry points now guard; the layout resolver returns the error instead of dereferencing it. | FIXED 710f3997 |
| WG1 | P3 | core/widget `SetLazyLoad` / `SetLazyLoadFn` | Resolved onto the concrete and never read: lazy loading was not implemented. Removed along with the rest of the Widget API rename (owner request 3, section 4, OR3): the field, getters and resolver line are gone. Breaking change. | FIXED 24a28d03 |
| LG1 | P3 | core/logger | Every logger call was formatted with `Printf`, and ~27 call sites concatenated error text into the format string (`logger.Error("…: " + err.Error())`), so a `%` in the error (URL-encoded paths, percentages) printed as `%!x(MISSING)`, garbling the very message that explains a failure (including assert panic messages). Fixed at the root: a message without arguments is now passed to the logger as `"%s"` and the message; a custom `ILogger` must format both (section 5). | FIXED d4c3f299 |
| PG2 | P3 | page/base_page.go `AuthMiddleware` | `AuthMiddleware` replaced the page's list and every `CanAccess` was built on it, so calling `CanAccess` twice kept only the last check — a shared admin gate plus a page's own check let every user passing the second one in. Checks now add up (AND) on routes and in the nav lock (section 1, PGS-3). Breaking change. | FIXED 91395ef |
| PG6 | P2 | page/base_page.go `GetPageMux` | (Round 1 PGS-4.) A page's own route ran `Middleware` then `CanAccess`; every sub-route (widgets, form/table routes, actions, `CustomRoutes`, child pages) ran `CanAccess` first — a check relying on page middleware (a team/tenant loader) denied all sub-routes while the page itself still rendered. Fixed to run the same order everywhere; a follow-up (section 1, RV-9) found the order was aligned only *between* the two groups — within each list, a page's own route still ran its middleware and `CanAccess` checks last-listed first while its sub-routes ran them first-listed first. Both now share one middleware list built the same way. Breaking change (a page listing several middlewares relying on the old order needs to reverse the list). | FIXED a50bcbd, 47c9569 |
| PG7 | P2 | network/wrapper/mux_prefix.go (`CustomRoutes` mux) | (Round 1 PGS-5.) `"POST /sync"` became `"/reportsPOST /sync"`: a boot panic for any method-qualified custom route. The prefix now goes after the method. | FIXED 6a829f5 |
| PG8 | P2 | page/base_page.go `RegisterRoutes` | (Round 1 PGS-6.) A page at the panel root registered pattern `"/"`, a net/http catch-all: every unknown URL under the panel (typos, stale HTMX routes) rendered the dashboard with 200. Root pages now register `"/{$}"`. Breaking change. | FIXED 7900464 |
| PG9 | P2 | core/routes/util.go `Slugify` | (Round 1 PGS-7.) Route parameter names were lowercased and `_` turned into `-`: `Route("/teams/{teamID}")` registered `{teamid}`, so `ctx.Param("teamID")` was always empty (driver 404 on every request); `RecordParam("roomID")` and `{team_id}` panicked at boot; `{path...}` lost its catch-all. Names are now kept verbatim. Breaking change. | FIXED 4ebd5b5 |
| PG10 | P2 | view/root/page/errors.templ `UnauthorizedPage` | (Round 1 PGS-10.) Passed `ErrorPageData{}` by value while the view is registered for `*ErrorPageData`, so resolution always failed, and every error page then rendered its (nil) component anyway: a confirmed nil-pointer panic whenever `ErrorPages` answered a full page load with 401 (status already written, response truncated). Now passes a pointer; every error page renders a plain message when resolution fails (section 1). | FIXED 96c8e89 |
| PG11 | P3 | core/panel/panel_resolvable.go `PanelMiddleware`/`AuthMiddleware` docs | (Round 1 PGS-11.) Docs said `PanelMiddleware` "runs after `AuthMiddleware`, so the request is already authenticated" — the stack actually runs root → panel → auth, so a permission check placed there sees no user. Docs corrected to point permission checks at `CanAccess`/`AuthMiddleware`, with a guard test pinning the order (section 4). | FIXED 75579df1 |
| PG12 | P3 | core/resource `RegisterRoutes`; core/panel `registerPanelItems` (groups) | (Round 1 PGS-12.) Resource sub-pages and nav-group children were always registered on the auth tier, so their `SkipAuth`/`SkipPanel` were ignored (fail-closed: a public page inside a group needed a login). A new `wrapper.TieredRegisterer` lets resources and nav groups register through the right tier (section 4). Breaking change (a page that already called `SkipAuth()` inside a resource/group becomes public). | FIXED be4eb347 |
| PG13 | P3 | page/panel `CompileRoute` (`Carrier.Prefix`), `RegisterWidgets` (`SetSlug`) | (Round 1 PGS-13.) Registering the same page/resource object in two panels prefixed its carried action routes twice and doubled widget slugs, so the first panel's actions/widgets 404'd. The page now keeps its carrier's routes and each widget's own slug from the first compile (section 4). | FIXED 27ad958a |
| PG14 | — (owner) | core/iridium/app.go, core/panel/panel_resolvable.go, network/wrapper | (Owner, OWNER-1, from `audit/alpha-candidate`.) `IridiumApp.ObserveRoutes` and `Panel.ObserveRoutes` report every route pattern as mounted (general, asset and panel routes, the panel path prefixed), after the mux accepts it, so an application can audit what it serves. Follow-up (section 8 reviewer, P3): `RegisterPanels` passed the app's observer to every panel even when it had none, and a panel refuses an observer once its routes are registered, so listing such a panel panicked in an app that observes nothing; the observer is passed only when set. | FIXED e05d47f2 (owner), 2a9b21b2 |
| PG15 | P3 | view/root/page/panel_page.templ, static/iridium.css | Header widgets sat directly on the page content: their container had only top padding and the content's top margin was commented out, so a table or form touched the widget row above it on every page type. A header container holding widgets is now marked `data-has-widgets`, and the content below it keeps the 16px widget gap (12px with compact padding). The clean stylesheet rebuild also drops utility classes that only an untracked nested worktree used, and adds `w-24` from a tracked test. | FIXED (this commit) |
| PG16 | P2 | core/panel/panel_resolvable.go `registerPages`; network/middleware/spa.go; core/context/ctxkeys | (Docs rewrite P20.) With `Spa` among the panel's middleware, as recommended, a standalone page, documented as rendering without the panel's chrome, came back as the panel's shell around a second `<html>` document unless it also skipped the panel and auth tiers. Standalone pages now register through the same tiers with their requests marked first (`ctxkeys.StandalonePage`), and `Spa` leaves a marked page's response as it rendered; the rest of the panel's middleware still runs. | FIXED 1436e9a48 |
| PG17 | P2 | core/page/panel/panel_form_record_page.go `HeaderActions`; core/driver/resolvable.go `IsSet` | (Docs rewrite P21.) A record page's header action without a driver of its own answered every click with a 500 ("record action requires a driver"), although the page's form has one. Such an action now loads its record with the page form's driver, resolved per request. (The entry's other half, no `Driver` method on the action, is already fixed at HEAD: `ActionResolvable.Driver` exists.) | FIXED 57fc556e1 |
| PG18 | P2 | core/resource/resource.go, interfaces.go | (Docs rewrite P2; owner decision.) A resource's `Driver` and `DriverFn` were never read, though the comment said the driver served table listing, form load and save and navigation badge counts, and `GetTable` and `GetForm` always answered nil. AGENTS.md scoped a user's rows with a resource `DriverFn`, which scoped nothing. They are removed, with the `make:resource` template, the alias comment, AGENTS.md (scoping now on each table and form) and the e2e and integration apps; each page's table and form takes the driver. Breaking change. | FIXED 662e110e2 |
| PG19 | P3 | core/page/panel/IPanel/interface.go; core/layout/navigation/nav_link_group.go; core/page/panel/resolvers.go `sortPageTabs` | (Docs rewrite P3; owner decision.) An element without a `NavigationOrder` or `PageTabOrder` got a hash of its name (1000 to 1999), and ties sorted by name: the default sidebar and page tab order was stable but arbitrary, neither registration order (which `PanelItems` and the resource comment promised) nor alphabetical. Unset orders are `IPanel.DefaultOrder` (1000), and every navigation and tab sort keeps entries of the same order in registration order (no name tie-break). An order below 1000 sorts first, above it last. Breaking change. | FIXED 6b7e527ba |
| PG20 | P3 | core/layout/navigation/nav_top_menu.go; core/panel/panel_resolvable.go | (Docs rewrite P4.) A panel's top menu copied `AppName`, `AppDescription` and `AppIcon` when `NewPanel` ran, so a panel built before `NewIridiumApp(cfg)` showed "Iridium / v0.1.0". The menu reads them when the panel renders, where the panel sets no title, description or icon of its own (`NavTopMenu.WithAppDefaults`). Same class as FM133 and FM138. | FIXED abd7232fd |
| PG21 | P3 | core/page/panel/table_page.go; panel_table_page.go; resolvers.go | (Docs rewrite P23.) A standalone `TablePage` returned its table as a bare fragment, with no HTML document (which `StandalonePages` serves without the panel shell, PG16) and no `View` hook, unlike a standalone `FormPage`. It renders the table in the base page document, and `View(fn)` overrides the rendering around the table, on a standalone and a panel table page alike. Breaking change. | FIXED 68ab0040b |
| PG22 | P3 | core/layout/menu/menu_resolvable.go `NoAvatar` | (Docs rewrite P7, comment only.) `NoAvatar` said the menu would show no avatar at all, but the view keeps a circle with the label's initial on purpose: in the mini sidebar and the top bar it is the only part of the button to click. The comment says so. | FIXED 87071a311 |
| PG23 | P3 | core/panel/panel_resolvable.go `SSE`, `NavTopLink`; core/page/panel/custom_panel_page.go `Slug` | (Docs rewrite P8, comments only.) `Panel.SSE` said it enables server-sent events, but the stream is always registered and `SSE` only sets its middleware; `NavTopLink` uses its URL as written, unlike the panel-relative `PanelNavLink` and `HXRedirect`; `CustomPanelPage.Slug` returns nothing because `page.IPage` asks for that signature (`Route` chains). The comments say so; renaming or changing signatures would break apps. | FIXED 3d1170c5f |
| PG24 | P3 | core/panel/constants.go `NewHeaderAction` | (Docs rewrite P12 and Q16.) `NewHeaderAction` carried "TODO - double check that resolver!"; its resolver is the one a page's header actions use, and a test shows a panel header action running its callback. A header action's name is also its route slug (any letters kept; a non-ASCII route works), which the doc comment now says. | FIXED 5747fafdf, 7b160cecb |
| PG25 | P3 | tools/generate_builders/templates/pages.go `Breadcrumbs`, `BreadcrumbsFn` | (Docs rewrite P22.) `Breadcrumbs` and `BreadcrumbsFn` said they enable breadcrumbs, but no view renders any. They are marked deprecated with that reason; implementing breadcrumbs or removing the methods is left to the owner. | FIXED 5d6c9b649 |
| PG26 | P3 | AGENTS.md | (Docs rewrite P19, documentation half.) A standalone page renders without the panel shell, so it has no notification stream and no `#content`; AGENTS.md now says how a custom view wraps its content in `global_sse` and to leave the page with `ctx.HardRedirect` after a save. Giving the default standalone root that plumbing is INPUT. | FIXED f50836ad9 |
| PG27 | P3 | AGENTS.md | (Docs rewrite P3, documentation.) AGENTS.md now says the sidebar and page tabs follow registration order, with `NavigationOrder`/`PageTabOrder` moving an item (lower first, 1000 when unset). | FIXED e15d890c8 |
| PG28 | P3 | test/integration/basic_app/routing_test.go `TestAllGeneralRoutes` | (Found while running the checks.) The test expected Go's plain 404 text for an unmatched route inside a panel, but since f3cc5bcfb the panel's middleware renders the panel's not-found page, so it failed at `origin/main` too. It expects the 404 status and that page. Test only. | FIXED 238f999a9 |
| PG29 | P2 | view/root/root.templ, standalone_shell.templ; view/root/page/base_page.templ; core/page/base_page.go, standalone.go; core/context/context.go `HXRedirectRaw`; core/iridium/iridium.go | (Docs rewrite P19.) A standalone page's default view put its content straight into `<body>`: no notification stream, so a toast sent from its form never showed, and no `#content`, so `ctx.Reload`, `ctx.HXRedirect` and a form's reload after a save failed with "htmx Target not found". The default view wraps the page in `root.StandaloneShell` (the panel's notification stream when a panel serves the page, and `#content`), which a custom view can use too. A standalone page answers a reload of its `#content` with its content alone, and a `#content` navigation from another page with a full load; `HXRedirect` from a standalone page loads its URL in full. Pages outside every panel are marked standalone too. Breaking change. | FIXED 3629d6bc9 |
| PG30 | P3 | core/panel/panel_resolvable.go `NavSideFullyCollapsible` | (Docs rewrite P5, owner decision: remove; no deprecations before a public release.) `NavStyle(panel.NavSideFullyCollapsible)` did nothing: the sidebar treats every style but `top` as `left`, and its mini and hidden states already cover collapsing. The constant is removed. | FIXED dc5df59e9 |
| PG31 | P3 | tools/generate_builders/templates/pages.go; core/page/panel/panel_page_resolvable.go, resolvers.go | (Docs rewrite P22, owner decision: remove until breadcrumbs are implemented.) `Breadcrumbs` and `BreadcrumbsFn` on the panel pages rendered nothing; PG25 had deprecated them. They are removed, with `HasBreadcrumbsBool` on the page resolvable and concrete, so breadcrumbs can be designed from the navigation later. | FIXED 27da94004 |
| PG32 | P3 | core/page/panel/IPanel/interface.go; core/layout/navigation/nav_link_group.go; core/page/panel/resolvers.go; view/root/page/panel_page.templ; core/panel/panel_resolvable.go; tools/generate_builders/templates/pages.go | (Owner request, 2026-10-21.) A page whose `CanAccess` refused the user stayed in their sidebar, greyed out, so every role saw every page it could not open; a denied sub-page's tab stayed a link to the access-denied error; and a page beneath a denied one stayed a usable link. Owner decision: hide by default. A denied page leaves the sidebar and the page tabs; `ShowDeniedNavigation()` on the panel, or on one page, group or resource, shows denied entries greyed out (a shown tab is a disabled button), and what is beneath a denied entry is denied with it. Breaking change. | FIXED c9477a9a4 |
| PG33 | P3 | core/page/panel/panel_nav_group.go; core/resource/resource.go; core/page/panel/IPanel/interface.go; network/wrapper/mux.go | (Owner request, 2026-10-21.) A navigation group or resource had no `CanAccess`, so restricting a section meant a check on each page beneath it, some built in other packages. Groups and resources have one: it guards every page beneath them on every tier, and the checks stack like middleware with a parent group's and each page's own. | FIXED 802d43f4c |
| PG34 | P3 (build time, binary size) | core/page/panel/resolvers.go and the panel page constructors | (Compile-time work, 2026-10-22.) Building any panel page registered the resolvers of every page kind for its model: form, record, custom and table. A registration is a generic function instantiated per model, so every model with a form page compiled and linked a table page for itself, and the table stack behind it (`TableResolvable` and the table it renders). Each kind now registers its own resolvers when a page of it is built, and the chrome every page shares registers for the page's context type. `panel.RegisterPageResolvers` was removed; it is back for apps that call it (registering every kind for a model), and Iridium no longer calls it. | FIXED (checkpoint branch `perf/lazy-table-views-checkpoint`) |
| PG35 | P3 (build time, binary size) | bootstrap/batch/register_once.go `RegisterUserType`, `RegisterTableViews`; core/page/panel/table_page.go; cmd/alias/templates/table.go, widgets.go; bootstrap/views/defaults/widgets.go | (Compile-time work, 2026-10-22.) Each model's generated `init` calls `batch.RegisterUserType`, which registered the model's column, tab filter, table and table widget views. A view registration is a generic function instantiated for the model, so every model compiled and linked the table stack for itself, table or not; 31 of a target application's 41 generated models build no table. `RegisterUserType` now runs the model's startup checks only, and the new `batch.RegisterTableViews` registers the table views: `NewTablePage` and the generated `Table` and `TableWidget` helpers call it. A table widget built from `table.NewTable`, for a model without a table page, needs the call at startup; the missing-view error says so. The form widget's view isn't generic and registers once with the default views. With PG34, on that application: functions in the binary 81,060 → 57,342, binary 147.0 → 116.5 MB (105.1 → 85.7 MB stripped), cold `go build ./...` 70.9 → 47.5 s wall and 299 → 221 s of CPU (medians of five, empty build cache). Superseded by T45: the table views are no longer generic, so nothing registers them per model and `batch.RegisterTableViews` is removed again. | FIXED (checkpoint branch `perf/lazy-table-views-checkpoint`); superseded by T45 |
| PG36 | P3 (build time, binary size) | core/page/panel/panel_page_resolvable.go, resolvers.go and the panel page types; core/action/actions/interfaces.go; tools/generate_builders/templates/pages.go | (Compile-time work, 2026-10-22.) `PanelPageResolvable`, what every panel page has in common, took the page's model as a type parameter only to type its header actions, so every model with a page linked its own copy of the navigation and page tab methods (40 functions for a form page). It is now keyed by the page's context type alone, and holds its header actions as the non-generic `actions.IHeaderAction` (the `HeaderActions` builders still take typed actions), so pages of every model share it. `test/linkcheck` `TestPanelPageBaseLinksOnce` fails if a model links it. On a target application: binary 83.1 → 81.4 MB (62.3 → 61.3 MB stripped), functions 38,305 → 36,844. Breaking change for code that names `PanelPageResolvable[Ctx, T]` or `NewPanelPage[Ctx, T]` (see Breaking changes). | FIXED (`perf/lazy-table-views`) |
| PG37 | P3 | core/page/panel/panel_page_resolvable.go and the panel page types | (Review of PG36.) Code that names `PanelPageResolvable[Ctx, T]` or `NewPanelPage[Ctx, T]`, or reads `HeaderActionsArr` as typed actions, no longer compiles. Options: (a) keep it (current); (b) restore the names as a generic alias, `PanelPageResolvable[Ctx, T] = PanelPageBase[Ctx]`: code naming the type compiles again, but Go 1.27's compiler crashes ("internal compiler error: shaped receiver") on a generic type of the app's that embeds the alias with its own type parameter and calls one of its methods, which is the code the alias would be for; (c) give the page base its model back, which undoes PG36 (a target application: 81.4 → 83.1 MB). Recommendation: (a). | INPUT |
| PG38 | P3 | static/iridium.css `.ir-panel-page-header-content`, `.ir-panel-page-actions` | (Owner report, 2026-11-05, substitution's Notifications page.) The heading and the header actions were both free to shrink, so a description longer than its line squeezed the actions into a narrow column. Three buttons wrapped onto two rows, left-aligned, and the first row stopped short of the right edge. From the small breakpoint up, the actions now keep their width, up to half the header, and every row sits against the right edge; the heading takes the rest and its description wraps. `test/e2e/tests/panel_page_header.spec.ts` fails on the old CSS: the three actions are on two rows. | FIXED (this commit) |
| PG39 | **P2** (security) | core/page/panel/panel_page_resolvable.go `registerChildren`; network/wrapper `MuxFor` | (Security audit, 2026-11.) A page's sub-pages and nested pages were registered on the parent's tier without reading their own `SkipAuth`/`SkipPanel`, so every child of a `SkipAuth` page, and every route beneath it, was served without the panel's `AuthMiddleware` unless the child guarded itself. Resource and navigation-group pages already got the tier their own flags select (PG12). The owner chose option (a), each child gets the tier its own flags select: a tier from `MuxFor` keeps the panel's stack, with the parent page's middleware and checks added to every tier of it, and `wrapper.ChildMux` registers each child on its own tier beneath them. Breaking change (a child of a `SkipAuth` page is behind the login unless it calls `SkipAuth` too; a `SkipAuth` child of a private page is public unless the parent's `CanAccess` refuses). | FIXED a2e943b8a |
| PG40 | P3 (API) | core/page/panel/table_page.go `CanAccess` | (Pre-beta re-check, docs Q38.) `TablePage.CanAccess` took a `*context.Context` where every other page's takes a `*ctxPanel.PanelPage`, so one check couldn't guard both kinds of page. It takes the page context. | FIXED 2e06d0159 |
| PG41 | P3 | core/panel/panel_resolvable.go `Path` | (Pre-beta re-check, docs P1.) A panel at the site root (`Path("")` or `Path("/")`) mounted `//{path...}` and answered every route but `/` with a redirect to itself; the owner decided a panel needs a path, but nothing enforced it and the doc comment offered the root. `Path` panics on the root. | FIXED 345b15c69 |

### Widgets (`core/widget`)

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| WG2 | — | core/widget/**, tools/generate_builders | (Owner request 3, section 4.) Widget builders were `SetName`/`SetNameFn`, `SetHidden`/`SetHiddenFn`, `SetLazyLoad`/`SetLazyLoadFn` (and the chart's `WidgetName`/`WidgetNameFn`) on the embedded `WidgetResolvable`, returning the base type, so a chain lost the widget's own builders (`SetHidden(true).Stats(...)` did not compile). Every widget type now has generated `Label`/`LabelFn`, `Hidden`/`HiddenFn`/`Visible`/`VisibleFn` (field style, returning the widget's own type). Breaking change (see Breaking changes). | FIXED 24a28d03 |
| WG3 | P2 | view/core/widgets/stat_widget.templ | (Round 1 PGS-8.) A stat without an icon (optional) was a nil-pointer panic mid-render, failing the whole page. Icon is now skipped when nil. | FIXED 28253b3 |
| WG4 | **P2** (security) / **DECIDED Q4** | page/panel `RegisterWidgets`; core/widget `HiddenFor` | (Round 1 PGS-9.) A widget hidden with `SetHidden`/`SetHiddenFn` was left off the page but its routes stayed reachable to anyone who could open the page — confirmed: a hidden table widget still served its rows at `<page>/<widget>/table/data`. Owner decision Q4: "Hidden means prevent the routes." Every route a page registers for a widget, including carried actions, now checks `Hidden` per request and answers 403 like a failed action `Can` (section 1). | FIXED e213fd2 |
| WG5 | P3 | core/widget/stats `StatsWidgetResolvable.Component(w, r)`; other widget types | (Round 1 PGS-14.) `Component(w, r)` returned `templ.NopComponent` for stats (rendered nothing outside a page), and no widget type's `Component(w, r)` checked `Hidden`: a widget hidden from a user rendered its data for them anyway when a page's own content called it. Stats now resolves and renders; all four widget types check `HiddenFor` first (section 4). | FIXED 22d6c2f3 |
| WG6 | P3 | view/core/widgets/chart2.templ `MetricChart` | (Round 1 PGS-15.) Unused demo component with a large inline `x-data` object and console logging (not CSP-compatible). Removed (section 4). | FIXED 7989e542 |
| WG7 | P3 | widget/chart `ChartWidgetResolvable.RegisterRoutes` | (Section 1, S1-1.) The chart widget registered `"/widget/" + Slug` under a page, producing an unclean joined path (`/widget//reportssales`) that net/http redirects before routing — dead code, since lazy loading (the only reason for the route) was never implemented. The chart now registers no route and renders with its page (section 4). | FIXED e840c418 |
| WG8 | **P2** (security) / **DECIDED Q4** | core/panel `Panel.Widgets` / `registerWidgets` | (Section 4, S4-1.) Panel-level widgets registered their routes on the auth tier directly, bypassing the Hidden check WG4 added for page widgets (a table widget hidden from guests still served its rows), and never registered their actions (row actions 404'd). Both paths now share `widget.Register`. | FIXED fde49954 |
| WG9 | P2 / **DECIDED Q4** | page/panel `resolvePageWidgets` | (Section 4, S4-2.) A page resolved every widget's content (table `DriverFn`, form `FillModel`) and only then dropped hidden ones: a widget hidden from a user still loaded its data for them on every page view, and a hidden widget whose content failed showed its rendering error to the users it was hidden from. `HiddenFor` is now checked first. | FIXED c3072e7e |
| WG10 | P3 | core/action/actions `Callback`/`ModalForm` (`ActionRouting.SlugStr`) | (Section 4, S4-3.) One table/form definition object used by two pages (e.g. a list page and a dashboard widget built from the same `TableDefinition`) keeps only the route registered last, so both pages' buttons post to it; when the two pages have different access checks this can answer 403 for users the other page allows (no privilege gain). Section 8 (the second sketch): a warning at registration names both routes (an action registered at a second route; a widget under a second slug), and the `NewTable`, `widget.Register` and action route docs say to build one per page. A resource in two panels registers the same panel-relative routes and is not warned about. Resolving an action's URL per render was not done. | FIXED df47a9ec |
| WG11 | P3 | core/widget (stats, table, form default views) | (Section 4, S4-I1.) `Label` is on every widget type (OR3) but only the chart view renders it. Section 8 (Q25): the stats, table and form views show a non-empty `Label` as a heading, once, and none for an empty one; the `Label` docs suggest leaving it empty for a table or form with its own title. Breaking change. | FIXED 2fc4cda8 |
| WG12 | P3 | core/panel `Panel.Widgets` | (Section 4, S4-I2.) Panel-level widgets register their routes (now gated, WG8) but the panel never renders them; the only real use is a widget a page's own content renders with `Component(w, r)`. Section 8 (Q26): `Panel.Widgets` removed; the `widget.Register` docs point at `HeaderWidgets`/`FooterWidgets`, and `CustomRoutes` for a widget a page renders itself. Breaking change. | FIXED d1def04e |
| WG13 | P3 | static/js/components/apex_chart.js, apex_chart_options.js | (Section 7, plan E5, JS SC-4.) Charts kept the other colour scheme after a dark mode toggle and animated under reduced motion. They redraw when the page's scheme flips and animate only when motion is allowed. | FIXED 2f685d85 |
| WG14 | P2 | static/js/components/apex_chart_options.js, apex_chart.js | (Docs rewrite Q6.) Charts used one colour: every series and slice took `--color-chart-1`, so a chart with several series couldn't be read. Pie and donut charts got the axis options (no slice labels, a series ApexCharts can't plot as slices), and the area's fading gradient made line charts faint and heatmaps grey. Series now take the theme's chart colours in turn (each with its own gradient), line charts and heatmaps use a solid fill, and pie and donut charts take their labels from the categories, a flat series, slice borders, data labels and a legend. Not checked in a browser: whether pie charts still render small. | FIXED 47297c45f |
| WG15 | P2 | static/js/components/stat_count.js | (Docs rewrite Q5.) A stat's count-up read `data-count-to` once, in `init`. `ctx.Reload()` morphs the page, so the stat keeps its element and only the attribute changes, which Alpine does not initialise again: the number stayed at its old value after an action changed the data. The counter now watches the attribute and counts to the new value. | FIXED 839e40bd0 |
| WG16 | P3 | view/core/widgets/chart.templ `chartHeight`; core/widget/chart/chart_widget_concrete.go | (Docs rewrite Q7.) A chart's `height` was read only when it was an `int`, so `400.0` (decoded from JSON), `int64(400)` or `"400"` fell back to 280; it is read as any positive number or numeric string. `ChartWidgetConcrete.Options`, `SetOptions` and `GetChartJSOptions` were set and read by nothing (the view builds the ApexCharts configuration itself); they are marked deprecated rather than removed. | FIXED fd75f591a |
| WG17 | P3 | core/widget/widget_resolvable.go `NewWidgetResolvable`; view/core/widgets/chart.templ | (Docs rewrite Q8.) Chart and stats widgets kept a slug without a leading `/`, unlike table and form widgets, so a page glued it to its route (`/reportssales`, outside the page, with the DOM id `chart-/reportssales`), which broke custom widgets with routes. Every widget's slug starts with `/`, and the chart's DOM id is made selector-safe (`chart-reports_sales`). The `StatWidget` alias comment's typo ("staticitics") is fixed. Breaking change. | FIXED 30c9a7fc9 |
| WG18 | P3 | view/core/widgets/table_widget.templ | (Demo review, 2026-11-03.) The table widget wraps the table in `bg-card rounded-xl border shadow-sm`, but `.ir-table-container` already has its own border, radius and card background. Every table widget gets a doubled edge with a shadow, unlike a table page's single border. A tab filter set to `AboveTable` renders inside the outer card, above a second card holding the table. The widget no longer wraps the table in a card; the table's own `.ir-table-container` is the only one, and an `AboveTable` tab filter sits above it as on a table page. `TestTableWidgetDrawsOneCard` (`core/page/panel`) fails on the old view. | FIXED (this commit) |
| WG19 | P3 | static/ir-theme.css `.dark --chart-1`; static/iridium.css `.ir-stat-widget-icon` | (Demo review, 2026-11-03.) The built-in theme's light `--chart-1` is the orange primary, but its dark `--chart-1` is still shadcn's indigo (`oklch(0.488 0.243 264.376)`). In dark mode, stat widget icons and every chart's first series turn blue next to orange buttons and badges. The dark `--chart-1` is now the dark primary, `oklch(0.72 0.17 45)`. The dark `--chart-3` (amber) and `--chart-5` (red) were too near it and are now blue and yellow. `test/js/theme_palette.test.js` checks each mode's `--chart-1` follows its primary and the dark series sit at least 40 degrees apart; both fail on the old theme. | FIXED (this commit) |
| WG20 | P2 | static/js/components/apex_chart_options.js `readChartColours` | (Pre-beta re-check, docs N1.) Charts read `--color-chart-1` to `5`, but Tailwind keeps a theme variable only where a class uses it, so the shipped stylesheet defines `--color-chart-1` alone and every series after the first had no theme colour. The chart falls back to the theme's `--chart-N`; an app's own `--color-chart-N` still wins. | FIXED d8c687965 |

### Sessions and auth (`core/context`, `core/auth`, `config`)

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| AU1 | **P2** (security) | core/context/context.go `User`; core/context/session/session.go `User` | Only `RequireUserAccount` checked a session's `expires_at`; `ctx.User()`/`UserPtr()`/`session.FromCtx(ctx).User()` accepted any cookie the store could decode (30 days). The SSE stream registers under `ctx.UserPtr()`, so an expired session kept receiving that user's targeted events although every page refused it. One check (expiry, user ID, lookup) is now used by all three (section 2). | FIXED e0e977db |
| AU2 | **P2** (security) | core/auth/user/session.go `SessionUser` | A user lookup returning `(nil, nil)`, a typed nil, a zero value, or another user for a deleted account passed `RequireUserAccount` as signed in; a session with `user_id` 0 was also accepted. `SessionUser` now requires a non-nil user whose `GetID()` matches the session's user ID (section 2). | FIXED 31eb9db2, 0e009fe1 |
| AU3 | **P2** (security) | config/config.go `SetIridiumConfig` | `AppKey`, the HMAC key signing every session cookie, was accepted at any length (1, 8, 16 bytes) and not checked as base64 until later — a short key makes session cookies forgeable offline. The app now refuses to start unless `AppKey` decodes to at least 32 bytes and `AppEncryptionKey` to exactly 32 (section 2/5). Breaking change. | FIXED 9d6a15de |
| AU4 | **P2** (security, open redirect) | network/middleware/remove_trailing_slash.go | In front of the mux, `GET //evil.example/` was answered `301 Location: //evil.example` (also via `/%2F…` and `/\…`). The target is now the escaped path with leading slashes/backslashes collapsed into one (section 2). | FIXED 3c169d7e |
| AU5 | P3 (security) | core/context/cookie.go, network/middleware/csrf.go, require_authentication.go | `CookiePath`/`CookieDomain` applied only when the CSRF cookie was set (its deletion at login/logout used `Path=/`, so the token that should rotate could survive); the auth session and anonymous ID ignored both. `config.CookieOptions` now builds every Iridium cookie (section 2). | FIXED 6e8e36f7 |
| AU6 | **P2** (security default) / **DECIDED Q10** | config/config.go `NewIridiumConfig`, `SetIridiumConfig`, `IsProduction`; core/iridium/app.go | Every safety default keyed off `AppEnv == "production"`, and the default was `"development"`: an app deployed without setting `AppEnv` (or `staging`, `prod-eu`) sent session cookies without `Secure`, kept internal asserts on, sent no HSTS and stored uploads under `./test_files`. Owner decision Q10: only `development`/`dev`/`local`/`test` relax the defaults; anything else, unset included, is production, with a startup warning in development (section 5). Breaking change. | FIXED e0a62ea5 |
| AU7 | **P2** (security default) | config/config.go `GetCookieSecureForRequest` | Follow-up to AU6: plain HTTP to a loopback `Host` still dropped `Secure` whatever `AppEnv` — a same-machine reverse proxy that forwards `Host: 127.0.0.1` (nginx's default) served a public HTTPS site with a non-`Secure` session cookie. Cookies are now `Secure` outside development whatever the Host (section 5). Breaking change. | FIXED 9168d4d7 |
| AU8 | **P2** (security) | core/context/cookie.go `LoginUser`; core/auth/throttle, core/context/login_throttle.go, config/login_throttle.go (new) | No login throttling (`ErrTooManyAttempts` was declared, never used), and every attempt costs a bcrypt comparison at cost 14 (~1 CPU-second): unauthenticated login posts are a CPU-exhaustion lever and guessing is unlimited. Section 8 (Q27): new hashes at cost 12 (the unknown-account hash too, built lazily), and a user model implementing `user.PasswordHashUpdater` is rehashed at its next sign-in (an older cost-14 hash otherwise shows by timing that the account exists; dormant accounts keep that gap until reset, documented). Outside development, failures are counted in memory per identifier and address (5, cleared by a success), per identifier (50) and per address (100) in a 15-minute window, each blocking for 15 minutes; a sign-in is reserved before the account lookup and charged alike for unknown and known identifiers, so a refusal shows nothing about which accounts exist; identifiers are trimmed, lower-cased and hashed; the client address is the peer or, behind `config.TrustedProxies`, the forwarded client (IPv6 by /64). At most `GOMAXPROCS` password checks (dummy ones included) run at once, and a sign-in waits up to 10 s or until its client leaves. `config.LoginThrottle` changes or disables it (docs/authentication.md); the example login page's own limiter is removed, so there is one. Follow-ups (RV-5, RV-7): sign-ins held open no longer pin a full table, and a failure whose entry made room for others still counts. Follow-up (compliance sweep, Q27): the cap on concurrent password checks still applied in development, where a sign-in could wait 10 s and be refused; development now has no sign-in limits at all. The per-identifier limit's lockout trade-off is AU11. Breaking change. | FIXED 5e27c054, 67317ec0, bd8748e5, 5bc86df3, e55a9e6a |
| AU9 | — / **DECIDED Q11** | core/context session store | Session revocation: a session cookie copied before logout stays valid until `expires_at` (stateless cookie store). Owner decision Q11 (2026-09-28): keep stateless sessions — Iridium runs with no files or services — and document the mitigations (`docs/sessions.md`: shorter `SessionMaxAge`, rotate `AppKey` to sign everyone out); a server-side revocation store may be revisited later. | ACCEPTED |
| AU10 | P3 (privacy) | static/js/components/security.js, utils/table_state.js (new); docs/sessions.md | (Section 7, plan E3.) Logout's handler swept htmx session keys htmx 4 no longer writes, and each table's saved search, filters and sorts stayed in the browser for the next user. It clears the saved table states. Only an htmx sign-out runs the handler; docs/sessions.md says so (b7fa8615). | FIXED cc977b73 |
| AU12 | P2 | core/context/cookie.go `LogoutUser` | Logout navigated to its POST-only callback URL after clearing the session. It now returns to the current panel login page and keeps the browser-state clearing event. | FIXED |
| AU13 | P2 (binary size) | bootstrap/auth/policy/policies.go `CallPolicyMethod`; bootstrap/auth/gate/gates.go `check` | (Docs rewrite D1.) The gate called a policy's ability through `reflect.Value.MethodByName(capitalize(ability))`. A `MethodByName` whose name is only known at run time makes Go's linker keep every exported method of every reachable type, so any app that could reach a gate check (`gate.Can` and the rest, or a select column's default `update` check) grew by about a third: a one-table panel with a select column went from 13.2 to 18.0 MB (darwin/arm64) and from 22.6 to 33.9 MB (js/wasm). Policies are now called explicitly: a policy implements `policy.Policy` (`Authorize(ctx, ability, args...)`) or is built with `policy.For[Model]().Ability(name, check)`. Ability names match exactly (`view-any` works), a check gets the model as `*T` whether the gate was given a `T` or a `*T`, and a panicking check still denies. `CallPolicyMethod` is now `Check`; `ValidatePolicyMethods` and `PolicyMethodNameGuard` are gone. A test builds two small programs and checks that an unused exported method is left out of both. Breaking change. | FIXED 0b8c11012 |
| AU11 | P3 (security trade-off) | config `LoginThrottle.MaxFailuresPerIdentifier` (AU8) | (Section 8, the AU8 INPUT.) The per-identifier limit (50 failures in 15 minutes) stops guessing one account's password from many addresses, but anyone who can send 50 failures from 10 addresses (the per-pair limit is 5) locks that account out everywhere for 15 minutes, its owner included. The owner chose option (a): keep 50, within NIST 800-63B's "no more than 100 consecutive failures", documented in docs/authentication.md with the lockout cost and how to raise it or turn it off. | DOCUMENTED dd164df4c |
| AU14 | P2 | core/context/context.go `HardReload` | (Docs rewrite Q3.) `ctx.HardReload()` redirected to the request's own URL, which from an action is its POST route (`HX-Redirect: /admin/header-actions/export`), and a GET there answers 405. It now reloads the page the action was clicked on (`HX-Current-Url`), as `Reload` does. | FIXED 9e6619727 |
| AU15 | P2 | config/config.go (the default `Config` before the app sets its own) | (Docs rewrite Q11.) The package's default configuration, in force until `NewIridiumApp` runs, had internal asserts on although its unset `AppEnv` means production, so an assert hit while the app was being built (a theme or asset registered before `NewIridiumApp`, say) panicked in production. The default now has asserts off; `NewIridiumConfig()` is unchanged, and `SetIridiumConfig` still turns them off outside development. Three tests that relied on the old default turn asserts on themselves. Breaking change. | FIXED 5c7a880c5 |
| AU16 | P2 | core/context/cookie.go `checkCredentials`; core/auth/user/session.go `IsNil` | (Docs rewrite Q18.) Signing in with no registered user type called the nil `user.UserFactory` (its "user factory not configured" branch was unreachable), and a `GetByIdentifier` returning a typed-nil `*User` with no error passed the `u == nil` check and was dereferenced: both panicked instead of refusing the sign-in. The first answers `user.ErrNoUserType`; the second is an unknown identifier (`ErrInvalidCredentials`, after the same dummy hash check), using the typed-nil check `SessionUser` already had, now `user.IsNil`. | FIXED 86aeb30bf |
| AU17 | P3 | core/context/context.go `Reload`, `HardReload` | (Docs rewrite P10, same family as Q3.) Without `HX-Current-Url`, which htmx always sends but other clients may not, `Reload` and `HardReload` sent the browser to the request's own URL: from an action, its POST route, which answers a GET with 405. Both now fall back to this site's `Referer` (a plain form post sends one) before the request's URL; another site's Referer is ignored. | FIXED 23920db89 |
| AU18 | P3 | bootstrap/auth/gate/gates.go `runGate`; bootstrap/auth/policy/policies.go | (Docs rewrite Q19, the parts D1 left.) A gate callback that panicked failed the request, while a policy check that panics denies (`policy.Check`); it now denies too, saying it panicked. `PolicyWithAfter` and `AfterFn` said only that they run when no method is found; they now say `After` runs only for an ability the policy has no check for, always with `result` false, and not after the policy's own checks. The reflective-dispatch items (parameter count message, pointer receivers, kebab-case abilities, the promised development warning) went with D1 (AU13). | FIXED dbdb43f34 |
| AU19 | P3 | core/page/example/login.templ | (Docs rewrite Q20.) The example login page linked "Reset your password" to `/admin/reset-password`, which no page serves (in any panel), and its unused `Form()` template linked to `<panel>/register`. The link and the template are removed; an app that copies the page adds its own reset link. | FIXED 9f93ede23 |
| AU20 | P3 | core/page/example/login.go `GetLoginForm` | (Docs rewrite Q17, second half.) The example login's email field was `Live()`, gaining nothing: each pause while typing it re-rendered the form, which wiped the password (fixed in general by FM146), and submitting within the debounce could race the live request into "This form can no longer be continued". The email field isn't live. | FIXED b08323b85 |
| AU21 | **P2** (security) | network/middleware/require_authentication.go `RequireUserAccount` | (Security audit, 2026-11.) The panel strips its path before routing, but the login exemption compared the stripped path with the panel's full login path: a protected page whose panel-relative route began with `/admin/login` (a group "Admin" holding a page `/login`) was served with no session check, and the panel's own login page never matched (with `RequireUserAccount` on every route it redirected to itself). Only routes registered as `/login` or under `/login/` pass, judged by the matched pattern, so a route such as `/{team}/board` reached through `/login/board` still needs a session. | FIXED 9ce899594 |
| AU22 | P3 (security) | core/context/cookie.go `LogoutUser` | (Security audit, 2026-11, deferred areas.) Signing in expires the browser's anonymous ID; signing out kept it. That ID is where an anonymous visitor's toasts go and what their toast actions are bound to, so the next person on a shared browser carried an ID the previous user could read from their own cookies, open a stream with, and use to receive and act on the next person's toasts. Signing out expires it too (docs/sessions.md). | FIXED 90380df4e |
| AU23 | P3 (DX) | bootstrap/auth/gate/gates.go `runGate`; bootstrap/auth/policy/policies.go `Check` | (Pre-beta re-check, docs N3.) A gate or policy check that panicked denied with no log, so a typed gate's type check, which panics in development, failed silently. The recovered panic is logged. | FIXED d0a8d35c8 |
| AU24 | P3 | bootstrap/auth/gate/gates.go `typedGateSubjects` | (Pre-beta re-check.) The gate decided "no user" with a helper of its own that saw only a nil pointer, unlike `user.IsNil`: a typed nil of another kind reached a typed gate's callback as a user. It uses `user.IsNil`. L 1. | FIXED c0504f8f5 |

### Network and middleware (`network/middleware`, `network/sse`)

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| NW1 | **P1** | network/middleware/error_pages.go | `ErrorPages` buffered every response behind a writer without `Flush`: in the scaffold's root tier the SSE stream answered 500 (live notifications never connected), downloads sat in memory, an error's own headers (Allow, Retry-After, cookies, HX-Trigger) were dropped, and an HTMX error went out over SSE to every tab with an empty response. The writer now decides at `WriteHeader`: replaced errors are held, everything else is written through (section 2). | FIXED 02e737a0 |
| NW17 | P3 | core/panel/panel_resolvable.go mounted mux | Unknown paths and method mismatches bypassed panel middleware, leaving plain 404 responses even with ErrorPages enabled. Mux-generated errors now pass through root and panel middleware, preserving 405 and Allow. | FIXED |
| NW18 | P3 | network/middleware/spa.go `Spa`, lang.go `Lang`; core/panel/panel_resolvable.go `PanelMiddleware` | (Docs rewrite Q9, owner decision: document the order.) With `PanelMiddleware(middleware.Spa, middleware.Lang)` the page kept `lang="en"` and an untranslated navigation: `Spa` renders the shell with the request it receives, so a locale resolved by middleware after it reaches the page content only. The doc comments and AGENTS.md now say to list `Lang` first. | FIXED 4b361e6be |
| NW2 | **P2** (security, disclosure) | network/sse/sse.go, core/form/form_resolvers.go | One broker served every panel and untargeted broadcasts reached every authorized stream: a form's record-change warning broadcast its FEID/record ID (and any advisory title/message/URL) to users of every other panel (a customer portal next to the admin panel). Streams now record their panel; `Broker.ForPanel(path)` scopes what is sent (section 2). | FIXED da1d02f3 |
| NW3 | P3 (security) | network/middleware/headers.go | Production HSTS was always `max-age=31536000; includeSubDomains; preload`: subdomains and preload are the app owner's call. Default is now `max-age=31536000`; `config.StrictTransportSecurity` sets the whole value (section 2). Breaking change. | FIXED 5b9b2e32 |
| NW4 | **P2** (security, clickjacking) | network/middleware/headers.go | The only middleware sending `X-Frame-Options`/nosniff/referrer/opener/HSTS also sent a CSP whose `script-src` stops the regular Alpine build, so a panel outside `CSPMode` (the default) had no frame protection. New `middleware.SecurityHeaders` sends the headers without a CSP (section 2). | FIXED 4ecd8899 |
| NW5 | P3 | network/middleware/spa.go | Spa passed any panel path with a dot through as a static file: a record page such as `/admin/users/a.b@example.com` got no page shell on reload and no `no-store`. A dotted path is now a page like any other (section 2). Breaking change. | FIXED d4e9939c |
| NW6 | P3 | network/http.go | Precompressed `.br`/`.gz` static assets were sent without `Vary: Accept-Encoding` (a shared cache could serve brotli to a client that can't read it), and `/static/assets/` listed its directories (section 2). Breaking change. | FIXED 796f04d0 |
| NW7 | P3 | core/context/context.go `Reload` | Without `HX-Current-URL` (a plain form post, or an HTMX request without the header), `Reload` sent the client to the path with the panel prefix stripped: `/settings` instead of `/admin/settings`, a 404 (section 2). | FIXED bae6bacb |
| NW8 | P3 | core/context/ctxTable/table.go, core/context/context.go | `RefreshTable` replaced `HX-Trigger`, dropping a notification or navigation refresh added before it, and `AppendHXTrigger` dropped a header holding bare event names (section 2). | FIXED e3ab3724 |
| NW9 | P3 (security) | core/files/local_file_upload.go `Load` | `Load` served every stored upload `inline`; an app serving uploads through it on its own route rendered an uploaded HTML or SVG file in its own origin. Only raster images, PDFs and plain text are inline now; everything else downloads as an attachment, all with `nosniff` (section 2). Breaking change. | FIXED 7041265a |
| NW10 | P3 (security) | network/middleware/cors.go | Listing `"null"` (or an empty entry) in `AllowedOrigins` admitted sandboxed frames and `file:` pages with credentials and the CSRF token header. Both are now refused even when listed (section 2). Breaking change. | FIXED bcfac545 |
| NW11 | P3 | core/context/ctxkeys/ctxkeys.go | Request-context keys are exported untyped strings (`"ir-user"`, …), so another package using the same string collides (staticcheck SA1029). Section 8 (Q32): the eight context keys are `ctxkeys.Key`; the session, cookie and session-value names (`AuthSessionID`, `AnonSessionID`, `FormBindingID`) stay strings, and the CSRF token's session and cookie get their own name, `ctxkeys.CSRFSession`, beside the `CSRF` context key. Breaking change. | FIXED 4d930877 |
| NW12 | P2 (HTTP/1.1) | static/js/components/sse.js; network/sse/sse.go | (Section 7, plan E1, JS SC-6; decisions Q15 and Q24.) Each tab's event stream held one of HTTP/1.1's six connections to the host, so the seventh tab never loaded. A hidden tab closes its stream and reconnects at once when shown (a background tab connects when first shown; going back online after the give-up retries); on any reconnect the page refreshes its live components. Fixed with SSE1. | FIXED f55be59c |
| NW13 | P3 | network/middleware/headers.go | (Section 7, plan A2.) `SecurityHeadersMiddleware` sent its Content-Security-Policy whatever `CSPMode` said, which breaks the regular Alpine build. The policy is sent only in `CSPMode`; `ContentSecurityPolicy` builds it. Breaking change. | FIXED df714dc1 |
| NW14 | P3 (security) | network/middleware/headers.go; test/e2e/server (script fragment route) | (Section 7, plan A3, decision Q14.) With `'strict-dynamic'`, a script that a trusted script inserted ran whatever its origin. It is dropped: script-src is `'self'` and the nonce, so a script from another site in swapped HTML is refused (Chromium reports the request as failed with "csp"). Breaking change. | FIXED f1c1461a |
| NW15 | P3 | network/middleware/headers.go, view/root/root_tags.templ, apex_chart*.js; test/e2e/server (hidden chart page) | (Section 7, plan A4.) style-src had no nonce, so nonce'd styles (the CSS variables block, `RootTags`, ApexCharts' stylesheet) were blocked. style-src takes the nonce; `RootTags` stamps style tags; charts pass the nonce to ApexCharts. | FIXED e238c87e |
| NW16 | P3 | network/sse/queue.go | (Section 7, RV-52 note 2, on SSE1's queue.) Past 128 pending messages a stream's queue is replaced by one resync message, which also drops pending toasts that a resync doesn't bring back (persisted ones come back with the bell's refresh). Only a stream far behind its events gets there. | ACCEPTED |
| NW19 | P3 (security) | core/files/local_file_upload.go `Load`; core/form/file_net.go (upload route) | (Security audit, 2026-11.) A stored file went out with `Last-Modified` and no cache directive unless the tier's middleware added one (`Spa` skips upload routes; only `RequireUserAccount` sets `no-store`), so on a `SkipAuth` page, or with an app's own authentication, a shared cache could keep a file the route's checks served to one user for anyone asking for the URL. Both send `Cache-Control: private, no-store` unless a directive is already set. | FIXED c3b544121 |
| NW20 | P3 (security, log forging) | core/files/metadata.go `ExtractMetadata`; local_file_upload.go | (Security audit, 2026-11.) An upload's file name comes from the request, and an RFC 2231 `filename*` can carry CR/LF: it went into the temp file's name, which the janitor and promotion errors log, so one upload could add a forged log line. Control characters, line and paragraph separators and bidirectional controls in the name become `_`. | FIXED cad5e2475 |
| NW21 | P3 (DoS) | network/helpers/form.go `GetFormData`; config `MaxMultiPartFormSizeBytes` | (Security audit, 2026-11.) Form, upload and select-search requests parsed their bodies with `ParseMultipartForm`, whose limit bounds memory only: file parts past it went to disk with no limit, and a row action's `RowIndex` did the same through `FormValue`. `MaxMultiPartFormSizeBytes` was documented as a hard stop but only the opt-in `middleware.MaxRequestBodySize` read it, and no guide or scaffold mounts it; on a `SkipAuth` form an anonymous client could make the server store an arbitrarily large body. The owner chose option (a), the cap in `GetFormData`: `helpers.ParseRequestForm` caps the body at `MaxMultiPartFormSizeBytes` before parsing it (and a URL-encoded body at net/http's own 10MB, which net/http drops for a capped body) and refuses a longer one with 413. `GetFormData`, a select's search and `RowIndex` use it. Breaking change (an upload past the limit needs the limit raised). | FIXED eb84e73c6 |
| NW22 | **P2** (security, stale authorization) | core/panel/panel_resolvable.go `authorizeSSE`; network/sse/sse.go; static/js/components/sse.js | (Security audit, 2026-11, deferred areas.) A panel's SSE stream was authorized once, when it opened, and lasts as long as its tab: after the session expired, the user was removed or the panel's middleware stopped accepting them (a role taken away), it kept receiving the panel's broadcasts (record advisories with their titles and messages, custom events and their payloads) and the user's toasts. A stolen cookie's stream outlived `SessionMaxAge` the same way. The panel now gives each stream that is authorized or has a user a check (`sse.WithRecheck`): every `sse.RecheckInterval` (a minute) it runs the panel and auth middleware again on a copy of the stream's request, and a stream they no longer answer the same for sends `iridium-reconnect` and ends. The page reconnects at once, without the connection toasts, and catches up, which sends a page that is no longer signed in to sign in. A sign-out in one tab still leaves another tab's stream on the cookie it opened with until that tab is hidden and shown, or the cookie expires (docs/sessions.md). | FIXED 450455922 |
| NW23 | P3 (security) | network/sse/sse.go `listen` | (Security audit, 2026-11, deferred areas.) Every new stream's anonymous ID was logged at Debug, the default `InternalLogLevel`. That ID is where the browser's anonymous toasts go, action buttons included, so anyone reading the logs could open a stream with it and receive them. The line says only whether there is one. | FIXED 7696cd21b |
| NW24 | P3 (security, API) | network/sse/sse.go `Broker.Send` | (Security audit, 2026-11, deferred areas.) `Broker.Send` was documented as sending an event to the current user, but it broadcast to every authorized stream of every panel; an app that trusted the comment would show one user's data to all of them. Removed: `Broadcast`, `ForPanel`, `SendToUser` and `SendToSession` say who they reach. Nothing in the repository called it. Breaking change. | FIXED 3d84ee059 |
| NW25 | P3 (availability) | network/sse/limits.go; sse.go `ServeHTTP` | (Pre-beta re-check, GitHub #74.) Streams had no cap and no lifetime: each holds a goroutine and a broker slot for as long as its client keeps it open. `sse.MaxStreams` (10000) and `sse.MaxStreamsPerClient` (32, per signed-in user or anonymous browser) refuse a stream past them with 503 and `Retry-After`; an anonymous stream ends after `sse.AnonymousStreamLifetime` (30 minutes) with the reconnect event, and its page opens a new one. | FIXED 6fd6b34e9 |

### Notifications (`core/notification`)

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| NT2 | P3 | core/notification/action.go `Invocation` | An action payload over 8 KiB (its size depends on user data) panicked the request after the change it reported was already saved. The action is now left off the notification, with an error log (section 2). Breaking change. | FIXED 19df42ab |
| NT3 | P3 | core/notification/persisted.go `PersistAll` | `PersistAll` broadcast `persisted-notifications-changed` to every client of every panel, so all of them refetched their unread count. It now pings each recipient (section 2). Breaking change. | FIXED 370fac6c |
| NT4 | P3 | core/notification/notification.go | A notification sent to a user was rendered in the app's default language, not the recipient's (`user.LocaleProvider`) (section 2). | FIXED 82017c17 |
| NT5 | P3 (security) | core/notification/action_temporary.go, action.go | Temporary action tokens were a bare HMAC under `AppKey`, the same key that signs session cookies; they are now signed with a key derived for this purpose (section 2). Breaking change (tokens issued before the upgrade fail after it). A token can still be used again until it expires (24 h default); documented as by-design (an action that must not run twice checks the state it changes). | FIXED 20713cd9 |
| NT6 | P3 | core/notification/action_resolver.go | The toast action token travels in the query string, so it reaches access logs; accepted, since it is bound to the recipient's session and useless alone. (Security audit, 2026-11: not alone for an anonymous recipient, whose session the token carried; see NT23.) | ACCEPTED |
| NT7 | P2 | static/js/utils/safe_html.js (new), iridium.core.js; test/e2e/server/main.go | (Section 7, plan C3.) Toasts arrive over SSE or the notify `HX-Trigger` and go through `x-safe-html`, then `htmx.process`. Their action buttons were rendered by another request, so they carried that request's nonce, or none for a recipient's notification; hx-csp rewrites nonces only in htmx response bodies, so with `CSPMode` on it stripped `hx-post` from every toast button and notification actions did nothing. `x-safe-html` now gives the elements using the allowed htmx attributes (NT8) this page's nonce before htmx processes the toast. | FIXED 14aae735 |
| NT8 | P3 (security) | static/js/utils/safe_html.js | (Section 7, plan C2.) The toast sanitizer let every `hx-` attribute through (and the `data-hx-` forms as data attributes): `hx-on` handlers, `hx-get` or `hx-trigger` on load, `js:` values. It now keeps only `hx-post`, `hx-swap`, `hx-push-url`, `hx-target`, `hx-confirm`, `hx-confirm-title` and `hx-nonce`, and removes `data-hx-` attributes; DOMPurify's URL check (kept for `hx-post`) drops `js:` and `javascript:` actions, which htmx would run as script. Fixed in one commit with NT7: stamping the nonce is only safe once the allowlist is in place. | FIXED 14aae735 |
| NT9 | P3 | static/js/utils/safe_html.js | (Section 7, S7-2, found testing NT8.) DOMPurify checks every allowed attribute value as a URL and drops one whose first word is followed by a colon, so a toast action with the confirmation "Warning: this cannot be undone" (or such a title) lost `hx-confirm` and posted at once without asking. `hx-confirm` and `hx-confirm-title` are exempt from that check; NT10 removes script values. | FIXED 82c572b8 |
| NT10 | **P2** (security, CSPMode) | static/js/utils/safe_html.js | (Section 7, S7-2 follow-up, reviewer.) NT9's exemption also let `js:` and `javascript:` confirmations through. htmx runs those as script when no dialog handles the confirm event (pages rendered with `root.Root` have no confirm dialog), and the toast button carries the page nonce, so with safeEval, injected toast markup ran script on one click. Such `hx-confirm` and `hx-confirm-title` values are removed before the nonce is stamped. | FIXED 76d8cfa4 |
| NT11 | P3 | core/notification/notification.go, persisted.go | (Section 7, reviewer coverage SC-4.) A typed-nil recipient passed `recipient == nil` and `GetID` panicked in `SendTo`; `Persist` and `PersistAll` had the same check. `SendTo` skips it; `Persist` and `PersistAll` refuse it before writing. | FIXED 09e48644 |
| NT12 | P3 | view/core/notification/global_notifications.templ | (Section 7, plan F6, templ SC-5.) Toasts weren't announced. The toast list is a polite live region (it keeps its list role; a status role would orphan its items). | FIXED a259cd2e |
| NT13 | P3 | static/js/components/persisted_notifications.js, persisted.templ | (Section 7, plan E6, JS SC-10.) The swipe found its button by translated label in an attribute selector; a label with a double quote made the selector throw. Buttons carry `data-notification-action`. | FIXED ee93fd95 |
| NT14 | P3 | view/core/notification/persisted.templ; static/js/utils/local_time.js (new) | (Section 7, plan E7, templ SC-9.) Notification times used the server's zone and a fixed format. The server sends UTC, and `x-local-time` formats it in the viewer's zone and language. | FIXED a71e5cc5 |
| NT15 | P3 | static/js/components/toast_item.js | (Section 7, S7-8, found by the page-error guard N5.) A toast's swipe captured the pointer without a guard; `setPointerCapture` throws when the pointer is no longer active (it ended before the handler ran, or the event came from script), and the error escaped as an uncaught page error. The capture is tried and a failure ignored, as the notification centre's swipe does. | FIXED f682d13d |
| NT16 | P3 (feature) | config/config.go, core/enum/notification.go (new), core/notification, view/core/notification/global_notifications.templ, notifications.js, sse.js, core/iridium/app.go | (Owner request; section 9, S9-2.) An app couldn't choose where its toasts appear: toasts without a position went top-right and the ones the browser makes top-centre. New boot option `IridiumConfig.NotificationPosition` (top-right unless set): a toast without a position takes it when it is sent, and an explicit position still wins; the toast container carries it, so the toasts the browser makes (request and network errors, copied values, connection toasts) use it too; an unknown value means top-right, with a startup warning. The position type moves to core/enum, which config already imports, and the notification package keeps its names as aliases. Test follow-up (S9-6, S9-RV-2 note 1): an e2e test where the browser-made toast comes first (056cd115). Behaviour change. | FIXED a803fb7d, 056cd115 |
| NT18 | P2 | core/notification/notify.go `generateNotifyCmd` | (Docs rewrite Q2.) A toast sent from work that outlives its request (an action that starts a goroutine and calls `Send(ctx)` when it is done) rendered with the request's context, cancelled once the handler returned: "notification render failed: context canceled", and the user got "Something went wrong" instead of the message. It renders with the request's values but without its cancellation (`context.WithoutCancel`). An anonymous session still has no supported way to receive a toast from work started without a request. | FIXED fd9491298 |
| NT19 | P3 | core/notification/notify.go, notification.go; static/js/components/sse.js `notifyUser` | (Docs rewrite Q4.) `TimeoutMs(0)` reached the client as 0, which `sse.js` replaced with 5000; `MustBeDismissed()` with `NotDismissable()` gave a toast nobody could close until a reload; and `notifyUser` dropped `dismissable`, so the "connection lost" toast showed a close button it asked to hide. A server toast with a timeout of zero or less stays until dismissed, a toast that must be dismissed is always dismissable (both documented on the builders), and `notifyUser` passes `dismissable` on. The shared stack position is left as it is (intended). Breaking change. | FIXED ccbe787ad |

| NT17 | P3 | static/js/components/notifications.js | A taller notification behind a short front notification exposed its content above the collapsed stack. Rear cards are clipped to their preview edge, and expansion restores each full card. | FIXED (this commit) |
| NT20 | P3 | static/js/components/notifications.js `animateToastReflow`, `positionToasts` | (Owner report, 2026-10-28.) A large expanded stack collapsed jerkily when the pointer left it. The rear cards' clip to their peeking strip was set at once, so on the first frame they were cut down where they stood before moving, and cards leaving the three-card preview faded on the same front-loaded spring as their movement, so they were mostly gone before they had moved. The clip now animates with each card's FLIP, and a fading card keeps its opacity for the first 85% of its path. The e2e test `a large stack collapses by moving its cards back rather than cutting them away` records every frame of an eight-card collapse (the old code clipped a card by 36px on the first frame). | FIXED (this commit) |
| NT21 | P3 (feature) | core/auth/user/user.go, config/config.go, core/notification/notification.go, notify.go, view/core/notification/global_notifications.templ, notifications.js, sse.js | (Owner request, 2026-11-05.) An app that lets each user choose where toasts appear could only position the toasts it sent itself: its other toasts went to the app's `NotificationPosition`, and so did the ones the browser makes, so a user's toasts appeared in two places and the shared stack jumped between them. A user model can implement `user.NotificationPositionProvider`: a toast sent to that user (`Send`, `SendTo`) without a position of its own takes theirs, and the toast container on their pages carries it, so the browser's toasts follow. An empty or unknown value means the app's default. `notification.SyncDefaultPosition(users...)` sends the `notify-default-position` SSE event so pages already open take a changed position without a reload (toasts on screen stay put until the next one). Not a breaking change: it applies only to user models that implement the interface. | FIXED (this commit) |
| NT22 | **P2** (security) | core/notification/action_registry.go `execute`; core/action/actions/action_authorization.go | (Security audit, 2026-11, deferred areas.) `Hidden`/`HiddenFn`/`Disabled`/`DisabledFn` promise to refuse an action's routes with 403, and every route an action registers checks them with `Can` (AC1). A notification action's invoke route checked only `Can`, so posting a disabled action's URL ran its callback: a disabled button still carries its `hx-post` and token, and a stored notification's action needs only its IDs. The route now refuses like the others, through the new `ActionResolvable.Refuses`. Breaking change. | FIXED 9b4bcc9aa |
| NT23 | P3 (security) | core/notification/action_temporary.go, action_request.go | (Security audit, 2026-11, deferred areas.) NT6 accepted the toast action token in the URL as useless alone, but a token sent to an anonymous browser carried the session it was bound to in its plain JSON: a token read from an access log was enough to run the action until it expired (set the anonymous cookie to the value inside). The token now carries a SHA-256 digest of the session. Breaking change (an anonymous toast action sent before the upgrade answers 404). | FIXED 69c3dd4dc |

### Rules (`core/rules`)

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| RU1 | P2 | core/rules/numbers.go `StepFrom` | The step check divided floats with rounding error that grows with the value: `Step(0.01)`, every number input's default, refused about 1 amount in 25 between 1,000,000.00 and 1,010,000.00. Value, base and step are now compared exactly as the decimals their shortest representation spells (`big.Rat`) (section 3). | FIXED d83a028d |
| RU2 | P2 | core/rules/general.go (`MaxLength`, `MinLength`, `ExactLength`, `LengthBetween`), arrays.go | Length and count rules skipped any value that was only whitespace, so 50 spaces passed `MaxLength(5)` and every text input's implicit length rule, and 10 blank entries passed `ArrayMaxCount(5)`. Only an empty value (`""`) is skipped now (section 3). Breaking change. | FIXED 2d0b7782, 95a4c6b7 |
| RU3 | P3 | core/rules/numbers.go `Digits`; dates.go (`TimeAfter`/`TimeBefore`/etc.) | `Digits` passed an int to a `%s` message ("Must be exactly %!s(int=3) digits"). Date rules printed their bound with Go's default format in the zone it was made in ("2026-03-01 14:30:00 +0000 UTC" for a Toronto user). Both now format correctly, the date rules through the field's own state codec (section 3). Breaking change (message text). | FIXED dacb815b |
| RU4 | P3 | core/rules/strings.go `Same`, general.go `Prohibits`; files.go size rules | `Same`/`Prohibits` name the other field by its form path, not its resolved label; file/directory size-limit messages show raw bytes rather than a readable size. Section 8: a rule context can give a field's label (the form's field context resolves it, a repeater row's own field included) and both rules use it, falling back to the path; size limits read in the largest unit they fill with at most one decimal, in each locale's words and decimal separator ("5 MB", "1,5 Mo"). Breaking change (the two size messages take a size string). | FIXED a31cedba |
| RU5 | P3 | core/rules/booleans.go `Accepted`, `Declined` | Both mark their field required, but skipped an empty or missing value, so `Accepted` on a text/select/radio field ("type YES to confirm") saved nothing. Both now fail unless there is a value and every value is one of their answers (section 3). Breaking change. | FIXED eb5286bc |
| RU6 | P3 | core/rules/types.go `CustomRule.Validate` | An unchecked type assertion: a `Custom` rule for another model, or run outside a form (reachable through `Bail`), panicked on every validation; a rule with no callback showed an untranslated internal message. Both now assert in development and fail the field with `validation.general` otherwise (section 3). | FIXED 0c2d9787 |
| RU7 | P3 | core/rules/strings.go `Email` | `Email` accepted what `net/mail` parses, including a display name, angle brackets or a comment around the address (`Bob <bob@example.com>` was stored). The parsed address must now be the whole value (section 3). Breaking change. | FIXED de815d3a |
| RU8 | P3 | core/rules/helpers.go `parseFiniteFloat`; numbers.go `Decimals`, `Digits` | Go hex floats (`0x1p4`) passed every number rule; `Decimals` counted characters after the point including the exponent (so `1e-10` passed `Decimals(2)` while `1.5e1` was refused); `Digits` accepted any Unicode digit. All three fixed (section 3). Breaking change. | FIXED 4ea359c3, c896840b, 3f915f5a |
| RU9 | P3 | core/field/components/input_resolvable.go `Pattern`/`PatternFn`; core/rules/strings.go `Regex` | `Pattern` mirrors the HTML pattern attribute, but the browser matches the whole value while the server matched anywhere (`Pattern("[0-9]+")` accepted `abc1def`), and a second `Pattern` call left the first server rule in place. The mirrored rule is now anchored, and a later call replaces the earlier one; an invalid pattern is now logged instead of silently failing every value (section 3). Breaking change. | FIXED badc95d1, fbbf4a7e |
| RU10 | P3 | core/field/rules.go `RunFieldValidation` | A rule's (or `Custom`/`ValidateFn`'s) error text is shown to the user as-is, so a custom validator wrapping an internal failure (a driver error) leaks it. Section 8 (Q28, keep): docs/forms.md says a rule's error text is user-facing; wrap internal failures with `rules.NewValidationError` and log the original. The compliance sweep put the same note in the godoc where such a check is written: `rules.Custom` and every `ValidateFn` (builder template, ten generated fields, the custom field). | DOCUMENTED 9c18efd6, aa0e1fe3 |
| RU11 | P3 (security-adjacent) | core/field/components/input_resolvable.go `URL` | `URL()` adds no server rule (only `type=url`); a crafted post stores `javascript:alert(1)`, which the browser's `type=url` also accepts. Templates escape `href` through `templ.URL`, so the risk is app code building links/redirects from the value. Section 8 (Q29): new `rules.URL(schemes...)` (http and https by default; absolute with a host, the scheme compared regardless of case, an edge space or any control character refused, since browsers drop them from a link), an implicit rule of every url-type input (`URL()`, `Type`, `TypeFn`). Breaking change. | FIXED 4dc4089c |
| RU12 | P2 | core/files/metadata.go `ExtractMetadata` | (Section 7, reviewer coverage SC-2.) `ExtractMetadata` sniffed a zero-padded 512-byte buffer, so every upload shorter than 512 bytes read as binary and MIME rules for text refused small CSV, JSON, TXT or SVG files. It sniffs only the bytes read. | FIXED a3e0a4c4 |
| RU13 | P2 | core/rules/files.go `AllowedMIMETypes` | (Section 7, reviewer coverage SC-3.) The upload field's `Accept` list goes to the browser's picker and to this rule, which compared the exact sniffed string: `Accept("image/*")`, `text/plain`, `text/csv`, `application/json` or `image/svg+xml` let the picker offer a file and then refused every upload. Types now match without parameters or case, with `type/*` and `*/*`, and text formats accept sniffed plain text (XML formats sniffed XML or plain text), documented on the rule and on `Accept` and `AllowedMIMETypes`. | FIXED 97a37dbd |
| RU14 | P2 | core/rules/files.go | (Section 7, RV-24, follow-up to RU13.) Office Open XML, OpenDocument and EPUB files sniff as zip, legacy Office files as binary data, gzip, WAV and Ogg under other names, and `image/jpg` is a common spelling: all were refused. An alias table covers them, documented as such, and a type wildcard also accepts the sniffed name of a type under it, except the generic ones, so `image/*` still takes no text file. | FIXED 713734f1 |
| RU15 | P3 (security) | core/rules/files.go | (Section 7, RV-34, on RU14.) A declared type matched every file under its generic sniffed name: `application/msword` took a program (sniffed as binary data), the xlsx type any zip archive, `text/csv` any text file. A match only through a generic sniffed name (binary data, zip, plain text, XML) now also needs one of the declared type's usual extensions; specific other names (`audio/wave` for `audio/wav`) don't. Breaking change. | FIXED 0290591f |
| RU16 | P2 | core/rules/dates.go | (Docs rewrite D38.) A date-only field holds the picked date at midnight UTC, and `MinDate`/`MaxDate` compare their bound as that calendar date, but `DateAfter`, `DateAfterOrEqual`, `DateBefore`, `DateBeforeOrEqual` and `DateEquals` compared the bound as an instant: `DateAfterOrEqual(time.Now())` refused today, and outside UTC a bound at local midnight refused its own day (Toronto: 1 January refused by a bound of 1 January). The rules now compare the bound as the field holds its values, written and read back through the field's codec: a calendar date on a date-only field, a clock on a time-only one. | FIXED 946d91eed |
| RU17 | P3 | core/rules/dates.go `Time` | (Docs rewrite D29.) `Time()` parsed only `HH:MM:SS`, so it refused `14:45` and the value a time-only field posts (`0001-01-01T14:45:00.000`): a time field with `Rules(rules.Time())` refused every value with a 422. It now takes `HH:MM`, `HH:MM:SS` and a clock the field reads from its own format (year 0 or 1), and still refuses a value with a date. The doc comment says so. | FIXED 8e9fb399a |
| RU18 | P3 | core/rules/strings.go `NotRegex`, `NotRegexFn`; tools/generate_builders/templates/rules/string.go; i18n/translations | (Docs rewrite API gaps, owner decision.) There was no rule for a format a value must not have. `NotRegex` and `NotRegexFn` (in `rules` and on every field with string rules) fail a non-empty value that matches the pattern, the reverse of `Regex`, with a new `validation.not_regex` message in each locale. The messages of rules Iridium doesn't have are removed from every locale (`validation.accepted_if`, `validation.accepted_unless`, `validation.accepted_with`, `validation.confirmed`, `validation.declined_if`, `validation.declined_unless`, `validation.filled`, `validation.required_if`, `validation.required_unless`, `validation.required_with`, `validation.uuid`, `validation.mac_address`, `validation.phone`, `validation.timezone`, `validation.unique`): a conditional requirement is `RequiredFn`. | FIXED 2cfce4029 |

### Actions (`core/action`, `core/attributes/shortcuts`)

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| AC1 | **P1** (security) | core/action/actions/action_resolvable.go `Callback`, `ModalForm` | An action's `Can` guarded only its callback route; the routes `ModalForm` registers (fill, refresh, live, action, upload, field actions) never consulted it, so a user the action refused could open the modal form and run its Action. `Hidden`/`HiddenFn`/`Disabled`/`DisabledFn` refused nothing either. Every route an action registers now checks `Can`/`Hidden`/`Disabled` for that request, answering 403 like a failed `Can` (section 2, owner decision Q5). Breaking change. | FIXED 9089ffc5 |
| AC2 | P3 | core/action/actions/action_resolvers.go `registerPanelMenuAction` | A panel menu action over a model other than `any` had no context factory or button resolver: rendering it panicked and its route answered 500. Both are now registered for the action's model too (section 3). | FIXED c999ca91 |
| AC3 | **P2** (DoS by a signed-in user) | core/action/actions/action_resolvers.go (bulk context factory) | A bulk action looked every posted ID up through the driver (one query each) before `Can`/`Hidden`/`Disabled` could refuse the request, so a few megabytes of IDs ran hundreds of thousands of lookups even for a refused user. More than `config.BulkActionMaxSelection` rows (default 1000) now answers 400 before any lookup (section 3). Breaking change. | FIXED 9a96163f |
| AC4 | P3 | action_resolvers.go `uniqueSelectionIDs`; static/js/components/table.js `getSelectedRowsJSON` | Every `ids` value is split on commas (htmx 4 sends `hx-vals` arrays comma-joined), so a string key containing a comma can't be selected: it becomes two unknown IDs, silently skipped. Section 7: the table sends a JSON array; the server reads a value starting with `[` as JSON, anything else as before. Breaking change (the request format). | FIXED b060589b |
| AC5 | P3 | action_resolvers.go (bulk lookup) | The selection is still looked up one `FindByID` per row (up to the limit). Section 8: optional `driver.IFindByIDs` (optional, so app drivers and test fakes keep compiling): GORM runs one `IN` query through the same scope and preloads as `FindByID`, the slice driver one pass; the records come in the order asked, each once, in scope only; a driver without it is asked row by row; `drivertest` checks the contract. The alpha candidate reverted it (8e4c01ee) pending RV-26: a driver embedding a built-in one inherited `FindByIDs`, so a bulk action skipped the wrapper's own `FindByID` (a per-record check). `IFindByIDs` now names its driver (`LookupDriver`), `driver.FindByIDsOf` takes the one query only when that is the driver in use, and the GORM driver leaves out an ID its key column can't hold (one failed the whole `IN` on Postgres). Breaking change (`LookupDriver`). | FIXED bcf45dcf, a641b2f4, d9816804 |
| AC6 | P3 | core/blocks/button_concrete.go `Copy` | `ButtonConcrete.Copy` dropped `IsHTMLLinkBool` (latent: nothing copies a concrete button today). Fixed, with a test covering every field (section 3). | FIXED f7a84f81 |
| AC7 | P3 | core/attributes/shortcuts/shortcuts.go `ToJavaScript`, `NewShortcut` | `ToJavaScript` (exported, unused by the framework) emits a window listener with the old matching (fires while typing, ignores extra modifiers); `NewShortcut` silently drops an unknown modifier (`"Crtl+S"` becomes a plain `S`) and accepts key names that never match. Section 8 (Q33): `ToJavaScript` removed; `NewShortcut` logs an unknown modifier or a missing key once per shortcut (bounded at 256 shortcuts, since `ShortcutFn` builds them per request). Breaking change. | FIXED 98d0a580 |
| AC8 | P2 | static/js/utils/shortcut.js | A button's shortcut was a window keydown listener that fired on any matching key wherever focus was: `Shortcut("D")` clicked its action on every `d` typed into a field, and a page button answered while a modal covered it. A shortcut without Ctrl/Cmd/Alt now ignores keys typed into inputs/textareas/selects/contenteditable, and while a modal is open only its own buttons answer (section 3; a covered modal behind another modal was fixed in the same pass). Breaking change. | FIXED 7871d4ed, eb2bd5b5 |
| AC9 | P2 | static/js/utils/shortcut.js `shortcutMatches` | Modifiers a shortcut did not name were ignored, so `Shortcut("C")` fired on Ctrl+C (copying page text also clicked the button and prevented the copy). Ctrl/Cmd/Alt must now be exactly those named (section 3). Breaking change. | FIXED 25e07010 |
| AC10 | P2 | static/js/utils/shortcut.js; view/core/table/table_row.templ; static/js/components/table.js | Each row's copy of a row action's `x-shortcut` registered the same key on window, so one key press clicked the action on every visible row. A button inside `tr[data-row-id]` now answers only for the row with focus; a follow-up fixed the table's own type-to-search stealing the key before the shortcut could see it (section 3). Breaking change. | FIXED d6330f2b, 6a2a0c96, 30367636, aee14e95 |
| AC11 | P3 | view/blocks/button.templ `ShortcutAttrs`, `ShortcutHint` | `ShortcutFn` returning `""` rendered an empty hint badge and a dead `x-shortcut` binding; a trailing `"Ctrl+"` rendered a hint for a shortcut that could never fire. Neither renders now (section 3). Breaking change. | FIXED f9c8e8f3 |
| AC12 | P2 | static/js/utils/general.js, static/js/iridium.core.js | `general.js` registered `x-shortcut` on the standard `alpinejs` import, but the CSP entry starts `@alpinejs/csp`'s separate Alpine instance: with `CSPMode` on, no keyboard shortcut fired at all. `init()` now registers the directive on whichever Alpine each entry passes it (section 3, found by a new e2e spec). Breaking change (shortcuts now fire under CSP). | FIXED 4ecd4bac |
| AC13 | P3 | S3-11 second half: a refused action's button still shows | Routes refuse a user `Can` refuses (AC1), but the button renders and answers 403 when clicked. Section 8 (Q30): where a button renders with the context its route checks (every action but a bulk one), `Can` runs at render and a refused button is hidden (no button, menu item or shortcut); a refused row click leaves the row without click attributes; a group with nothing shown has no trigger or right-click menu; a `Can` that panics at render (it needs the posted form, say) counts as a refusal and is logged. A bulk action's `Can` needs the selection, so its button stays and its route refuses, as the `Can` docs say. Breaking change. | FIXED 0651f0fc |
| AC14 | P3 | view/blocks/button.templ | (Section 7, templ SC-10.) The Button block rendered a button without a type, which inside a form is a submit button: a Button an app placed in a form submitted it, and Enter in a field ahead of it clicked it. Latent in Iridium's own forms. It renders `type="button"` unless the app sets `type`, `:type` or `x-bind:type`. Breaking change. | FIXED 5f2475f8 |
| AC15 | P2 | core/action/actions/action_resolvable.go `Callback` | (Docs rewrite Q1.) Each `Callback` call registered the action's route again, so an action given a callback twice (`RowAction("x").Callback(f).Callback(g)`, or a base action whose callback is overridden) panicked at startup with a route that "conflicts with" itself. The route is registered once; a later `Callback` replaces the function it calls. | FIXED b13c7179e |
| AC16 | P2 | core/action/actions/action_resolvable.go `Resolve` | (Docs rewrite P9.) A page's `HeaderActions` take any `actions.IActionResolvable[T]`, so a table's header or row action compiles there, and rendering it asserted the page's context to the action's with no check: an "interface conversion" panic took the page down. The assertion is checked: a mismatch asserts with both context types named (a panic in development) and leaves the action out (logged in production). Narrowing the pages' parameter types would catch it at compile time but breaks every caller passing an interface value. | FIXED 9ec45d7af |
| AC17 | P3 | core/action/actions/action_resolvable.go `URL`, `URLFn`, `OpenInNewTab`; menu_action_resolvable.go; action_resolvers.go `linkAttributes`; static/iridium.css (buttons) | (Docs rewrite T6, an API gap.) An action could only run a callback or open a modal form; `Link()` styles the button like a link, but it still posts to the action's route, and nothing gave an action an address. `URL` and `URLFn` make an action a link (an `<a href>`, in a menu too), `OpenInNewTab` opens it in a new tab without access to the page, a `javascript:` URL is refused, and a disabled link has no address (buttons style `aria-disabled` as disabled). | FIXED 5e86e75a4 |
| AC18 | P3 | core/action/actions/action_resolvers.go `withAppAttributes`; action_resolvable.go, menu_action_resolvable.go `Attributes` | (Owner's decision on docs rewrite Q23.) An action's `Attributes` lost to the attributes Iridium sets to run it (`hx-post`, `hx-swap`, `hx-vals`, a link's `href` and `target`), while a field's win over the live attributes Iridium adds, so an app could not send a callback's response elsewhere, open a link in a named window or point a table action at another route. The app's attributes now win, as a field's do, and one the app sets also replaces an Alpine binding of the same attribute (a table action's `:hx-post`, a bulk action's `:hx-vals` and `:disabled`), which would otherwise put Iridium's value back. | FIXED f72a3d2ae |
| AC19 | P3 (security) | core/panel/panel_resolvable.go `HeaderActions`, `UserMenu`; core/layout/menu `Actions`; page `HeaderActions` (builder template) | (Security audit, 2026-11.) As T57, for the panel's header actions and user menu, a menu's actions and a page's header actions. `traits.Actionable` records which builder call added each route (`PrefixedSubActionableFrom`) and drops them on that builder's next call (`RemoveSource`). Breaking change. | FIXED 871fe103a |

### CLI and scaffold (`cmd/iridium`, `cmd/alias`, `tools/generate_builders`, `core/page/example`, test servers)

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| CL1 | P2 | cmd/iridium/templates/admin_panel.go | `iridium init` wrote a panel calling `Panel.Pages`, which no longer exists: a new project did not compile. An earlier pass (section 2, S2-10) fixed it naming `middleware.SetPanel`, which does not exist either, and mounted no recovery, security headers or CSRF. Owner decision Q12 (section 6, a quick update, not the planned scaffold rework): the panel now compiles and mounts `RecoveryMiddleware`, `SecurityHeaders` and CSRF, with a commented auth block. | FIXED 149a338f, be8960b6 |
| CL2 | P2 | cmd/iridium/cmd/create-resource.go | `make:resource` output used APIs that no longer exist (`resource.New`, `core/view`, `form.New`) and imported the model by file path assuming a package named `models`: it never compiled. Now reads the model file, derives the import path from `go.mod`, and writes against today's API (section 6). | FIXED 58ad9aeb |
| CL3 | P2 | cmd/iridium/cmd/create-resource.go | A second `make:resource` run for the same model silently overwrote hand-edited resource files (`os.Create`). Every target file is now checked first; `--force` overwrites (section 6). | FIXED aec073f8 |
| CL4 | P3 | cmd/iridium/cmd/create-resource.go | Called with no arguments, `make:resource` panicked (`args[0]`). Now `cobra.RangeArgs(1, 3)`: a usage error (section 6). | FIXED 9eb3ec2d |
| CL5 | P3 | cmd/iridium/cmd/create-resource.go | Unchecked resource/model names: `../../../x` wrote above the project, and invalid identifiers produced uncompilable packages. The model name must be an exported identifier and the resource name `[a-z][a-z0-9_]*` (section 6). | FIXED a2070c24 |
| CL6 | P2 | core/page/example/ip_rate_limiter.go, login.go | The example login limiter counted every request through the login page (loads, live requests, submits), so ~3 reloads could lock a visitor out for 15 minutes. It now counts only sign-ins refused with `ErrInvalidCredentials` (section 6). Breaking change. | FIXED d5f31231 |
| CL7 | **P2** (security) | core/page/example/ip_rate_limiter.go, login.go | Follow-up to CL6: failures were counted only after `LoginUser` returned (~1 s of bcrypt), so parallel sign-ins all passed the check (12 of 12 reached a password check with `MaxAttempts` 3). `Begin(r)` now reserves the attempt atomically before the check; `done(failed)` releases it (section 6, RV-7). | FIXED 85f8534d |
| CL8 | P3 | core/page/example/ip_rate_limiter.go | No sliding window: attempts only reset when cleanup found an address unseen for a whole window, so a visitor mistyping now and then over hours stayed blocked. Now a sliding window of failure times (section 6). | FIXED 4e5c5b0a |
| CL9 | **P2** (security) | core/page/example/ip_rate_limiter.go | A full table evicted a tenth of its entries in map order, blocks included, so fresh addresses could lift an attacker's block. A new address now replaces expired entries or the oldest one; an active block is never evicted (section 6). | FIXED 73b171e7 |
| CL10 | P2 | core/page/example/ip_rate_limiter.go | Keyed on `RemoteAddr`: behind a reverse proxy every user shared one bucket, so ten failures anywhere locked everyone out. New `TrustedProxies` counts the rightmost non-proxy `X-Forwarded-For` address (section 6). | FIXED b52f65e6 |
| CL11 | P3 | core/page/example/ip_rate_limiter.go | Each IPv6 address was its own bucket, so a host could step through its /64 without limit. Now counted by /64 (section 6). | FIXED d032a0e5 |
| CL12 | P3 | core/page/example/ip_rate_limiter.go | Zero config values crashed the process (`time.NewTicker(0)`) or disabled the limiter (`MaxEntries: 0`, nil `OnBlocked`). Zero values now take `DefaultConfig`'s (section 6). | FIXED d5666f7b |
| CL13 | P3 | tools/generate_builders/main.go | A rule template that failed to execute was dropped silently (partial output, `-check` then agreed with the partial output). Errors now returned through `render` (section 6). | FIXED ddb4bcbc |
| CL14 | P3 | tools/generate_builders/main.go | The generator's `init()` created `tools/generate_builders` under the working directory on every run (including tests), leaving a stray tree. Removed (section 6). | FIXED 550810e9 |
| CL15 | P3 (security) | test/e2e/server/main.go | The e2e server (every request signed in as user 1, unauthenticated `/e2e` helpers) listened on all interfaces. Now loopback only (section 6). | FIXED 09e05ce0 |
| CL16 | P3 | test/integration/basic_app/config/panel.go | The integration app mounted no recovery, security headers or CSRF. Now mounts what the scaffold mounts (section 6). | FIXED 4445f25c |
| CL17 | P3 | test/integration/basic_app/config/start.go | `initDB` returned a nil DB on a migration error (then `SetGlobalDB(nil)`) and ignored the seed error. Both now panic (section 6). | FIXED 1f73e8bc |
| CL18 | P3 | test/e2e/server/resources/city.go, test/integration/.../city, company | The test servers' "view" record pages were editable forms (the e2e one saved). Now a disabled form with the view operation, like the generated `ViewPage` helper (section 6). | FIXED 20dba491 |
| CL19 | P3 | cmd/alias/generate.go | `-templates` was ignored unless `-group=` was passed explicitly empty (`-group` defaulted to `resource` and won); the usage text listed groups/templates that don't exist. Now `-templates` or `-group` (exclusive), `-type` required, unknown names are errors (section 6). Breaking change. | FIXED 35502f6c |
| CL20 | P3 | cmd/alias/templates | Templates generated on their own didn't compile (missing/unused imports) and left out the general template (model registration). Import lists fixed; general always included (section 6). | FIXED 04997dd5 |
| CL21 | P3 | cmd/iridium/cmd/shorts.go, main.go | The shipped CLI had cobra's leftover sample `short` command ("short called") and placeholder help text. Removed/fixed (section 6). Breaking change (none in practice). | FIXED 5965e611 |
| CL22 | P2 | cmd/alias/templates/pages.go `ViewPage`, `EditPage`, `CreatePage` | The generated page helpers configure the form definition they are given: `ViewPage(f)` called `f.Disabled()` on the caller's form, so every page built from `f` afterward (`EditPage(f)`, `CreatePage(f)`) rendered disabled and could not save. `ViewPage` now disables `f.Copy()` (section 4/6, sec6 SC-10). Breaking change (regenerate with `go generate`). | FIXED 84fe663b |
| CL23 | **P2** (security) | tools/generate_builders/templates/pages.go (four page types), core/panel/panel_resolvable.go | The panel and page middleware setters (`Middleware`, `PanelMiddleware`, `AuthMiddleware`, `SSE`, and generated page `Middleware`) kept the caller's slice while the `Append*` variants appended to it; a list reused with spare capacity made every tier, panel or page run whichever middleware was appended last, so a panel could run another panel's access check. The setters now copy (section 6). | FIXED df3c1032 |
| CL24 | P3 | tools/generate_builders/templates/actions.go | The `Actions` template is dead (commented out) and holds nonsense code (`if time.Now().Hour() < 12 {}`). Section 7: deleted (its registration and every use were commented out, so it was never parsed). | FIXED e2b5a3d2 |
| CL25 | P3 | test/e2e/server/main.go | (Section 7, plan G2.) The e2e server had no favicon: the browser's favicon request answered 404 and logged a console error on every first load, so any spec asserting no console errors from a first load failed (form.spec.ts:114 once BR1 was fixed). The server registers a small SVG favicon. | FIXED f38355b8 |
| CL26 | P3 | cmd/alias/templates/pages.go `CreatePage`, `EditPage` | (Docs rewrite D34.) The generated `CreatePage` and `EditPage` gave their copy of the form a saving `Action` when `f.FormHooksArr.Action == nil`, but every form has an action (the default saves), so the branch never ran and the comment ("Without an Action on f, its own copy of f saves the record") described behaviour that didn't exist. The check is gone (the pages use the form's own action, as they did), with the template's now unused `ctxForm` import; the tracked aliases are regenerated. | FIXED bd60eb919 |
| CL27 | P3 | README.md | (Docs rewrite Q26.) The README badge linked iridiumgo.dev, the mail link had a typo (gpiridium.dev), and the Discord invite differed from the docs site's. They now point at goiridium.dev, mail@goiridium.dev and the docs' invite. | FIXED 7e415ded7 |
| CL28 | P3 | cmd/alias/templates/form.go `FormWizard`, `WizardStep` | (Docs rewrite, wizard API gap; owner decision.) The form aliases had `FormTabs` and `FormTab` but not the wizard: its aliases were commented out as coming after V1, so apps and the docs wrote their own helpers. `FormWizard` and `WizardStep` are generated with the other layouts. | FIXED a958e5419 |
| CL29 | P2 | cmd/iridium/cmd/prune-aliases.go (help text) | (Review of `prune:aliases`.) A line of the command's help, in a Go string, began with `//go:generate`, and go generate runs every line that does, so `go generate ./...` failed on this module (`running "line": exec: "line": executable file not found`), the command MAINTAINING.md gives for regenerating `*_iridium.go`. The help says it another way and names the command's limit: only the module's own code is read, so a module nested in this one or beside it in a go.work workspace can lose a helper it uses. `TestGoGenerateRunsOnlyTheModulesDirectives` (module root) fails on the old text. | FIXED (this commit) |
| CL30 | P3 | cmd/iridium/cmd/prune-aliases.go `pruneFile` | (Review of `prune:aliases`.) The note that says a file was pruned, which AGENTS.md tells agents to look for, was put after the header's `\n` before the file was formatted, so a generated file checked out with `\r\n` line endings (git's autocrlf on Windows) was pruned without it. The note goes in after formatting, which ends every line with `\n`. `TestPruneAliasesNotesThePruneInAFileWithCRLFLineEndings` fails on the old code. | FIXED (this commit) |
| CL31 | P3 (docs) | docs/assets.md "Compiling your own Tailwind CSS" | (Pre-beta re-check.) Told apps to write a Tailwind v3 `tailwind.config.js` with `content` globs and run `npx tailwindcss`; Iridium uses Tailwind v4, so an app following it got missing classes. Rewritten for v4. | FIXED f9a2dd7ba |

### i18n (`i18n`)

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| I1 | P3 | i18n/translations/*.go | `validation.hour_increment` was a copy of the minute message in all 9 locales ("Minutes must be in increments of %d"). Each now says hours (section 6). | FIXED dde10c15 |
| I2 | P3 | i18n/translator.go `SetDefaultLocale`, `supportedLocale` | An app's catalogue installed with `i18n.SetTranslator` at startup was replaced at `Initialize` by `SetDefaultLocale`, which always rebuilt over the built-in catalogue, so an app locale (`it`) normalised away to the default on every request. `SetDefaultLocale` now keeps the current catalogue (section 5). Breaking change. | FIXED 403a88c0 |
| I3 | P3 | i18n/translations/*.go | (Docs rewrite D30.) `AlphaDash` accepts digits, as its doc comment says, but its message said only letters, dashes and underscores were allowed, in all 9 locales. Each now names numbers too, with the word its `AlphaNumeric` message uses. | FIXED ef75d9994 |
| I4 | P3 | i18n/translator.go `SetDefaultLocale`, `DefaultLocale` | (Docs rewrite Q13.) A translator's fallback locale doubled as the app's default locale (`DefaultLocale` returned it), so `Initialize`'s `SetDefaultLocale(AppLocale)` set both to `AppLocale`: an app's `NewTranslator("it", "en", ...)` lost its English fallback and a key its Italian catalogue lacked showed as the raw key. The application translator's `Locale` is the default locale, `FallbackLocal` is only for missing keys, and `SetDefaultLocale` keeps the current fallback. With the built-in translator, a missing key now falls back to English rather than to `AppLocale` again. Breaking change. | FIXED 6ef1207f5 |

### Browser runtime, CSP and accessibility (`static/js` shared code, `view/root`, `view/blocks`, `core/security/csp`)

Section 7 (owner requests 1 and 2: Alpine's CSP build and accessibility). A finding tied to one feature is in that
feature's area above (T22–T25, F3, FM92–FM101, RU12–RU15, NT7–NT15, NW12–NW16, L5–L9, A6, WG13, AU10, AC14, CL25,
N5); this table holds the shared browser runtime, with section 9's BR14–BR16.

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| BR1 | P3 | static/js/utils/history_restore.js (new), iridium.core.js | (Section 7, plan G1.) form.spec.ts:114 ("the known CSP failure") was a real race, not a nonce problem: htmx starts on a timer after the entry script and only then restores pages on Back, and Chromium fires `load` about 50 ms earlier, so Back right after a reload changed the address bar and left the reloaded page on screen, with no restore request. Iridium notes a traversal to an htmx history entry from the moment its entry runs until htmx has processed the body, and then reloads so the page matches the address bar. | FIXED 7ba3e4c8 |
| BR2 | P3 | core/security/csp/csp.go `containsHTMXAttribute` | (Section 7, plan C1.) `key[:4] == "data-hx-"` can never be true and the long Alpine form `x-bind:hx-` wasn't matched, so with `CSPMode` an attribute map using htmx 4's `data-hx-` prefix or `x-bind:hx-post` got no nonce and hx-csp stripped it. The check strips an Alpine binding prefix and matches `hx-` and `data-hx-`. | FIXED 94701fb6 |
| BR3 | P3 | static/js/utils/request_errors.js (new), iridium.core.js | (Section 7, plan C5.) Every non-validation htmx error showed its whole body as the toast description: a proxy's HTML 502 page became a wall of markup. Only a short text/plain body (what Iridium's `i18n.Error` and `ErrorPages` write) is shown; anything else gets the generic text. | FIXED 2d624e67 |
| BR4 | P3 (security) | static/js/components/security.js | (Section 7, plan C6.) The CSRF header went with every htmx request, to any origin (it matters if an app switches htmx to cors mode). It now goes only to same-origin URLs; documented with BR10. | FIXED 1c7dd0dc |
| BR5 | P2 | static/js/components/tooltip.js, input.js, form.js, file_upload.js (+ sidebar.js, confirm_dialog.js) | (Section 7, S7-4, found fixing BR6.) Alpine writes a property a component never declared to the outermost scope (the page's `global_body` data), so every instance shared it: tooltips and clearable inputs replaced each other's handlers (destroying one removed another's listeners), every upload called the last upload's server-file sync, and two forms on a page shared their save-pending flag and edit counter. The fields are declared; a node test scans the components for undeclared assigned properties (two deliberate parent-state writes allowed). | FIXED e9657830 |
| BR6 | P3 | static/js/components/tooltip.js, view/blocks/tooltip.templ | (Section 7, plan F2, JS SC-5; not the filter row F2.) A shown tooltip couldn't be dismissed with Escape, and a field's info icon was a plain span keyboard users couldn't reach and screen readers never read. Escape hides a shown tooltip and marks the key used; the info icon is focusable with the help text as its name; tooltip content has the tooltip role. | FIXED e00730ed |
| BR7 | P3 | view/blocks/button.templ, static/*.templ, repeater_card.templ, card.templ, table.templ; i18n | (Section 7, plan F5, templ SC-4.) Buttons showing only an icon had no accessible name. The shared button takes its tooltip as its name unless the app named it; the bell, the theme switcher, the repeater card buttons (3 keys, 9 locales), the filter popover trigger and the collapsible card toggle get names. | FIXED 5b74ddb7 |
| BR8 | P3 | view/root/document_title.go (new), root.templ, page/panel_page.templ; network/middleware/spa.go | (Section 7, plan F8, templ SC-7.) Every page's title was the app name, also after HTMX navigation. The title is now the page title and the app name; a full load records it for the shell's head, and an HTMX navigation carries its own title element, which htmx applies. | FIXED dc48c9e9 |
| BR9 | P3 | static/js/utils/storage_guard.js, storage.js (new); dark_mode.js, general.js, theme.js; both entries | (Section 7, plan E2, JS SC-9.) With site data blocked, reading `localStorage` throws, and Alpine's CSP build reads every global as it loads: the bundle stopped and nothing on the page worked. A guard imported first replaces a throwing storage property; storage helpers guard every read and write. | FIXED b10f6d0f |
| BR10 | P3 (docs) | docs/assets.md, config/config.go, cmd/iridium/templates/admin_panel.go | (Section 7, plans A1 and A5, decision Q13.) `CSPMode`'s policy is sent by `SecurityHeadersMiddleware`, which the docs didn't say. The docs' CSP section gives the policy as sent, the Alpine CSP build's limits, htmx nonce gating, the CSRF origin check (BR4) and the toast attribute allowlist (NT8, RV-10); the `CSPMode` comment no longer says inline Alpine expressions stop working, and the scaffold says the middleware is needed. | DOCUMENTED 844a1682 |
| BR11 | P3 (security) | view/root/root.templ, htmx_config.go (new) | (Section 7, plan A6.) htmx reads its configuration from the first `htmx-config` meta in the page. The shell rendered none, so one that reached the head first (`RootTags`, a head hook, injected markup) could set htmx's mode or its extensions. The shell renders its own, with the same-origin mode, right after the charset. Breaking change. | FIXED 8d896fd6 |
| BR12 | P2 | static/js/utils/htmx_events.js (new); iridium.core.js, security.js, sidebar.js, nav.js, modal.js, file_upload.js, htmx_alpine.js, apex_chart_options.js | (Section 7, S7-7; the owner's item 5 from the pause.) Once a swap detaches a request's source element, htmx 4 sends the rest of its events to `document`, which body listeners never saw: a queued request whose source was replaced went without the CSRF header; a request whose swap removed its source lost its error toast and 422 handling; an outer swap's swap and settle events missed the nav path, the nav refresh hold, the modal, the upload resync, charts and htmx/Alpine processing. `onHtmxEvent` listens on the body and, for events whose target is `document`, on `document`. form.js and repeater.js keep their element listeners: the component goes with its element, and repeater indexes are server-rendered. | FIXED 25bed49f |
| BR13 | — | style policy (`style-src`) | (Section 7, plan H, decision Q31.) A strict style-src (no inline style attributes) stays out of this release; apps that want one can adjust the middleware. The plan's list (server-rendered colours, morph copying style, ApexCharts' inline styles) is kept for later. | ACCEPTED (decided non-change, Q31) |
| BR14 | P2 | static/js/utils/htmx_alpine.js, iridium.core.js | (Owner report; section 9, S9-1.) In a table with selectable rows and row actions (infinite or paged), the first row threw "Alpine Expression Error: rowSelected is not defined" and "menuRendered is not defined", then uncaught errors. A live refresh morphs the table body; when the table showed its empty row, htmx's morph matched that row (a `tr` without `x-data`) with the first new row (`x-data="tableRowActionMenu"`), kept the old element and copied the new attributes onto it. Alpine had set it up without `x-data`, so the row's data, and its selection box wrapper's, was never created, and their children evaluated in the table's scope. Only the first row: the others had nothing to match and were inserted. An htmx extension now refuses htmx's soft match between an element with `x-data` and one without, so the new element is inserted and set up from scratch; elements that both have `x-data` still morph and keep their state. The refusal also covers a nav refresh where a group gains or loses its sub-links. Behaviour change. | FIXED bcb19bb1 |
| BR15 | P3 (docs) | docs/assets.md | (Section 9, S9-4; S9-RV-1 note 2.) "Alpine components in live and refreshed markup": keep the same `x-data` on an element in every render. An element that gains or loses `x-data` is replaced by the morph (BR14) and loses focus and typed text, so a custom view keeps `x-data` on both renders. | DOCUMENTED 9821adf6 |
| BR16 | P3 | static/js/utils/htmx_alpine.js (htmx 4 morph, elements matched by id) | (Section 9; S9-RV-1 note 1.) BR14's refusal applied to soft matches only: htmx keeps an old element that has the new one's id without asking `isSoftMatch`, so an element with an id that gains or loses `x-data` was still morphed (one uncaught "Undefined variable" error, then Alpine ran the new `x-data`). The morph extension's `htmx_before_morph_node` hook now inserts a copy of the new element before the old one, cancels the old one's morph, and removes it once the morph is done. No built-in view does this; custom views could. | FIXED 7348ea69e |
| BR17 | P3 | static/js/utils/alpine_transitions.js (new), iridium.core.js | (Section 10, found by the final checks' flaky "upward flick" e2e test.) Alpine rejects a cancelled `x-show` transition's promise with `{ isFromCancelledTransition: true }` and means to ignore it, but attaches that handler a frame later. An infinite table's back-to-top button is hidden at the top and shown again when the prepended page restores the scroll position, sometimes within one frame, so the page reported an uncaught rejection (about 1 run in 10). An `unhandledrejection` listener ignores exactly that marker; every other rejection is reported as before. | FIXED ef719605 |
| BR18 | P3 | static/js/utils/shortcut.js `shortcutMatches` | (Docs rewrite D15.) Shortcuts compared `event.key`, the character typed, so a shortcut with Alt never fired on a Mac (Option+1 types ¡, Option+S types ß) and Shift with a digit never matched anywhere (Shift+1 types !), though the hint showed ⌥1. With Alt or Shift, a letter or digit now also matches by the key pressed (`event.code`); every other key still matches its character. | FIXED d5196b23a |
| BR19 | P2 | view/root/page/panel_page.templ; view/root/app/app_content.templ | (Docs rewrite Q21.) The `ContentTop` and `ContentBottom` hooks rendered in the shell, inside `#content`, which a sidebar navigation (Spa answers it with the page alone) replaces: a hook showed on a full load and vanished on the next navigation. The page view renders them now, around the page, so they come with every panel page whichever way it loads; the shell no longer does (no duplicates). An unregistered hook renders nothing. Breaking change. | FIXED 1610e3ab5 |
| BR20 | P3 | static/iridium.css | (Docs rewrite D25.) Grid layouts and column spans take a `2xl` breakpoint (`fieldUtil` writes `2xl:grid-cols-N` and `2xl:col-span-N`), but the stylesheet's safelist covered only `sm` to `xl`, so `SchemaColumns({"xs": 1, "2xl": 4})` rendered a class with no rule. The safelist includes `2xl`. The `SchemaColumns` doc comment listed a `default` key, which is ignored; it now lists the keys (`xs` to `2xl`). | FIXED 945eee380 |
| BR21 | P3 | static/js/components/sidebar.js | (Docs rewrite P6.) Every htmx swap saved the current navigation layout, so a user who never touched the switcher had the panel's style saved and kept it after the app changed `NavStyle`. The layout is saved only when the user chooses one (the switcher, the size controls). | FIXED d6188e099 |
| BR22 | P3 | static/iridium.css `.ir-select-trigger` | (Docs rewrite P24, first half.) A disabled select rendered `aria-disabled="true"`, but its trigger is a `div` and the stylesheet styled only `:disabled`, so it looked and behaved enabled (on a view page, for instance). The trigger is dimmed and inert when `aria-disabled` is true. | FIXED 396645ed5 |
| BR23 | P3 | core/layout/navigation/nav_link_group.go; view/core/navigation/nav_link.templ; static/js/components/nav_item.js | (Docs rewrite P24, second half.) On a resource's record pages (view, edit), which aren't links in the sidebar, the resource's group matched neither its link nor its sub-links and rendered collapsed. A resource group now carries the URL its pages live under (`data-branch-prefix`), and the nav item treats every page under it as the current branch. | FIXED 78a3d0079 |
| BR24 | P3 | bootstrap/views/views.go; bootstrap/resolvers/resolvers.go | (Docs rewrite Q24.) Several view names are never rendered (`ActionView`, `PagePanelForm`, `NavSideBarFooter`, `NavTopBarFooter`, `DatabaseNotificationTrigger`), never used at all (`PagePanelBase`, `PagePanelTable`, `Dashboard`, `FormViewExternal`, the table action and filter views but tabs, `TextFieldSet`) or never registered (`LayoutMenu`), and three resolver names repeat others: overriding any did nothing. They are marked deprecated with the reason, not removed. | FIXED 99d6d3b31 |
| BR25 | P3 | view/root/root.templ, theme_script.go; static/js/utils/dark_mode.js, general.js | (Docs rewrite Q14.) The shell rendered `<html class="dark">` and the script bundle then switched to light unless the user had chosen dark, so pages flashed dark first and a system set to dark mode was never followed. An inline script at the top of the head, with the page's CSP nonce, sets the theme before the page paints: the user's choice, or else `prefers-color-scheme`. The `darkMode` store applies the same rule and follows the system as it changes until the user picks a theme. | FIXED 2fbb0eeb0 |
| BR26 | P2 | view/blocks/class.go `MergeClass`, `WithoutOwnAttribute`; view/blocks/button.templ, tab_buttons.templ; view/blocks/fields/*.templ; view/core/field/layout/*.templ; view/core/navigation/nav_top_menu.templ; view/core/table/columns/*.templ, filters/tab_filters.templ, table.templ; view/root/page/panel_page.templ | (Docs rewrite Q22; generalises T37.) Elements with a class of their own spread the app's `Attributes` beside it, so `Attributes({"class": ...})` rendered a second class attribute that the browser ignored: inputs, selects, switches, radios, colour and time inputs, buttons, menu items, grids, tabs, wizards, the top menu link, text and badge columns, tab filters and the panel page and its header. The app's class joins the element's own. An element that is an Alpine component of Iridium's (the table root, cards, repeaters, tab containers and their tabs, tab buttons, wizards) ignored a user `x-data`, or, on the repeater, which spread the app's attributes first, let it replace its own: a user `x-data` there is dropped and asserts. A test scans the templates for an element that spreads the app's attributes beside a class or an `x-data` of its own. Breaking change. | FIXED caeb6d9df |
| BR27 | P3 | bootstrap/override.go `OverrideView`, `OverrideStaticView`, `OverrideResolver`, `ViewFor`, `StaticViewFor`, `ResolverFor`; bootstrap/registry.go | (Docs rewrite Q25.) The last registration of a view or resolver won, and Iridium registers its own as it starts and lazily (a field type's resolver when the first field of that type is built), so an app's view registered in an `init`, or a resolver registered before the type's first field, was silently replaced; nothing returned the registered view for an override to wrap. Overrides are kept apart and checked first, so they win whenever they are made, and `ViewFor`, `StaticViewFor` and `ResolverFor` return what an override replaces. | FIXED c69bef52d |
| BR28 | P2 | static/iridium.css (wizard) | (Docs rewrite Q27.) The rule that hides a form's own footer under a wizard targeted `.ir-form:has([data-form-hide-footer-when-wizard]) > footer`, but the form renders its footer as `<div data-form-footer>`, so it matched nothing and a wizard's last step showed the form's Submit as well as the wizard's. It targets `> [data-form-footer]`. | FIXED 9ee71250b |
| BR29 | P3 | static/iridium.css `.ir-wizard-footer` | (Docs rewrite Q32.) The wizard's footer spread its buttons apart (`justify-between`), so on the first step, where Back is hidden, Next was its only item and sat on the left, though Next and Submit belong on the right. The footer packs its buttons to the right and Back's auto margin keeps it on the left. | FIXED 590bf1b0c |
| BR30 | P2 | static/js/components/color.js `global_color`; static/js/iridium.core.js (morph reconcilers); view/blocks/fields/color.templ | (Docs rewrite Q33.) The colour field's label lived in an inline `x-data="{ val: ... }"` with the value baked in, which hx-alpine-compat keeps across a morph, and the post-morph pass didn't cover it: when a live update set the colour (from another field's `AfterStateUpdated`), the swatch changed and the label kept the old hex. The field uses a `global_color` component, the same x-data on every render, that reads the label from the input when it starts and after each morph, as `global_range` does. | FIXED 949535c28 |
| BR31 | P3 | static/js/components/color.js `blockIfReadOnly`; view/blocks/fields/color.templ | (Docs rewrite Q35.) A read-only colour rendered `readonly`, which browsers ignore on `type=color`: its picker opened and took a colour that the server then discarded (a locked field keeps its stored value). The click that opens the picker, which Enter and Space also send, is cancelled on a read-only colour, and a read-only or disabled swatch drops the pointer cursor. | FIXED bf8de8ca5 |
| BR32 | P2 | view/blocks/button.templ | (Reported by the owner.) A button's tooltip rendered inside the button, so a table row action's tooltip sat in its row: on the first row, where it opens over the header, the table's sticky header cells covered it and only its bottom edge showed (raising its z-index didn't help), and a container that hides its overflow cut it off. A button's tooltip opens in `<body>`, as a table cell's, the form submit's and the theme switcher's already did. | FIXED 905f6fab5 |
| BR33 | P3 | bootstrap/views/views.go, bootstrap/views/defaults; bootstrap/resolvers/resolvers.go; core/layout/menu/menu_resolvable.go; tools/generate_builders/templates/resolvable_layouts.go; core/widget/chart/chart_widget_concrete.go | (Owner decision: nothing is deprecated before a public release.) The docs rewrite deprecated what it should have removed: the view names nothing renders and the resolver names that repeat others (BR24), the layouts' `ColumnsFixed`/`ColumnsFixedFn` (FM144), and the chart concrete's `Options`, `SetOptions` and `GetChartJSOptions` (WG16). They are removed, with the default registrations of those views, the empty `NavSideBarFooter`/`NavTopBarFooter` components and `MenuResolvable.ResolveToComponent`, which resolved the never-registered `LayoutMenu`. Of the page resolver names, the `...PanelPageResolver` ones the code uses stay: `FormPageResolver` (the same name as `FormPanelPageResolver`) goes, with `TablePageResolver` and `FormPageResolverNew`, under which nothing is registered. | FIXED 9677661df |
| BR34 | P2 | view/blocks/tooltip.templ; static/js/components/tooltip.js, modal.js, filter_popover.js; static/js/utils/popovers.js | (Reported by the owner.) A field's tooltip rendered inside its label, so in a modal form, which scrolls, long help text was cut off at the dialog's edge and, reaching past its bottom or right, gave the dialog scrollbars; a table filter popover's fields did the same. A field's tooltip opens in `<body>`, as a button's does (BR32), and stays open while the pointer is over it. The modal, the filter popover and the popovers' pointer-distance closing treat a tooltip as part of what opened it. | FIXED cf6cae3a2 |
| BR35 | P2 | static/js/components/tooltip.js; view/blocks/tooltip.templ; static/iridium.css | (Owner request: tooltips on phones.) On a touch screen, a tap on a field's info icon went through to its label, which focused the field (opening the keyboard) instead of showing the help, and a tap on a button showed its tooltip after the delay and left it up until the next tap. A tooltip opened in `<body>` was placed while hidden, at no size, so it first showed in the wrong spot; on a phone, overflowing the screen there zoomed the page out and it settled over its own icon. A tooltip could also be wider or taller than the screen, and the 12px icon was hard to tap. Touch no longer opens tooltips as hover, and focus opens one only from the keyboard; a tap opens and closes an info icon's tooltip without reaching the label, and a tap elsewhere closes it. Tooltips in `<body>` stay laid out while they fade, fit the screen's width and scroll when taller than the room beside their trigger; the icon's target is 24px on touch screens. | FIXED a0c06c6ae |
| BR36 | P2 | static/js/utils/press_origin.js; static/js/components/modal.js, confirm_dialog.js, persisted_notifications.js; view/core/notification/persisted.templ | (Reported by the owner.) A click's target is the nearest element holding both ends of the press, so a text selection started in the modal and released past the dialog's edge clicked the overlay and closed the modal (or asked about unsaved changes). The confirmation dialog and the notification centre closed the same way. Each now records where a press began and closes only when it began outside too. | FIXED (this commit) |
| BR37 | P2 | static/js/components/date_picker.js `finalizeSelectedDates`; docs/table-filters.md | (Reported by the owner.) A range picker closed after its first day kept that day in its hidden input but sent no live request or filter broadcast, since only a two-date range finalized; an outside click then also let flatpickr empty the visible input. Closing after one day now commits a range of that day, both ends set to it. | FIXED (this commit) |
| BR38 | P3 (security, XSS) | static/js/components/apex_chart_options.js | (Security audit, 2026-11.) Chart categories and series names reached ApexCharts unescaped, and ApexCharts writes legend text and tooltip titles and labels with `innerHTML`. The chart options now give the legend and the tooltip's title and label formatters that escape the text (axis and data labels are SVG text). | FIXED 9d2143f4c |
| BR39 | P3 (security) | core/attributes/action.go, bulk_actions.go (`hx-confirm`) | (Security audit, 2026-11.) Action confirmation text went into `hx-confirm`, which htmx 4 runs as script when it starts with `js:` or `javascript:`; only the panel shell's confirm dialog intercepted it. Such a message, in any case and after leading spaces, now gives way to the default confirmation message. | FIXED a22481db0 |
| BR40 | P3 (privacy) | core/context/cookie.go `LoginUser`; static/js/utils/table_state.js | (Security audit, 2026-11.) Saved table search and filters in localStorage were keyed by the table only, and only an htmx sign-out cleared them, so the next account to sign in on the browser got them. The owner chose option (a): `LoginUser` sends the same `ClearHTMXSession` trigger once the new session is saved. | FIXED 285d03d63 |
| BR41 | P3 | view/core/navigation/nav_link.templ, view/root/page/panel_page.templ (`hx-get`) | (Security audit, 2026-11.) Navigation-group and page-tab URLs went into `hx-get` raw, while the matching `href` used `templ.URL`. `hx-get` now takes the same checked URL, so a script URL becomes templ's `about:invalid` placeholder in both. | FIXED 57b7129bc |
| BR42 | P3 | view/core/modal/modal_form.templ; static/iridium.css | (Pre-beta re-check, GitHub #53.) A form modal without a title started its form at the dialog's top beside the close button, and one with only a size showed an empty bordered header. A headless form modal starts its content below the close button, and the header shows only with a title or description. | FIXED 51cbe2095 |
| BR43 | P3 | static/iridium.css (Tabs, `[role="tablist"]`); static/js/utils/tab_strips.js; `test/e2e/tests/tab_strips.spec.ts`, `test/js/tab_strips.test.js` | (Owner report, 2026-11-15.) A tab strip wider than its container wrapped onto more rows, each centred, so it read as several strips (on a phone the demo's activity log showed "Team" alone under its other kinds). Horizontal strips (page tabs, form tabs, tab buttons, tab filters) now stay on one row and scroll sideways, with a shadow inside each end that has more tabs beyond it and the start never cut off; `tab_strips.js` scrolls the strip (never the page) to keep the selected tab in view. A tab filter above a table, or in its top bar, may be narrower than its tabs, so it no longer widens the page. A dropdown for the tabs that don't fit was the alternative considered; scrolling keeps every tab one tap away without new markup. The spec checks a strip in a narrow container (two rows before) and above a table (wider than its row before). | FIXED 567380f1d |

### Dependencies (`go.mod`, `package-lock.json`)

(Security audit, 2026-11, the dependency check it could not run offline; run 2026-11-10 against the Go vulnerability
database, updated 2026-11-05, and `npm audit`.)

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| DEP1 | P3 (no reachable use) | package-lock.json `dompurify` 3.4.15 | `npm audit` reports five DOMPurify advisories up to 3.4.16, rated critical: GHSA-p98j-92pf-mc4p, GHSA-6688-9rhm-gjv2 and GHSA-mrv2-3pqr-j5jr need `IN_PLACE` (with node-removing hooks), GHSA-cg2g-xh64-v4q7 needs `SAFE_FOR_TEMPLATES` with a DOM output mode, and GHSA-c6gr-qvv4-5v3f needs `PARSER_MEDIA_TYPE` `application/xhtml+xml`. Iridium's only call (`static/js/utils/safe_html.js`, toasts) sanitizes to a string with `ADD_ATTR` and `ADD_URI_SAFE_ATTR`, registers no hook, and its DOMPurify is not exposed to the page, so none applies. Upgraded anyway, on the owner's go-ahead, to 3.4.17 (`package.json` asks for at least that), and the bundle rebuilt; `test/js/dependency_floors.test.js` holds the lockfile to it and checks the shipped core chunk carries the locked DOMPurify. | FIXED 32b33ab40, bc858ba73 |
| DEP2 | P3 (development machine) | package-lock.json `vite` 6.4.3, `source-map-js` 1.2.1 | Vite up to 6.4.3 has dev-server advisories (cross-origin script execution through custom middleware, files outside `server.fs.allow` served, and launch-editor command handling): they affect `npm run dev`, the Vite dev server, not `vite build` or the bundle. source-map-js before 1.2.2 can be stalled by a crafted source map; the build only reads its own. Upgraded, on the owner's go-ahead, to Vite 6.4.6 and source-map-js 1.2.2, held there by `test/js/dependency_floors.test.js`. | FIXED 32b33ab40 |
| DEP3 | P3 (no reachable use) | go.mod | Version matching flags `golang.org/x/net` v0.59.0 (seven advisories: the HTTP/2 ones also in the standard library, fixed in Go 1.27.2, and two in `x/net/html`, fixed in 0.62.0), `github.com/andybalholm/brotli` v1.2.3 (decompression memory, fixed in 1.2.7), `golang.org/x/crypto/openpgp` and `github.com/yuin/goldmark`'s HTML renderer; the `gorilla/sessions` entry is withdrawn. None is imported by Iridium's packages: `x/net/html` only by tests (goquery), brotli only by the `templ` CLI's dev proxy, and openpgp and goldmark not at all; the standard library's HTTP/2 is fixed in the Go 1.27.3 used here. The `go` line allows 1.27.0, whose HTTP/2 server has the four server-side advisories, so apps should build with Go 1.27.2 or later. Sortable 1.15.2, which `@alpinejs/sort` bundles in place of the locked 1.15.7, has no advisory. On the owner's go-ahead `x/net` is now 0.62.0 and brotli 1.2.7 (with `x/crypto` 0.58.0, `x/text` 0.43.0, `x/sync` 0.24.0, `x/sys` 0.49.0 and `x/tools` 0.51.0, which `x/net` 0.62.0 requires), held there by `test/js/dependency_floors.test.js`. The `go` line now requires 1.27.2 (owner's decision), so apps build with a fixed standard library. Breaking change. | FIXED 4f574c6c0, a80df5224 |
| DEP4 | **P2** (security, supply chain) | go.mod `module`; every import | (2026-11-11, on the owner's go-ahead.) The module path was `github.com/iridiumgo/iridium`, but the repository moved to the `goiridium` organization and no GitHub account holds `iridiumgo` any more, so every fetch went through GitHub's rename redirect. Whoever registered the name and created an `iridium` repository there would end the redirect and serve the module: `go.sum` keeps the versions an app already has, but a tag pushed there would be the newest version, the one an upgrade takes. The module is `github.com/goiridium/iridium`, and its imports, `go:generate` lines, docs, test apps and scaffold follow; `module_path_test.go` fails on a file that still names the old path. Breaking change. | FIXED 8882c05d9 |
| DEP5 | **P2** (security, supply chain) | go.mod `github.com/iridiumgo/iridium-icons` | (2026-11-11.) The icons module, which every app links through Iridium, still has its path in the `iridiumgo` organization; its repository moved to `goiridium/iridium-icons` with Iridium's. It is public, so the Go module proxy keeps serving the versions it has fetched (v1.0.9 here) whatever happens to the name, but a newer tag pushed by whoever registers `iridiumgo` would be what `go get -u` takes. **Fix:** release the icons module as `github.com/goiridium/iridium-icons` (in its own repository) and require that here. Registering `iridiumgo` also keeps the name from anyone else, but it ends the redirect that apps still on Iridium's old path fetch through, so it comes after they have moved. | FLAG |

## Temporary ID map

Every temporary ID used in `audit-notes/*.md` and its final ID above. IDs not listed here (most `RV-n` review
entries, and every `SC-n`/`RV-n` marked "OK, nothing to do" in a `pair/*/review.md`) were verification-only and
produced no separate finding.

| Temporary ID (notes file) | Final ID |
|---|---|
| FORM-1 (form.md) | FM20 |
| FORM-2 (form.md, s1-followups.md) | FM21 |
| FORM-3 (form.md, s1-followups.md) | FM22 |
| FORM-4 (form.md, s1-followups.md) | FM23 |
| FORM-5 (form.md, s1-followups.md) | FM24 |
| FORM-6 (form.md, s1-followups.md) | FM25 |
| FORM-7 (form.md, s1-followups.md) | FM26 |
| FORM-8 (form.md, s1-followups.md) | FM27 |
| FORM-9 (form.md, s1-followups.md) | FM28 |
| FORM-10 (form.md, s1-followups.md) | FM29 |
| FORM-11 (form.md) | FM30 |
| FORM-12 (form.md, s1-followups.md) | FM31 |
| RB-P1 (form.md) | FM32 |
| RB-P2 (form.md) | FM33 |
| FST-1 (formstate.md) | FM34 |
| FST-2 (formstate.md) | FM35 |
| FST-3 (formstate.md) | FM36 |
| FST-4 (formstate.md) | FM37 |
| FST-5 (formstate.md) | FM19 |
| FST-6 (formstate.md) | FM38 |
| FST-7 (formstate.md) | FM39 |
| FST-8 (formstate.md) | FM40 |
| FST-9 (formstate.md) | FM41 |
| FST-10 (formstate.md) | FM42 |
| FST-11 (formstate.md) | FM30 |
| FST-12 (formstate.md, s1-followups.md) | FM43 |
| FLD-1 (fields.md) | FM44 |
| FLD-2 (fields.md) | FM45 |
| FLD-3 (fields.md) | FM46 |
| FLD-4 (fields.md) | FM47 |
| FLD-5 (fields.md) | FM48 |
| FLD-6 (fields.md) | FM49 |
| FLD-7 (fields.md, s1-followups.md) | FM50 |
| FLD-8 (fields.md) | FM51 |
| FLD-9 (fields.md) | FM52 |
| FLD-10 (fields.md, s1-followups.md) | FM53 |
| FLD-11 (fields.md) | FM54 |
| FLD-12 (fields.md) | FM56 |
| FLD-13 (fields.md, s1-followups.md) | FM57 |
| FLD-14 (fields.md) | FM58 |
| FLD-15 (fields.md, s1-followups.md) | FM59 |
| FLD-16 (fields.md) | FM60 |
| FLD-17 (fields.md) | FM61 |
| FM17 (fields.md) | FM17 |
| FM18 (fields.md) | FM18 |
| TBL-1 (tables.md) | T7 |
| TBL-2 (tables.md) | T8 |
| TBL-3 (tables.md) | T9 |
| TBL-4 (tables.md) | T10 |
| TBL-5 (tables.md) | T11 |
| TBL-6 (tables.md) | T12 |
| TBL-7 (tables.md) | T13 |
| TBL-8 (tables.md) | T14 |
| TBL-9 (tables.md) | T15 |
| TBL-10 (tables.md) | T16 |
| TBL-11 (tables.md) | F2 |
| TBL-12 (tables.md) | T17 |
| TBL-13 (tables.md) | T20 |
| TBL-14 (tables.md) | D11 (fixed part), D17 (remainder, INPUT) |
| TBL-15 (tables.md) | T18 |
| TBL-16 (tables.md) | T19 |
| PGS-1 (pages.md) | PG5 |
| PGS-2 (pages.md) | PG1 |
| PGS-3 (pages.md) | PG2 |
| PGS-4 (pages.md) | PG6 |
| PGS-5 (pages.md) | PG7 |
| PGS-6 (pages.md) | PG8 |
| PGS-7 (pages.md) | PG9 |
| PGS-8 (pages.md) | WG3 |
| PGS-9 (pages.md, s1-followups.md) | WG4 |
| PGS-10 (pages.md) | PG10 |
| PGS-11 (pages.md, s4-widgets-pages.md) | PG11 |
| PGS-12 (pages.md, s4-widgets-pages.md) | PG12 |
| PGS-13 (pages.md, s4-widgets-pages.md) | PG13 |
| PGS-14 (pages.md, s4-widgets-pages.md) | WG5 |
| PGS-15 (pages.md, s4-widgets-pages.md) | WG6 |
| L2 (pages.md, s4-widgets-pages.md) | L2 |
| L3 (pages.md, s4-widgets-pages.md) | L3 |
| WG1 (pages.md, s4-widgets-pages.md) | WG1 |
| RV-1 (s1-followups.md) | FM62 |
| RV-2 (s1-followups.md) | FM63 |
| RV-9 (s1-followups.md) | PG6 |
| RV-36 note 2 (s1-followups.md) | FM64 |
| SC-1 (s1-followups.md, table) | T21 |
| SC-2 (s1-followups.md, form) | FM65 |
| SC-3 (s1-followups.md) | FM66 |
| SC-4 (s1-followups.md) | FM67 |
| SC-6 (s1-followups.md) | FM68 |
| SC-7 (s1-followups.md) | FM69 |
| SC-8 (s1-followups.md) | FM70 |
| SC-9 (s1-followups.md) | FM71 |
| SC-10 (s1-followups.md) | FM72 |
| SC-11 (s1-followups.md) | FM58 |
| SC-12 (s1-followups.md) | FM73 |
| SC-13 (s1-followups.md) | FM74 |
| RV-45(c) (s1-followups.md) | FM55 |
| S1-1 (s1-followups.md) | WG7 |
| S1-2 (s1-followups.md) | FM77 |
| S1-3 (s1-followups.md) | FM78 |
| S1-4 (s1-followups.md) | FM79 |
| S1-5 (s1-followups.md) | FM75 |
| S1-6 (s1-followups.md) | FM76 |
| S1-7 (s1-followups.md) | FM80 |
| S1-8 (s1-followups.md) | FM81 |
| S1-9 (s1-followups.md) | FM82 |
| S1-10 (s1-followups.md) | FM83 |
| S1-11 (s1-followups.md) | FM84 |
| S1-12 (s1-followups.md) | FM85 |
| FM9 (s1-followups.md) | FM9 |
| FM19 wiring / FST-5 (s1-followups.md) | FM19 |
| S2-1 (s2-network.md) | AC1 |
| S2-2 (s2-network.md) | D9 |
| S2-3 (s2-network.md) | AU1 |
| S2-4 (s2-network.md) | AU2 |
| S2-5 (s2-network.md) | AU3 |
| S2-6 (s2-network.md) | AU4 |
| S2-7 (s2-network.md) | AU5 |
| S2-8 (s2-network.md) | NW1 |
| S2-9 (s2-network.md) | NW2 |
| S2-10 (s2-network.md) | CL1 |
| S2-11 (s2-network.md) | NW3 |
| S2-12 (s2-network.md) | NW4 |
| S2-13 (s2-network.md) | AU8 |
| S2-14 (s2-network.md) | MW1 |
| S2-15 (s2-network.md) | NW5 |
| S2-16 (s2-network.md) | NW6 |
| S2-17 (s2-network.md) | S3 |
| S2-18 (s2-network.md) | NT1 |
| S2-19 (s2-network.md) | NW7 |
| S2-20 (s2-network.md) | NW8 |
| S2-21 (s2-network.md) | NT2 |
| S2-22 (s2-network.md) | NT3 |
| S2-23 (s2-network.md) | NT4 |
| S2-24 (s2-network.md) | NT5 |
| S2-25 (s2-network.md) | NW9 |
| S2-26 (s2-network.md) | NW10 |
| S2-27 (s2-network.md) | FM30 |
| S2-28 (s2-network.md) | FM79 |
| S2-29 (s2-network.md) | S5 |
| SC-16c (s2-network.md) | NT6 |
| SC-12 (s2-network.md, context keys) | NW11 |
| Q11 (s2-network.md) | AU9 |
| RV-6 (s2-network.md, user_id 0) | AU2 |
| SC-8 / SC-8 (RV-1) (s3-rules-actions.md) | AC8 |
| S3-1 (s3-rules-actions.md) | AC9 |
| S3-2 / S3-2 (RV-6, RV-9) (s3-rules-actions.md) | AC10 |
| S3-8 (s3-rules-actions.md) | AC12 |
| S3-5 (s3-rules-actions.md) | AC11 |
| SC-5 (s3-rules-actions.md) | RU1 |
| SC-1 (s3-rules-actions.md) | RU2 |
| S1-12 (s3-rules-actions.md) | FM85 |
| SC-13 (s3-rules-actions.md) | AC3 |
| SC-13b (s3-rules-actions.md) | AC4 |
| SC-13c (s3-rules-actions.md) | AC5 |
| SC-14 (s3-rules-actions.md) | RU3 |
| SC-14b (s3-rules-actions.md) | RU4 |
| S3-3 (s3-rules-actions.md) | FM86 |
| S3-6 (s3-rules-actions.md, s4-widgets-pages.md) | FM87 |
| SC-6 (s3-rules-actions.md) | RU5 |
| SC-7 (s3-rules-actions.md) | RU6 |
| SC-10 (s3-rules-actions.md) | AC6 |
| SC-2 (s3-rules-actions.md) | RU7 |
| SC-3 (s3-rules-actions.md) | RU8 |
| SC-4 (s3-rules-actions.md) | RU9 |
| S3-4 (s3-rules-actions.md) | AC2 |
| SC-11, SC-12 (s3-rules-actions.md, dup of S2-1) | AC1 |
| S3-7 (s3-rules-actions.md) | AC7 |
| SC-9 (s3-rules-actions.md) | RU11 |
| RV-8 (s3-rules-actions.md) | RU10 |
| OR3 (s4-widgets-pages.md) | WG2 |
| S4-1 (s4-widgets-pages.md) | WG8 |
| S4-2 (s4-widgets-pages.md) | WG9 |
| L2-b (s4-widgets-pages.md) | L4 |
| S4-3 (s4-widgets-pages.md) | WG10 |
| S4-4 (s4-widgets-pages.md) | FM88 |
| SC-10 (s4-widgets-pages.md, sec6) | CL22 |
| S4-I1 (s4-widgets-pages.md) | WG11 |
| S4-I2 (s4-widgets-pages.md) | WG12 |
| S4-I3 (s4-widgets-pages.md) | FM90 |
| SC-2 (s5-bootstrap.md) | D10 |
| SC-7 (s5-bootstrap.md) | D11 |
| SC-6 (s5-bootstrap.md) | AU6 |
| SC-6 follow-up / RV-4 (s5-bootstrap.md) | AU7 |
| SC-3 (s5-bootstrap.md) | D12 |
| SC-4 (s5-bootstrap.md) | D13, D16 |
| SC-8 (s5-bootstrap.md) | I2 |
| SC-9 (s5-bootstrap.md) | R3 |
| SC-10 (s5-bootstrap.md) | FM91 |
| LG1 (s5-bootstrap.md) | LG1 |
| A3 (s5-bootstrap.md) | A3 |
| A4 (s5-bootstrap.md) | A4 |
| R1 (s5-bootstrap.md) | R1 |
| S5-2 (s5-bootstrap.md) | D14 |
| S5-3 (s5-bootstrap.md) | D15 |
| S5-1 (s5-bootstrap.md) | A5 |
| S5-I1 (s5-bootstrap.md) | D17 |
| S5-I2 (s5-bootstrap.md) | D16 |
| SC-1 (s6-tools.md) | CL1 |
| SC-2(a) (s6-tools.md) | CL2 |
| SC-2(b) (s6-tools.md) | CL3 |
| SC-2(c) (s6-tools.md) | CL4 |
| SC-2(d) (s6-tools.md) | CL5 |
| S6-1 (s6-tools.md) | CL6 |
| RV-7 (s6-tools.md) | CL7 |
| SC-4(a) (s6-tools.md) | CL8 |
| SC-4(b) (s6-tools.md) | CL9 |
| S6-2 (s6-tools.md) | CL10 |
| S6-3 (s6-tools.md) | CL11 |
| S6-4 (s6-tools.md) | CL12 |
| SC-5 (s6-tools.md) | FM89 |
| SC-6 (s6-tools.md) | I1 |
| SC-7(a) (s6-tools.md) | CL13 |
| SC-7(b) (s6-tools.md) | CL14 |
| SC-8(a) (s6-tools.md) | CL15 |
| SC-8(b) (s6-tools.md) | CL16 |
| SC-8(c) (s6-tools.md) | CL17 |
| SC-8(d) (s6-tools.md) | CL18 |
| SC-3(a) (s6-tools.md) | CL19 |
| SC-3(b) (s6-tools.md) | CL20 |
| SC-9 (s6-tools.md) | CL21 |
| SC-10 (s6-tools.md) | CL22 |
| S6-5 (s6-tools.md) | CL23 |
| S6-6 (s6-tools.md, s7-browser.md) | CL24 |
| G2 (s7-browser.md) | CL25 |
| G1 (s7-browser.md) | BR1 |
| S7-1 (s7-browser.md) | T22 |
| B1 (s7-browser.md) | T23 |
| B2 (s7-browser.md) | T24 |
| B3 (s7-browser.md) | F3 |
| B4 (s7-browser.md) | FM92 |
| C3 (s7-browser.md) | NT7 |
| C2 (s7-browser.md) | NT8 |
| S7-2 (s7-browser.md) | NT9 |
| C1 (s7-browser.md) | BR2 |
| C4 (s7-browser.md) | FM93 |
| C5 (s7-browser.md) | BR3 |
| C6 (s7-browser.md) | BR4 |
| S7-3 (s7-browser.md) | F2 |
| S7-2 follow-up (s7-browser.md) | NT10 |
| D1 / templ SC-1 (s7-browser.md) | FM94 |
| 6b SC-1 (s7-browser.md) | A6 |
| 6b SC-2 (s7-browser.md) | RU12 |
| 6b SC-3 (s7-browser.md) | RU13 |
| 6b SC-4 (s7-browser.md) | NT11 |
| D1 follow-ups / RV-20 (s7-browser.md) | FM95 |
| F1 / JS SC-1 (s7-browser.md) | L5 |
| S7-4 (s7-browser.md) | BR5 |
| S7-5 (s7-browser.md) | FM96 |
| F2 (plan) / JS SC-5 (s7-browser.md) | BR6 |
| F3 (a) / templ SC-2 (s7-browser.md) | FM97 |
| S7-6 (s7-browser.md) | L6 |
| RV-24 (s7-browser.md) | RU14 |
| F3 (b) / templ SC-2, RV-37 note (s7-browser.md) | T25 |
| F4 / templ SC-3 (s7-browser.md) | FM98 |
| F5 / templ SC-4 (s7-browser.md) | BR7 |
| F6 / templ SC-5 (s7-browser.md) | NT12 |
| F7 / templ SC-6 (s7-browser.md) | L7 |
| F8 / templ SC-7 (s7-browser.md) | BR8 |
| F9 / templ SC-8 (s7-browser.md) | L8 |
| E2 / JS SC-9 (s7-browser.md) | BR9 |
| E3 (s7-browser.md) | AU10 |
| E4 / JS SC-2, RV-50 note (s7-browser.md) | L9 |
| E5 / JS SC-4 (s7-browser.md) | WG13 |
| E6 / JS SC-10 (s7-browser.md) | NT13 |
| E7 / templ SC-9 (s7-browser.md) | NT14 |
| E1 / JS SC-6 (s7-browser.md) | NW12 |
| SSE1 (s7-browser.md) | SSE1 |
| A2 (s7-browser.md) | NW13 |
| A3 (s7-browser.md) | NW14 |
| A4 (s7-browser.md) | NW15 |
| T19 (s7-browser.md) | T19 |
| T15 (s7-browser.md) | T15 |
| T16 (s7-browser.md) | T16 |
| F2 (AUDIT) (s7-browser.md) | F2 |
| AC4 (s7-browser.md) | AC4 |
| FM81 (s7-browser.md) | FM81 |
| FM82 (s7-browser.md) | FM82 |
| RV-52 note 1 (s7-browser.md) | SSE1 |
| RV-52 note 2 (s7-browser.md) | NW16 |
| A1 (s7-browser.md) | BR10 |
| A5 (s7-browser.md) | BR10 |
| A6 (s7-browser.md) | BR11 |
| S7-7 (s7-browser.md) | BR12 |
| SC-10 (templ) (s7-browser.md) | AC14 |
| SC-11 (templ) (s7-browser.md) | FM99 |
| RV-34 (s7-browser.md) | RU15 |
| L4 / L2-b (s7-browser.md) | L4 |
| S7-8 (s7-browser.md) | NT15 |
| T15 test / RV-58 note (s7-browser.md) | T15 |
| e2e waits (s7-browser.md) | N5 |
| RV-76 note (s7-browser.md) | L4 |
| G3 / RV-6 (s7-browser.md) | N5 |
| H (s7-browser.md) | BR13 |
| RV-19 (s7-browser.md) | FM100 |
| FilePond note (s7-browser.md) | FM101 |
| S8-1 / SC-2 (s8-cleanup.md) | F4 |
| S8-2 / SC-15 (s8-cleanup.md) | FM102 |
| S8-3 (s8-cleanup.md) | FM103 |
| S8-4 (s8-cleanup.md) | S6 |
| AU8 INPUT (per-identifier limit) (s8-cleanup.md) | AU11 |
| OWNER-1 (s8-cleanup.md) | PG14 |
| OWNER-2 (s8-cleanup.md) | FM104 |
| OWNER-3 (s8-cleanup.md) | FM105 |
| OWNER-4 (s8-cleanup.md) | FM106 |
| SC-1, RV-2 (s8-cleanup.md) | T20 |
| SC-3, SC-4, SC-5, RV-5, RV-7 (s8-cleanup.md) | AU8 |
| SC-6 (s8-cleanup.md) | RU11 |
| SC-7 (s8-cleanup.md) | FM54 |
| SC-8 (s8-cleanup.md) | FM56 |
| SC-9 (s8-cleanup.md) | FM51 |
| SC-10 (a-c) (s8-cleanup.md) | FM47 |
| SC-10 (d) (s8-cleanup.md) | FM48 |
| SC-11 (s8-cleanup.md) | FM77 |
| SC-12 (s8-cleanup.md) | S4 |
| SC-13, RV-15 (s8-cleanup.md) | FM52 |
| SC-14 (s8-cleanup.md) | FM61 |
| SC-16, RV-26 (s8-cleanup.md) | AC5 |
| SC-17 (s8-cleanup.md) | AC13 |
| SC-18 (s8-cleanup.md) | NW11 |
| SC-19 (s8-cleanup.md) | A5 |
| SC-20 (s8-cleanup.md) | AC7, RU4 |
| SC-21 (s8-cleanup.md) | FM78, FM80 |
| SC-22 (s8-cleanup.md) | T17, WG10, WG11 |
| SC-23 (s8-cleanup.md) | FM49 |
| SC-24 (s8-cleanup.md) | FM46 |
| RV-11 (s8-cleanup.md) | T17 |
| RV-40 (s8-cleanup.md) | FM78 |
| D16, D17, T13/T14, T17, T20, FM46-FM49, FM51, FM52, FM54, FM56, FM61, FM77, FM78, FM80, FM83, FM84, FM90, S4, A5, WG10-WG12, AU8, NW11, RU4, RU10, RU11, AC5, AC7, AC13 (final IDs used as they are) (s8-cleanup.md) | the same IDs |
| a666c4fb, edcff850, 31e1fc41 (owner reports between the sections; commit messages, no notes file) | FM107, T26, FM108 |
| S9-1 (s9-fixes.md) | BR14 |
| S9-2 (s9-fixes.md) | NT16 |
| S9-3 (s9-fixes.md) | FM109 |
| S9-4 (s9-fixes.md) | BR15 |
| S9-5 (s9-fixes.md) | FM110 |
| S9-6 (s9-fixes.md) | NT16 |
| the open persistent-id note (s9-fixes.md; S9-RV-1 note 1) | BR16 |
| S9-RV-1 note 1 (s9-fixes.md) | FM109, BR16 |
| S9-RV-1 note 2 (s9-fixes.md) | BR15 |
| S9-RV-2 note 1 (s9-fixes.md) | NT16 |
| S9-RV-3 note (s9-fixes.md) | FM110 |
| S11-1 (s11-final.md) | FM111 |
| S11-RV-4 (s11-final.md) | FM111 |
| S11-5, SC-26 (s11-final.md) | FM112 |
| S11-2, S11-3, S11-4 (s11-final.md) | test fixes, in the [section 11 record](#section-11-finished-2026-10-03--date-and-time-fields-after-section-8) |
| the two flaky e2e tests (section 10, no notes file) | T27, BR17; the seven-tabs timing is a test fix in the [section 10 record](#section-10-finished-2026-10-03--flaky-e2e-tests) |
| OWNER-5, S12-RV-1 (section 12, no notes file) | FM113, FM116 |
| S12-RV-3, S12-RV-8 | FM113 |
| S12-RV-5, S12-RV-7, S12-RV-9 | FM114 |
| S12-RV-6, S12-RV-12 | FM115 |
| S12-RV-10 | FM117 |
| S12-RV-12 note (accepted behaviour) | FM118 |
| S12-RV-13, S12-RV-14, S12-RV-15 | FM119 |
| FC-1 (final checks) | S7 |
| AU8 compliance-sweep follow-up, e55a9e6a (s8-cleanup.md) | AU8 |
| Q28 docs (s8-cleanup.md) | RU10 |
| Q7 test (s8-cleanup.md) | N6 |
| RV-49 nit, 8c2760e5 (s8-cleanup.md) | FM106 |

### Still to fix (consolidated)

What is still open, with final IDs: every `FLAG` (with a fix sketch) and every `INPUT` (with its options and
recommendation). Everything fixed by a section, and every decided item (Q1–Q35, in Decisions), is off this list; see
the area tables above for the full write-up of each row.

The earlier items (F4, FM101, BR16, FM118, FM173–FM175, BR38, BR39 and BR41 as flagged; AU11, T53, D25, FM171,
FM172 and BR40 with the owner's chosen options) were closed on 2026-11-10, and so were the findings of the security
audit's deferred areas (NT22, NT23, NW22–NW24, AU22, FM176–FM178) and the dependency upgrades of DEP1–DEP3,
whose last part, `go.mod` requiring Go 1.27.2, the owner chose. The pre-beta re-check's open items (FM179–FM189,
T59, T60, PG40, PG41, AU23, AU24, S9, NW25, WG20, BR42 and CL31) were fixed the same day, and the module path moved
on 2026-11-11 (DEP4).

Open: **DEP5** (FLAG), the icons module's path, still in the `iridiumgo` organization nobody holds. Release the icons
module as `github.com/goiridium/iridium-icons` and require that; see its row.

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
| X20 | An override for one model's types that compiles but is never asked (T46, FM166; recorded 2026-10-23) | (1) every view, resolver and context factory key a lookup asked for, traced through the whole Go test suite and the Playwright suite on main and on `perf/lazy-table-views`, compared with type arguments collapsed; (2) every method Iridium calls through an interface or a type parameter, and every type assertion to an interface, listed with go/types on both; (3) every func-typed field (a hook) and whether anything calls it | Views and resolvers: besides T46 (fixed), every per-model key main looks up is still looked up with the model's own types, except the table, row and table widget views (T45, T47), whose old types lost their type parameter, so an old override fails to compile instead of being ignored. Methods: every call Iridium stopped making is on a field (FM164): `GetAfterStateUpdated`, `GetFormatStateUsing`, `GetMutateStateBeforeFill`, `GetMutateStateBeforeValidate`, `CanRunLiveCallback`, `Disable`, `GetDataPath`, `GetTreePath`, `GetFieldRelationship`, `SetFormRoute`, `SetParentLayout`, `SetModelDriver`, and the layout marker `IsDataShapingLayout`. FM166 keeps that by design; AUDIT_MIGRATION.md now lists them all, where it named three. Columns, filters, actions, pages, drivers and rules are still called through the app's own objects. Hooks: every hook a builder sets is still called (the form's through `eraseHook`); `ctxForm.Erased.Save` and `HasDriver` are built but never called (dead code, no behaviour lost; FLAG). `TestAnOverrideForOneModelsTypesRuns` (`test/integration/overrides`) overrides 66 per-model views and resolvers for one model and fails if one isn't asked; on 80e0e54 it fails for the seven T46 views. |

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

### Run complete (2026-10-03): branches and the pause list

The run paused on 2026-09-30 when the owner's weekly usage ran out, partway through sections 7 (browser) and 8 (Go
cleanup), and resumed on 2026-10-02. Sections 7 to 12 and the compliance sweep are merged into `audit/hardening`
and folded into this file; every hand-written Go file, templ view and `static/js` file is read in full
([AUDIT_COVERAGE.md](AUDIT_COVERAGE.md)).

Final checks (2026-10-03, at `420f213e`; the bundle rebuilt after `audit-notes/` was removed, `d91c7c09` and
`8cc9af45`): `go build ./...` and `go vet ./...` clean; `go tool templ generate` leaves no drift; `go test` of all
143 packages, one at a time, passes under TZ=UTC (with `-cover`; `core/form` 78.8%), under TZ=America/Toronto and
with `-race` (the `-race` run found S7, fixed in `491d7197`; `core/iridium` and the two packages that embed the
assets were run again after their last change); `npm run test:js` 482/482; the full Chromium e2e suite 255/255 in
two halves.

After the final checks: the CI workflow (off), the agent guides (`AGENTS.md`, `MAINTAINING.md`) and T28, whose
change ran with its tests and the packages that depend on it (`core/page/panel`, `core/panel`, `core/resource`,
`bootstrap`, the CLI, integration and e2e server packages) and the table and pagination specs.

**Branches**

| Branch | What it is |
|---|---|
| `audit/complete` | **Target for apps.** Frozen from the final tip of `audit/hardening` after the final checks. |
| `audit/alpha-candidate` | Updated to the same tip. |
| `audit/hardening` | The audit trunk: sections 1–12, the compliance sweep, decisions Q1–Q35 and the owner's fixes. |
| `audit/s7-browser`, `audit/s8-cleanup`, `audit/s9-fixes`, `audit/s10-flakes`, `audit/s11-final`, `audit/s12-uploads` | Section branches, merged (`97f5a224`, `5900c08e`, `e76df39c`, `b8a9db71`, `ddd87526`, `49fc9d4b`). |
| `audit/wip-s7-browser`, `audit/wip-s8-cleanup` | The pause's uncommitted work, superseded by the section branches. |
| `audit/wip-handoff` | Storage from the pause, never merge: the scratchpad and both reviewers' probes. |

**What was left at the pause**

1. Section 7: done, merged at `97f5a224` (notes `8d0a8350`); see [Section 7
   finished](#section-7-finished-2026-10-02--browser-side-csp-build-accessibility).
2. Section 8: done, merged at `5900c08e` (notes `aa08b59d`), with the compliance sweep at `45e9b45a`; see [Section 8
   finished](#section-8-finished-2026-10-03--go-cleanup-decisions-q16q35-and-the-owners-fixes) and [Compliance
   sweep](#compliance-sweep-2026-10-03).
3. Owner decisions: Q18 is recorded as narrowed to disabled filters (T20; hidden filters carry `Broadcast()`), and the
   AU8 per-identifier limit is the one `INPUT` left, AU11 in [Still to fix](#still-to-fix-consolidated).
4. The busy-port test race: done in section 8 (S6, `5df3ad97`).
5. htmx events on `document`: done in section 7 (BR12, `25bed49f`).
6. Final: the folds and the coverage ledger are done; deleting `audit-notes/` before the final CSS build, the full
   checks and freezing `audit/complete` go in the "Final checks" line above. Held for later by the owner: the test
   audit and repository hygiene.

**Breaking changes for apps:** the tables under [Breaking changes](#breaking-changes) (sections 1–12 and the owner's
fixes). Every row has a one-line migration; [AUDIT_MIGRATION.md](AUDIT_MIGRATION.md) has them as a checklist grouped by
area, starting with the changes that stop an app from compiling or starting.

The first phase 2 run was stopped early when its budget ran out, partway through round 1. Everything it
produced is on `audit/hardening`.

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

### Section 7 finished (2026-10-02) — browser side: CSP build, accessibility

Merged into `audit/hardening` at `97f5a224` (section notes `8d0a8350`, bundle rebuilt in `e7771b3f`). Files:
`audit-notes/s7-browser.md` (findings, regression verification with each old-code failure, breaking changes, checks),
`audit-notes/pair/browser/PLAN.md` (the merged JS and templ review plan, fix sets A to H) and the reviewer's
`review.md` (RV-1 to RV-78, all OK; the notes' Review section lists them; the copy stored on `audit/wip-handoff` stops
at RV-39). Owner decisions Q13–Q15 and Q31.

**What's in it:**
- **Alpine's CSP build and htmx 4 under `CSPMode`:** the row actions menu, filter bindings and reset control (T23,
  F3, T24), JSON in `x-data` (FM92), toast actions and their sanitizer (NT7–NT10), nonces on `data-hx-` attributes
  (BR2), the policy itself (NW13–NW15, BR11), undeclared component state shared page-wide (BR5), and the CSP docs
  (BR10). A guard test parses every static Alpine directive with the CSP parser; an e2e fixture fails any test on
  a page error or CSP violation (N5).
- **History and navigation:** Back after any table search, filter, sort or page showed the wrong page (T22, P1), a
  Back right after a reload kept the old page (BR1), sidebar route values went stale after HTMX navigation (L4), and
  htmx events sent to `document` after a swap were missed (BR12).
- **Accessibility:** validation messages tied to their controls with focus on the first invalid field (FM94, FM95),
  labels, ids and names (FM97, FM98, T25, BR6, BR7, L7, L8, NT12), and page titles (BR8).
- **Uploads and rules (reviewer coverage of the last 27 Go files):** the embedded bundle missed a chunk (A6), small
  text uploads sniffed as binary (RU12) and `Accept` lists were refused or too loose (RU13–RU15).
- The AUDIT items folded into the section: SSE1 with NW12, T15, T16, T19, F2, AC4, FM81, FM82, L4, CL24.

**Still open from section 7:** FLAG FM101 (FilePond, third party); accepted FM100, NW16, BR13.

**Checks (section notes, `8d0a8350`):** `npm run test:js` 457/457; Chromium e2e 234 passed, 0 failed with the
page-error and CSP-violation guard on; `go build ./...`, `go vet` of the touched packages, and `TZ=UTC go test` of the
48 packages that depend on a package changed since `8d896fd6`, all passing. Each fix's tests were run with the fix
reverted (the failures are in the notes' regression table).

### Section 8 finished (2026-10-03) — Go cleanup, decisions Q16–Q35 and the owner's fixes

Merged into `audit/hardening` at `5900c08e` (section notes `aa08b59d`). Files: `audit-notes/s8-cleanup.md` (findings,
regression verification with each old-code failure, review outcomes, breaking changes, checks) and the reviewer's
`final/review.md` in the pair scratchpad (RV-1 to RV-50 and OWNER-1 to OWNER-4, all OK at the merge). Owner decisions
Q16–Q35; the lead agreed one deviation, Q18 for disabled filters only (hidden filters carry `Broadcast()`), which
goes back to the owner.

**What's in it:**
- **The open list after section 6, closed:** D16 (a tenant scope on one `Get[T]` driver leaked into every other), T20
  (a disabled filter bypassed through the URL), AU8 (framework login throttling, cost-12 hashes, a cap on password
  checks), RU11 and FM56 (server rules for URL and colour inputs), S4 (a busy port fails in production), A5, T13,
  T14, T17, FM46–FM49 (time and date fields: year 0, calendar dates, bounds, offsets with seconds), FM51, FM52,
  FM54, FM61, FM77, FM78 (stable repeater item IDs, checkpoint version 2), FM80, WG10–WG12, NW11 (typed context
  keys), RU4, AC5 (one-query bulk lookups, only through the driver's own lookup), AC7, AC13 (refused buttons hidden).
  D17, FM83, FM84, FM90 and RU10 are documented, as decided.
- **New:** FM103 (S8-3, P2: a form that stays after saving refused its next save when the save added a row), FM102
  (layout attributes dropped), S6 (the SIGTERM race from the pause), and F4 (S8-1, option-limited filters: FLAG).
- **The owner's fixes from `audit/alpha-candidate`**, merged through `63c1156a` and reviewed here: route
  observation (PG14), indexed saves and protected positions (FM104, FM106), tabbed repeater triggers (FM105), with
  the follow-ups 2a9b21b2, b142a386 and 64d11fe1. Also folded: the owner-reported fixes between the sections, FM107
  (Q35), T26 and FM108.

**Still open from section 8:** FLAG F4; INPUT AU11 (the per-identifier limit) and the owner's confirmation of Q18's
hidden filters; WG10's per-render action URLs were not done (the warning and docs are).

**Checks (section notes, merge message):** at the tip, core/form under TZ=UTC and America/Toronto,
`tests/form_workflows` and every touched package pass. After the final merge of hardening (`7efaf784`), `go build`
and `go vet` of `./...` were clean and the touched packages passed under TZ=UTC, one package per lock hold, except
`TestAutoBindArrays` (fixed in b142a386); core/iridium and core/panel pass at 2a9b21b2. Each fix's regression test
fails with only the fix reverted (the notes' regression table).

### Section 9 finished (2026-10-03) — owner-reported fixes after the pause

Merged into `audit/hardening` at `e76df39c` (notes `3be8f8f3`, bundle rebuilt in `82d2552a`; `text_input_templ.go`
regenerated with templ at the merge, keeping FM61's conditional length attributes). Files: `audit-notes/s9-fixes.md`
and the section 7 reviewer's verdicts S9-RV-1 to S9-RV-7, all OK.

- **BR14 (S9-1, P2, owner report):** the first row of a live table refreshed from its empty state lost its Alpine
  components; htmx's morph no longer turns an element into an Alpine component (or back). BR15 documents the rule for
  custom views; BR16 (an element matched by id) stays open as a FLAG.
- **NT16 (S9-2, owner request):** `NotificationPosition`, a boot option for where toasts appear by default.
- **FM109, FM110 (S9-3, S9-5):** the text input wrapper is always `global_input`, and its clear control reads the
  value when a live update adds it.

**Checks:** JS 461/461; Chromium e2e at the branch tip 242 of 244, the two failures being flakes that also fail at
`e7771b3f` (an uncaught rejection during a fast upward infinite scroll, and the seven-tab stream wait); the section's
regression tests fail with only their fix reverted.

### Section 10 finished (2026-10-03) — flaky e2e tests

Merged into `audit/hardening` at `b8a9db71`; the section 7 pair, reviewed as S10-RV-1 to S10-RV-3, all OK. Two e2e
tests failed now and then in the section 9 checks; each hid something real.

- **T27 (P2, predates the audit):** an infinite table with a full window, scrolled fast back to the top, reloaded
  pages 1 and 11 in turn about 60 times a second for as long as the page stayed open.
- **BR17 (P3):** Alpine's cancelled `x-show` transition surfaced as an uncaught rejection.
- **Test fix (`1f9e7b6b`):** the seven-tabs test timed Playwright polling a background tab (7 to 903 ms) instead of
  the reconnect (3 to 13 ms in the page). The tab is brought to the front and the reconnect is timed in the page.

**Checks:** each fix's test fails before it (the flick test 20 of 20, the seven tabs 2 of 20) and passes 20 of 20
after; JS tests pass.

### Section 11 finished (2026-10-03) — date and time fields after section 8

Merged into `audit/hardening` at `8ce6c6b2` and `ddd87526` (notes `e65a0133`). Files: `audit-notes/s11-final.md` and
the section 8 reviewer's verdicts S11-RV-1 to S11-RV-8, all OK. The final checks found
`modal_form.spec.ts:39` failing on every run: a disabled date-only picker showed the date at midnight since FM48. That
rendering was decided (Q20), but asking whether a save rewrote the stored value found that an enabled field did.

- **FM111 (S11-1, P2 data loss, a regression from FM47 and FM48):** untouched date-only and time-only values are
  stored unchanged again, and a crafted value answers 422, never 500.
- **FM112 (S11-5, P3, predates the audit):** the refresh route renders display values like every other route, so a
  save after a refresh keeps the stored time.
- **Test fixes:** S11-2, the helper behind the FM46–FM48 tests dropped the app zone they pinned, so those subtests ran
  in the process's zone; S11-3, the disabled date picker spec expects the date-only rendering and checks the stored
  value through a real save; S11-4, the seven-tabs spec also checks that a hidden tab's stream object is gone.

**Behaviour change:** untouched date-only and time-only values are stored as they were (no migration; to normalise
stored values, set them from the app or migrate the column). No breaking changes.

**Checks:** core/form, core/field/components, core/blocks/bfield and test/integration under TZ=UTC and
TZ=America/Toronto; full Chromium e2e at `b3b58b78` 245 of 246, the one failure a toast's dismiss button "not stable"
during a slow 27-minute run, which passed on rerun (31 of 31). Each fix's test fails with only its fix reverted.

### Section 12 finished (2026-10-03) — uploads after the owner's FilePond fix

Merged into `audit/hardening` at `49fc9d4b` and `ad242384`; the section 7 pair, reviewed as S12-RV-1 to S12-RV-15 (OWNER-5
included), all OK with the follow-ups. Section 12 took in the owner's `a227f6a3` from `audit/alpha-candidate` (FM113), which broke
`upload.spec.ts:399` and, the review found, could clear a stored file after a refused replacement. Its follow-ups
fixed both, and the run fixed five upload bugs that predate it:

- **FM114 (P2):** removing a stored file and saving kept it on a form without live fields.
- **FM115 (P2):** a record whose stored file left storage could never be saved again (400).
- **FM116 (P2):** replacing a single-file field's stored file was refused ("Maximum file count exceeded (1)").
- **FM117 (P3):** after a refused upload was removed, the form could not be saved.
- **FM119 (P2):** a save right after picking or dropping a file went out without it.
- **Open:** FM118 (FLAG), an emptied single-file uploader shows empty until the save keeps its file. Accepted by the
  lead: a replacement removed again before saving keeps the stored file.

**Behaviour changes:** a removal in the uploader clears the field on save (it was kept on forms without live fields);
a record's own reference to a missing file is kept on save and can be removed; a single-file field takes a
replacement. No breaking changes.

**Checks:** each fix's test fails with only that fix reverted (Go, JS and e2e); JS 478/478 or more; `upload.spec.ts`
three times 75/75 and the form specs 101/102 (the one failure `modal_form.spec.ts:39`, fixed on hardening by
S11-3); core/form, core/field/components and core/files pass. The security checks on the count and the removal route
are in the review (S12-RV-11, S12-RV-12).

### Compliance sweep (2026-10-03)

At `audit/hardening` `e68f7a64` (base `962ee879`), before the section 9 merge:

- **Code comments the audit added:** no references to the audit, finding IDs or the prompt (one hit is an app's
  "audit log", a domain term); no emojis; US spellings only in code identifiers (12 lines), none in comments or docs.
- **Commits:** 446 non-merge commits (403 by the audit's agents and lead, 43 by the owner); all 403 carry both
  trailers exactly, and no model name appears outside them.
- **Tree:** probe files only under `audit-notes/pair/_reviewer-probes` (an underscore directory Go never builds), and
  `audit-notes/` is removed from the final branch. The owner's hygiene files (`REBASE_REVIEW.md`,
  `playwright.tmp.config.ts`, `todo.txt`) are left for the owner; the owner's `tests/form_workflows` sits beside
  `test/`.
- **Decisions Q1–Q35** checked against the code by the section 8 reviewer: 33 as recorded, Q3 superseded by Q10 (its
  entry rewritten), Q27 aligned in `e55a9e6a` (AU8: development no longer caps password checks). Q24's "resend the
  current state" is a refresh of the page's live components on reconnect.
- **Fixes:** `e55a9e6a` (Q27), `aa0e1fe3` (Q28 in the `Custom` and `ValidateFn` godoc, RU10), `43e43b17` (a test
  for Q7's disabled option, N6) and `8c2760e5` (the RV-49 wording in `AutoBindArrays`' doc, FM106), reviewed as RV-51
  to RV-55 and merged at `45e9b45a`.


### Proposed test audit (owner: hold for a later, separate audit)

Recorded 2026-09-28 at the owner's request; not part of this run.
1. **Security test matrix:** one table-driven test that walks every route type (page, action, modal form, widget,
   table data, inline edit, upload, SSE, notification action) with refused, hidden and disabled users. Today each fixed
   route has its own "refused user is refused" test, but a new route type could still ship without its check.
2. **Full shared driver suite:** filters, search, sort, scoped updates and deletes for both drivers (section 5 adds
   parity cases for the bugs it fixes), and a GORM run against Postgres (`scripts/test-all.sh` with
   `docker-compose.test.yml`), which hasn't been run in this audit.
3. **CI matrix:** `.github/workflows/ci.yml` (added after the run, off until the repository variable
   `IRIDIUM_CI_ENABLED` is `true`; `IRIDIUM_CI_RUNNER` names the runner). Every pull request to `main` that isn't a
   draft, as the checks a branch rule on `main` should require: build, vet, templ and bundle drift, Go tests under `TZ=UTC`, JS tests and Chromium e2e. Nightly: Toronto, `-race`,
   Firefox and WebKit, and the GORM driver on Postgres as a service. Not run yet: it needs a runner with more than 8 GB
   for the `core/form` test build.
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
| An unset `AppEnv`, or any value but `development`, `dev`, `local` or `test`, runs with production settings: `Secure` session cookies, internal asserts off, HSTS, cached assets. `NewIridiumConfig` no longer sets `AppEnv`, and `IsProduction()` is true for every other value (new `IsDevelopment()`). | Set `AppEnv` to `"development"` for local work (and in tests that rely on development behaviour). A deployment that set `AppEnv` to something like `"staging"` and relied on the relaxed settings must now set `CookieSecure` explicitly; internal asserts stay off outside development whatever `EnableInternalAsserts` says (Q3, superseded by Q10). |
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

**Section 7 (pair run, 2026-09-29 to 2026-10-02; browser side):**

| Change | Migration |
|---|---|
| `fields.ValidationMessages(errors)` takes the field id first: `ValidationMessages(fieldID, errors)` (FM94; the messages' element gets the id the control names in `aria-describedby`) | Pass the field's `GetID()`; only custom field views that render messages themselves call it. |
| `SecurityHeadersMiddleware` sends its Content-Security-Policy only with `config.CSPMode` on (NW13) | An app that mounted it without CSPMode had its Alpine components broken by the policy; nothing to do. An app that wants a policy without CSPMode writes its own middleware. |
| The CSPMode policy has no `'strict-dynamic'`; script-src is `'self'` and the nonce (NW14, Q14) | A registered script that injects a script from another site (a CDN loader) is now refused: self-host it through `asset.JS`, or send your own policy. |
| The sidebar's saved layout moved from the `navLayout` storage key to one key per panel path (L9) | None; each user's saved sidebar position and size reset once. |
| A custom select keeps a stored value that is no longer an option and refuses it on save, like the native select (FM82, Q7) | Forms whose options change under a stored value (dependent selects) now ask the user to pick again instead of clearing it silently. |
| Bulk actions receive `ids` as one JSON array value (AC4) | Handlers read the models Iridium resolves, so nothing changes; a hand-built request with comma-separated ids still works. |
| The Button block renders `type="button"` unless the app sets a type (AC14) | A submit button an app builds from the Button block (for example a form's `SubmitButtonComponent`) no longer submits until it sets its type: `SetAttributes(map[string]any{"type": "submit"})`. |
| The shell renders its own `htmx-config` meta first in the head, and htmx reads only the first one (BR11) | An app's own `htmx-config` meta (through `RootTags` or a head hook) is ignored: set `htmx.config` options from a registered script instead (`asset.JS`). |
| `FormConcrete.FooterActions` is removed (FM99) | It was never rendered; put those actions in the form page's `HeaderActions`. |
| `AllowedMIMETypes`: a file that matches a declared type only through a generic sniffed name (binary data, zip, plain text, XML) needs one of the type's usual extensions (RU15) | Uploads named with their format's extension are unaffected. To take any name, declare the generic type itself (`application/octet-stream`, `application/zip`, `text/plain`). |

**Section 8 (pair run, 2026-09-29 to 2026-10-03; Go cleanup and decisions Q16–Q35, with the owner's fixes from the candidate):**

| Change | Migration |
|---|---|
| `gormdriver.Get[T]()` returns a new driver on every call instead of one shared driver per model (D16). | Configure the driver once (`WithGlobalQuery`, `WithFilter`, ...) and pass that driver to every resource, table and form that should share the configuration; a second `Get[T]()` no longer sees it. |
| A disabled table filter ignores the value a request, a link or a stored table state gives it and applies its default, or no value (T20). | Enable the filter where a link or stored state must set it, or set the value from `OnTableRequest`. |
| `HashPassword` makes bcrypt cost 12 hashes instead of 14 (AU8). Older hashes still verify, but checking one takes longer than an unknown account, which shows by timing that the account exists. | Implement `user.PasswordHashUpdater` on the user model so accounts are rehashed at their next sign-in, and reset dormant accounts' passwords if their existence must not show (docs/authentication.md). |
| Outside development `LoginUser` answers `ErrTooManyAttempts` past its failure limits, and runs at most `GOMAXPROCS` password checks at once (AU8; development has neither, e55a9e6a). | Set `config.LoginThrottle` to change the limits or `Disabled` to turn them off; behind a reverse proxy set `config.TrustedProxies`, or every client shares the proxy's address. Handle `ErrTooManyAttempts` on the login page. |
| `core/page/example`: `IPRateLimiter`, `IPRateLimiterConfig`, `DefaultConfig`, `NewIPRateLimiter`, `NewDefaultIPRateLimiter`, `Begin` and `BasicIPRateLimiter` removed; `UserLoginPage` no longer adds a middleware (AU8: one limiter). | Configure `config.LoginThrottle` (limits) and `config.TrustedProxies` (was `IPRateLimiterConfig.TrustedProxies`); a login form built on the example calls `LoginUser` and shows `errors.too_many_attempts` for `ErrTooManyAttempts`. |
| A url-type text input (`URL()`, or `Type`/`TypeFn` set to url) refuses anything but an absolute http or https URL with a host (RU11). | To allow other schemes, add `rules.URL("ftp", ...)` through `Rules` with `NoImplicitRules`. |
| Outside development, `Serve` fails when the configured port is in use instead of moving to the next free one (S4). | Free the port, or set `AppEnv` to a development value for local work where the fallback is wanted. |
| `PerPageFn` and `PaginationStyleFn` take `func(*ctxDriver.Column)`; `ColumnResolvable.CellAttributesFn` takes `func(*ctxDriver.TableCell[T])` (T13, T14). | Change the callback's parameter type (the old ones never worked). |
| Iridium's own assets are served with `Cache-Control: no-cache` and an ETag (A5). | None. |
| A colour field refuses a value that isn't `#` and six hexadecimal digits (FM56). | For another format (an input given `alpha` or `colorspace`), use `NoImplicitRules` and your own rule. |
| Every layout's `Attributes` takes `templ.Attributes` and `AttributesFn` a callback returning it (FM102). | A map literal still compiles; declare a callback's result as `templ.Attributes` (the old types never worked). |
| `Panel.Widgets` is removed (WG12). | List the widget in a page's `HeaderWidgets` or `FooterWidgets`; for a widget a page's content renders itself, call `widget.Register` from the page's `CustomRoutes`. |
| Stats, table and form widgets show a non-empty `Label` as a heading (WG11). | Clear `Label` where a table or form already shows its own title. |
| `shortcuts.Shortcut.ToJavaScript` is removed (AC7). | Bind a shortcut with the `x-shortcut` directive (`blocks.ShortcutAttrs`), as buttons do. |
| A button whose action's `Can` refuses the request is hidden where the contexts match, and `Can` runs on every render of the button (AC13). | A `Can` that needs only the route (the posted form) should tolerate being called with the button's context, or move that check into the callback; a bulk action's button is unchanged. |
| Time-only values are stored on 0000-01-01 in the field's location instead of 0001-01-01 (FM47). | Code comparing a stored time-only value's clock, or a `MinDate`/`MaxDate` written on year 1, works unchanged (bounds are compared as clocks); a report formatting the date part of a time-only column sees year 0. |
| A date-only field (no `ShowTime`) stores the picked date at midnight UTC and shows a stored value as its calendar date whatever the zones, instead of converting between the app's and the field's zones (FM48). | Format or compare date-only values in UTC (their year, month and day in UTC); give a field that holds an instant `ShowTime`. |
| A text input has no default maximum length (FM61); `constants.TextMaxLength` is 0. | Set `MaxLength(n)` where a limit is wanted. |
| `validation.file_size_max` and `validation.directory_size_max` take a size string (RU4). | An app catalogue overriding them must use `%s`; the new `ui.size.*` and `ui.number.decimal_separator` keys are translated in the nine built-in locales. |
| `driver.IFindByIDs` has a second method, `LookupDriver() IDriver[T]` (AC5, RV-26). | A driver implementing `FindByIDs` itself returns itself from `LookupDriver`; a driver embedding a built-in driver and overriding `FindByID` is asked row by row unless it implements both. |
| The form state's checkpoint payload is version 2 (FM78); version 1 is still read. `formstate.NewRecordItemID` is deprecated. | Nothing for apps; during a rolling deploy a form opened on a newer instance asks to be reloaded on an older one. Code minting record item IDs uses `NewItemID` and `State.SetItemOrigin`. |
| The request-context keys in `ctxkeys` (`Panel`, `PanelPath`, `User`, `Locale`, `CSRF`, `NonceKey`, `FEIDOverride`, `FEIDResolved`) are `ctxkeys.Key`, not `string` (NW11). | Pass them to `context.WithValue`/`ctx.Value` as they are; a value stored under the plain text (e.g. "ir-user") no longer reaches Iridium; where a string is needed use `string(key)`; the CSRF session and cookie name is `ctxkeys.CSRFSession`. |
| `form.AutoBindArrays` and form saves keep sparse indices at their positions instead of compacting them: `x[0]` and `x[2]` give `[val0, "", val2]`, and a position without a control keeps the record's value (FM106, the owner's 48bbe7c6). | An app relying on compaction compacts the slice itself. |

**After the pause (owner fixes, 2026-09-30):**

| Change | Migration |
|---|---|
| A model from `FillModel` shows as it is on a create form too: its zero values are values, no longer "not filled in" (Q35) | A create form that relied on a zero from `FillModel` giving way to the field's `DefaultValue` or placeholder: leave that field empty in the model (a nil pointer such as `*int`, or an empty string), or put the default in the returned model. |

**Section 9 (owner-reported fixes after the pause, 2026-10-03):**

| Change | Migration |
|---|---|
| An element that gains or loses `x-data` between renders is replaced by htmx's morph instead of morphed (BR14). | None for Iridium's views. A custom view that adds or removes `x-data` around an input loses that input's focus and typed text on a live update: keep `x-data` on both renders (docs/assets.md, BR15). |
| `notification.New()` no longer fills `PositionStr` (it was `"top-right"`); a toast without a position takes the app's default when it is sent (NT16). | Read `GetPosition()` for the position a toast will use. |
| Toasts the browser makes (request errors, network errors, copied values, connection toasts) appear at the app's default, top-right unless set, instead of top-centre (connection toasts: top) (NT16). | None; set `NotificationPosition` to move them. |
| A toast without a position moves the stack to the default; before, the stack stayed where the last positioned toast put it (NT16). | Give the toast a position to keep the stack elsewhere. |
| `notification.NotificationPosition` is an alias of `enum.NotificationPosition` (NT16). | None; only `%T` prints the new name. |


**Docs rewrite fixes (`fix/docs-issues`, 2026-10-12):**

| Change | Migration |
|---|---|
| Policies are called explicitly instead of by method name: `policy.Policy` is an interface (`Authorize(ctx, ability, args...) (auth.Response, bool)`), `CallPolicyMethod` is now `Check`, and `ValidatePolicyMethods` and `PolicyMethodNameGuard` are removed (AU13). | Build each policy with `policy.For[Model]()` and name its abilities: `policy.RegisterTypedPolicy[Order](policy.For[Order]().Ability("view", p.View).Ability("delete", p.Delete))`. Each check takes `(context.CustomContext, *Order)` and returns `bool`; use `AbilityResponse` for an `auth.Response` or for arguments after the model. A `Before` or `After` method becomes `BeforeFn(p.Before)` or `AfterFn(p.After)`. |
| Select and radio `MultipleFn` return the `[]string`-typed field, as `Multiple()` does (FM123). | Typed callbacks set after `MultipleFn` (`AfterStateUpdated`, `DefaultValue`, `DefaultValueFn`) take `[]string`; a single-select render holds one element. Set typed callbacks after `MultipleFn`. |
| Fields on the positions of a slice (`Tags[0]`, `Tags[1]`, ...) save one element per declared position, empty when the field has no value; `form.AutoBindArrays` sizes each slice to its highest declared index (FM135). | Nothing for most apps: switches left off now save `false` instead of shortening the slice. An app that relied on trailing unchanged positions being left out trims the slice itself. |
| `Set`, `SetArr` and the generated `Set[T]` return an error, and change nothing, for a value the target field can't hold (not its value type, refused by its model field, or unreadable by a time field); `Set[T]` writes a typed value in the target's format, a time in the target's zone (FM136). | Handle `Set`'s error where it was ignored. A value that was stored and failed later (on the next render or save) now fails at the `Set`: write it in the target's type. Regenerate `*_iridium.go` for the new `Set[T]`. |
| `resource.BaseResource` has no `Driver`, `DriverFn`, `GetDriver`, `GetTable` or `GetForm`, and `resource.IResource` asks for `GetSubPages` instead of `GetTable`, `GetForm` and `GetDriver`; none of them was read (PG18). | Delete `.Driver(...)` and `.DriverFn(...)` from resources (the `make:resource` template wrote one). A resource `DriverFn` that scoped rows scoped nothing: give that `DriverFn` to each table and form of the model (AGENTS.md shows one function for both). |
| A time-only value (`ShowTime().HideCalendar()`) is a clock on 0000-01-01 in UTC, in the model and in typed callbacks, instead of in the field's or the app's zone (FM143). | Read a time-only value's clock (`t.Clock()`), not its zone; code that compared one with a time built in a zone builds the other in UTC (`time.Date(0, 1, 1, h, m, 0, 0, time.UTC)`). Stored values load as their clock either way. |
| `column.ColumnConcrete` has no `WidthStr` or `GetWidth`, and `IColumnConcrete` no `GetWidth`; `NewColumn` is not sortable by default (T34). | Drop reads of `GetWidth`/`WidthStr` (no view used them). Set `SortableBool` on a column built with `NewColumn` that should sort. |
| The sidebar and page tabs follow registration order by default: an element without `NavigationOrder`/`PageTabOrder` is at `IPanel.DefaultOrder` (1000) instead of a hash of its name, and entries of the same order keep registration order instead of sorting by name (PG19). | List `PanelItems`, `Pages` and `SubPages` in the order they should appear, or set orders. An order of 1000 to 1999 set to sit among the hashed defaults now sorts after every entry without an order; equal explicit orders follow registration rather than the name. |
| A range time filter posts its two dates as two values, so a custom `WithFilter` query gets them in `filter.Values` (F10). | Read the dates with `filter.Range()`, which also splits a value from an older link that joins them with " to "; don't split `filter.Get()` yourself. |
| `TableDefinition.DefaultFilters()` returns `map[string]any` (a multiple filter's defaults as a list) instead of `map[string]string` (F9). | Read a single filter's default as `value.(string)` and a multiple filter's as `value.([]string)`. |
| A tab filter renders in the shared field wrapper, and the view interface `filters.IViewTabFilter` asks for the field wrapper's methods, `GetShownLabel` and `GetAttributes` (F14). | Nothing for most apps. A custom tab filter view implements the new methods (the built-in `TabFilterConcrete` has them). |
| `FileUploadResolvable.FilePondDriver` is nil unless a driver is given; `GetFilePondDriver()` builds the default uploader from the configured storage paths when the field is used (FM133). | Call `GetFilePondDriver()` instead of reading the field. |
| `bfield.ITextAreaBlock` asks for `IsSpellCheckSet()`, and a textarea set not to check spelling renders `spellcheck="false"` (FM137). | A custom text area block implements `IsSpellCheckSet` (embed `bfield.TextAreaBlock`). |
| Tab containers render plain, container-scoped ids (`<tree path>-tab-<tab>`, `<tree path>-panel-<tab>`) instead of `tabpanel-"<tab>"`, and show their `Label` above the tab strip (FM141, FM142). | Select tab panels by `[role=tabpanel]` or the new ids; `data-tab-id` is unchanged. |
| `config.Config`'s package default has `EnableInternalAsserts` false, so an assert before `NewIridiumApp` sets the app's configuration logs instead of panicking (AU15). | Tests that expect an assert's panic set `config.Config.EnableInternalAsserts = true` themselves. |
| A logger installed with `logger.SetLogger` gets only the levels `SetLevel` allows (the app's `InternalLogLevel`; error only before the app sets it), and level names are read in any case with `warning` for warn (L10). | A logger that did its own filtering can keep it; one that relied on getting every level sets `logger.SetLevel(logger.LevelDebug)`. Tests capturing warnings set the level they need (`logger.GetLevel` restores it). |
| The application translator's `Locale` is the default locale (`i18n.DefaultLocale`), and `FallbackLocal` is only for missing keys, kept by `SetDefaultLocale`; with the built-in translator a missing key falls back to English (I4). | Nothing for most apps. An app that read `DefaultLocale()` as the fallback reads `GlobalTranslator.FallbackLocal`. |
| The `ContentTop` and `ContentBottom` hooks render in the panel page view, around each page, instead of in the shell's `#content` (BR19). | A custom `PanelPage` view renders the hooks itself (see `view/root/page/panel_page.templ`); a custom shell no longer needs to. |
| Every widget's slug starts with "/", so chart and stats widgets sit beneath their page's route, and a chart's DOM id is `chart-<slug with each run of other characters as _>` (WG17). | Update selectors or routes that used a chart's or stats widget's glued slug (`/reportssales`, `#chart-/reportssales`). |
| A toast with `TimeoutMs(0)` (or less) stays until it is dismissed instead of closing after 5 seconds, and a toast that must be dismissed is always dismissable (NT19). | Give a toast that should close a positive `TimeoutMs`. |
| A standalone `TablePage` renders its table in the base page document (as a standalone `FormPage` does) instead of returning the bare table (PG21). | Code that embedded `TablePage.GetComponent` as a fragment renders the table with `TableResolvable.ResolveRaw`, or sets `View` to return the table alone. |
| A standalone page's default view wraps its content in `root.StandaloneShell`: the panel's notification stream and a `#content` with the panel content area's padding. `ctx.HXRedirect` from a standalone page (a panel's `StandalonePages`, or `RegisterExternalPages`) loads the URL as a full page instead of swapping `#content` (PG29). | Nothing for most apps: toasts, `ctx.Reload` and the reload after a save now work on standalone pages. A custom standalone `View` that added its own `global_sse` wrapper can render `root.StandaloneShell` instead; one that relied on `HXRedirect` swapping its own `#content` now gets a full page load. |
| A `class` in `Attributes(...)` joins the element's own classes instead of being ignored, on fields, buttons, menu items, layouts, columns, tab filters and panel pages; an `x-data` in the `Attributes` of a table, card, repeater, tab container or tab, tab buttons or wizard is dropped and asserts (BR26). | Check the look of elements whose `Attributes` set a `class`: it now applies. Move an `x-data` set through those components' `Attributes` onto an element inside or around them. |
| `ColorResolvable` no longer has `Alpha`, `AlphaNumeric`, `AlphaDash`, `Ascii`, `IPAddress`, `IPAddressWithPort`, `JSON`, `Lowercase`, `Uppercase`, `ExactLength` or `LengthBetween` (or their `Fn` forms): on a colour, always #rrggbb in lower case, each always failed or always passed (FM152). | Delete those calls on colour fields: each refused every colour or accepted every one. Use `Regex` or `In` to restrict colours. |
| An action's `Attributes` win over the attributes Iridium sets to run it (`hx-post`, `hx-swap`, `hx-vals`, `hx-target`, a link's `href` and `target`), plain or bound through Alpine (`:hx-post`), instead of losing to them (AC18). | Drop from an action's `Attributes` any such attribute that was there without effect. On a row action an `hx-vals` of yours replaces the row index it posts, so `request.RowIndex` reads 0. |
| `panel.NavSideFullyCollapsible` is removed: it never had an effect, the sidebar showing it as `NavLeft` (PG30). | Use `panel.NavLeft`. |
| `Breadcrumbs`, `BreadcrumbsFn` and `HasBreadcrumbsBool` are removed from the panel pages (`CustomPanelPage`, `PanelTablePage`, `PanelFormPage`, `PanelFormRecordPage`); they never rendered anything (PG31). | Delete the calls. |
| The view names nothing renders are removed from `bootstrap/views` (`PagePanelBase`, `PagePanelForm`, `PagePanelTable`, `Dashboard`, `FormViewExternal`, `NavSideBarFooter`, `NavTopBarFooter`, `TableHeaderAction`, `TableRowAction`, `TableBulkAction`, `TableSwitchFilter`, `TableInputFilter`, `TableSelectFilter`, `TableDateFilter`, `ActionView`, `LayoutMenu`, `TextFieldSet`, `DatabaseNotificationTrigger`), with `MenuResolvable.ResolveToComponent` and the `navigation.NavSideBarFooter`/`NavTopBarFooter` components (BR33). | Delete overrides or registrations of these names; they never had an effect. |
| The resolver names `FormPageResolver`, `TablePageResolver`, `FormPageResolverNew`, `FormLifecycleResolverLive` and `FormLifecycleResolverAction` are removed (BR33). | Use `FormPanelPageResolver`, `FormResolverLive` and `FormResolverAction`, which are the same names; nothing was registered under the other two. |
| The layouts' `ColumnsFixed`/`ColumnsFixedFn` and the chart widget concrete's `Options`, `SetOptions` and `GetChartJSOptions` are removed (BR33). | Use `ColumnSpanFixed`/`ColumnSpanFixedFn`; drop the chart options, which nothing read. |
| The translations of validation rules Iridium doesn't have are removed: `validation.accepted_if`, `validation.accepted_unless`, `validation.accepted_with`, `validation.confirmed`, `validation.declined_if`, `validation.declined_unless`, `validation.filled`, `validation.required_if`, `validation.required_unless`, `validation.required_with`, `validation.uuid`, `validation.mac_address`, `validation.phone`, `validation.timezone`, `validation.unique` (RU18). | A custom rule that used one of these keys returns its own message, or the app adds the key to the catalog of a translator it sets with `i18n.SetTranslator`. |
| A custom field whose component sends nothing under its name keeps its stored value instead of failing the submit; `ClearWhenOmitted()` empties it instead (FM153). | Give a custom checkbox or radio group that must be able to clear `ClearWhenOmitted()`, or render a hidden input with the field's name and the value `false` before the checkbox. |
| `attributes.LiveFieldAttributes` takes a fourth argument, `onBlur`, for `LiveOnBlur` fields (FM154). | Pass `false` for the trigger it had. |
| A wizard step renders its fields in a grid (`[data-grid]`, one `[data-grid-item]` per field), as a tab does, so a step's `SchemaColumns` and its fields' `ColumnSpan` take effect (FM156). | Check wizard steps that set columns or spans; CSS that targeted a step section's direct children targets `[data-grid-item]`. |
| An empty colour field shows no colour and posts nothing instead of showing black or its default; its input has a name only while it holds a colour, and `bfield.BrowserColour` takes the value alone and returns "" for no colour (FM157). | Pass `BrowserColour` the value alone; a script that found the colour input by its name finds an empty field's input by its id or `data-name`. |


**Owner requests (`feat/denied-navigation`, 2026-10-21):**

| Change | Migration |
|---|---|
| A page whose `CanAccess` refuses the user leaves their sidebar and page tabs instead of showing greyed out, and so does what is beneath it (PG32). | Call `ShowDeniedNavigation()` on the panel to keep the greyed-out entries, or on the pages that should keep them. |

**Compile-time work (`perf/lazy-table-views`, 2026-10-22):**

| Change | Migration |
|---|---|
| `batch.RegisterUserType` no longer registers a model's table views: the table views are not generic and register once with the default views (PG35, T45). `table.TableInstance`, `table.TableRowInstance` and `widget/table.TableWidgetInstance` lost their type parameter: a table instance holds its columns as `column.IColumnHeader` and filters as `filter.ITableFilterView`, a row its model as `any` and its cells as `column.IColumnCell`. Each column view takes its kind's cell (`components.TextCell`, `IconCell`, `BadgeCell`, `ImageCell`, `SelectCell`, `CustomCell`), the tab filter view a `filter.ITabFilterView`; a column instance and a tab filter keep a view of their own type that renders it, so an override for one model's `*components.TextColumnInstance[Model]` or `*filter.TabFilterConcrete[Model]` still applies (T46). | Regenerate `*_iridium.go` (`go generate ./...`). Drop the type argument where code names `TableInstance[T]`, `TableRowInstance[T]` or `TableWidgetInstance[T]`, and assert a row's `Model` to the model type. A custom table, row or table widget view registers for the non-generic payload and applies to every model's table. |
| The form lifecycle is not generic (FM163): `form.FormNode` and `form.FormRoot` lost their type parameter (a node holds a `*field.AnyFormField`; `NewRootNode()`, `NewFormTree` returns `*FormRoot`), `FormLifecycleManager[T]` embeds the non-generic lifecycle and its `FormHooks` holds untyped hooks, `FormDefinitionConcrete[T]` embeds `FormDefinitionSettings`, `FormResolvable[T]` embeds `FormResolvableBase`, and `ctxForm.FormSubmit` embeds `ctxForm.SubmitState`. | None for apps that build forms with the builders. Code that walked the form tree drops the type argument and reaches a node's typed field with `ResolvableField.Typed()`; a composite literal of `FormDefinitionConcrete` or `FormResolvable` names the embedded struct. |
| `IFormFieldResolvable[T]` is `FieldNode()`, `Resolve` and `Copy` (FM164). Field builders no longer have `GetID`, `GetName`, `GetDataPath`, `GetTreePath`, `GetDefaultValue`, `SetDataPath`, `SetTreePath`, `SetParentLayout`, `SetFormRoute`, `SetModelDriver`, `Disable`, `CanRunLiveCallback`, `GetFieldRelationship`, `GetActionable`, `GetSlug`/`SetSlug` (the action route is the named field `ActionRouting`, no longer embedded) or the hook getters (`GetFormatStateUsing`, `GetMutateStateBeforeValidate`, `GetMutateStateBeforeFill`, `GetAfterStateUpdated`). `IFieldResolvable`, `IFormFieldHooksResolvable`, `ICopiableField`, `IFormFieldRepeaterResolvable`, `IDataShapingLayout` and `BaseFieldLayoutResolvable` are removed, as are `BaseFieldResolvable.ParentLayout`, `BaseFormFieldResolvable.ModelDriver` (never read) and `BaseFormFieldLayoutResolvable.FieldRelationships`. | `f.FieldNode().Name` for `GetName()`, `.IDStr` for `GetID()`, `.DataPath()`, `.TreePath()`, `.FormIdentifier()`, `.Relationships()`, `.Actionable()`, `.SetFormRoute(fn)`, `.SetParent(n)`; `field.Disable(f)` (or the `Disabled()` builder); the hooks are the fields `FormatStateUsingFn`, `MutateStateBeforeValidateFn`, `MutateStateBeforeFillFn`, `AfterStateUpdatedFn`; a field's route is `f.ActionRouting.SlugStr`; a repeater is `FieldNode().IsDataShaping()`. Drop `SetModelDriver` calls. A field type of your own that defines one of the methods Iridium no longer calls (`GetAfterStateUpdated`, `GetFormatStateUsing`, `GetMutateStateBeforeFill`, `GetMutateStateBeforeValidate`, `CanRunLiveCallback`, `Disable`, `GetDataPath`, `GetTreePath`, `GetFieldRelationship`, `SetFormRoute`, `SetParentLayout`, `SetModelDriver`, or the layout marker `IsDataShapingLayout`) is no longer asked: the form reads the field's options and node, so set what it did with the builders, and mark a data-shaping layout with `FieldNode().SetDataShaping()`. |
| `panel.PanelPageResolvable` and `panel.NewPanelPage` lost their model type parameter, and `PanelPageResolvable.HeaderActionsArr` holds `actions.IHeaderAction` (PG36). | Drop the second type argument (`PanelPageResolvable[*ctxPanel.PanelPage]`). Set header actions with a page's `HeaderActions` builder. |

**Security audit (2026-11-09):**

| Change | Migration |
|---|---|
| The conditions a GORM driver's `WithGlobalQuery`, `WithFilter` or `WithSort` callback adds are one parenthesised group, so an `Or` in one no longer combines with conditions added outside it (D22). | None, unless a callback meant its `Or` to reach past its own conditions; write the whole condition in one callback. |
| A scoped GORM `Upsert` refuses a model whose primary key has more than one field, a composite key including `ID` too (D23). | Use `Create` and `Update`, or an unscoped driver, for composite-key models. |
| A remote-search select in a form searches through the form's search route (POST `.../form/search?field=<path>`, with the form's checkpoint); the select's own route no longer answers it (FM169). | None for the built-in view. A custom select view or script posts to the new URL and includes the enclosing form. |
| Calling a table's `RowActions`, `BulkActions`, `HeaderActions` or `GroupedActions`, a panel's `HeaderActions` or `UserMenu`, a menu's `Actions` or a page's `HeaderActions` again drops the routes of the actions it replaces (T57, AC19). | Pass every action that should stay to the last call. |
| `RequireUserAccount` lets through only routes registered as `/login` or under it, judged by the matched route (AU21). | None, unless a protected page relied on the old path match. |
| A row click URL with a scheme other than http, https, mailto, tel, ftp or ftps leaves the row unclickable (T58). | Use a relative or http(s) URL. |
| Stored files are sent with `Cache-Control: private, no-store` unless the response already has a directive (NW19). | Set `Cache-Control` before `Load` for files meant to be cached. |
| Control characters, line separators and bidirectional controls in upload file names become `_` (NW20). | None. |
| `npm run build:css` runs the locked Tailwind CLI and refuses to download one (A7). | Run `npm ci` before rebuilding the assets. |
| A form, upload, select search or row action whose request body is longer than `MaxMultiPartFormSizeBytes` (32MB by default) is refused with 413, and so is a URL-encoded body over 10MB (NW21). | Raise `MaxMultiPartFormSizeBytes` for larger uploads; a file upload's `MaxSizeBytes` cannot exceed it. |
| A page's `SubPages` and `NestedPages` get the panel tier their own `SkipAuth`/`SkipPanel` ask for instead of their parent's: a child of a `SkipAuth` page is behind the login unless it calls `SkipAuth` too, and a `SkipAuth` child of a private page is public unless the parent's `CanAccess` refuses the request (PG39). | Call `SkipAuth()` on each child of a public page that must stay public; remove it from a child that must stay behind the login. |
| A select or tab filter value outside the options the filter offers for the request, or a disabled option, no longer filters the table's listing; it is dropped as if the filter weren't set. A filter without options takes any value (F4). | Offer every value the filter can take, or give the filter a `WithFilter` query that reads the value itself. |
| A repeater row field that is locked when the form is saved (disabled, read-only, hidden) keeps its stored value instead of the value the draft took while it was editable (FM173). | Mark a read-only row field `Dehydrated()` if the server computes its value and the save must keep it. |
| A `Dehydrated` read-only field runs its rules on save, the options rule included; a failing rule fails validation (FM174). | None, unless a Dehydrated field's value can fail its own rules: fix the rule or the value. |
| A save checks `StorageMaxDirSize` again with every upload it stores, and stops with the size message when the directory would pass the limit (FM175). | None; raise the limit if saves are refused. |
| A repeater or key-value maximum of 0 (`MaxCount(0)`, `FixedCount(0)` or a callback returning 0) allows no rows; it meant no limit for adds. `repeater.NoMaxCount` sets no limit (FM171). | Replace a maximum of 0 meant as "no limit" with `repeater.NoMaxCount`. |
| A form checkpoint is bound to the values of the form route's parameters, so a draft opened under one parent record doesn't open under another (FM172). | None; forms open during the upgrade ask for a reload once. |
| A scoped GORM `Create` or `Upsert` (a driver with `WithGlobalQuery`) leaves the model's associations out (D25). | Save related rows through their own scoped driver, or call `WithAssociations()` on a driver whose scope covers them. |
| `LoginUser` clears the browser's saved table search and filters, as signing out does (BR40). | None. |
| A confirmation message that starts with `js:` or `javascript:` is replaced by the default message (BR39). | None. |
| Chart categories and series names are escaped in the legend and tooltips (BR38). | None, unless a chart label was meant as HTML: it now shows as text. |
| Navigation-group and page-tab links send htmx the URL their `href` uses, through `templ.URL`, so a script URL becomes `about:invalid` (BR41). | None. |
| An element htmx would keep by its id across a morph, when it gains or loses `x-data`, is replaced by the new element instead, and its Alpine state starts afresh (BR16). | None. |
| A notification action's `Hidden`/`HiddenFn`/`Disabled`/`DisabledFn` refuse its invoke route with 403, as they refuse every other action's routes (NT22). | None, unless something posted to a hidden or disabled notification action on purpose: guard it with `Can` instead. |
| A toast action sent to an anonymous browser is bound to a digest of its session; one sent before the upgrade answers 404 afterwards (NT23). | None; send the notification again if it matters. |
| An open SSE stream is checked against the panel's middleware every minute (`sse.RecheckInterval`); once its session has expired, its user is gone or the middleware refuses it, the page reconnects (NW22). | None. Middleware with side effects (counting requests, logging) also runs for these checks. |
| `sse.Broker.Send` is removed: it broadcast to every panel's users (NW24). | `Broadcast` (or `ForPanel(path).Broadcast`) for what every user may see, `SendToUser(id, ...)` for one user. |
| `LogoutUser` expires the browser's anonymous ID, as `LoginUser` does (AU22). | None. |
| A view form (`Operation("view")`) refuses submits and live updates with 400, as a disabled form does (FM176). | None, unless something posted to a view form on purpose: use an edit form or an action. |
| A duplicated repeater row copies only the fields the user may change and read-only `Dehydrated` ones; hidden, disabled and other read-only fields start from their defaults, as in an added row (FM178). | None, unless a duplicate relied on copying such a field: make it `Dehydrated` if the server computes it from the row, or set it in the form's `Action`. |
| `go.mod` requires Go 1.27.2, whose HTTP/2 server fixes four advisories in 1.27.0 and 1.27.1 (DEP3). | Build with Go 1.27.2 or later. `go get` raises the app's `go` line; with `GOTOOLCHAIN=local`, update an older toolchain first. |
| A save runs an upload field's `FileRules` again: per-file ones on each new upload it brings in, the others (counts, total size) on every file the saved value references (FM179, FM180). | Check the `FileRules` on existing upload fields; a record whose files break a count or size rule fails validation on that field until files are removed. |
| `LocalFileUploader.MoveProcessed` and `MoveProcessedForOwner` return `files.ErrAlreadyStored` for a file already in storage (FM181). | Treat `errors.Is(err, files.ErrAlreadyStored)` as done; a custom `FilePondDriver` should return it too. |
| Two fields with one name side by side panic with the duplicate data paths message; the second used to replace the first (FM185). | Rename or remove one of the fields. |
| An upload field's `Multiple()` and `MultipleFn` return the `[]string`-typed field (FM186). | Typed callbacks on a multiple upload take `[]string`; set them after `Multiple`. |
| `ctxForm.Erased` has no `Save` or `HasDriver` hooks (FM188). | Call `Save` on the typed `ctxForm.FormSubmit`. |
| `TablePage.CanAccess` takes a `*ctxPanel.PanelPage` (PG40). | Change the callback's parameter type; the context's methods are on it. |
| `panel.Path("")` and `Path("/")` panic (PG41). | Give the panel a path of its own. |
| `iridium.Version()` and the start-up banner give the Iridium version Go recorded in the build, or `(devel)` (S9). | None, unless something parsed `Version()`. |
| SSE streams past `sse.MaxStreams` (10000) or `sse.MaxStreamsPerClient` (32) get 503; an anonymous stream is renewed every `sse.AnonymousStreamLifetime` (30 minutes) (NW25). | Raise the limits at boot if needed; set `AnonymousStreamLifetime` to 0 to keep anonymous streams open. |
| The module path is `github.com/goiridium/iridium`; it was `github.com/iridiumgo/iridium`, an organization name nobody holds (DEP4). | Drop the old requirement, rewrite the imports and `go:generate` lines, and `go get github.com/goiridium/iridium@latest`: v0.1.0-alpha.25 or later, since earlier tags declare the old path. AUDIT_MIGRATION.md has the commands. |

---

## Decisions

Recorded 2026-09-24. The owner delegated Q1 and Q2 ("do what you think is best"); Q3 was an application setting,
superseded by Q10.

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
  middleware on the action's routes; keep it consistent with Q4. An action is refused when it is disabled, hidden or
  unauthorized. To be implemented with the action `Can` fix in the next section.
- **Q6 (SC-10) — no default upload storage directory limit.** Owner, 2026-09-28: apps opt in with `StorageMaxDirSize`.
- **Q7 (RV-48) — a stored select value that is no longer an enabled option fails validation** until the user changes
  it. Owner, 2026-09-28.
- **Q8 (FST-11) — a create form that stays after saving shows a fresh create draft.** Owner, 2026-09-28.
- **Q9 (S1-4) — stored repeater row keys are pinned** (read-only on rows from the record). Owner, 2026-09-28.
- **Q10 (sec5 SC-6) — secure by default:** only an explicit development `AppEnv` (`development`, `dev`, `local`,
  `test`) relaxes the safety defaults; unset means production settings, with a startup warning in development. Owner,
  2026-09-28; to be implemented in section 5.
- **Q11 (session revocation) — keep stateless cookie sessions and document them.** Owner, 2026-09-28: Iridium needs no
  files or services to run; a revocation store may be revisited later.
- **Q12 (sec2 SC-8) — nothing is auto-mounted on panels.** Owner, 2026-09-29: the scaffold includes the security
  middleware instead (recovery, `SecurityHeaders`, CSRF, and a commented auth block). The scaffold got a quick update in
  section 6; a full rework is the owner's planned follow-up.
- **Q13 (browser A1) — `CSPMode` without `SecurityHeadersMiddleware`: leave the behaviour, document it.** Owner,
  2026-09-29: apps learn from the docs to mount the middleware; no auto-mount and no startup refusal.
- **Q14 (browser A3) — drop `'strict-dynamic'` from the CSP's `script-src`.** Owner, 2026-09-29.
- **Q15 (browser E1) — close a hidden tab's SSE stream and reconnect immediately when it is visible again.** Owner,
  2026-09-29 (so many tabs over HTTP/1.1 don't exhaust the browser's connection limit).
- **Q16–Q34 (the open list after sections 1–6).** Owner, 2026-09-29. Every other `FLAG` in [Still to
  fix](#still-to-fix-consolidated) is to be fixed as sketched, including the docs lines FM83 and FM84.

  | Q | ID | Decision |
  |---|---|---|
  | Q16 | D16 | `gormdriver.Get[T]` returns a fresh driver on the global database on every call. |
  | Q17 | D17 | Skip for the alpha: filters keep exact matching. Filter match modes are recorded as later work. |
  | Q18 | T20 | Disabled filters ignore request values and apply their default. Hidden filters keep taking them: a hidden filter is how a field's `Broadcast()` drives a table (the e2e infinite list relies on it), so it is documented as not access control. |
  | Q19 | FM47 | Time-only values are stored with year 0. |
  | Q20 | FM48 | Date-only fields use calendar-date semantics, with no zone conversion. |
  | Q21 | FM61 | Text inputs have no default maximum length. |
  | Q22 | FM90 | Keep: a locked row field with a legacy value that breaks a newer rule still blocks the save; the app fixes its data. Documented. |
  | Q23 | S4 | A busy port fails with a clear error; the port+1…+9 fallback stays for development only. |
  | Q24 | SSE1 | Coalesce live events per client by type, and resend the current state on reconnect. |
  | Q25 | WG11 | The default stats, table and form widget views show `Label` as a heading when it is set. |
  | Q26 | WG12 | Remove `Panel.Widgets`. |
  | Q27 | AU8 | Login throttling in the framework: an in-memory failure limiter, a cap on concurrent password checks, and bcrypt cost 12 for new hashes. No throttling in development. |
  | Q28 | RU10 | Keep: a rule's error text is user-facing. Documented (wrap internal failures). |
  | Q29 | RU11 | `Input.URL()` attaches a `rules.URL` rule that allows http and https by default. |
  | Q30 | AC13 | Hide a refused action's button where the contexts match; bulk actions keep it, documented. |
  | Q31 | H | Not now: apps that want a strict `style-src` can adjust the middleware. |
  | Q32 | NW11 | Typed request-context keys now, before the public release. |
  | Q33 | AC7 | Remove `shortcuts.ToJavaScript`; warn on unknown modifiers. |
  | Q34 | T13, T14 | Fix the `PerPageFn`, `PaginationStyleFn` and `CellAttributesFn` callback types. |
- **Q35 — a model from `FillModel` shows as it is.** Owner, 2026-09-30, after a settings page (a panel form page with
  `FillModel` and no record route, so a create form) stored `Mode = 0` and its select showed no option. Only a create
  form without `FillModel` skips zero values (its model is the zero struct). A field that should start empty is empty
  in the model: a nil pointer such as `*int`. The operation no longer changes how the model's values are read.
- **Q3 — internal asserts in production: superseded by Q10.** Phase 1 recorded that an app with any `AppEnv` other
  than `"production"` kept `EnableInternalAsserts` on, so every remaining `logger.Assert` panicked, and recommended
  turning it off for production. Since Q10 (section 5), `SetIridiumConfig` turns internal asserts off for every
  `AppEnv` that isn't a development value (`development`, `dev`, `local`, `test`), an unset one included, and an
  app can't keep them on outside development (config `TestAppEnvGetsProductionSettingsUnlessItIsADevelopmentValue`).
  Cookies are `Secure` outside development too (AU7), so local work over plain HTTP sets a development `AppEnv`.
- **Verified (2026-10-03).** The section 8 reviewer checked all 35 decisions against the code at `e68f7a64`
  (`pair/final/decisions-check.md` in the pair scratchpad): 33 as recorded, Q3 superseded by Q10, and Q27 aligned in
  `e55a9e6a` (development no longer caps password checks).

---

Recorded 2026-10-12, on the docs rewrite's open items (`fix/docs-issues`; IDs from its issue list, not the Q numbers
above):

- **No deprecations before a public release.** While only alpha tags exist, an unwanted or dead API is removed, not
  deprecated (P5, P22, and what the docs rewrite had deprecated: BR33).
- **An app's attributes win.** Attributes an app passes merge with the ones Iridium puts on the element, and the
  app's value wins a clash: actions follow fields (Q23, AC18). Attributes a template writes itself (an input's
  `type` or `name`, a button's `name`) still win over the app's; making them yield is a larger change, shelved.
- **D3 — a custom control that sends nothing keeps the stored value;** `ClearWhenOmitted()` empties it (FM153).
- **D5 — files `Visibility` hides stay listed** by name, without a download link.
- **D6 — the GORM driver's `Update` saves the related records the form edits.** Worked on separately, for review.
- **D9 — custom fields stay bare:** a custom component renders its own label, errors and live wiring.
- **P1 — a panel needs a path** for now.
- **Q9 — `Lang` goes before `Spa`,** documented (NW18).
- **P11 — toasts over the page-header actions:** left for now.
- **T13 — table reordering stays opt-in.**
- **F8 — a filter's default coming back after a reload is intended.**
- **Q31 — a wizard step lays its fields out as a grid does** (FM156), and the aliases include the wizard (CL28).
- **Q34 — a colour field can be empty** (FM157).
- **Rules — no `RequiredIf`, `Confirmed`, `UUID` and the like** (a conditional requirement is `RequiredFn`), so their
  messages are removed; `NotRegex` is added (RU18). `LiveOnBlur` and `ColumnSpanFullFn` are added (FM154, FM155).
  Persisting the active tab, `AfterStateHydrated` and a skip-blank `AfterStateUpdated` are not added for now.
- **Q15 — iridium-icons:** no change for now.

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

