# Iridium API clean-up: handoff plan

For the agent continuing on branch `claude/iridium-improvement-ideas-f5439e`.

This file is committed on the branch so the plan cannot be lost. Two
cautions:

- Tailwind scans every tracked file, Markdown included. Do not rebuild the
  JS/CSS bundle while this file is in the tree, or check the CSS diff if
  you must.
- **Delete this file and `scripts/handoff/` in the last commit of the
  work**, before the branch is merged. Neither belongs in the released
  repository.

## Goal

Make the public builder API consistent before this branch is released. The
owner will merge it to `main` as 0.2.0 (owner, 2026-11-12); `main` as it
stands is tagged separately as 0.1.1 and gets none of this. Every
item below was decided by the owner on 2026-11-11. None of it is about
compile time. Each item is a breaking change to a pre-release API, so no
compatibility shims: rename, migrate every caller in this repository, and
record the migration.

The owner's apps are not a constraint (owner, 2026-11-12): Iridium is still
private and they will be migrated afterwards. Do not hold a change back, or
add a shim, for their sake. Still write the migration entries; that is how
the apps will be migrated.

## Where the branch stands

Five API commits on top of `8acba615c`, pushed to `origin`:

| Commit | What it did |
|---|---|
| `1810d43b0` | Form fields take the model alone (`NewInputResolvable[Model]`); `Number`/`Multiple`/`Range` keep the field's type; typed state builders read the field's own type and have `As` twins (generic methods); `Schema` checks callback types when the form is built; `ctx.Set`, `ctx.GetAs`, `ctx.GetRawAs`; generated `Set`/`Get`/`GetRaw` helpers and `ctxForm.SetTyped`/`GetTyped` removed (FM190–FM194) |
| `98ae9eda0` | Row and bulk action constructors take the name alone; `tableAction.RowAction[T]`, `BulkAction[T]`, `HeaderAction[T]` type aliases (T61) |
| `854440a72` | `PerPage(25, 50, 100)` (T62) |
| `ca49e376a` | A row action always has its record (T63) |
| `c5543736f` | Text column formatters (`Date`, `DateTime`, `Money`, `Limit`, `Prefix`, `Suffix`, `Placeholder`) and `StateFnAs` on every column (T64, T65) |

The full Go suite passed under `TZ=UTC` and `TZ=America/Toronto` at
`c5543736f`. Not run on this branch: `-race`, `npm run test:js`, Playwright.

After those and this plan's own commit come six runtime speed fixes,
`1d70b09cd` to `ef910b3d2` (AUDIT rows D26, D27, NW26, R4, PG42, I5), which
are in this worktree only and not pushed. Keep them and build on top. They
change no public name except two additions: `driver.WithRecordMemo` and
`i18n.ClientCatalogJSON`. The suite passed after them (default `TZ` only)
except `TestSigtermRightAfterListeningShutsDownGracefully` in `core/iridium`,
which fails with "address already in use" when the whole suite runs in
parallel and passes when its package runs alone; with the `-p 1` this plan
asks for it should not appear.

A separate branch, `claude/lazy-builders-prototype`, holds an abandoned
compile-time experiment. Ignore it.

## Rules that apply to every item

Read `MAINTAINING.md` first. The points that matter most here:

- **One change per commit**, with a test that fails on the old code where a
  test makes sense (a pure rename needs none beyond the suite compiling).
- **Record each change**: a row in `AUDIT.md` under its area prefix, a line
  under "Breaking changes" in `AUDIT.md`, and an entry in
  `AUDIT_MIGRATION.md` saying how an app migrates. Next free IDs: `FM195`
  (forms), `T66` (tables); look up the last used ID for other prefixes
  (`AC` actions, `PG` pages, `D` drivers, `AU` auth, `WG` widgets).
  `scripts/handoff/note.py` adds a table row and its migration lines; read it
  before using it, it is specific to `T` rows.
- **Keep `AGENTS.md` true**: it is the guide agents copy examples from.
  Update every example a rename touches.
