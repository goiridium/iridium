# Section 6: generator, CLI, translations, examples, test servers

Branch `audit/s6-tools` (from `31a43651`, section 5 finished). Pair: implementer (this file) and reviewer
(`audit-notes/pair/sec6/review.md` in the scratchpad pair directory). New finding IDs `S6-<n>`; the reviewer's
suspects keep their `SC-<n>` IDs.

Owner decisions for this section (2026-09-29): the scaffold gets a quick update, not a redesign (a full scaffold
rework is the owner's planned follow-up job); Q12, nothing is auto-mounted on panels, the scaffold mounts
`RecoveryMiddleware`, `SecurityHeaders` and CSRF with a clear place for auth; the example rate limiter's bugs are
fixed as bugs, with no framework throttling in `LoginUser` (S2-13 stays open for the owner).

## Files read

| File | Status | Note |
|---|---|---|
| cmd/iridium/main.go | Full | |
| cmd/iridium/cmd/create-project.go | Full | `init` |
| cmd/iridium/cmd/create-resource.go | Full | `make:resource`, rewritten (SC-2) |
| cmd/iridium/cmd/shorts.go | Full | |
| cmd/iridium/templates/admin_panel.go (+ test) | Full | the `init` scaffold (SC-1) |
| cmd/alias/generate.go | Full | |
| cmd/alias/templates/*.go | Full | templates.go, general, resource, actions, rules, widgets, filters, form, table, pages |
| tools/generate_builders/main.go (+ test) | Full | |
| tools/generate_builders/templates/*.go | Full | resolvable form fields, concrete fields, layouts, columns, filters, pages, widgets, actions (unused) |
| tools/generate_builders/templates/rules/*.go | Full | general in full; string, number, date, bool, array checked rule by rule (method → rule function, Fn variant) |
| core/page/example/*.go | Full | ip_rate_limiter, login, dashboard (+ tests) |
| test/e2e/server/main.go | Full | |
| test/integration/basic_app/config/start.go, panel.go, city/*, company/* | Full | hand-written files; `_iridium.go` by the alias templates |
| i18n/translator.go, translator_test.go | Partial | `format`, `lookup`, parity tests |
| i18n/translations/*.go | Partial | increment keys; parity by the reviewer's probe (below) |
| core/panel/panel_resolvable.go | Partial | middleware tiers, `generateStack`, `PanelItems`, `StandalonePages` (to target the scaffold) |
| network/middleware (headers, csrf, panic_catch, require_authentication) | Partial | what the scaffold mounts |
| Reviewer, in full at b32f9d2f | Full (reviewer) | i18n/translations (all 9, parity probe), tools/generate_builders templates, cmd/alias, cmd/iridium, core/page/example, test/e2e/server (main, resources), test/integration/basic_app/config; see review.md SEARCH line |

## Findings

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| SC-1 | P2 | cmd/iridium/templates/admin_panel.go | `iridium init` wrote a panel calling `Panel.Pages`, which no longer exists: a new project did not compile. It mounted no recovery, security headers or CSRF (Q12: Iridium mounts none itself), pointed `ThemePath` at a file it never creates, and left `AuthMiddleware()` empty with no hint. Now: the example dashboard as first page, `RecoveryMiddleware`, `SecurityHeaders`, `CSRFMiddleware` on every route, Compression/Spa/ErrorPages on the panel tier, a note on `SecurityHeadersMiddleware` for CSPMode, and a commented auth block (`StandalonePages(example.UserLoginPage())`, `AuthMiddleware(middleware.RequireUserAccount)`, register a user type first). The test builds, vets and runs the generated panel in a temp module, then enables the auth lines and checks the login redirect and CSRF on the login form. | FIXED be8960b6 |
| SC-2 (c) | P3 | cmd/iridium/cmd/create-resource.go | `make:resource` with no arguments panicked (`args[0]`). Now `cobra.RangeArgs(1, 3)`: usage error. | FIXED 9eb3ec2d |
| SC-2 (d) | P3 | cmd/iridium/cmd/create-resource.go | Unchecked resource/model names: `../../../x` wrote above the project, `nested/name` nested directories, `Blog-Post` or `""` uncompilable packages. The model name must be an exported identifier and the resource name `[a-z][a-z0-9_]*`. | FIXED a2070c24 |
| SC-2 (b) | P2 | cmd/iridium/cmd/create-resource.go | A second run for the same model silently overwrote the hand-edited resource files (`os.Create`). Every target file is checked first; `--force` overwrites. | FIXED aec073f8 |
| SC-2 (a) | P2 | cmd/iridium/cmd/create-resource.go | Generated resources never compiled (model imported by file path, assumed package `models`, removed APIs `resource.New`, `core/view`, `form.New`). The command now reads the model file (struct present, not package main), derives the import path from go.mod (aliasing a package name that clashes with the templates'), and writes gofmt-formatted files against today's API: resource over a passed driver, list/view/create/edit pages over one table and one form. | FIXED 58ad9aeb |

## Regression verification

Each test was run with only the fix reverted (test kept), then with the fix restored.

| ID | Test | Old-code failure |
|---|---|---|
| SC-1 | cmd/iridium/cmd `TestInitScaffoldBuildsAndServesThePanel` | `go vet`: `admin_panel.go:16:3: ….PanelItems().Pages undefined (type *panel.Panel has no field or method Pages …)` |
| SC-2 (c) | `TestMakeResourceWithoutArgumentsIsAUsageError` | `make:resource [] panicked: runtime error: index out of range [0] with length 0` |
| SC-2 (d) | `TestMakeResourceRefusesNamesThatAreNotPackageNames` | every name accepted; wrote `…/001/escaped_resource` (outside the app), `nested`, `Blog-Post_resource`, `_resource`, `user_resource` |
| SC-2 (b) | `TestMakeResourceDoesNotOverwriteWithoutForce` | `a second make:resource overwrote the hand-edited resource.go` |
| SC-2 (a) | `TestMakeResourceBuildsAndServesTheResource`, `TestMakeResourceChecksTheModel` | `go vet`: `"./models/user.go" is relative …`, `package store/form/order.go is not in std`, `does not contain package …/core/view`; a missing model file and a missing struct were accepted |

## Review

(RV/SC items and their outcomes as they are handled.)

- SC-1: fixed in be8960b6. Reviewer heads-up on CSPMode: the scaffold does not set it; its comment says to use
  `SecurityHeadersMiddleware` with CSPMode (the only source of the page nonce).
- SC-2: fixed in 9eb3ec2d (no arguments), a2070c24 (names), aec073f8 (overwrite, `--force`), 58ad9aeb (compiles).

## Breaking changes

| Change | Migration |
|---|---|

## INPUT

## Left to do

- The example rate limiter (owner decision, SC-4); SC-5, SC-6, SC-7, SC-8, SC-3, SC-9; the builder generator review.
- A full scaffold rework is the owner's planned follow-up job (not this section).

## Checks run

- `TZ=UTC go test -count=1 ./cmd/iridium/...` (the CLI tests build generated code in temp modules with
  `GOFLAGS=-mod=mod GOPROXY=off`, using this checkout through a `replace`; about 10 s with a warm build cache).
