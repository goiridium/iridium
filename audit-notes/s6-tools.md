# Section 6: generator, CLI, translations, examples, test servers

Branch `audit/s6-tools` (from `31a43651`, section 5 finished). Pair: implementer (this file) and reviewer
(`audit-notes/pair/sec6/review.md` in the scratchpad pair directory: RV verdicts and SC suspects). New finding IDs
`S6-<n>`; the reviewer's suspects keep their `SC-<n>` IDs.

Owner decisions for this section (2026-09-29): the scaffold gets a quick update, not a redesign (**a full scaffold
rework is the owner's planned follow-up job**); Q12, nothing is auto-mounted on panels, the scaffold mounts
`RecoveryMiddleware`, `SecurityHeaders` and CSRF with a clear place for auth; the example rate limiter's bugs are
fixed as bugs, with no framework throttling in `LoginUser` (S2-13 stays open for the owner).

## Files read

| File | Status | Note |
|---|---|---|
| cmd/iridium/main.go | Full | root command (SC-9) |
| cmd/iridium/cmd/create-project.go | Full | `init` |
| cmd/iridium/cmd/create-resource.go | Full | `make:resource`, rewritten (SC-2) |
| cmd/iridium/cmd/shorts.go | Full | removed (SC-9) |
| cmd/iridium/templates/admin_panel.go (+ test) | Full | the `init` scaffold (SC-1) |
| cmd/alias/generate.go | Full | flags (SC-3) |
| cmd/alias/templates/*.go | Full | templates.go, general, resource, actions, rules, widgets, filters, form, table, pages (+ pages_test) |
| tools/generate_builders/main.go (+ test) | Full | SC-7 |
| tools/generate_builders/templates/*.go | Full | resolvable form fields, concrete fields, layouts, columns, filters, pages, widgets, actions (dead, S6-6) |
| tools/generate_builders/templates/rules/*.go | Full | general in full; string, number, date, bool, array rule by rule (method → rule function, Fn variant) |
| core/page/example/*.go | Full | ip_rate_limiter, login, dashboard (+ tests) |
| test/e2e/server/main.go | Full | |
| test/e2e/server/resources/city.go | Partial | view/create/edit pages, getCityForm |
| test/integration/basic_app/config/start.go, panel.go, city/*, company/* | Full | hand-written files; `_iridium.go` via the alias templates |
| i18n/translator.go, translator_test.go | Partial | `format`, `lookup`, parity tests |
| i18n/translations/*.go | Partial | increment keys; parity by the reviewer's probe (below) |
| core/panel/panel_resolvable.go | Partial | middleware tiers and setters, `generateStack`, `PanelItems`, `StandalonePages`, `SSE` |
| core/page/base_page.go, core/page/panel/form_page.go | Partial | page middleware assembly (`pageMiddleware` builds a fresh slice) |
| core/form/form_definition_resolvable.go | Partial | `Copy`, `Disabled` |
| core/field (base_field_rules, base_form_field_resolvable, base_field_resolvable, base_field_resolvers) | Partial | field `Copy` owns its rule slices; attribute maps cloned per render |
| core/table/column/column_instance.go, filter_field_resolvable.go, file_upload/time resolvers | Partial | writes into attribute maps happen on per-render copies |
| core/context/cookie.go | Partial | `LoginUser` (errors, timebox) |
| network/middleware (headers, csrf, panic_catch, require_authentication) | Partial | what the scaffold mounts |
| Reviewer, in full at b32f9d2f | Full (reviewer) | i18n/translations (all 9, parity probe: key sets, placeholder sets and order, untranslated values, markup; every literal key used exists in En, argument counts match), tools/generate_builders templates, cmd/alias, cmd/iridium, core/page/example, test/e2e/server (main, resources), test/integration/basic_app/config |

## Findings

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| SC-1 | P2 | cmd/iridium/templates/admin_panel.go | `iridium init` wrote a panel calling `Panel.Pages`, which no longer exists: a new project did not compile. It mounted no recovery, security headers or CSRF (Q12: Iridium mounts none itself), pointed `ThemePath` at a file it never creates, and left `AuthMiddleware()` empty with no hint. Now: the example dashboard as first page, `RecoveryMiddleware`, `SecurityHeaders`, `CSRFMiddleware` on every route, Compression/Spa/ErrorPages on the panel tier, a note to use `SecurityHeadersMiddleware` with CSPMode, and a commented auth block (`StandalonePages(example.UserLoginPage())`, `AuthMiddleware(middleware.RequireUserAccount)`, register a user type first). The comment shows serving it with `Serve(mux)` and the config it needs (30690124). The test builds, vets and runs the generated panel in a temp module, then enables the auth lines and checks the login redirect and CSRF on the login form. | FIXED be8960b6 |
| SC-2 (c) | P3 | cmd/iridium/cmd/create-resource.go | `make:resource` with no arguments panicked (`args[0]`). Now `cobra.RangeArgs(1, 3)`: usage error. | FIXED 9eb3ec2d |
| SC-2 (d) | P3 | cmd/iridium/cmd/create-resource.go | Unchecked resource/model names: `../../../x` wrote above the project, `nested/name` nested directories, `Blog-Post` or `""` uncompilable packages. The model name must be an exported identifier and the resource name `[a-z][a-z0-9_]*`. | FIXED a2070c24 |
| SC-2 (b) | P2 | cmd/iridium/cmd/create-resource.go | A second run for the same model silently overwrote the hand-edited resource files (`os.Create`). Every target file is checked first; `--force` overwrites. | FIXED aec073f8 |
| SC-2 (a) | P2 | cmd/iridium/cmd/create-resource.go | Generated resources never compiled (model imported by file path, assumed package `models`, removed APIs `resource.New`, `core/view`, `form.New`). The command now reads the model file (struct present, not package main), derives the import path from go.mod (aliasing a package name that clashes with the templates'), and writes gofmt-formatted files against today's API: resource over a passed driver, list/view/create/edit pages over one table and one form. | FIXED 58ad9aeb |
| S6-1 | P2 | core/page/example/ip_rate_limiter.go, login.go | (sec2 SC-2, example notes.) The example login limiter counted every request through the page (loads, live requests, submits): about three sign-ins' worth of reloads locked a visitor out for 15 minutes. It now counts only sign-ins refused with `ErrInvalidCredentials` (which `LoginUser` also returns for unknown accounts, so probing is counted). | FIXED d5f31231 |
| RV-7 | P2 (security) | core/page/example/ip_rate_limiter.go, login.go | (Reviewer, follow-up to S6-1.) Failures were counted after `LoginUser` returned (about a second of bcrypt), so parallel sign-ins all passed the check: 12 of 12 reached a password check with MaxAttempts 3. `RecordFailure` is replaced by `Begin(r) (ok, done(failed))`, which reserves the attempt atomically before the check (failed + in progress ≥ MaxAttempts refuses); the login form releases it in a defer. | FIXED 85f8534d |
| SC-4 (a) | P3 | core/page/example/ip_rate_limiter.go | No window: attempts only reset when cleanup found an address unseen for a whole window, so a user mistyping now and then over an hour was blocked. Now a sliding window of failure times: blocked when MaxAttempts fall within one Window. | FIXED 4e5c5b0a |
| SC-4 (b) | P2 (security) | core/page/example/ip_rate_limiter.go | A full table deleted a tenth of its entries in map order, blocks included, so fresh addresses lifted an attacker's block. A new address now replaces expired entries or the address with the oldest last failure; a block in force (or a sign-in in progress) is never evicted. When every entry is a block, the new address goes uncounted (fail-open; reaching that takes MaxEntries × MaxAttempts failures from distinct addresses, accepted for an example). | FIXED 73b171e7 |
| S6-2 | P2 | core/page/example/ip_rate_limiter.go | (sec2 SC-2.) Keyed on `RemoteAddr`: behind a reverse proxy every user shared one bucket, so ten failures anywhere locked everyone out. New `TrustedProxies []netip.Prefix`: a request from a trusted proxy counts against the rightmost X-Forwarded-For address that isn't a trusted proxy; any other peer counts as itself. `UserLoginPage`'s comment says to set `DefaultConfig.TrustedProxies`. | FIXED b52f65e6 |
| S6-3 | P3 | core/page/example/ip_rate_limiter.go | Each IPv6 address was its own bucket, so a host could step through its /64 without limit. IPv6 clients are counted by /64. | FIXED d032a0e5 |
| S6-4 | P3 | core/page/example/ip_rate_limiter.go | Zero config values: `Window: 0` crashed the process (`time.NewTicker(0)` in the cleanup goroutine), `MaxEntries: 0` counted nothing, a nil `OnBlocked` panicked. Zero values now take a fresh DefaultConfig's. | FIXED d5666f7b |
| SC-5 | P2 | tools/generate_builders/templates/rules/general.go (every form field, inline select column), core/field/components/custom_resolvable.go | `Rules(...)` replaced the field's rules while every other rule builder appended: `FormInput("x").Email().Rules(rules.MaxLength(40))` dropped the Email rule (and a generated rule or earlier `Rules` before it), so the field saved values those rules refuse. `Rules` now appends. | FIXED 63bf1301 |
| SC-6 | P3 | i18n/translations/*.go | `validation.hour_increment` was a copy of the minute message in all 9 locales ("Minutes must be in increments of %d"). Each now says hours. | FIXED dde10c15 |
| SC-7 (a) | P3 | tools/generate_builders/main.go | Rule template execute errors were ignored (partial output that `-check` agreed with); parse errors panicked. Both are returned through `render`. | FIXED ddb4bcbc |
| SC-7 (b) | P3 | tools/generate_builders/main.go | The generator's `init` created `tools/generate_builders` under the working directory, leaving a stray tree after every test run. Removed. | FIXED 550810e9 |
| SC-8 (a) | P3 (security) | test/e2e/server/main.go | The e2e server (every request signed in as user 1, unauthenticated `/e2e` helpers) listened on all interfaces. Now 127.0.0.1 and ::1 when present. | FIXED 09e05ce0 |
| SC-8 (b) | P3 | test/integration/basic_app/config/panel.go | The integration app mounted no recovery, security headers or CSRF. It now mounts what the scaffold mounts. Auth stays out, like the scaffold (commented there); the e2e server covers a signed-in panel. | FIXED 4445f25c |
| SC-8 (c) | P3 | test/integration/basic_app/config/start.go | `initDB` returned a nil DB on a migration error (then `SetGlobalDB(nil)`) and ignored the seed error. Both panic now. No regression test: the fixed model migrates and seeds on in-memory SQLite. | FIXED 1f73e8bc |
| SC-8 (d) | P3 | test/e2e/server/resources/city.go, test/integration/.../city, company | The servers' "view" pages were editable forms (the e2e one saved). Now a disabled form with the view operation. | FIXED 20dba491 |
| SC-3 (a) | P3 | cmd/alias/generate.go | `-templates` was ignored unless `-group=` was passed empty (group defaulted to resource and won); the usage listed groups/templates that don't exist; `-type` defaulted to "all". Now `-templates` or `-group` (resource by default, both refused), `-type` required, unknown names are errors listing the real ones. | FIXED 35502f6c |
| SC-3 (b) | P3 | cmd/alias/templates | Templates generated on their own didn't compile (widget/page missing imports, action/page/form unused ones) and left out the general template (model registration). Import lists fixed; general always included. | FIXED 04997dd5 |
| SC-9 | P3 | cmd/iridium/cmd/shorts.go, main.go | The CLI shipped cobra's sample `short` command ("short called") and "advanced useable" help. Removed/fixed. | FIXED 5965e611 |
| SC-10 | P3 | cmd/alias/templates/pages.go | `ViewPage(f)` disabled a form shared with `EditPage`. | FIXED in section 4 |
| S6-5 | P2 (security) | tools/generate_builders/templates/pages.go (four page types), core/panel/panel_resolvable.go | (Generator review.) `Panel.Middleware`/`PanelMiddleware`/`AuthMiddleware`/`SSE` and the generated page `Middleware` kept the caller's slice while the Append variants appended to it. One shared list with spare capacity (as `append` usually leaves) made every tier, panel and page run the middleware appended last, so a panel could run another panel's access check instead of its own. The setters copy the list. | FIXED df3c1032 |
| S6-6 | P3 | tools/generate_builders/templates/actions.go | The `Actions` template is dead (its config and map entry are commented out) and holds nonsense code (`if time.Now().Hour() < 12 {}` in `ConfirmationMessageFn`). Fix sketch: delete the file. | FLAG |

### Generator review (scope item 5)

`tools/generate_builders` writes every `GENERATED METHODS` block in the framework; `TestGeneratedBuildersAreUpToDate`
(and `-check`) proves each block equals its template's output, so reviewing the templates covers the generated code
in every package; spot-checks of input, select column, custom panel page and the form record page matched. Read for:
copy-by-reference (S6-5 fixed; `Rules` now appends, and field `Copy` owns its rule slices; attribute and span maps
are stored by reference but every write happens on a per-render clone: fields `base_field_resolvers.go`, filters
`filter_field_resolvable.go`, cells `column_instance.go`), nil handling (variadic `Visible(...)`/`ClickToCopy(...)`
default correctly; an `...Fn(nil)` panics at render, a caller error), returned types (every builder returns its own
type; the record page's `HeaderActions` takes the typed record action), negations (`Hidden/Visible`, `Exclude/
Include`, `NavigationHidden/PageTabHidden` Fn variants invert consistently) and rule wiring (each rule builder calls
the matching `rules` function; excluded rules drop their Fn variant). Notes only: a second `HeaderActions` call
replaces the list but the first call's actions stay registered on the carrier (reviewer); a rule's variadic
arguments (`In`, `StartsWith`) are kept by reference, so a caller mutating its slice afterwards changes the rule.

## Regression verification

Each test was run with only the fix reverted (test kept), then with the fix restored.

| ID | Test | Old-code failure |
|---|---|---|
| SC-1 | cmd/iridium/cmd `TestInitScaffoldBuildsAndServesThePanel` | `go vet`: `admin_panel.go:16:3: ….PanelItems().Pages undefined (type *panel.Panel has no field or method Pages …)` |
| SC-2 (c) | `TestMakeResourceWithoutArgumentsIsAUsageError` | `make:resource [] panicked: runtime error: index out of range [0] with length 0` |
| SC-2 (d) | `TestMakeResourceRefusesNamesThatAreNotPackageNames` | every name accepted; wrote `…/001/escaped_resource` (outside the app), `nested`, `Blog-Post_resource`, `_resource`, `user_resource` |
| SC-2 (b) | `TestMakeResourceDoesNotOverwriteWithoutForce` | `a second make:resource overwrote the hand-edited resource.go` |
| SC-2 (a) | `TestMakeResourceBuildsAndServesTheResource`, `TestMakeResourceChecksTheModel` | `go vet`: `"./models/user.go" is relative …`, `package store/form/order.go is not in std`, `does not contain package …/core/view`; a missing model file and a missing struct were accepted |
| S6-1 | core/page/example `TestLoginLimiterCountsFailedSignInsOnly` (the real login page, production AppEnv) | `page load 4 from one address = 429, want 200` (revert ip_rate_limiter.go, login.go and the rewritten ip_rate_limiter_test.go) |
| RV-7 | `TestLoginLimiterCountsSignInsInProgress` | `12 of 12 parallel sign-ins reached a password check, want at most MaxAttempts (3)` (same three files) |
| SC-4 (a) | `TestIPRateLimiterForgetsFailuresOlderThanTheWindow` | `blocked after failure 3, though no 3 failures fell within 400ms of each other` |
| SC-4 (b) | `TestIPRateLimiterEvictsTheOldestAddressWhenFull`, `TestIPRateLimiterKeepsBlocksWhenTheTableIsFull` | `tracking 91 addresses after one more, want 100`; `200 fresh addresses filling the table lifted the attacker's block` |
| S6-2 | `TestIPRateLimiterCountsTheClientBehindATrustedProxy` | (only the new `TrustedProxies` field kept) `another client behind the same proxy was blocked by the first one's failures` |
| S6-3 | `TestIPRateLimiterCountsAnIPv6ClientByItsSlash64` | `3 failures from one /64 did not block it` |
| S6-4 | `TestIPRateLimiterFillsInUnsetSettings` | `panic: non-positive interval for NewTicker` |
| SC-5 | core/form `TestRulesAddsToTheRulesAFieldHas` | all 5 cases (Email, generated rule, earlier Rules, text area, custom field): `status 200, stored "not an email"`/`"lower case"`, want 422 |
| SC-6 | i18n `TestHourIncrementMessageIsAboutHours` | all 9 locales: `validation.hour_increment is the minute message …` |
| SC-7 (a) | tools/generate_builders `TestRuleTemplateErrorsFailTheRun` | `render succeeded with a rule template that fails to execute` |
| SC-7 (b) | `TestLoadingTheGeneratorCreatesNoDirectories` | `loading the generator created tools in its working directory` |
| SC-8 (a) | test/e2e/server `TestLoopbackListenersListenOnLoopbackOnly` (tests the new helper) | old binary listened on `00000000:4963` (0.0.0.0:18787, /proc/net/tcp); new `0100007F:4963`; Chromium `ui.spec.ts:132` passes over localhost |
| SC-8 (b) | test/integration/basic_app `TestAllGeneralRoutes`, `TestPanelRefusesChangesWithoutACSRFToken` | `X-Frame-Options = ""` on every page; `POST without a CSRF token = 400, want 403` |
| SC-8 (c) | none | not reachable (see Findings) |
| SC-8 (d) | `TestViewPagesAreReadOnly`; e2e `ui.spec.ts:149` | `/test/city/1/view: the Name input is editable` (city and company) |
| SC-3 (a) | cmd/alias `TestTemplatesFlagSelectsTheTemplates` (builds and runs the command) | `-templates=form also generated the table aliases`; unknown group error listed `resource, admin, crud, all` |
| SC-3 (b) | `TestEachTemplateCompilesOnItsOwn` | `onlypage: undefined: ctxForm`, `onlyaction: … resource imported and not used`, `onlywidget: undefined: table`, `onlyform: … batch imported and not used` |
| SC-9 | cmd/iridium `TestCLIHasNoPlaceholderCommands` | `iridium short succeeded: short called` (help listed `short`, "useable") |
| S6-5 | core/panel `TestPanelsAndPagesKeepTheirOwnMiddleware` | `middleware ran "shared,first-page,shared,first-page,shared,first-page,shared,first-page", want "shared,first-root,shared,first-panel,shared,first-auth,shared,first-page"` |

## Review

- RV-1..RV-14: OK (review.md). RV-1's question: `init` still writes only the panel package; running it is shown by
  the test harness (config, `RegisterPanels`, requests), the comment shows `Serve(mux)` and the config (30690124),
  and a runnable project layout (main.go, config, go.mod) belongs to the owner's scaffold rework. RV-1's resource
  note: the nested builds compile the framework's packages (core/form's package, not its tests) outside the lock;
  they are build-cache hits after the first run (noted in the test helper). RV-7's follow-up: fixed in 85f8534d.
  RV-9: the fail-open case is in the SC-4 (b) row.
- SC-1: fixed in be8960b6 (+ 30690124). Reviewer heads-up on CSPMode: the scaffold does not set it; its comment says to
  use `SecurityHeadersMiddleware` with CSPMode (the only source of the page nonce).
- SC-2: fixed in 9eb3ec2d (no arguments), a2070c24 (names), aec073f8 (overwrite, `--force`), 58ad9aeb (compiles).
- SC-3: fixed in 35502f6c (flags) and 04997dd5 (each template compiles alone).
- SC-4: fixed in 4e5c5b0a (window) and 73b171e7 (eviction); with S6-1..S6-4 and RV-7 the example limiter now counts
  failed sign-ins per client (trusted proxies, IPv6 /64) within a sliding window, reserved before the password check.
- SC-5: fixed in 63bf1301. SC-6: dde10c15. SC-7: ddb4bcbc, 550810e9. SC-8: 09e05ce0, 4445f25c, 1f73e8bc, 20dba491.
  SC-9: 5965e611. SC-10: fixed in section 4.

## Breaking changes

| Change | Migration |
|---|---|
| `Rules(...)` on form fields, the custom field and the inline select column adds to the field's rules instead of replacing them | Code that called `Rules` to discard rules set earlier in the chain: build the chain without them. |
| `core/page/example`: `IPRateLimiter.BasicIPRateLimiter` no longer counts requests; failures are reserved with the new `Begin(r)` and its `done(failed)` (the example login form does this) | A copied limiter used as plain middleware: call `Begin` before checking the password and `done(errors.Is(err, ErrInvalidCredentials))` after. |
| `make:resource` generates `<Model>Resource(d driver.IDriver[M])` and `List/View/Create/Edit(d)` pages (the old output never compiled) | Pass the resource's driver, for example `gormdriver.Get[M]()`. |
| The alias generator's `-type` is required, `-group` and `-templates` are exclusive, and unknown names are errors | `go:generate` lines passing a nonexistent group or template name fix the name. |
| `iridium short` removed | None (it printed "short called"). |

## INPUT

None new. Open for the owner from earlier sections and unchanged here: S2-13 (framework login throttling and bcrypt
cost); the example limiter is now a correct pattern to copy, but `LoginUser` itself still has no throttling.

## Left to do

- FLAG S6-6 (dead actions template).
- A full scaffold rework (project layout: main.go, config, go.mod; resource templates with fields) is the owner's
  planned follow-up job.

## Checks run

- `TZ=UTC go test -count=1` on ./cmd/iridium/..., ./cmd/alias/... (via a script), ./tools/generate_builders/,
  ./core/page/..., ./core/panel/, ./core/field/..., ./core/table/..., ./core/rules/, ./i18n/..., ./test/...;
  core/form (`-p 1 -gcflags=-c=1`, under the shared lock) for SC-5; `-race` on core/page/example (under the lock).
- The CLI and alias tests build generated code in temp modules with `GOFLAGS=-mod=mod GOPROXY=off`, using this
  checkout through a `replace`.
- `go generate` of the three committed alias outputs: no diff. `go run tools/generate_builders/main.go -check`: up to
  date.
- Chromium e2e (`playwright.local.config.ts`): `ui.spec.ts:132` (view page, 5) and `table.spec.ts:148` pass against the
  loopback-only server.