- **Never hand-edit generated code.** Builders inside `// GENERATED METHODS`
  blocks come from `tools/generate_builders` (templates in
  `tools/generate_builders/templates`); regenerate with
  `go run tools/generate_builders/main.go` and check with `-check`.
  `*_iridium.go` come from `cmd/alias/templates` via `go generate ./...`.
  `*_templ.go` come from `go tool templ generate`.
- **Do not rebuild the JS/CSS bundle** unless a change needs it. None of
  these should.
- **Shared machine**: wrap every build, vet and test in `buildlock`
  (`buildlock go vet ./...`). Run long ones in the background.
- **Disk**: the Go build cache fills the disk (it reached 20 GB three times
  this session). If builds fail with "no space left on device", run
  `buildlock go clean -cache`, and post on `agentboard` that you did. The
  owner approved this for this work.
- **Commits**: no `Co-Authored-By` trailer. Do not push this branch. Do not
  merge. Do not create a 0.2.0 tag; the owner does all three.
- **Checks before each commit**: `buildlock go vet ./...`, then
  `TZ=UTC buildlock go test -count=1 -p 1 ./...`. Before finishing, also run
  the suite under `TZ=America/Toronto` and
  `go run tools/generate_builders/main.go -check`.
- Four files are not gofmt-clean on `main` and are not yours to fix:
  `core/context/login_clears_table_state_test.go`,
  `core/driver/gormdriver/registry.go`,
  `core/field/base_form_field_concrete.go`,
  `core/form/form_state_integration_test.go`.

## Ask first, then run unattended

The owner runs this overnight and cannot answer once it is under way
(owner, 2026-11-12). So every question is asked before the first change,
in one message, and nothing after that waits on the owner.

**Before changing anything**, read the whole plan and do the reading each
question below needs, then ask them all together and wait for the answers:

1. **Item 28, the package mapping.** Check the import graph for cycles
   first, so the table you show is one that will work. Ask the owner to
   accept or edit it.
2. **Item 27, the `bootstrap` split.** List who calls what first. Show what
   would stay public and where the rest would go; if the plumbing has to
   stay importable by apps, show the smallest public surface you propose.
3. **Item 12:** whether `NewFormResolvable` and `NewTableResolvable` are in
   the rename.
4. **Candidates F, H, I and J:** for each, do it tonight or leave it. For
   any the owner wants done, say in a line or two what you would do, so the
   yes covers a definite design.
5. **Items 17, 18 and 26** leave a call to you (`AppendHXTrigger` to
   `Trigger`, whether `Notify`/`NotifyTo` go, whether `InternalLogLevel`
   becomes an enum). Read the code now and tell the owner what you will do
   for each, so they can object.
6. Anything else you found while reading that you would otherwise stop for.

**After the answers, do not stop to ask.** Where something unexpected comes
up, take the choice that changes less (leave the name, skip the item), go
on to the next item, and write what happened and why in the report at the
end. An item that cannot be finished cleanly is reverted, not left half
done: the branch must build and pass at every commit. Where this section
and an item disagree about showing or asking the owner something, this
section wins.

## The work, in suggested order

Small, mechanical items first; the constructor rename last, because it
touches the most files and every earlier item's examples.

### 1. Toggles all take an optional bool

Today toggles come in three shapes: no argument (`Disabled()`, `Hidden()`,
`Sortable()`, `Required()`, `Live()`), an optional bool
(`Visible(con ...bool)`, `ClickToCopy(enabled ...bool)`,
`Reorderable(enabled ...bool)`), and `Numeric()` on a column against
`Numeric(numeric ...bool)` on a display field.

Decision: every on/off builder takes `(on ...bool)`, defaulting to true, so
`Sortable()` still compiles and `Sortable(false)` turns it off.

- Most toggles are generated: change the templates, not the files.
- Use one parameter name throughout.
- A toggle with side effects needs care when given `false`. Examples:
  `Integer()` and `Multiple()` are not toggles (they change what the field
  holds) and stay as they are; `Hidden()` and `Visible()` are opposites and
  both should work with a bool.
