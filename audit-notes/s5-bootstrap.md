# Section 5: bootstrap, config, drivers, support

Pair run. Implementer branch `audit/s5-bootstrap` (off `audit/hardening` @ 5ca63193, the section 4 finished state).
Shared files: `audit-notes/pair/sec5/` in the scratchpad (`commits.md`, `review.md`). New finding IDs: `S5-<n>`; the
reviewer's suspects keep their `SC-<n>` IDs.

GORM tests run on SQLite here; the Postgres runs (`TEST_POSTGRES_DSN`, `scripts/test-all.sh`) need Docker, which this
machine doesn't have. Where Postgres matters, the SQL GORM builds for the Postgres dialect is checked in dry-run mode
(no server), which proves the statement, not its execution.

## Files read
| File | Status | Note |
|---|---|---|
| core/driver/gormdriver/driver.go, registry.go | Full | |
| core/driver/slicedriver/driver.go | Full | filter, search, sort, pagination, CRUD |
| core/driver/drivertest/*.go | Full | suite case list and helpers |
| core/driver/interfaces.go, helpers.go, resolvable.go | Full | |
| core/table/table_resolvers.go | Partial | buildDriverQuery (which filters, searches and sorts reach a driver) |
| core/table/filter/*_concrete.go | Partial | the values each filter type sends (switch "true", time picker text) |
| network/request/table_request.go | Partial | parseTableRequest (empty filters never reach a driver) |
| config/config.go | Full | |
| core/iridium/app.go | Full | NewIridiumApp, Initialize (startup warning, locale) |
| network/middleware/headers.go, network/http.go, core/asset/registry.go, core/page/example/login.go | Partial | the `IsProduction` callers (HSTS, asset compression and caching, login rate limit) |
| core/context/cookie.go | Partial | LoginUser (session cookie options) |
| cmd/iridium (scaffold) | Full | generates only panels/admin_panel.go: no config, so nothing to set AppEnv in |
| docs/*.md | Partial | config examples (sessions.md, assets.md) |
| bootstrap/registry.go | Full | |
| bootstrap/views/views.go | Full | constants only |
| i18n/translator.go | Full | |
| network/middleware/lang.go | Full | cookie and account locale; there is no Accept-Language negotiation to check |
| core/types/value.go | Full | |
| core/context/ctxForm/field.go | Partial | ParseState, GetTyped (the types.Parse callers) |
| core/field/base_form_field_layout_resolvers.go, base_form_field_resolver.go, base_form_field_resolvable.go | Partial | the dereferenced Must* result (SC-9) |
| core/collections/cow.go | Partial | Load on an uninitialised map |
| core/*/dynamic_resolvers.go (18), core/notification/action_resolver.go | Full | R1 (19 register-once copies) |
| core/context/ctxForm/form_submit.go | Partial | Save (the only framework caller of Update; nothing calls Upsert) |
| core/internal/recordlookup/recordlookup.go | Full | ErrNotFound consumers |
| core/asset/asset.go, registry.go | Partial | FileAsset options, RegisterRoutes, streamFile (A3, A4) |
| core/logger/logging.go | Full | LG1 |
| network/http.go | Partial | GeneralRoutes (the core bundle's caching, S5-1) |
| bootstrap/batch/register_once.go | Full | RegisterUserType registers views only; resolvers are lazy (R1) |
| (reviewer) every file in `pair/sec5/files.txt` except bootstrap/auth and core/security/csp | Full | see review.md SEARCH line |

## Findings
| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| SC-2 | P2 (Postgres: every default filter) | core/driver/gormdriver/driver.go default filter, `DefaultSearchQuery` | The default filter and search used the table's field key (the Go field name) as the SQL column; only the sort mapped it through the schema. A multi-word field (`CountryCode`, column `country_code`) failed every filter and search with "no such column" (table 500). On Postgres every default filter failed: the filter quoted the Go name (`"Status"`), and quoted names are case-sensitive there (dry-run SQL: `WHERE "Status" = 'open'`). A relation path (`User.Name`) failed with the database's error. Fields now resolve through the schema to the table-qualified column; other plain names stay columns; a relation path is refused with an error naming the custom query to register (the queries don't join relations). The default search is a plain `Where` (it was `Or(Where(x))`, which built `x OR x`), and the search group's errors reach the caller. | FIXED 66230e8c |
| SC-7 | P2 | core/driver/slicedriver/driver.go `applyFilters`; gormdriver default filter; core/driver/drivertest | Round 1 TBL-14. The drivers disagreed on the default filter. The slice driver matched a filter value as a case-insensitive substring (a select filter `Status=active` also returned `inactive` rows; `Score=10` returned 100 and 110) and silently ignored a filter on a field it couldn't read (every row shown as if filtered). The GORM driver compared the raw text with `IN`, so a switch filter's `"true"` never matched a boolean column on SQLite (stored as 1; on MySQL it would match the false rows). Neither handled a time filter (it sends the picker's text): the slice driver matched it as a substring of `time.Time.String()`, GORM matched nothing (SQLite) or only midnight (Postgres). Contract (documented on `driver.Filter`, both `WithFilter`): a record matches when its field equals one of the values, compared in the field's type (text exactly, numbers by value, booleans in `ParseBool` forms); a value that doesn't fit matches nothing; a field the default can't compare (unknown, unexported, a time, a GORM relation) is an error; a filter without values is skipped, custom or not. Chosen from the filter types: select, tab and switch send option values, and GORM already compared exactly. Shared suite cases (`DefaultFilters`) hold both drivers to it. Left open: S5-I1 (text and time filters). RV-2 follow-up: a `driver.Valuer` field (`sql.NullString`) was read by the slice driver as its Go value (`"{x true}"`), so `Nickname=x` matched nothing there and a search for "true" matched every non-NULL row; it now reads `Value()` (NULL is no value) for filters, searches and sorts, and both drivers refuse `sql.NullTime` and types defined on it or on `time.Time` (`gorm.DeletedAt`) like `time.Time`. | FIXED 8ffa038a, 6cc4db32 |
| SC-6 | P2 (security default; owner decision Q10) | config/config.go `NewIridiumConfig`, `SetIridiumConfig`, `IsProduction`; core/iridium/app.go | Every safety default keyed off `AppEnv == "production"/"prod"`, and the default was `"development"`: an app deployed without `AppEnv` (or with `staging`, `prod-eu`, `live`) sent session cookies without `Secure` on a public host, kept internal asserts that panic the request, sent no HSTS, served assets uncached, and stored uploads under `./test_files`. Q10: only `development`, `dev`, `local` or `test` (any case, trimmed) relax the defaults; anything else, unset included, is production (`IsProduction` = not `IsDevelopment`, new). `NewIridiumConfig` sets no `AppEnv`; default upload paths `./storage/files`, `./storage/tmp` (siblings, so the temp directory is never inside the stored-file root; `/storage/` ignored in git). `NewIridiumApp` logs a warning while running with development settings, and an info line for an `AppEnv` that is neither. (Plain HTTP to a loopback Host still dropped `Secure` at this commit; the RV-4 follow-up below removes that.) The integration app now sets `AppEnv = "test"` (the e2e server already did); docs/sessions.md shows it. The scaffold writes no config, so it has nothing to set. The full suite (83 packages) passes unchanged: the tests that depend on development behaviour already set `AppEnv`. | FIXED e0a62ea5 |
| SC-6 follow-up (RV-4) | P2 (security default) | config/config.go `GetCookieSecureForRequest` | Plain HTTP to a loopback `Host` dropped `Secure` whatever the `AppEnv`. A reverse proxy on the same machine forwards public traffic that way (nginx's default `proxy_pass` sends `Host: 127.0.0.1:3333`), so `https://admin.example.com` got a session cookie without `Secure`, which the browser also sends over plain HTTP. Q10 lets only a development `AppEnv` relax the defaults: cookies are now `Secure` outside development whatever the Host (`CookieSecure` still overrides). Chromium and Firefox accept a `Secure` cookie from `http://localhost`, so local sign-in keeps working there. docs/assets.md's example now shows its config (with `AppEnv`) and the real `asset.CSS`/`JS`/`CSSURL`/`JSURL` names (it used `asset.Css`/`Js`, which don't exist). | FIXED 9168d4d7 |
| SC-3 | P3 (Postgres: P2 for number columns) | core/driver/gormdriver/driver.go `DefaultSearchQuery` | The search value went into the LIKE pattern unescaped: `%` or `_` matched every row and `a_b` matched `axb` (the slice driver matches the text). Case-insensitivity was SQLite's ASCII LIKE; Postgres LIKE is case-sensitive, and a number column has no LIKE on Postgres, so a searchable ID or amount column failed every search there. Now `LOWER(col) LIKE LOWER(pattern) ESCAPE '!'` with `%`, `_` and `!` escaped (not a backslash: MySQL reads one inside the literal), and a column that isn't Go text cast to text (`TEXT`; `CHAR` on MySQL, `NVARCHAR(MAX)` on SQL Server). Shared suite `DefaultSearch` on both drivers; Postgres statement checked in dry-run. Case folding stays the database's (SQLite folds ASCII only; the slice driver folds Unicode). | FIXED 8490fcc1 |
| SC-4 | P2 (part 1: wrong database) | core/driver/gormdriver/registry.go `NewGormDriver`, `SetGlobalDB`, `Get` | Part 1: `NewGormDriver` called `SetGlobalDB` behind a `sync.Once`, so the first GORM driver ever built fixed the database of every `Get[T]`, and a later `SetGlobalDB` (the app's main database, after a driver on an audit-log database or a replica) was ignored: `Get` read and wrote the wrong database with no error. `NewGormDriver` no longer touches the registry; `SetGlobalDB` sets the database, and another one starts the registry over (drivers handed out before keep theirs); `Get` reads the registry under its lock. Part 2 (`Get[T]` hands every caller one mutable driver, so a `WithGlobalQuery` tenant scope one resource sets replaces or leaks into another's): documented on `Get`, decision in S5-I2. | FIXED 9a5be4e2 (part 1); INPUT S5-I2 (part 2) |
| SC-8 | P3 | i18n/translator.go `SetDefaultLocale`, `supportedLocale` | An app's catalogue installed with `i18n.SetTranslator` at startup (as its comment says) was replaced at `Initialize` by `SetDefaultLocale`, which always used the built-in catalogue, and supported locales came from the built-in catalogue, so an app locale (`it`) was normalised to the default on every request: the app's strings were never shown. `SetDefaultLocale` keeps the current catalogue; supported locales come from it (`pt-br`, `zh-tw` still stay regional for the browser's upload and date picker strings when the catalogue has `pt`/`zh`); `SetTranslator`'s comment says how to extend the built-in catalogue. No `Accept-Language` negotiation exists (cookie and account preference only), so the scope's malformed-header case doesn't apply. | FIXED 403a88c0 |
| SC-9 | P3 | bootstrap/registry.go `ResolveStaticView`, `ResolveContextFromRequest`; core/field/base_form_field_layout_resolvers.go | The two resolvers read the registry without creating it: a call before any registration panicked on a nil map holder instead of returning an error (in practice `core/iridium`'s init registers first). The layout resolver dereferenced the nil a failing `MustResolveConcreteWithContext` returns (reachable only with a hand-built layout: the constructor registers the base resolver); it now returns the error. A comment states the `Must*` contract (nil concretes on failure, callers check). The other 75 `Must*` call sites store a possibly-nil concrete; not changed (a refactor), each call site's resolver is registered by the same constructor. | FIXED 710f3997 |
| SC-10 | P3 | core/types/value.go `Parse`, `parseSingleReflect` | `Parse[time.Time]` (fast path) accepted only the state layout, while `Parse[*time.Time]`/`[]time.Time` (reflection) also accepted RFC 3339; floats accepted NaN and the infinities. One `parseTime` for both paths (layout, then RFC 3339); non-finite floats refused. Empty slice entries were checked and agree already (0 for `[]int` on both paths, nil for `[]*int`); not changed. | FIXED 63450e35 |
| LG1 | P3 | core/logger/logging.go | Every logger call used its message as a printf format, and ~27 call sites concatenate error text into it (`logger.Error("file load failed: " + err.Error())`), as do the registry errors that pre-format a name: a `%` (URL-encoded path, percentage) printed as `%!q(MISSING)`, garbling the line that explains a failure, an assert's panic message too. Fixed at the root: the package functions pass a message without arguments to the logger as `"%s"` and the message; a message with arguments is still a format, and custom `ILogger`s keep receiving a format and its arguments. The call sites are left as they are. | FIXED d4c3f299 |
| A3 | P3 | core/asset/asset.go `FileAsset.ContentType`/`Header`; registry.go `RegisterRoutes` | The options changed the asset the registry holds without its lock while the handler read them and ranged over the header map per request: a data race after `Serve` started (and a concurrent map read and write the runtime can end the process for). Options are set under the registry lock; the handler reads the content type and a copy of the headers under it. | FIXED c0408b09 |
| A4 | P3 (performance) | core/asset/registry.go `streamFile` | A file in an `embed.FS` has no modification time, so registered assets, files and the favicon had no `Last-Modified` or `ETag`: with `no-cache` in development and after the hour of `max-age` in production, every page load downloaded them again. A file without a modification time now gets an `ETag` from a hash of its content, unless a `Header` call set one; a matching `If-None-Match` gets 304. RV-16: the tag was remembered for any comparable file system, so a custom one with changing content kept a stale tag (304 for new content); now only `embed.FS` tags are remembered, others are hashed per request. | FIXED 643ee574, fa4c3034 |
| R1 | P3 | 19 register-once helpers (`core/**/dynamic_resolvers.go`, `core/notification/action_resolver.go`) | Resolvers are registered the first time a type is constructed, which can be during a request (a schema built by a callback). The helpers marked a type registered before registering it, so a second request using the type at the same moment returned at once and resolved it before its resolvers existed (a one-off rendering error). All 19 now use `bootstrap.Registrations`: the first caller registers, any other waits until it has finished. The phase 1 note feared a `sync.Once`-style wait deadlocks a registration that re-enters its own key; an instrumented run of the core, test and bootstrap suites (60 packages, every registration routed through a probe that recorded any key found started but unfinished) recorded none. The wait is still bounded (5 s, logged, naming the key) so an untested re-entrant registration continues instead of hanging. | FIXED 344c424f |
| S5-2 | P3 | core/driver/gormdriver/driver.go `Update` | `driver.ErrNotFound` is documented as wrapped by the built-in drivers for a record that doesn't exist or is outside the scope; GORM's `Update` answered both with a plain error (the slice driver wraps it), so `errors.Is(err, driver.ErrNotFound)` differed by driver. Both errors wrap it. The form's save (the only framework caller) answers 500 either way; this is for apps checking the error. Noted, not changed: `Update` treats `RowsAffected != 1` as not found, which MySQL reports as 0 for an update that changes nothing (without `CLIENT_FOUND_ROWS`). | FIXED b070a8b9 |
| S5-3 | P2 (security: scope escape) | core/driver/gormdriver/driver.go `Upsert` | `Upsert` on a driver scoped with `WithGlobalQuery` ran `INSERT ... ON CONFLICT DO UPDATE`, which takes no WHERE: a model whose key belonged to a record outside the scope overwrote that record and moved it into the scope, so a driver scoped to tenant A given tenant B's ID took over B's row (the slice driver refuses). Nothing in the framework calls `Upsert`; an app importing or syncing records with IDs from a request does. Under a global query, `Upsert` now looks the keys up with and without the scope in the write's transaction and refuses a key that exists only outside it (`driver.ErrNotFound`, nothing written). Reviewer follow-up: the lookups went through GORM's default scope, which hides soft-deleted rows that still hold their keys, so tenant A's upsert took over and restored tenant B's deleted row; both lookups are now `Unscoped` (a deleted row inside the scope can still be upserted). A model without a single primary key (composite) can't be checked and is refused. Limit: under the database's default isolation the shared transaction narrows, but doesn't close, the window for another transaction to create or move a record with the same key between the check and the write. Noted, not changed: `Upsert`'s reload (like `FindByID`) assumes a single primary key, so a composite-key model's unscoped `Upsert` writes and then fails its reload. | FIXED 14f25eb0, c7595a9e |
| S5-1 | P3 (performance) | network/http.go `GeneralRoutes` (`/static/assets/`) | Same as A4 for Iridium's own bundle (iridium.js, iridium.css, charts, date picker; entry names aren't content-hashed): served from `embed.FS` by `http.FileServer` or `ServeContent` with a zero modification time and no `Cache-Control`, so there is no validator and no freshness: every full page load downloads the bundle again (HTMX navigations don't reload it). Section 2's file; not changed here. Fix sketch: the same content `ETag` (move `contentTag` somewhere both can use, e.g. `core/tools`), plus `Cache-Control: no-cache` so browsers revalidate; or content-hashed names with `immutable`. | FLAG |

## Regression verification
| ID | Test | Old-code failure (observed by reverting only the fix) |
|---|---|---|
| SC-2 | drivertest `QueryFields/filter/multi_word_field`, `search/multi_word_field` (GORM suite); gormdriver `TestDefaultQueriesUseTheModelColumnOnPostgres`, `TestDefaultQueriesRefuseRelationFieldsWithAClearError` | `Query: no such column: CountryCode` (slice driver passes); Postgres statement `WHERE "Status" = 'open' AND "CountryCode" = 'FR' AND (Name LIKE '%par%' OR Name LIKE '%par%' OR ...)`; relation: `no such column: User.Name` instead of the named custom query |
| SC-7 (RV-2) | drivertest `DefaultFilters/valuer/*`, `DefaultFilters/refused/nullable_time_field` (both drivers) | slice: `Nickname=x` → no rows (want a); `"{x true}"` → a; search "true" → a, c; `ArchivedAt` (sql.NullTime) not refused on the slice driver or GORM |
| SC-6 | config `TestAppEnvGetsProductionSettingsUnlessItIsADevelopmentValue`; core/context `TestLoginCookieIsSecureOnAPublicHostWithoutAppEnv`; core/iridium `TestStartupWarnsAboutDevelopmentSettings` | unset, staging, prod-eu, live, developer: `IsProduction() = false`, cookies on a public host not Secure, asserts on, an assert panicked (`[ASSERT FAILED] ...`), default upload path `./test_files/storage`; login on `admin.example.com`: `ir-session=...; HttpOnly; SameSite=Strict` without `Secure`; no startup warning for development or test |
| SC-6 (RV-4) | config `TestCookieSecureForRequest` (loopback cases, unset, development); core/context `TestLoginCookieIsSecureOnAPublicHostWithoutAppEnv` (+ `http://127.0.0.1:3333` with `X-Forwarded-Proto: https`) | `GetCookieSecureForRequest() = false, want true` for production localhost, 127.0.0.1, [::1] and unset 127.0.0.1; login through `127.0.0.1:3333`: `ir-session` without `Secure` |
| SC-4 | gormdriver `TestGetUsesTheDatabaseSetGlobalDBWasGiven` | `after SetGlobalDB with the first database, Get read []` |
| SC-8 | core/iridium `TestInitializeKeepsTheAppTranslations` | an Italian request got "Cancel", want the app's "Annulla" |
| SC-9 | bootstrap `TestResolvingBeforeAnyRegistrationReturnsAnError` (runs itself in a fresh process); core/field `TestLayoutResolverReturnsItsBaseFieldError` | child: `panic: runtime error: invalid memory address or nil pointer dereference` in ResolveStaticView; layout: the same nil dereference, recovered by the test |
| LG1 | core/logger `TestAMessageWithoutArgumentsIsPrintedAsItIs` | `[ERROR] file load failed: open /storage/files/report%!q(MISSING)3.pdf: 100%!m(MISSING)issing` for every level; the assert panicked with the same garbled text |
| A3 | core/asset `TestFileAssetOptionsCanChangeWhileItIsServed` (run with `-race`) | `WARNING: DATA RACE` (Header/ContentType against the handler); after RV-15 the overlap runs ten times: the old code fails 3 of 3 runs (4 races each) |
| A4 | core/asset `TestEmbeddedAssetsCanBeRevalidated` | `status 200, ETag ""; want 200 with an ETag` (embed.FS and fstest.MapFS); "different content has the same ETag" |
| R1 | core/field `TestASecondCallerWaitsForTheRegistrationToFinish`; bootstrap `TestRegistrationThatReentersItsKeyDoesNotHang` (guard) | "the second caller returned before the registration had finished" |
| A4 (RV-16) | core/asset `TestAChangedFileGetsANewETag` | after the file changed: status 304, body ""; want 200 with the new content |
| S5-2 | drivertest `RunScopedSuite` `WritesStayInScope/Update/outside_the_scope_is_not_found` (both drivers) | GORM: `error update: record with id 4 not found in driver scope, want driver.ErrNotFound` |
| S5-3 | drivertest `RunScopedSuite` `WritesStayInScope/Upsert/*` (both drivers) | GORM: `Upsert of a record outside the scope: error <nil>, want driver.ErrNotFound`; the record outside the scope was changed to "overwritten"/"in-scope" |
| S5-3 (follow-up) | gormdriver `TestScopedUpsertDoesNotTakeOverASoftDeletedRowOutsideTheScope`, `TestScopedUpsertRefusesACompositeKeyModel` | `Upsert onto another tenant's deleted row: error <nil>, want driver.ErrNotFound`; B's deleted row became `{ID:5 Tenant:A Title:A's upsert DeletedAt:{... Valid:false}}`; composite: B's row became `{Tenant:B Code:x Title:overwritten}` |
| SC-10 | core/types `TestParseReadsATimeTheSameWayOnEveryPath`, `TestParseRefusesNonFiniteFloats` | `"2026-09-29T10:30:00Z": time.Time err ... cannot parse "Z" as ".000", *time.Time err <nil>`; `Parse[float64]("NaN") = NaN`, `Parse[[]float64](1.5, "Inf") = [1.5 +Inf]` |
| SC-3 | drivertest `DefaultSearch/*` (both drivers); gormdriver `TestDefaultSearchOnPostgresIgnoresCaseAndWildcards` | GORM (SQLite): `%` → all 4 rows (want "100% cotton"), `_` → all 4 (want a_b), `a_b` → a_b and axb; Postgres statement lacks `LOWER("test_models"."name") LIKE LOWER('%Par!%!_!!%') ESCAPE '!'` and the `CAST` for the score column (the slice driver passes throughout) |
| SC-7 | drivertest `DefaultFilters/*` (both drivers); slicedriver `TestArrayDriver_DefaultFilter_ExactValue`, `TestArrayDriver_FilterWithoutFieldOrCallbackIsRefused`, `TestArrayDriver_CustomFilterSkippedWithoutValues`, `TestSliceDriver_UnexportedFieldIsNotQueryable` | slice: `Status=active` → rows a, b, d (want a); `Score=10` → a, b, c; `ACTIVE` → a, b, d; unknown field → all 4 rows; time field not refused; custom filter without values ran twice and removed every row. GORM (SQLite): `Active=true` → no rows (want a, c); `Active=false` → no rows; time field not refused (0 rows) |

## Review
- RV-1 (66230e8c) OK. Its note: the suite's `search/multi_word_field` requires a case-insensitive search, which
  Postgres LIKE isn't → settled in SC-3 (8490fcc1: `LOWER(...) LIKE LOWER(...)`, with a Postgres dry-run assertion).
- RV-2 (8ffa038a) OK with a parity gap: `sql.Null*` and other struct Valuer fields → fixed in 6cc4db32 (slice driver
  reads `Value()` for filters, searches and sorts; `sql.NullTime`-based fields refused like `time.Time`; suite model
  gains `Nickname sql.NullString` and `ArchivedAt sql.NullTime`). Its optional point (refuse a `TimeFilter` without a
  custom filter at boot): not done. The driver is resolved per request (`DriverFn`, `driver.Dynamic`), so a boot check
  can't see it in general; the per-request error names `WithFilter`, and S5-I1 covers the time filter default.
- RV-3 (notes) OK; the `sql.Null*` point is in the SC-7 row.
- RV-4 (e0a62ea5) OK, with a P2 follow-up (loopback Host dropped `Secure` in production) → fixed in 9168d4d7; its
  docs/assets.md point (the example never showed its config) → fixed in the same commit.
- RV-5 (6cc4db32) OK. Optional performance point (`storedValue` calls `Interface()` per field per row): not changed;
  the filter loop already boxes the whole model per row (`reflect.ValueOf(*item)`), so this is second-order.
- RV-6 (8490fcc1) OK; parity notes (bool as 0/1 after CAST on SQLite, ASCII-only LOWER) are under S5-I1.
- RV-7 (notes) OK.
- RV-8 (9a5be4e2), RV-9 (403a88c0), RV-10 (710f3997), RV-12 (63450e35), RV-13 (notes) OK. RV-8 agrees with S5-I2 (b).
- RV-11 (9168d4d7) OK, with a doc caveat: Safari refuses a `Secure` cookie from `http://localhost` → one line in
  docs/sessions.md (635b4445).
- RV-14 (d4c3f299) OK; an `ILogger` adapter that treats args as attributes would log "%s" → the contract is on
  `ILogger`'s comment (8cbb34df).
- RV-15 (c0408b09) OK; one race-detector run missed the old race about half the time → the test repeats its overlap ten
  times (8cbb34df; old code fails 3 of 3 runs).
- RV-16 (643ee574) OK; the tag cache assumed any comparable file system is immutable → only `embed.FS` (fa4c3034).
- RV-17 (notes) OK.
- SC-1, SC-5: fixed in section 2 (S2-2, S2-5), as the scope file says.
- Reviewer's early finding on 14f25eb0 (S5-3): soft-deleted rows missed by the scope check, composite keys unguarded,
  and an overstated comment on the transaction → fixed in c7595a9e (the race limit is recorded in the S5-3 row).
- RV-18 (344c424f) OK; the reviewer's own instrumented run (every non-form package and core/form, bound 300 ms, panic
  instead of the warning) also found no registration that re-enters its key. RV-19 (fa4c3034), RV-20 (8cbb34df),
  RV-21 (b070a8b9) OK. RV-22 (14f25eb0) → the soft-delete/composite gap, fixed in c7595a9e; RV-23 (c7595a9e) OK.
  RV-24 (notes), RV-25 (suites at b483858f, Q10 checklist) OK: section 5 signed off by the reviewer.

## Breaking changes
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

## INPUT
- **S5-I2: `gormdriver.Get[T]` hands every caller one mutable driver (SC-4 part 2).** `WithGlobalQuery`, `WithFilter`,
  `WithAfterSave` configure that shared driver, so a tenant scope one resource sets with
  `Get[Order]().WithGlobalQuery(...)` applies to every other `Get[Order]()` user, and a second `WithGlobalQuery`
  replaces it (the other resource's rows become visible). Documented on `Get` now. Options: (a) keep the shared
  driver, documented (current); (b) `Get` returns a new driver on the global database on every call (no shared
  configuration; `source := Get[T]().With...` as the e2e server does keeps working); (c) the `With*` methods refuse
  (assert) on a registry driver. Recommendation: (b): a registry whose value is shared mutable configuration is a
  footgun for scoping, and nothing in the repository relies on the sharing.
- **S5-I1: default matching for text and time filters (rest of round 1 TBL-14).** The driver sees only a filter's
  name and values, not its type, so SC-7 gives every default filter one rule, equality, which fits the option-valued
  filters (select, tab, switch). A text filter is compared exactly too, and a time filter is refused until it has a
  custom query. Options: (a) keep that and document it (current); (b) give `driver.Filter` a match mode the filter
  type sets (text: case-insensitive contains; time: the picker's date or range in `config.TimeZone`), implemented
  by both drivers and held by the shared suite. Recommendation: (b) after the alpha, as a feature; until then the
  errors and `driver.Filter`'s comment point to `WithFilter`.

## Left to do
- Nothing in scope. FLAGs: S5-1 (core bundle caching, section 2's file). INPUT: S5-I1, S5-I2.

## Checks run
- At 4f306c54 (every fix but c7595a9e): `go build ./...`, `go vet ./...` (under the core-form lock), generator
  `-check` ("Generated builders are up to date"), gofmt on every changed Go file: clean.
  `TZ=UTC go test -count=1 -gcflags=-c=1 -p 2 ./...`: 83 packages ok. `TZ=America/Toronto` over core/types, config,
  core/driver/..., core/form, core/field/..., core/iridium, core/context/...: 20 packages ok.
- Also at 344c424f (R1) and e0a62ea5 (Q10): the full `./...` suite under UTC, 83 packages ok; at 63450e35 (SC-10):
  core/form, core/field/..., core/types under UTC and America/Toronto (and config under Toronto), ok.
- After c7595a9e: `TZ=UTC` core/driver/..., core/table ok; `go vet` gormdriver ok.
- `-race`: core/asset (A3, A4), core/logger, bootstrap `TestRegistration*`: clean with the fixes.
- Instrumented R1 probe (not committed): core/..., test/..., bootstrap/... with every register-once call routed
  through a recorder: 60 packages ok, no key found started but unfinished.
- Chromium e2e at c7595a9e (`playwright.local.config.ts`), targeted: table, infinite_scroll, pagination (35/35);
  form, ui, repeater, select, shortcuts, notifications, upload (100 passed, 1 failed: the known CSP test
  `form.spec.ts:114`, failing on the baseline too).
- GORM on SQLite only; Postgres statements checked in dry-run (no server, no Docker here). Not run: the full e2e suite
  and `-race ./...` (the lead's merge checks). No JS or view changes, so no bundle rebuild or JS tests needed.
