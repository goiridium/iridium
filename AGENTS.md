# Building apps with Iridium: a guide for agents

This file is for an agent working in an **application that uses Iridium**. Working on Iridium itself? Read
[MAINTAINING.md](https://github.com/goiridium/iridium/blob/main/MAINTAINING.md) in its repository instead.

Iridium is an admin panel framework for Go. You describe resources, tables, forms, actions and widgets with typed
Go builders; Iridium renders them with templ, swaps them with htmx and runs its widgets with Alpine.js. App code is
Go only: no JavaScript to write and no Node at runtime.

**Find the source.** The module's own files are the best reference, and they match the version the app uses:

```sh
IRIDIUM=$(go list -m -f '{{.Dir}}' github.com/goiridium/iridium)
ls "$IRIDIUM/docs"                          # behaviour notes: forms, auth, sessions, filters, assets
ls "$IRIDIUM/test/e2e/server/resources"     # a working app that uses nearly every feature
cat "$IRIDIUM/MIGRATING.md"           # breaking changes, when upgrading an app
```

Read a builder's doc comment before guessing what it does; most of them say exactly when they run and what they
refuse.

**Commands.** Install the CLI at the version the app uses, so its output matches the library:

```sh
go install github.com/goiridium/iridium/cmd/iridium@$(go list -m -f '{{.Version}}' github.com/goiridium/iridium)
```

| Command | What it does |
|---|---|
| `iridium init [path]` | A new project (default `./iridium`). Writes AGENTS.md and CLAUDE.md too; `--agents=false` skips them |
| `iridium make:resource Model [ModelPath] [Package]` | Scaffolds list, view, create and edit pages in `./iridium/resources/<package>_resource` (model read from `./models/<model>.go` by default). `--force` overwrites |
| `iridium make:agents [path]` | Rewrites this guide for the installed version, as `iridium_agents.md` beside an existing AGENTS.md; `--force` overwrites it |
| `go generate ./...` | Writes each package's alias file (`*_iridium.go`) from its `go:generate` line; see [Generated aliases](#generated-aliases) |
| `iridium prune:aliases ./...` | Strips the alias helpers nothing uses, so packages compile several times faster. `--dry-run` lists them first |
| `templ generate` | Only if the app has `.templ` views of its own |

---

## Short guide

1. **Boot with real keys and an explicit environment.** `AppKey` must decode to at least 32 bytes and
   `AppEncryptionKey` to exactly 32 (base64), or the app refuses to start. An unset `AppEnv` runs with production
   settings (secure cookies, HSTS, login throttling); set `AppEnv = config.EnvDevelopment` for local work only.
2. **Build a panel**, give it the standard middleware, and list its resources and pages in `PanelItems`.
3. **One resource per model**: `iridium make:resource Model` scaffolds the list, view, create and edit pages; then
   run `go generate ./...` for its [aliases](#generated-aliases), then add columns to `ListTable`, fields to
   `RecordForm` (create and edit) and display fields to `Details` (view). Prune the aliases once it compiles.
4. **Drivers**: call `gormdriver.SetGlobalDB(db)` once, then build each model's driver with `gormdriver.New[T]()`;
   configure it once and share it. Use `slicedriver.New(&rows, nil)` in tests.
5. **Access control lives in three places**: `CanAccess` on pages, navigation groups and resources,
   `Can`/`Hidden`/`Disabled` on actions, and the **driver** for which rows a user may see (`DriverFn` or
   `WithGlobalQuery`). Filters are not access control.
6. **Never return a raw error from a validation rule.** A rule's error text is shown to the user as it is; log the
   cause and return `rules.NewValidationError("message for the user")`.
7. **Saving**: a form's `Action` usually just calls `ctx.Save()`. Read submitted values with `ctx.FormModel()` or
   `ctx.Get(...)`, never from `ctx.Request.FormValue`.
8. **Test with `httptest`**: build the panel, `Initialize(mux)`, and check each page answers 200 (see
   [Testing your app](#testing-your-app)).
9. **Upgrading Iridium**: work through `MIGRATING.md`, starting with "Do these first".

Minimal app:

```go
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"

	"example.com/app/iridium/resources/order_resource"
	"example.com/app/models"
)

func main() {
	gormdriver.SetGlobalDB(openDB())

	cfg := config.New()
	cfg.AppName = "Back office"
	cfg.AppKey = mustEnv("APP_KEY")                     // openssl rand -base64 64
	cfg.AppEncryptionKey = mustEnv("APP_ENCRYPTION_KEY") // openssl rand -base64 32
	env, known := config.ParseEnv(os.Getenv("APP_ENV")) // "development" locally; unset in production
	if !known {
		log.Printf("APP_ENV %q is not an environment Iridium knows: running with production settings", os.Getenv("APP_ENV"))
	}
	cfg.AppEnv = env

	mux := http.NewServeMux()
	admin := panel.New(mux).
		ID("admin").
		Path("admin").
		PanelItems(order_resource.New(gormdriver.New[models.Order]())).
		Middleware(middleware.Recovery, middleware.SecurityHeaders, middleware.CSRF).
		PanelMiddleware(middleware.Compression, middleware.Spa, middleware.ErrorPages)

	if err := iridium.NewApp(cfg).RegisterPanels(admin).Serve(mux); err != nil {
		log.Fatal(err)
	}
}
```

---

## Full guide

### How Iridium works

- **Server-rendered.** Every page, table and form is rendered on the server with templ. htmx swaps fragments; Alpine
  runs small widgets (pickers, selects, menus). The browser never holds the source of truth.
- **Form state lives on the server.** A form keeps a draft on the server and a signed checkpoint in the page. A
  `Live()` field sends each change to the server, which re-resolves the form (visibility, options, other fields'
  values) and sends back what changed. A submit validates the draft, then runs your hooks.
- **SSE** carries notifications, live table refreshes and form refreshes to open pages. Streams are capped:
  `sse.MaxStreams` (10000) in all and `sse.MaxStreamsPerClient` (32) per signed-in user or anonymous browser, past
  which a new stream gets 503; an anonymous stream is renewed every `sse.AnonymousStreamLifetime` (30 minutes). Set
  them at boot.
- **Builders are generic over your model**: `form.New[Order](d)`, `fields.NewInput[Order]("Reference")`.
  The field name is the model's struct field name; nested and repeated fields use paths
  (`Items[0].Name`). A constructor is `New` plus the kind of component (`fields.NewInput`, `columns.NewText`,
  `filters.NewSelect`: the package already says column or filter), or plain `New` where the package names the
  component (`tablewidget.New`). The type it returns keeps its full name (`*columns.TextColumnResolvable[Order]`).
- Most builders have a `...Fn` twin that takes a callback (`Label` / `LabelFn`, `Hidden` / `HiddenFn`), evaluated
  per request with a typed context.
- Every on/off builder takes an optional bool: `Sortable()` turns it on, `Sortable(false)` off, so a condition passes
  straight through (`Required(isNew)`).

### Generated aliases

Every builder is generic over the model, so `fields.NewInput[Order]("Reference")` repeats the type on every line.
The alias generator writes short, typed helpers for one model into its package: `FormInput("Reference")`,
`TextColumn("Total")`, `SelectFilter("Status")`. This is the usual way to write tables and forms:

1. **One package per model.** The helpers have plain names (`Form`, `Table`, `FormInput`, `RowAction`, ...) and
   types named after the model (`OrderTable`, `OrderForm`, `OrderResource`), so two models in one package
   collide. Don't declare those names yourself: `make:resource` uses `New`, `ListTable` and `RecordForm`.
2. **Add the line** at the top of a file in that package (`make:resource` writes it), then run `go generate ./...`:

   ```go
   //go:generate go run github.com/goiridium/iridium/cmd/alias -type=Order -source=models/order.go
   package order_resource
   ```

   - `-type`: the struct. It is `any` for pages with no model.
   - `-source`: the file declaring it, relative to the module root. Leave it out when the struct is in the same file.
   - `-templates=form,table`: only those helpers. The default is all of them (`form`, `table`, `filter`, `action`,
     `resource`, `page`, `widget`, `general`).

   It writes `<file>_iridium.go` beside the file. Never edit that file; run `go generate` again instead.
3. **Write the code with the helpers:**

   ```go
   func ListTable(d driver.IDriver[models.Order]) *OrderTable {
   	return Table(d).Columns(
   		TextColumn("Reference").Sortable().Searchable(),
   		BadgeColumn("Status"),
   	).Filters(SelectFilter("Status").Options(statusOptions))
   }

   func RecordForm(d driver.IDriver[models.Order]) *OrderForm {
   	return Form(d).Schema(
   		FormInput("Reference").Required(),
   		FormSelect("Status").Options(statusOptions),
   	)
   }
   ```

   `OrderTable`, `OrderForm` and `OrderResource` are the generated types, and `FieldContext` and
   `TableCellContext` the callbacks' contexts. The pages are `ListPage(table)`, `ViewPage(form)`, `CreatePage(form)` and
   `EditPage(form)`, or `PanelTablePage`, `PanelFormPage` and `PanelFormRecordPage` with a name of your own.
   Every builder has a helper: `Form<Field>` for fields and layouts, `Display<Field>`, `<Kind>Column`,
   `<Kind>Filter`, `RowAction`, `BulkAction`, `HeaderAction`, `GroupedActions`, `MenuAction`, `Action` and
   `RecordAction` (page headers), `TableWidget`, `StatWidget`. The rest of this guide's examples are written in
   the `Order` model's package with them.
4. **Prune once it compiles:** `iridium prune:aliases ./...`. Go compiles every helper in every package whether
   it is used or not, and a pruned file compiles several times faster. A pruned file starts with
   `// Pruned by iridium prune:aliases`. If an `undefined:` error then names a helper (`FormSelect`), run
   `go generate` to restore them all, write the code, and prune again. Never write a missing helper by hand.

### Configuration

`config.New()` gives the defaults. The settings an app usually touches:

| Setting | What it does |
|---|---|
| `AppName`, `AppIcon`, `AppLocale`, `TimeZone` | Branding, language and the zone time fields show |
| `AppKey`, `AppEncryptionKey` | Required. Sign and encrypt cookies and form checkpoints. Rotating `AppKey` signs everyone out |
| `AppEnv` | `config.EnvDevelopment` or `config.EnvTest` relax the defaults; unset (`EnvProduction`) is production. `config.ParseEnv(os.Getenv("APP_ENV"))` reads development, dev, local, test or production |
| `AppHost`, `AppPort` | Where `Serve` listens. In production a busy port is an error |
| `CSPMode` | Strict Content Security Policy with nonces. Needs `middleware.SecurityHeadersCSP` in place of `SecurityHeaders` |
| `RootFileStoragePath`, `RootFileTempStoragePath` | Upload storage (default `./storage/files`, `./storage/tmp`) |
| `SessionMaxAge`, `Cookie*` | Session lifetime and cookie attributes |
| `LoginThrottle`, `TrustedProxies` | Sign-in limits; list your proxies or every client shares one address |
| `NotificationPosition` | Where toasts appear by default (top right); a user can override it (see [Notifications](#notifications)) |
| `BulkActionMaxSelection` | Most rows a bulk action takes (1000) |
| `HideConnectionNotifications` | Turns off the "Connection lost / restored / failed" toasts; live updates still reconnect. For apps in a phone's web view |

[Signing users in](https://docs.goiridium.dev/v1/docs/authentication/logins/user_auth) and [the login page](https://docs.goiridium.dev/v1/docs/authentication/logins/login_page) cover
sessions, sign-in and throttling in full.

**Languages.** Iridium ships en, fr, es, de, pt (and pt-br), ja, ko, zh (and zh-tw) and ar. To add a language or
drop some, install your own catalogue at startup, before the app initializes. Its locales are the ones requests
and the browser's language switcher can use; a missing key falls back to the second locale:

```go
i18n.SetTranslator(i18n.NewTranslator("en", "en", i18n.Catalog{
    "en": translations.En,
    "fr": translations.Fr,
    "it": italian, // map[string]string with every key of translations.En
}))
```

The date picker and the upload field use the language's own strings from flatpickr and FilePond when those
libraries have it. Copy a map from `i18n/translations` before changing it.

To translate your own labels, titles, descriptions, tooltips, tab names and option labels, set
`config.TranslateText = true` and add entries keyed by the text as you wrote it (`fr["Save changes"] =
"Enregistrer les modifications"`), or by keys you choose with an entry in each locale. Text without an entry
shows as written. Callbacks (`LabelFn`, ...) and text you build at run time call `i18n.Text(ctx, s)`.

**Serving.** `app.Serve(mux)` binds `AppHost:AppPort`, prints the banner and stops gracefully on SIGINT/SIGTERM.
A program that owns its process (a desktop shell, a test, a socket from systemd) binds the listener itself and
calls `app.ServeListener(ctx, mux, ln)`: no signal handler, no banner, and cancelling `ctx` stops it with the same
30-second drain. [Deployment](https://docs.goiridium.dev/v1/docs/deployment/) has both.

### Panels, pages and navigation

- `panel.New(mux).ID("admin").Path("admin")` serves under `/admin`. A panel needs a path of its own:
  `Path("")` and `Path("/")` panic. `NavStyle(panel.NavLeft)` and the `NavTop...` options shape the sidebar and top
  bar. The sidebar is the modern style by default: collapsed until hovered, opening over the content, with the top
  bar's controls in its bottom row and no top bar on a desktop. The notification bell, and any header action built
  with `.Priority()` (`panel.NewHeaderAction("alerts").Icon(icons.Siren).Tooltip("Alerts").Priority()`), stay in
  sight instead: entries above the user menu, showing their icon while the sidebar is collapsed.
  `SidebarStyle(panel.SidebarTraditional)` keeps it beside the content with a top bar (where `HideTopBar` and
  `RevealTopBar` apply).
- `PanelItems(...)` takes resources and pages. Pages (`core/page/pages`):
  - `pages.NewPanelTablePage[T](name, slug, table)`: a table.
  - `pages.NewPanelFormPage[T](name, slug, form)`: a form without a record (create).
  - `pages.NewPanelFormRecordPage[T](name, "{id}/edit", form)`: a form on one record (edit, view). Build a view
    page from display fields (see [Display fields](#display-fields)), not a disabled copy of the edit form.
  - `pages.NewCustomPanelPage(name, slug)`: your own content; `SubPages(...)` nests pages under it.
- Page options: `Title` / `TitleFn`, `Description`, `Operation(enum.FormOperationEdit.String())`, `CanAccess`,
  `HeaderWidgets` / `FooterWidgets`, `NavHidden`, `TabHidden`.
- Resources group pages: `resource.New[T]("Order").NavGroup("Sales").NavIcon(...)
  .Pages(list, create, edit, view)`. A resource has no driver: each page's table or form takes one.
- The sidebar and page tabs follow the order items are registered in (`PanelItems`, `Pages`, `SubPages`).
  `NavOrder(n)` / `TabOrder(n)` move one: lower first, and an item without one is at 1000.
- Related records (`/buildings/{building}/rooms/{room}`): `NestedPages`, `RecordParam` and `ClickRecordPage`, in
  [Nested pages](https://docs.goiridium.dev/v1/docs/pages/#nested-pages). Build links with `page.URL(r, routes.Set(...))`, not by hand.
- `CanAccess` called twice requires both checks to pass.
- `Middleware`, `PanelMiddleware` and `AuthMiddleware` add to their tier's list, as a page's `Middleware` does: a second
  call runs after the first, never instead of it, so it can't drop the security middleware an earlier one listed.
- A page whose `CanAccess` refuses the user leaves their sidebar and page tabs, along with what is beneath it.
  `NavShowDenied()` shows denied entries greyed out instead: on the panel for all of them, or on one page.
- `CanAccess` on a `PanelNavGroup` or a resource guards every page beneath it. The checks stack like middleware: a
  request must pass the group's, any parent group's and the page's own.
- `SkipAuth()` serves one page without the panel's `AuthMiddleware`. Its `SubPages` and `NestedPages` stay behind the
  login unless they call `SkipAuth()` too; the parent's `CanAccess` still guards them.
- List `middleware.Lang` before `middleware.Spa`: `PanelMiddleware(middleware.Lang, middleware.Spa, ...)`. `Spa`
  renders the page shell (its `lang` and the navigation) with the request it receives, so a locale resolved after
  it reaches the page content only.
- `middleware.ErrorPages` replaces error responses (404, 403, 500...) with a full page that links back to the
  panel's root. `middleware.ErrorPagesWithHome("/admin/orders")` sends that link somewhere else; outside a panel
  it is the only way to get a link. A custom error view reads the destination from `ErrorPageData.HomeURL` (or
  `page.ErrorHomeURL(ctx)` in a per-status view).
- `StandalonePages(...)` serves pages without the panel shell (sign-in, sign-up), as `RegisterStandalonePages` does
  outside every panel. The default view wraps the page in `root.StandaloneShell`: the panel's notification stream
  (toasts) and a `#content` that `ctx.Reload` and a form's reload after a save replace. A custom `ViewFn` gets them by
  rendering `@root.Root() { @root.StandaloneShell() { ... } }`. From a standalone page `ctx.Redirect` loads the
  page it names in full; a page outside every panel has no notification stream.

### Authentication

1. Your user type implements `user.IUser` (`GetID`, `GetIdentifier`, `GetPasswordHash`, `GetByID`,
   `GetByIdentifier`); register it with `user.RegisterType[User]()`.
2. Serve a login page and require sign-in:

   ```go
   p.StandalonePages(example.UserLoginPage()) // /admin/login; copy core/page/example/login.go to customise
   p.AuthMiddleware(middleware.RequireUserAccount)
   ```
3. In a form action, `ctx.LoginUser(identifier, password)` signs in (answers `ErrInvalidCredentials` or
   `ErrTooManyAttempts`), and `ctx.LogoutUser()` signs out. Sign out with an htmx request so the browser also clears
   saved table state.
4. Hash passwords with `HashPassword` from `core/context/ctxbase` (bcrypt cost 12). Implement
   `user.PasswordHashUpdater` to upgrade old hashes on sign-in.
5. `ctx.User()` gives the signed-in user in every callback context.
6. **Policies** group one model's checks; ask them with `gate.Can(ctx, "update", order)` (a table's select column
   asks `update` by default). Name every ability; a check gets the model as a pointer:

   ```go
   policy.RegisterTypedPolicy[Order](policy.For[Order]().
   	Ability("view", func(ctx ctxbase.CustomContext, o *Order) bool { _, ok := ctx.User(); return ok }).
   	Ability("refund", canRefund))
   ```
7. Sessions last `SessionMaxAge` from sign-in. To keep active users signed in, add
   `middleware.RefreshSession(middleware.RefreshOptions{})` after `RequireUserAccount`; it renews the session while
   the user keeps making requests, up to `AbsoluteMax` (24h by default, `middleware.NoAbsoluteMax` for none). See
   [Sessions](https://docs.goiridium.dev/v1/docs/authentication/logins/user_auth).

### Drivers and data access

- **GORM**: `gormdriver.SetGlobalDB(db)` once, then `gormdriver.New[T]()`, a new driver on that database; share the
  one you configure. `gormdriver.NewWithDB[T](db)` builds one on another database.
- **Slice**: `slicedriver.New(&rows, mu)`, for tests and in-memory data.
- **Scope rows per user or tenant in the driver**, never in filters:

  ```go
  // teamOrders is the driver for the signed-in user's team.
  func teamOrders(ctx ctxbase.CustomContext) (driver.IDriver[Order], error) {
  	u, ok := ctx.User()
  	if !ok {
  		return nil, errors.New("not signed in")
  	}
  	teamID := u.(*models.User).TeamID
  	return gormdriver.New[Order]().WithGlobalQuery(func(q *gorm.DB) *gorm.DB {
  		return q.Where("team_id = ?", teamID)
  	}), nil
  }

  list := Table().DriverFn(func(ctx *ctxdriver.TableResolve) (driver.IDriver[Order], error) {
  	return teamOrders(ctx)
  })
  edit := Form().DriverFn(func(ctx *ctxdriver.Resolve) (driver.IDriver[Order], error) {
  	return teamOrders(ctx)
  })
  ```

  Give every table and form of the model the scoped driver (actions take `DriverFn` too). A scoped `Update`,
  `Delete` or `Upsert` refuses records outside the scope, and a scoped `Upsert` refuses a composite primary key.
  A scoped `Create` or `Upsert` leaves the model's associations out (GORM would save them by their own keys,
  outside the scope); save related rows through their own scoped driver, or call `WithAssociations()` when the
  scope covers them.
- **Filters match exactly** by default (in the field's type). For partial or case-insensitive matching, a date
  range or a relation, register a query: `driver.WithFilter("Name", func(q *gorm.DB, f driver.Filter) *gorm.DB
  {...})`. See [Filters](https://docs.goiridium.dev/v1/docs/tables/filters/).
- A model implementing `core.IDAware` (`GetID() string`, `SetID(string)`) skips reflection for IDs.

### Tables

```go
Table(d).
	Columns(
		TextColumn("Reference").Sortable().Searchable(),
		TextColumn("Total").Sortable().Numeric(),
		BadgeColumn("Status"),
	).
	Filters(SelectFilter("Status").Options(statusOptions)).
	HeaderActions(HeaderAction("export").Label("Export").Callback(export)).
	RowActions(RowAction("refund").Label("Refund").
		Can(canRefund).RequiresConfirmation().Callback(refund)).
	BulkActions(BulkAction("archive").Label("Archive").Callback(archive)).
	PerPage(25, 50, 100)
```

- Columns: text, badge, icon, image, select (edits inline, refuses values outside its options) and custom. A
  column on a relation takes a dotted key (`"Customer.Name"`), which loads the relation; a column that reads a
  relation another way (a custom column's `StateFn`) names it with `Relationship("Customer")`.
- A text column formats its values as a display text field does: `Date()`, `DateTime()`, `Money("USD")`,
  `Limit(40)`, `Prefix`, `Suffix`, `Placeholder` (an empty cell), and `Numeric()`. They change what a cell shows,
  not how the column sorts or searches. `StateFn` computes a cell from its value as a string; `StateFnAs` reads
  the value as the type its callback names (`func(paid time.Time, ctx ...) string`).
- Filters: text, select, switch, tab, time. A **disabled** filter ignores request values and applies its default;
  a **hidden** one still takes them.
- Actions: header, row, bulk and grouped (a row menu). An action runs a `Callback` or opens a
  [modal form](#modal-forms); `Shortcut("E")` binds a key. `Can`, `Hidden` and `Disabled` refuse the action's
  routes, not only its button.
- A menu action (grouped actions, the user menu) can open a submenu instead of running anything:
  `MenuAction("status").Label("Set status").Submenu(MenuAction("draft").Callback(...), ...)`. Items group by
  `GroupName` and can have submenus of their own. The trigger's `Can`, `Hidden` and `Disabled` also refuse every
  item's route, and a trigger with no item shown is left out. A trigger with a `Callback`, `URL` or `ModalForm`
  panics. See
  [Submenus](https://docs.goiridium.dev/v1/docs/tables/actions/grouped_row_actions).
- `URL(url)` or `URLFn(ctx)` (per row) makes an action a link, an `<a href>` in a menu too, and
  `OpenInNewTab()` opens it in a new tab. The URL is used as given: build a panel link with `page.URL` or
  `ctx.PanelPath()`. `Link()` only styles a button that still runs its callback.
- A table's own callbacks (`PerPageFn`, `TitleFn`, `EmptyMessageFn`, ...) get a `*ctxdriver.Table`: the request and
  the table's search, filters, sort and page. A column's and a filter's callbacks get a `*ctxdriver.Column`.
- Behaviour: `InfiniteScroll()`, `Live()` (refreshes over SSE), `Poll`, `MultiSort`, `Persist`, `ClickRecordPage`,
  `ClickModalForm`, `RightClickContextMenu`.
- A row action's `ctx.Model` is never nil in its callback or its per-row callbacks (`Can`, `HiddenFn`, ...): a
  request for a record that no longer exists gets a 404 first.
- Bulk actions get the selected models in `ctx.Models`; a selection over `BulkActionMaxSelection` is refused.
- Header actions get the table's current search, filters, sort and page in `ctx.TableRequest` (an export can
  honour them); it is the user's request, so scope the rows in the driver as everywhere else.

### Forms

```go
var statusOptions = []Pair{
	collections.Option("open", "Open"),
	collections.Option("refunded", "Refunded"),
}

Form(d).
	Schema(
		FormInput("Reference").Required().MaxLength(32),
		FormSelect("Status").Options(statusOptions).Live(),
		FormInput("RefundReason").
			HiddenFn(func(ctx FieldContext) bool {
				status, _ := ctx.Get("Status")
				return status != "refunded"
			}),
		FormTime("ShipsOn"),
	).
	Action(func(ctx *ctxform.FormSubmit[Order]) error {
		_, err := ctx.Save()
		return err
	})
```

- **Fields**: input (text, email, password, number with `Numeric()`, URL), text area, select (`Multiple`,
  `SingleLine` to keep a multiple select's badges on one row that scrolls sideways, `Searchable`, `Native`, remote
  search with `SearchResultsUsing` plus `OptionLabelFromValue`), radio, switch, time, file upload, colour, range,
  custom, and key-value (`FormKeyValue`: rows of a key and a value saved into a
  `[]Pair` in row order, stored with `gorm:"serializer:json"`; rows are deletable unless `Deletable(false)`, and
  `Reorderable()` lets the user drag them; every row needs a key and keys must be distinct; see [Key-value](https://docs.goiridium.dev/v1/docs/forms/components/fields/key_value)).
- **Layout**: `FormGrid`, `FormCard`, `FormFieldSet`, `FormTabs` with `FormTab`, `FormWizard` with `WizardStep`,
  and `FormRepeater` (rows with `Reorderable`, `Deletable`,
  `Duplicable`, `FixedCount`; `MaxCount` is 100 by default, 0 allows no rows, and `repeater.NoMaxCount` lifts the cap).
  `SchemaColumnsFixed(n)` and `ColumnSpan...` set the grid (`ColumnSpanFullFn` decides per request); a wizard step's
  fields sit in a grid, as a tab's do.
- **Custom fields** (`FormCustom`) render only your component: its label, errors and live
  wiring are yours to render. A submission with no value under the field's name keeps the stored value;
  `ClearWhenOmitted()` empties it instead (a radio group with nothing picked, an unchecked checkbox), or render a
  hidden input with the field's name and the value `false` before a checkbox.
- **Colour fields** hold `#rrggbb` (lower case) or nothing: an empty one shows no colour and posts nothing, and its
  clear button empties it unless the field is `Required`, `Disabled` or `ReadOnly`.
- **Validation**: field builders (`Required`, `MinLength`, `MaxLength`, `Email`, `MinValue`, ...), `Rules(rules.X(...))`
  (adds to the field's rules) and `ValidateFn`. Every rule runs on the server.
- **Live fields**: `Live()` (with `Debounce` for text) re-resolves the form on change; `LiveOnBlur()` sends a
  text field's change once, when the user leaves it. In `HiddenFn`,
  `DisabledFn`, `OptionsFn` and other callbacks, read other fields with `ctx.Get("Field")` (a string) or
  `ctx.GetAs[int]("Field")` (typed), and change them from `AfterStateUpdated` with `ctx.Set("Field", value)`: the
  value may be typed (`ctx.Set("Age", 30)`, a time is written in the target's zone). `Set` returns an error,
  changing nothing, for a value the target can't hold ("abc" for an `Integer()` input), and runs the target's
  `AfterStateUpdated` but not its rules.
- **Typed callbacks** (`DefaultValue`, `AfterStateUpdated`, `FormatStateUsing`, `MutateStateBeforeFill`,
  `MutateStateBeforeValidation`) read the state as the field's own type: a `string`, or a `bool` for a switch, a
  `time.Time` for a time field, a `float64` for a range. Each has an `As` twin that reads it as the type its
  callback names: `Integer().AfterStateUpdatedAs(func(state int, ...) (int, error))`,
  `Multiple().DefaultValueAs([]string{"a"})`. `Schema` panics, when the form is built, on an `As` type the field
  can't hold (an `int` on a text input whose model field is a string) and on a callback that reads one value of a
  `Multiple()` or `Range()` field.
- **Lifecycle hooks**, in order:
  - `FillModel`: the record (or starting model) for the first render.
  - `FillState`: set draft state directly.
  - Field `MutateStateBeforeFill`: turn a loaded value into the field's value.
  - `AfterFill`: the last change before the first render.
  - Field `AfterStateUpdated`: each live change.
  - `MutateStateBeforeValidation`: on submit.
  - `BeforeAction`: after validation; an error aborts the write.
  - `Action`: the write.
  - `AfterAction`: after it commits.
- **Zero values**: a model from `FillModel` shows as it is, so a stored `0` selects the option `"0"`. Use a pointer
  (`*int`) for a field that should start empty. Only a create form without `FillModel` skips zeros.
- **Locked fields** (`Disabled`, `ReadOnly`, hidden) are refused if a request changes them, and keep their stored
  values on save. A form saves into the record it loaded, and fields the form doesn't show keep their values.
- **Selects keep a stored value that is no longer an option**, but refuse it on save, so the user must pick a valid
  one.
- **Time fields** hold a date (stored at midnight UTC), a date and time (`ShowTime`, an instant in the field's
  zone) or a time of day (`ShowTime().HideCalendar()`, stored on 0000-01-01 in UTC). A stored value nobody
  touched is saved unchanged. See [Time](https://docs.goiridium.dev/v1/docs/forms/components/fields/time).
- Options: `WarnOnUnsavedChanges`, `RerenderAfterSubmit`, `RequiresConfirmation`, `SubmitLabel`,
  `SuccessNotification` / `DisableSuccessNotification`.
- After a save: `ctx.Redirect(url)` (htmx navigation), `ctx.HardRedirect(url)` (full load) or `ctx.Reload()`.

### Modal forms

Any action can open a form in a modal instead of running a callback: table header, row and grouped actions, a
page's `Action` and `RecordAction`, and a row click (`ClickModalForm`, `DoubleClickModalForm`).

```go
RowActions(
	RowAction("edit").Label("Edit").
		ModalTitle("Edit order").ModalSubmitLabel("Save").ModalLG().
		ModalForm(Form(d).Schema( // with a driver, the form loads the clicked row
			FormInput("Reference").Required(),
			FormSelect("Status").Options(statusOptions),
		).Action(func(ctx *ctxform.FormSubmit[Order]) error {
			_, err := ctx.Save()
			return err
		})),
)

// A page header action: the form starts empty, as a create form does.
Action("new").Label("New order").ModalForm(Form(d).Schema(FormInput("Reference").Required()).
	Action(func(ctx *ctxform.FormSubmit[Order]) error {
		_, err := ctx.Save()
		return err
	}))
```

- **Which record:** from a row (row action, row click), a form with a driver loads that row and saves into it. From
  a header, the form starts empty.
- **After submit:** a successful submit closes the modal and redraws the page's tables. `RerenderAfterSubmit()`
  keeps it open; `ReloadModalParentAfterSubmit()` reloads the page instead, for a form that changes something
  outside a table. `ctx.Halt("...")` stops with a danger notification and keeps the modal open: use validation for
  what the user can fix.
- **Text and size:** `ModalTitle`, `ModalDescription` and `ModalSubmitLabel` (each with an `Fn` twin), and
  `ModalSize` or `ModalSM` to `ModalFull`. A row click has `ClickModalTitle` and the like.
- **Access:** the action's `Can`, `Hidden` and `Disabled` also guard the form's routes and live updates.
- **Another model:** a form over another struct (a `RefundRequest` the order's row action opens) is built in that
  struct's package with its own aliases, and passed in.
- Build a new form for each action, from a function, rather than sharing one form between actions or pages.

### Display fields

Show a record's values with display fields (`core/field/display`, aliases `Display...`), not disabled inputs or
custom components. They go in a form's schema like fields, so cards, grids and tabs lay them out, and a form can mix
them with inputs. A view page is a form of display fields:

```go
details := Form(d).Schema(
	FormCard("Summary").SchemaColumnsFixed(3).Schema(
		DisplayText("Reference").Copyable(),
		DisplayBadge("Status").
			VariantFn(func(status string, _ FieldContext) display.BadgeVariant {
				if status == "cancelled" {
					return display.BadgeDestructive
				}
				return display.BadgePrimary
			}),
		DisplayText("Total").Money("CAD"),
		DisplayText("PlacedAt").Label("Placed").DateTime(),
		DisplayIcon("Paid"), // a bool: check or cross
	),
	DisplayRepeater("Lines").Schema(
		DisplayText("Product"),
		DisplayText("Quantity").Numeric(),
	),
)
view := ViewPage(details) // "{id}/view", in the view operation
```

The view operation disables every field and hides the submit button, and the server refuses the form's submits and
live updates, so a view page may also show the edit page's form without running its `Action`. `HideFooter` only
hides the button.

- **Fields**: `DisplayText` (`Numeric`, `Money`, `Date` / `DateTime`, `Limit`, `Prefix` / `Suffix`, `Bulleted`, `URLFn`),
  `DisplayBadge` (`Variant` / `VariantFn`, `Color` / `ColorFn`, `Icon`), `DisplayIcon` (`IconFn`, `ToneFn`),
  `DisplayImage` (`URLFn`, `Circular`, `Size`), `DisplayColor`, `DisplayKeyValue` (a `[]Pair`, as `FormKeyValue` edits)
  and `DisplayRepeater` (each item of a slice or has-many field, with display fields in its `Schema`).
- **Shared options**: `Label`, `Tooltip`, `Description`, `Inline`, `Hidden` / `Visible`, `ColumnSpan...`,
  `Placeholder` (shown when there is no value), `Copyable` (text, badge, colour), and the `...Fn` variants.
- **Values**: a field shows the value at its name. `StateFn(fn)` / `StateArrFn(fn)` show a computed value instead, and
  `FormatFn(fn)` turns each value into its text (a badge's variant still sees the raw value). They run when the page
  renders, never on save.
- **Related records**: a dotted name shows a related record's value and loads the relation, as a column's does:
  `DisplayText("Customer.Name")`. `DisplayRepeater("Lines")` loads a has-many relation's rows. A missing related
  record shows the `Placeholder`.
- **Read-only**: a form holding display fields saves like any other; the browser sends nothing for them and only
  the inputs are saved. A submission forging a display field's value, or adding or removing rows of
  `DisplayKeyValue` and `DisplayRepeater`, is refused and changes nothing, related records included. They are not
  access control: hide what a user may not see with `HiddenFn`.
- **Images** in CSP mode load from the app's own origin and `data:` only; serve other images through the app.
- See [Display fields](https://docs.goiridium.dev/v1/docs/forms/components/display/) for the formatting rules and view overrides.

### File uploads

```go
FormFileUpload("Invoice").
	Path("invoices").
	StorageMaxFileCount(1).
	MaxSizeBytes(5 << 20).
	Accept([]string{"application/pdf"}).
	AllowedExtensions([]string{".pdf"}).
	Deletable()
```

- A new upload is temporary until the form saves; removing a stored file deletes it only after a save that no longer
  references it.
- A single-file field takes a replacement directly. Always set size, type and extension limits.
- A save checks each new upload again with the field's size, type, name and per-file `FileRules` limits as they
  stand for the submitted values, so a limit that reads another field (`AcceptFn`, `MaxSizeBytesFn`) still holds.
  It runs the other `FileRules` (counts, total size) on every file the saved value references.
- Stored files can be removed unless `Deletable(false)` (or `DeletableFn` returning false); then the uploader offers
  no remove or replace and the server refuses a save that drops one.
- `Multiple()` lets the field hold several files. Its value is then a list of file IDs: `AfterStateUpdatedAs` and
  `DefaultValueAs` with a `[]string` see every file.
- A record whose stored file has gone missing from storage can still be saved, and the user can remove the
  reference.
- `StorageMaxDirSize` is checked on upload and again on save, with every file the save stores.
- Uploads of a form that is never saved stay in `RootFileTempStoragePath`. Start the janitor once at boot to delete
  those older than a day: `files.NewLocalFileUploader(config.Config.RootFileTempStoragePath,
  config.Config.RootFileStoragePath, false).StartJanitor(config.Config.RootFileTempStoragePath)`.

### Notifications

```go
notification.New("Order refunded").Success().Description("The customer has been emailed.").Send(ctx)
notification.New("Export ready").Info().SendTo(users...)
```

`Send(ctx)` reaches the current user or browser over SSE; `SendTo` reaches signed-in users. For a notification
centre that keeps them, give the app a store with `PersistedNotifications(...)` and call `Persist(recipients...)`.
Keep action payloads small (an ID): over 8 KiB, the action is left off.

To let each user choose where their toasts go, have the user model implement `user.NotificationPositionProvider`.
Toasts sent to that user without a position of their own use it, and so do the toasts the browser shows on their
pages (request errors, a lost connection, copied values). An empty or unknown value falls back to
`NotificationPosition`. After the user changes it, call `notification.SyncDefaultPosition(u)` so pages they already
have open move too:

```go
func (u *User) GetNotificationPosition() enum.NotificationPosition { return u.ToastPosition }
```

All toasts on screen share one position: a toast with an explicit `.Position(...)` moves the whole stack there.

### Widgets

- `stats.New(slug)` (with `stats.NewStat`), `tablewidget.New(slug, table)`, `formwidget.New(slug, form)` and
  `chart.New[Ctx](slug)`.
- A chart takes `ChartData(map[string]any{"categories": ..., "series": []map[string]any{{"name": ..., "data": ...}}})`
  and a `ChartType` of `area` (the default), `line`, `bar`, `pie`, `donut`, `polarArea` or `radar`. Iridium draws
  it with Chart.js in the theme's colours; other option keys are ignored.
- Put them on a page with `HeaderWidgets(...)` or `FooterWidgets(...)`. A hidden widget also refuses its routes.
- A non-empty `Label` shows as the widget's heading.

### Views, assets and CSP

- [Assets](https://docs.goiridium.dev/v1/docs/customization/assets) covers registering CSS and JS, themes, favicons and Tailwind for your own views;
  [Security](https://docs.goiridium.dev/v1/docs/security) covers CSP mode.
- Custom templ components run under Alpine's CSP build when `CSPMode` is on: no template literals or globals such as
  `Object` in Alpine expressions; put the logic in a registered component's methods.
- Keep the same `x-data` on an element in every render. htmx morphs live updates, and an element that gains or
  loses `x-data` is replaced rather than morphed.
- A `class` passed in `Attributes(...)` (fields, layouts, columns, actions, filters, pages) joins the element's own
  classes. An element that is an Alpine component of Iridium's (a table, a card, a repeater, tabs, a wizard) drops
  an `x-data` passed that way, and asserts: put your component on an element inside or around it.
- Other attributes in a field's or an action's `Attributes(...)` win over the ones Iridium adds to run it: a Live
  field's `hx-trigger`, an action's `hx-post` or `hx-swap`, a link action's `target`. On an action yours also
  replaces an Alpine binding of the same attribute (a table action binds its route as `:hx-post`).
- A control whose value the server never keeps or renders carries `data-iridium-unretained`, as Iridium's password
  inputs do; form state then leaves the value the user typed alone across live updates. Give a custom view's
  control of that kind the same attribute.
- `bootstrap.OverrideStaticView(hooks.RootTop, component)` adds your own header, footer or content markup.
- Replace one of Iridium's views or resolvers with `bootstrap.OverrideView`, `OverrideStaticView` or
  `OverrideResolver` (names in `bootstrap/views` and `bootstrap/resolvers`). An override wins whenever it runs;
  a plain `Register...` call made before Iridium's own registration (some happen lazily, when the first field of a
  type is built) is replaced. Inside an override, `bootstrap.ViewFor`, `StaticViewFor` or `ResolverFor` returns
  the one it replaces, to wrap it.
- A component of your own (a field, widget or block with its own builder, resolver and view) registers and
  resolves through `bootstrap/extend`: `extend.RegisterContextResolver` turns the builder into the value its view
  renders, `bootstrap.RegisterNamedView` registers the view, and `extend.MustResolveConcreteWithContext` and
  `extend.MustResolveTypedView` resolve them when Iridium renders it.
- A table, its rows and a table widget have one view for every model (`*table.TableInstance`,
  `*table.TableRowInstance`, `*tablewidget.TableWidgetInstance`). A column's view can be overridden for one model
  (`*columns.TextColumnInstance[Order]`) or for every model's cells (`*columns.TextCell`), and a tab filter's
  likewise (`*filters.TabFilterConcrete[Order]`, `filters.ITabFilterView`).
- Change what a field does with its builders, or with `OverrideResolver` for its type
  (`*fields.InputResolvable[Order]`). On a field type of your own, Iridium calls `FieldNode()`,
  `Resolve`, `Copy` and the state and layout interfaces of `core/field` it implements, and no other method: a hook
  getter you define is never called.

### Testing your app

```go
func TestPanelServesItsPages(t *testing.T) {
	cfg := config.New()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{1}, 64))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32))
	cfg.AppEnv = config.EnvTest
	orders := []models.Order{{ID: 1, Reference: "A-1"}}
	mux := http.NewServeMux()
	admin := panel.New(mux).ID("admin").Path("admin").
		PanelItems(order_resource.New(slicedriver.New(&orders, nil)))
	iridium.NewApp(cfg).RegisterPanels(admin).Initialize(mux)

	// table/data serves the table's rows.
	for _, path := range []string{"/admin/order", "/admin/order/table/data", "/admin/order/create", "/admin/order/1/edit"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s = %d", path, rec.Code)
		}
	}
}
```

Never put real keys in tests. `AppEnv = config.EnvTest` turns off login throttling and secure-only cookies. For browser
tests, Iridium's own Playwright setup (`playwright.config.ts`, `test/e2e`) is a working template.

### Things to avoid

- Returning a raw `err` from a rule, or showing one in a notification: users see the text.
- Showing a record with a disabled form or custom components where a display field fits (`DisplayText`,
  `DisplayBadge`, ...).
- Trusting filters, hidden fields or the table state a request sends to limit what a user may see or do.
- Hand-building panel URLs; use the page's `URL`.
- Forms that read `ctx.Request.FormValue` (CRLF line breaks, unvalidated values).
- Removing middleware from the scaffold's list without knowing what it guards (recovery, security headers, CSRF).
- Editing files marked `GENERATED` or `*_iridium.go`; regenerate them instead (`go generate ./...`).
- Putting two models' aliases in one package, or writing a helper a prune removed (see
  [Generated aliases](#generated-aliases)).