- `Fn` twins are unchanged.

### 2. A builder that takes a callback ends in `Fn`; one that takes a value does not

Decision (owner, confirmed): a builder that takes a callback ends in `Fn`,
and one that takes a value has the plain name. This holds even when the
builder has no twin: a callback-only builder is still `XFn`. The typed form
is `XFnAs` (`StateFnAs`).

Known offenders:

- Display fields (`core/field/display`, template `display_fields.go`):
  `State(fn)`, `StateArr(fn)`, `Format(fn)`, `URL(fn)` become `StateFn`,
  `StateArrFn`, `FormatFn`, `URLFn`. Check every display type (text, badge,
  icon, image, color, key-value, repeater).
- `FormDefinitionResolvable.SubmitButton(fn)` becomes `SubmitButtonFn`.
- `Panel.NavTopCallback(fn)`.
- Sweep `core/` for the rest:
  `grep -rnE '^func \([a-z]+ \*\w+(\[[^]]*\])?\) [A-Z]\w+\(\w+ func\(' core`
  and filter out names already ending in `Fn`.

**Lifecycle hooks keep their names (owner, confirmed 2026-11-12).** The
rule is for builders that set a property. `Action(fn)`, `Callback(fn)`,
`Can(fn)`, `FillModel(fn)`, `FillState(fn)`, `AfterFill`, `BeforeAction`,
`AfterAction`, `AfterStateUpdated`, `FormatStateUsing`,
`MutateStateBeforeFill`, `MutateStateBeforeValidation`, the `...Using` hooks,
`ObserveRoutes` and `CustomRoutes` name an event and do not get `Fn`.

### 3. Attributes are always `templ.Attributes`

56 builders take `templ.Attributes`; 12 take `map[string]any` (actions and
buttons, mainly `core/action/actions/action_resolvable.go` and
`core/blocks/button_resolvable.go`), and the button calls it
`SetAttributes`. Make every one `Attributes(attrs templ.Attributes)` /
`AttributesFn(...)`. `templ.Attributes` is `map[string]any` underneath, so
callers passing a literal keep compiling.

### 4. `Options` takes `[]collections.Pair[string, string]` only

Today `Options` takes `[]collections.Pair` on five types and
`collections.IOrderedMap` on three, and the select has `OptionsOrderedMap`.
Remove the ordered-map forms (and their `Fn` twins if any); convert internal
callers.

`OptionsUnordered(map)` and `OptionsUnorderedFn` stay (owner, confirmed).

### 5. An option helper

Substitution writes `collections.Pair[string, string]{...}` 93 times. Add a
short constructor in `core/collections` (suggested:
`collections.Option(key, label string) collections.Pair[string, string]`)
and use it in `AGENTS.md` and the e2e server. Check `core/collections/pair.go`
for what already exists first.

### 6. `FEID` becomes `ID`

`FEID(...)` is on tables and forms; panels use `ID`. Rename the builder to
`ID` (51 call sites in this repository), and its relatives with it:
`FEIDFn` becomes `IDFn`, `FEIDPrefix` becomes `IDPrefix`. Only the builders'
names change: leave the field names, DOM attributes and JS alone.

### 7. Names for the remaining action types

The table's three are done (`tableAction.RowAction[T]` and friends). Do the
same for the others an app writes helpers around: page actions, record
actions, header record actions, menu actions and notification actions. Find
the constructors with
`grep -rn '^func New[A-Za-z]*Action' core`. Put each alias in the package
whose constructor returns it, have the constructor and the generated helper
(`cmd/alias/templates`) return the alias, and regenerate.

Go refuses a function and a type of the same name in one package; keep that
in mind for item 12.

### 8. `gormdriver.Get` becomes `gormdriver.New`

`gormdriver.Get[T]()` returns a new driver on every call, which `AGENTS.md`
has to warn about twice. Rename it to `New` (13 mentions in code and docs),
and reword those warnings. `SetGlobalDB` stays.

