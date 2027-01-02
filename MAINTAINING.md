# Maintaining Iridium: a guide for agents

This file is for an agent working **on Iridium itself**. Building an app with Iridium? Read [AGENTS.md](AGENTS.md).

## Read first

- [GitHub issues](https://github.com/goiridium/iridium/issues): what is still open. Read the issues for the area
  before changing related code.
- History: the hardening audit's findings and the owner's decisions (Q1–Q35) lived in `maintainers/AUDIT.md`,
  removed on 2026-12-03. Commits and MIGRATING.md cite its IDs (`FM52`, `PG51`, ...): `git log --grep=FM52`
  finds the fix, and `git log -1 -- maintainers/AUDIT.md` names the removal commit, whose parent still holds the file
  (`git show <commit>^:maintainers/AUDIT.md`).
- [MIGRATING.md](MIGRATING.md): what apps had to change; add to it when you break something.
- The docs site (`iridium-docs`, served at docs.goiridium.dev): behaviour that apps rely on. When a change alters
  what an app developer sees, update the matching page there alongside it.
- A builder's doc comment is its contract. Keep it true.

## Layout

| Path | What lives there |
|---|---|
| `core/form`, `core/formstate` | Form definitions, the lifecycle (fill, live, submit), the server-side draft and signed checkpoint |
| `core/field` | Fields (`core/field/fields`), layouts (grid, card, fieldset, tabs, wizard, repeater) and display fields (`core/field/display`) |
| `core/table` | Tables, columns (`core/table/column/columns`), filters (`core/table/filters`), table actions (`core/table/tableactions`), infinite scroll and live refresh |
| `core/page`, `core/panel`, `core/resource` | Pages (panel pages in `core/page/pages`), panels, navigation, resources and their routes |
| `core/action`, `core/widget`, `core/notification` | Actions and their routes, widgets (the table and form widgets in `core/widget/tablewidget` and `core/widget/formwidget`), toasts and the notification centre |
| `core/rules` | Validation rules |
| `core/driver` | The driver interface, `gormdriver`, `slicedriver` |
| `core/context` | Typed callback contexts: the base context, sign-in and throttling in `core/context/ctxbase`, sessions in `core/context/session`, one package per kind of callback (`ctxform`, `ctxdriver`, ...) |
| `core/iridium`, `config`, `bootstrap`, `internal/registry` | The app, `Serve`, configuration, type registration; `bootstrap` holds what apps call to override views and resolvers, `bootstrap/extend` what a package outside Iridium calls to add a component of its own, `internal/registry` the registry behind both that Iridium's packages use |
| `network` | Middleware (security headers, CSRF, CSP, recovery), SSE, the route wrapper |
| `view` | templ views |
| `static/js` | Alpine components and htmx extensions; `static/assets` is the built bundle, committed |
| `i18n/translations` | Message catalogues; every user-facing string has a key |
| `cmd/iridium`, `cmd/alias`, `internal/cmd/genbuilders` | The CLI (`init`, `make:resource`, `make:agents`, `prune:aliases`), the alias generator, the builder generator |
| `test/integration`, `test/e2e`, `test/js`, `test/form_workflows`, `test/repocheck` | Integration apps, the Playwright suite and its server, JS unit tests, the owner's form workflow tests, checks that scan the whole repository (module paths, `go:generate` lines) |

## Generated files

Never hand-edit these; change their source and regenerate:

| Files | Regenerate with |
|---|---|
| `// GENERATED METHODS` blocks in builders | `go run internal/cmd/genbuilders/main.go` (templates in `internal/cmd/genbuilders/templates`) |
| `*_templ.go` | `go tool templ generate` |
| `*_iridium.go` | `go generate ./...` (the alias generator in `cmd/alias`) |
| `static/assets` | `npm run build` |

**Bundle rebuilds:**
- Only the files themselves are committed. In production Iridium gzips its embedded JS and CSS on the first
  request for each (`network/http.go`), so there are no `.gz` or `.br` copies to build or commit.
- Rebuild once per merge, not once per commit, so merges don't conflict on hashed file names.
- If two branches both rebuilt it, take one side's `static/assets` and rebuild after the merge.

**Tailwind** v4 scans every file in the repository that git doesn't ignore, Markdown included. A class-like string
in a note or a test can add a rule to the shipped stylesheet. Check the CSS diff after a rebuild.

## Checks

Run these before pushing. GitHub runs them again once for each merge into `main`, along with Firefox, WebKit and the
GORM driver on Postgres (`.github/workflows/ci.yml`). Pull requests and other branches run nothing there; a run can be
started by hand under Actions, or for a few browser specs alone, in every browser they run in:
`gh workflow run ci.yml --ref dev -f specs="form.spec.ts"`. The repository variable `IRIDIUM_CI_ENABLED` switches it all off.

```sh
go build ./... && go vet ./...
go tool templ generate && git diff --exit-code -- '*_templ.go'
TZ=UTC go test -count=1 -p 1 ./...
TZ=America/Toronto go test -count=1 -p 1 ./...   # time fields behave differently off UTC
go test -count=1 -p 1 -race ./...
npm run test:js
npx playwright test --project=chromium            # each worker starts its own e2e server
```

- **Memory:** building the `core/form` test binary takes about 7 GB (15 GB before FM196). On a smaller machine, run one package at a
  time with `GOGC=25`, and don't build it while the e2e suite is running.
- **Disk:** the Go build cache grows fast during full runs. `go clean -cache` frees it.
- **E2E workers:** global setup builds the server once, and each Playwright worker starts its own copy on a free
  port, with its own database and stored files (`test/e2e/fixtures.ts`). A spec that writes a file the server reads
  or uploads uses `e2eFilesRoot()` or `e2eTempPath()`, never a fixed path in the temp directory, or workers clash.
- **Firefox and WebKit:** they run a subset of specs (`form`, `live_latency`, `live_widgets`,
  `table_column_widths`, and `alpine_morph`, `app_scripts`, `fresh_form`, `infinite_scrollbar`, `key_value`,
  `live_opening`, `menu_keys`, `modal_form`, `nav_orientation`, `new_build` and `table_selection` in WebKit only);
  see `playwright.config.ts`. GitHub runs WebKit on a Mac, where it stands for Safari: its Linux port has scrollbars,
  fonts and networking that no Safari has.
- **Flakes:** "flaky" is not a root cause. Every flake fixed in the audit hid a real bug, such as an endless reload
  loop or a lost upload.

## How changes are made

- **One fix per commit, with a regression test that fails on the old code.** Prove it: revert only the fix, run the
  test and see it fail, then restore.
- **Breaking changes are allowed** when they fix something, with an entry in MIGRATING.md saying how an app migrates
  and a "Breaking:" line in the commit message.
- **Product decisions belong to the owner.** If a fix changes decided behaviour or picks between reasonable
  behaviours, ask, or open a GitHub issue with the options and a recommendation. Don't quietly choose.
- **Keep AGENTS.md true.** When a public API or a default changes, update its examples; agents building apps copy
  them. The CLI embeds it (`iridium.AgentsGuide`) and `init`/`make:agents` copy it into apps, so link only to
  anchors or full URLs, never to files in this repository.
- **Findings go in GitHub issues.** Fix it in the same change, or open an issue saying what happens, where, and the
  fix you'd suggest. A commit that fixes one says `Fixes #N`.
- **Merge, don't rebase,** shared branches, and never force-push one. In a merge conflict on generated files,
  regenerate rather than hand-resolve.

## Invariants not to regress

These were each a real bug at some point.

- **Every route checks access itself:**
  - an action's `Authorize`, `Hidden` and `Disabled` refuse its callback, its modal form and that form's field routes;
  - a hidden widget refuses its routes;
  - a page's `Authorize` checks compose, and a navigation group's or resource's stack with those of every page
    beneath it;
  - `test/integration/route_access` asks for every route as those who may not reach it. A new route fails it until
    its table (`everyRoute`) says who may.
- **Locked fields** (disabled, read-only, hidden) refuse a changed value and keep their stored one.
- **A form saves into the record it loaded,** starting from a copy of it, so fields the form doesn't show keep their
  values. Repeater rows keep their origin.
- **Submitted values must be among the options offered:** selects, remote-search selects and inline select columns.
- **Scoped driver writes need a key condition.** A scoped `Delete` or `Upsert` must never reach outside its scope.
- **Validation messages reach the user verbatim,** so never pass an internal error through.
- **CSP mode** means nonces, no inline handlers and Alpine's CSP build:
  - no template literals or globals such as `Object` in view expressions;
  - logic goes in component methods.
  - an element's use of htmx, and the script htmx runs, are decided by the markup the server sent
    (`static/js/utils/nonce_guard.js`). No Alpine expression may write or read the nonce
    (`static/js/utils/alpine_csp.js`), and a component gives it only to a toast's elements that carry the nonce the
    server rendered the toast with (`static/js/utils/toast_markup.js`);
  - on an update of Alpine or htmx, check both files against what they wrap: Alpine's list of refused names, and the
    function bodies htmx builds from its attributes.
- **htmx 4 and Alpine:**
  - after a request's source element is detached, htmx sends its events to `document`; listen through
    `static/js/utils/htmx_events.js`;
  - htmx morph soft-matches elements by tag; an element that gains or loses `x-data` is replaced, not morphed.
- **Safari's toolbar on an iPhone:** Safari fills the space behind it with a flat strip while something fixed lies on
  the bottom of the screen, and keeps the strip until that element is no longer displayed, even if it is empty by then:
  - a layer hides itself once it has closed (`x-show` on the layer, not only on its parts);
  - a container that has to stay in the page, like the toasts', leaves the layout for a frame when it empties.
- **Form state:**
  - the server's draft is the truth, and `form_state.js` is the client half of that protocol;
  - fill mutators receive the loaded value;
  - `AfterStateUpdated` never sees a value outside a field's options;
  - zeros from `FillModel` are kept (Q35).
- **Uploads:** FilePond's state must follow the server's. A refused or unfinished upload must never clear a stored
  file, and a save waits for every upload the user started.
- **Time fields:**
  - date-only values are stored at midnight UTC, and times of day on 0000-01-01;
  - a stored value nobody touched is saved unchanged;
  - tests pin the app zone (`pinAppZone`), and the suite runs under two `TZ` values.
- **Per-model code stays small:** Go compiles and links a copy of a generic function for every model type it is
  reached for, so work that is the same for every model is not generic:
  - the form lifecycle works on `ctxform.Erased` and `field.AnyFormField`; typed code only adapts a model's
    context, fields and callbacks to them;
  - an interface method name that a model's types share (`GetID() string`) keeps that method linked for every
    one of them, so give interfaces few, distinct methods: `IFormFieldResolvable` has three, and a field's name
    and place are in its non-generic `FieldNode`, whose methods are not promoted into the field types;
  - views take non-generic payloads (`table.TableInstance`, a column's `Cell`), so they register once with the
    default views, never per model. A column instance and a tab filter also render through a small view of their
    own type that renders the shared one, so an app's override for one model's column or tab filter still applies;
  - code reached for every model (an `init`, a registration every page makes) is compiled and linked once per
    model, so register per-model code only where the model uses it;
  - `test/linkcheck` budgets the code a model links.
- **An override for one model's types still runs:** an app overrides a view or resolver for one model with
  `OverrideView` or `OverrideResolver`, which match the exact types Iridium looks up. When per-model code becomes
  shared, keep looking up the model's own types (a column instance, a field, a page), or remove the old type so an
  override of it fails to compile. `test/integration/overrides` overrides every per-model view and resolver its
  pages render; add new ones there.
- **The module paths are `github.com/goiridium/iridium` and `github.com/goiridium/iridium-icons`.** The
  organization they moved from, `iridiumgo`, is a name nobody holds, so whoever registers it would serve what the
  old paths fetch. A branch from before the move needs the same rewrite when it's merged (the commands are in
  MIGRATING.md); `test/repocheck/module_path_test.go` fails on any file that names a path in `iridiumgo`.

## Style

- **Comments:** brief, Canadian spelling, no emojis. Explain the code to someone reading it later; never mention
  audits, finding IDs, reviews or prompts in code comments.
- **Section headers in code:** a single line, `// Name //`.
- **Commit messages:** say what changed and why, and name the failure the test reproduces.
- **Every user-facing string** goes through `i18n`, and a count in one through `internal/count` (`formatCount` in
  the browser).

## Known open items

- **Bugs and open questions:** [GitHub issues](https://github.com/goiridium/iridium/issues).
- **The proposed test audit, held by the owner:** more fuzzing.