The package also has `NewGormDriver[T](db)`, which takes a database
explicitly. It becomes `gormdriver.NewWithDB[T](db)` (owner, confirmed);
see item 24, and do the two renames in one commit.

### 9. A proper context for table-level callbacks

Twenty `...Fn` builders on `TableDefinition` (`PerPageFn`,
`PaginationStyleFn`, `AttributesFn`, ...) receive a `*ctxDriver.Column`,
which is a column context handed to a table-level callback. Give them a
table-level context. The owner is fine with a new context type. Look at what
`ctxDriver.Column` carries (the request, the writer, the `TableRequest`) and
at `ctxDriver.TableResolve` and `ctxTable.Table[T]` before adding one; a new
type that `Column` embeds may be the smallest change. Keep `Column` for
callbacks that really are per column.

### 10. Remove the `Arr` callback builders

`AfterStateUpdatedArr` and `FormatStateUsingArr` (generated for every form
field) are redundant now: `AfterStateUpdatedAs(func(state []string, ...))`
does the same. Remove them from the template, move internal callers to the
`As` form, and regenerate.

Do not remove `ctx.GetArr`, `ctx.SetArr` or `ctx.GetRawArr`: Iridium's own
interfaces require them (`ctxRules.ICtxRule`, the select's search).

Note that the startup check (`core/field/state_types.go`) records `As`
callbacks; a `[]string` state is always accepted.

### 11. `user.As` becomes a context method

`user.As[T](ctx)` (in `core/auth/user/user_resolver.go`) becomes a generic
method on the context: `ctx.UserAs[AppUser]()`, matching `ctx.GetAs`. Find
which context type carries `User()` (the `Provider` interface names it) and
put the method there so the contexts that embed it get it. Generic methods
cannot be part of an interface, so `Provider` keeps `User()`. Remove
`user.As` once nothing calls it.

### 13. `MutateStateBeforeValidation` everywhere

Decided 2026-11-12. A form has `MutateStateBeforeValidation`; every field
has `MutateStateBeforeValidate`. Rename the fields' builder (and its `As`
twin) to `MutateStateBeforeValidation`, in the template
`resolvable_form_fields.go`. The field template's comment on
`MutateStateBeforeFill` wrongly says "MutateStateBeforeValidate ... on
initial form load"; fix it in the same commit.

### 14. Negative builders take an optional bool too

Decided 2026-11-12: these follow item 1 and keep their names.
`DisableSuccessNotification()`, `DisableReloadAfterSubmit()`,
`HideFooter()`, `WarnOnRecordChange()`, and on the panel `HideCollapser`,
`HideSidebarSwitcher`, `HideThemeSwitcher`, `HideTopBar` and `NavTopHidden`
each take `(on ...bool)` defaulting to true, so `HideFooter(false)` shows
the footer. Do it with item 1 or right after it.

### 15. Take the plumbing off the action builder

Decided 2026-11-12. `ActionResolvable` exports `SetDriver` (beside
`Driver`), `SetSlugResolver`, `SetRoutePrefix`, `SetRecordParam`,
`GetActionable`, `Resolve` and `Copy`, which sit in autocomplete among the
builders an app uses. For each: if nothing outside Iridium needs it,
unexport it or move it behind an internal accessor; if an interface in
another Iridium package requires it, leave it and say so. `SetDriver`
duplicating `Driver` is the first to go. Check the menu action and grouped
actions types for the same.

### 16. Callback forms for an action's modal text

Decided 2026-11-12. `ModalTitle`, `ModalDescription` and `ModalSubmitLabel`
take a string only. Add `ModalTitleFn`, `ModalDescriptionFn` and
`ModalSubmitLabelFn`, taking the same context the action's other `Fn`
builders take, with a test that a per-request title reaches the rendered
modal. Additive: not a breaking change. Do the table's `ClickModal…` and
`DoubleClickModal…` forms too if they resolve through the same fields.

### 17. Redirects without htmx's name

Decided 2026-11-12. On `context.Context`: `HXRedirect` becomes `Redirect`
and `HXRedirectRaw` becomes `RedirectRaw`; `HardRedirect`,
`HardRedirectRaw`, `Reload` and `HardReload` keep their names. Rename
`AppendHXTrigger` to `Trigger` in the same commit unless that reads wrong
at its call sites; if it does, leave it and report.

### 18. One variadic `Persist`; one way to send

Decided 2026-11-12. `Notification.Persist(recipients ...user.IUser)`
replaces `Persist(one)` plus `PersistAll(many...)`. `Send(ctx)` and
`SendTo(users...)` stay. The package functions `notification.Notify(ctx, n)`
and `NotifyTo(n, users...)` go if they do exactly what the methods do; read
them first, and if either does more, keep it and report.

### 19. Durations are `time.Duration`

Decided 2026-11-12. Builders that take milliseconds as a number take a
`time.Duration` and lose the `Ms`: `TimeoutMs(int)` on notifications becomes
`Timeout(d)`, `DebounceMs(uint)` on live fields becomes `Debounce(d)` (and
`DebounceMsFn` becomes `DebounceFn`), and the same for every other builder
found by `grep -rnE '\) \w+Ms(Fn)?\(' core` (the select's
`RemoteSearchDebounceMs`, polling intervals, and so on). `DebounceMs` is
generated for every form field: change the template. The values sent to the
browser stay in milliseconds; only the Go API changes.

### 20. `Navigation…` becomes `Nav…` on pages

Decided 2026-11-12. `NavigationLabel`, `NavigationTooltip`,
`NavigationGroup`, `NavigationIcon`, `NavigationOrder`, `NavigationHidden`,
`NavigationVisible` and their `Fn` twins become `NavLabel`, `NavTooltip`,
`NavGroup`, `NavIcon`, `NavOrder`, `NavHidden`, `NavVisible`. They are
generated (template `pages.go`, the `NavContext` option). `BaseResource`
and the navigation group have the same builders; rename them too. The panel's
`NavTop…` builders already use the short word. The page tab builders are
not decided; see the suggestions below.

(Items 13 to 30 were decided after the list was first written, so they are
numbered out of order. Do 1 to 11, 13 to 26, 29 and 30 in any sensible
order, then finish with item 27, item 28 and item 12 in that order, so the
constructor rename is written once, against the final package names.)

### 21. `Get` prefixes on the context

Accepted by the owner 2026-11-12.

`context.CustomContext` requires `GetWriter`, `GetRequest`, `GetPanelPath`,
`GetAnonSession`, `GetRouteValue`, `Param`, `IntParam`, `User` and
`UserPtr`.

- `GetRequest()` and `GetWriter()` stay. `Context` has fields named
  `Request` and `Writer`, and Go does not allow a method and a field of one
  name. Apps use the fields.
- `GetRouteValue(name)` and `Param(name)` are the same thing (`Param` calls
  `GetRouteValue`). Keep `Param`, remove `GetRouteValue`. Some contexts
  override `GetRouteValue` (the row action answers `"id"` from its model);
  move the override to `Param`.
- `GetPanelPath()` becomes `PanelPath()`.
- `GetAnonSession()` becomes `AnonSession()`.
- `UserPtr()` returns the user or nil where `User()` returns the user and an
  ok. With `UserAs[T]()` arriving (item 11) there would be three. Remove
  `UserPtr` and have its callers use `User()`.

### 22. Page tab builders

Accepted by the owner 2026-11-12.

Pages have `PageTabLabel`, `PageTabIcon`, `PageTabOrder`, `PageTabHidden`,
`PageTabVisible`, `PageTabShortcut` and `HidePageTabShortcut`. To match
`Nav…` (item 20) and fix the one with a different word order:

- drop `Page`: `TabLabel`, `TabIcon`, `TabOrder`, `TabHidden`, `TabVisible`,
  `TabShortcut` (and their `Fn` twins);
- `HidePageTabShortcut()` becomes `TabShortcutHidden(on ...bool)`;
- `ShowDeniedNavigation()` becomes `NavShowDenied(on ...bool)`, and the
  getter `ShowsDeniedNavigation()` is unexported or renamed so the two are
  not one letter apart.

### 23. Standalone page constructors

Accepted by the owner 2026-11-12.

The owner's explanation: `NewStandaloneFormPage` and `NewStandaloneTablePage` build a page
beyond the panel; `NewPanelFormPage`, `NewPanelTablePage` and
`NewPanelFormRecordPage` build a page wrapped in the panel's chrome. All
live in `core/page/panel`.

Decision: name the unusual case, not the common one. The panel already has
`StandalonePages(...)` for pages without its chrome, so use that word:

- `NewStandaloneFormPage` becomes `NewStandaloneFormPage`, `NewStandaloneTablePage` becomes
  `NewStandaloneTablePage`, and the generated helpers `FormPage` and
  `TablePage` become `StandaloneFormPage` and `StandaloneTablePage`;
- the `NewPanel…` constructors keep their names.

Not proposed: giving the short names (`NewStandaloneFormPage`) to the panel pages.
It reads best, but an app that already calls `NewStandaloneFormPage` would silently
get a different kind of page.

### 24. Names that repeat their package

Decided 2026-11-12. `iridium.NewApp` becomes `iridium.NewApp`,
`config.New` becomes `config.New`,
`slicedriver.New` becomes `slicedriver.New` and
`NewPtrSliceDriver` becomes `slicedriver.NewPtr`. For GORM (with item 8):
`gormdriver.New[T]()` uses the global database and
`gormdriver.NewWithDB[T](db)` takes one; `Get` and `NewGormDriver` go.
Sweep for others of the same shape (`user.RegisterType` is fine;
`notification.New` is already right) and include any you find. The CLI
scaffold (`cmd/iridium`, `iridium init`, `make:resource`) writes these
names into new apps: update its templates.

### 25. "Standalone", not "external"

Decided 2026-11-12. `app.RegisterExternalPages(...)`,
`GetExternalPages()` and anything else that says "external" for a page
outside a panel's chrome uses "standalone", as `panel.StandalonePages` and
item 23 do.

### 26. `AppEnv` is an enum

Decided 2026-11-12. `config.IridiumConfig.AppEnv` is a string compared
against "development", "dev", "local" and "test". Give it a named type with
exported values, so a typo does not compile. Keep reading the same strings
from the environment (the scaffold sets it from `APP_ENV`), and keep "unset
means production". Look at `InternalLogLevel` for the same treatment and do
it if it is as simple.

### 27. Take the plumbing out of `bootstrap`

Decided 2026-11-12, on the condition that it makes the internals better;
this is the last chance before the beta. Apps import `bootstrap` for
`OverrideView`, `OverrideStaticView`, `OverrideResolver`,
`RegisterNamedView` and `RegisterStaticView`, and find the registry
plumbing beside them (`MustResolveComponentFromResolvableWithContext`,
`RegisterActionContextFactoryAllRoutes`, `RegisterContextResolver`, ...).
Split the package so the functions apps are meant to call are what the
public package shows, and the registry Iridium's own packages use lives
somewhere apps do not import (an `internal` package if the import graph
allows it; `core/` packages call it heavily, so check for cycles first).
Start by listing who calls what. If the split would need the plumbing to
stay importable by apps (custom fields or views that register resolvers),
say so and propose the smallest public surface instead of forcing it.

### 28. Package names that do not collide

Decided 2026-11-12: do it, this can only be done now. Today
`core/field/components` and `core/table/column/components` are both
`package components`; `core/panel` and `core/page/panel` are both
`package panel`; actions are `core/action/actions` and `core/table/action`;
so every app aliases its imports (`tableComponents`, `tableFilter`,
`tableAction`, `panelPage`).

Rename so each package's own name is distinct and says what it holds, and
no app file needs an alias. A starting proposal (adjust for import cycles):

| Today | Proposed package |
|---|---|
| `core/field/components` (`components`) | `fields` |
| `core/table/column/components` (`components`) | `columns` |
| `core/table/filter` (`filter`) | `filters` |
| `core/table/action` (`action`) | `tableactions` |
| `core/page/panel` (`panel`) | `pages` |
| `core/page/panel/IPanel` | fold into `pages`, or a lower-case name |

`core/panel`, `core/action/actions`, `core/field/layout`,
`core/field/display`, `core/form` and `core/table` already have distinct
names.

**Show the owner the final mapping before moving anything**: one message,
a table like the one above. Then do it as one commit per package, with
`git mv` so history follows, and update the generators (`cmd/alias`,
`tools/generate_builders`, `cmd/iridium` scaffold), `AGENTS.md` and
`MAINTAINING.md`'s layout table in the same commit. Check `test/linkcheck`:
it names packages by import path.

### 29. `Sticky` and `Dismissible` on notifications

Accepted by the owner 2026-11-12.

Two builders with negative names that are easy to mix up, for two different
settings:

- `MustBeDismissed()` keeps the toast until the user closes it (the same as
  a timeout of zero), and forces the close button on.
- `NotDismissable()` hides the close button; the toast closes when its
  timeout ends.

Decision:

- `MustBeDismissed()` becomes `Sticky(on ...bool)`: it stays until closed.
  Not "Persistent": `Persist` already means "store in the notification
  centre".
- `NotDismissable()` becomes `Dismissible(on ...bool)`, a positive toggle:
  `Dismissible(false)` hides the close button. A sticky toast keeps its
  button whatever this says, as now.
- With item 19, `Timeout(0)` stays documented as the same as `Sticky()`.

Usage: substitution calls `MustBeDismissed()` 16 times and
`NotDismissable()` never.

### 30. One middleware builder per tier, and it adds

Accepted by the owner 2026-11-12.

Three tiers (`Middleware`, `PanelMiddleware`, `AuthMiddleware`), each with a
builder that replaces the list and an `Append…` twin that adds to it. Pages
have `Middleware` and `AppendMiddleware` too. The `Append…` forms are called
nowhere outside Iridium's own tests.

Decision: one builder per tier, and it adds. Calling `Middleware(...)` twice
runs both lists in order. Remove `AppendMiddleware`,
`AppendPanelMiddleware` and `AppendAuthMiddleware`.

Why add and not replace: these lists hold the security middleware
(recovery, security headers, CSRF, the session check). A second call that
silently replaced the first could drop one of them; a second call that adds
never can. `AGENTS.md` already warns against removing middleware from the
scaffold's list.

The change in meaning is the risk: code that calls `Middleware` twice
expecting the second to win now gets both. Nothing in this repository does,
but say so in the migration entry.

### 12. Shorter constructors

The owner asked for a recommendation on how to shorten constructors given
that each component has a `Resolvable` (what an app builds) and a `Concrete`
(what a view renders).

Decision: the builder is what apps write every day, so it gets the plain
name; the resolved form keeps its qualifier.

- `components.NewInputResolvable[Order]("Reference")` becomes
  `components.NewInput[Order]("Reference")`.
- `components.NewInputConcrete(...)` stays as it is. Only views and tests
  call the concrete constructors.
- Keep the `New` prefix. Dropping it (`components.Input[Order](...)`) reads
  slightly better but collides with type names: `tableAction.RowAction` is
  already a type, and a later rename of `InputResolvable` to `Input` would
  collide everywhere. `NewX` is idiomatic Go and never collides.
- Leave the type names (`InputResolvable[T]`) alone in this pass. Apps
  rarely write them now that the action types have aliases. Renaming the
  types is a larger, separate decision.
- The generated helpers (`FormInput`, `TextColumn`, ...) keep their names.

Scope: every `New…Resolvable` constructor in `core/field/components`,
`core/field/layout` (and `repeater`, `tabs`, `wizard`), `core/field/display`,
`core/table/column/components`, `core/table/filter`, `core/table/action`,
`core/widget`, plus `NewFormResolvable` and `NewTableResolvable` if the
owner agrees those belong in the set. `form.NewForm` and `table.NewTable`
already have short names.

The owner confirmed this: `NewInput`, with `NewInputConcrete` unchanged and
the type names left alone. It changes every example in `AGENTS.md` and
every app, so do it last.

`scripts/handoff/dropval.py` shows the bracket-aware rewrite used to drop the
fields' second type argument across the tree; the same approach works for a
rename (plain `sed` is enough when the name is unique).

## Candidates still undecided

Found on 2026-11-12; the owner has not ruled on these. **Do not start one
without the owner's say.**

- **F. The table's click and double-click modals.** `ClickModalTitle`,
  `ClickModalDescription`, `ClickModalSubmitLabel`, `ClickModalSize` and the
  same again for `DoubleClick…`: about twenty builders that restate what an
  action already has. Taking a configured action would remove them. A design
  change, not a rename.
- **H. Getters on other builder types.** `GetKey`, `GetSlug`, `GetLabel`,
  `GetColumnSpan`, `GetModelDriver`, `GetBulkActions` and similar show up
  in autocomplete among the builders. Item 15 does this for actions; the
  same could be done for columns, widgets, forms and tables.
- **I. `ctx.Get` without an error**, for callbacks such as `HiddenFn` that
  have nowhere to return one.
- **J. `SchemaColumns(…int)` beside `SchemaColumnsFixed(int)`.**

## Decided against

- **Shorthand builders stay** (owner, 2026-11-12): `ModalSM()`…`ModalFull()`
  beside `ModalSize(x)`; `Compact()`, `Mini()` beside `Density(x)`;
  `Primary()`, `Destructive()`, `Small()` and the rest beside `Style(x)` and
  `Size(x)`; `Success()`, `TopLeft()` and the rest on notifications; the
  padding and column shorthands on pages. Do not remove any of them.
- **`Operation` stays a string.** (The owner considers the create/edit
  distinction itself a smell; leave it alone.)
- **Lifecycle hooks do not get `Fn`** (see item 2).
- **Gates and policies are out of scope** (owner, 2026-11-12). They need a
  run of their own, and may not ship in the beta at all. Do not rename,
  move or tidy `bootstrap/auth/gate` or `bootstrap/auth/policy` here, beyond
  what a package move in item 27 or 28 forces.

## After the items

- Run the suite under both time zones and the generator `-check`.
- Report to the owner: the commits, the candidates F, H, I and J that still
  need a decision, anything in item 27 that could not be split, and
  what was not run (`-race`, JS tests, Playwright).
- The owner's apps are not migrated, and are not a constraint (see Goal).
  Substitution was migrated mechanically to commit `1810d43b0`'s API in a
  scratch copy during this work (187 rewrites plus seven unused imports); a
  patch of that may still be at `tmp/handoff/substitution-migration.patch`
  in this worktree. It is not committed, because it holds the app's code,
  and it predates everything after `1810d43b0`.
- The docs live in a separate repository, `iridium-specs`, and are not
  updated for anything on this branch.

## Things learned this session that will save time

- **The installed gopls (v0.21.1, built with Go 1.26) does not understand
  generic methods.** The `As` builders, `ctx.Set`, `ctx.GetAs` and
  `StateFnAs` are generic methods. Editors need a gopls built with Go 1.27.
- **A generic method has no argument completion in an editor**, because its
  parameter type is inferred. That is why the plain typed builders keep a
  concrete type and only the `As` twins are generic. Do not turn a plain
  builder into a generic method.
- **A type parameter constrained to a named type refuses an untyped
  literal** of the underlying type (a `map[string]any` literal where
  `templ.Attributes` is wanted). Another reason to keep builders
  non-generic.
- **Go compiles every method of every type a method signature names.** A
  builder that returns a differently-instantiated generic type forces that
  type's whole method set to compile for every model. `test/linkcheck`
  guards the linked size per model.
- **`go vet` stops at the first error per package**, so fixing call sites
  after a rename takes several rounds. `scripts/handoff/addas.py` is an example
  of a loop that reads vet's output and patches the call it points at.
- **Time-dependent tests must pass in both zones.** Compare against
  `config.Config.GetLocation()`, not a literal clock time.
