# Building apps with Iridium: a guide for agents

This file is for an agent working in an **application that uses Iridium**. Working on Iridium itself? Read
[MAINTAINING.md](https://github.com/goiridium/iridium/blob/main/MAINTAINING.md) in its repository instead.

Iridium is an admin panel framework for Go. You describe panels, pages, tables, forms, actions and widgets with typed
Go builders; Iridium renders them with templ, swaps them with htmx and runs its widgets with Alpine.js. App code is
Go only: no JavaScript to write and no Node at runtime. Data can live in a database (GORM), in memory or in files:
a form or table doesn't need a database.

**Find the source.** The module's own files are the best reference, and they match the version the app uses:

```sh
IRIDIUM=$(go list -m -f '{{.Dir}}' github.com/goiridium/iridium)
ls "$IRIDIUM/test/e2e/server/resources"     # a working app that uses nearly every feature
cat "$IRIDIUM/MIGRATING.md"                 # breaking changes, when upgrading an app
```

Read a builder's doc comment before guessing what it does; most of them say exactly when they run and what they
refuse. The e2e app shows features, not layout: it keeps several models in one package and uses the generic builders,
so follow this guide's layout and aliases instead. Behaviour notes (forms, auth, sessions, filters, assets) are at
[docs.goiridium.dev](https://docs.goiridium.dev).

**Commands.** Add the CLI to the app as a Go tool, so it is pinned in go.mod at the version the app uses and its output
matches the library (`go mod tidy` keeps it). Run it as `go tool iridium <command>`:

```sh
go get -tool github.com/goiridium/iridium/cmd/iridium
```

| Command | What it does |
|---|---|
| `iridium init [path]` | Writes `<path>/panels/admin_panel.go` (default path `./iridium`): the admin panel, its middleware, login page and user menu. With `--agents` (the default) it also writes AGENTS.md and CLAUDE.md at the Go module's root, as `make:agents` does |
| `iridium make:resource Model [ModelPath] [Package]` | Scaffolds a resource for a model in `<dir>/resources/<package>_resource`: a list page, its one entry in the sidebar, whose rows and buttons open the edit, view and create pages, and a `driver.go` keeping the records in memory behind one slice driver, or with `--driver gorm` in a database, whose `*gorm.DB` its `New` takes; `--dir` is the path given to `init` (default `./iridium`). The model's file (`./models/<model>.go` by default) gives its import path. The table's columns and the forms' fields come out empty for you to fill in. `--force` overwrites |
| `iridium make:agents [path]` | Writes this guide for the installed version as AGENTS.md, and a CLAUDE.md importing it, at the module's root. Rerun it after upgrading Iridium: it replaces the AGENTS.md it wrote. The app's own AGENTS.md or CLAUDE.md is kept, and the guide goes into `iridium_agents.md` or `iridium_claude.md` beside it; `--force` overwrites them, except a CLAUDE.md that links to AGENTS.md, which already reads as the guide |
| `go generate ./...` | Writes each package's alias file (`*_iridium.go`) from its `go:generate` line; see [Generated aliases](#generated-aliases) |
| `iridium prune:aliases ./...` | Strips the alias helpers nothing uses, so packages compile several times faster. `--dry-run` lists them first |
| `templ generate` | Only if the app has `.templ` views of its own |

**A new project.** `init` writes only the panel, so the rest is yours:

```sh
go mod init example.com/app
go get github.com/goiridium/iridium
go get -tool github.com/goiridium/iridium/cmd/iridium
go tool iridium init                        # iridium/panels/admin_panel.go
# write main.go (see Minimal app), your models in models/ and a user type
go tool iridium make:resource Order         # once models/order.go exists
go generate ./... && go build ./... && go tool iridium prune:aliases ./...
```

---

## Short guide

1. **Boot with real keys and an explicit environment.** `AppKey` must decode to at least 32 bytes and
   `AppEncryptionKey` to exactly 32 (base64), or the app refuses to start. An unset `AppEnv` runs with production
   settings (secure cookies, HSTS, login throttling); set `AppEnv = config.EnvDevelopment` for local work only.
2. **Lay the app out by panel** ([App layout](#app-layout)): one file per panel listing its pages, and one package
   per page or resource, each holding one struct and its [generated aliases](#generated-aliases).
3. **Write tables and forms with the aliases** (`Table`, `TextColumn`, `Form`, `FormInput`, ...), and prune them once
   the code compiles. A `make:resource` package already uses them, pages included (`ListPage`, `ViewPage`, ...).
4. **Pick the driver for where the data lives**: `gormdriver.New[T](db)` for a database, `slicedriver.New(&rows, &mu)`
   for data in memory or files. A form with no records to load (a settings page) needs no driver at all
   ([Forms without a database](#forms-without-a-database)).
5. **Access control lives in three places**: `Authorize` on pages, navigation groups and resources (a small
   `access` package of checks), `Authorize`/`Hidden`/`Disabled` on actions, and the **driver** for which rows a user may see. Filters are not access control.
6. **Saving**: with a driver, a form's `Action` calls `ctx.Save()`. Without one, read `ctx.FormModel()` and write it
   yourself. Never read `ctx.Request.FormValue`.
7. **Errors users see**: return `rules.NewValidationError("...")` from rules and `ctx.Halt("...")` from actions,
   never a raw error; log the cause.
8. **Background changes reach open pages** through SSE: give tables and forms stable IDs and call the broker
   ([Live updates](#live-updates-from-background-code)).
9. **Keep the security middleware** (`Recovery`, `SecurityHeaders`, `CSRF`) and test every page with `httptest`.
10. **Upgrading Iridium**: work through `MIGRATING.md`, starting with "Do these first".

Minimal app:

```go
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/iridium"

	"example.com/app/iridium/panels"
)

func main() {
	cfg := config.New()
	cfg.AppName = "Back office"
	cfg.AppKey = mustEnv("APP_KEY")                     // openssl rand -base64 64
	cfg.AppEncryptionKey = mustEnv("APP_ENCRYPTION_KEY") // openssl rand -base64 32
	env, known := config.ParseEnv(os.Getenv("APP_ENV")) // "development" locally; unset in production
	if !known {
		log.Printf("APP_ENV %q is not an environment Iridium knows: running with production settings", os.Getenv("APP_ENV"))
	}
	cfg.AppEnv = env

	app, err := iridium.NewApp(cfg) // an error names what the config is missing (the keys, say)
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	if err := app.RegisterPanels(panels.NewAdminPanel(mux)).Serve(mux); err != nil {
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
- **SSE** carries notifications and live refreshes to open pages. The config's `Streams` caps them (10000 in all
  and 32 per browser by default) and sets how often a panel authorizes them again.
- **Builders are generic over your model** (`form.New[Order](d)`, `fields.NewInput[Order]("Reference")`), and the
  aliases wrap them. A field name is the model's struct field name; nested and repeated fields use paths
  (`Items[0].Name`). A field, column, filter or layout without a `Label` shows its name in words: "First name" for
  `FirstName`, "Category ID" for `CategoryID`, "City" for `Address.City`.
- Most builders have a `...Fn` twin that takes a callback (`Label` / `LabelFn`, `Hidden` / `HiddenFn`), evaluated
  per request with a typed context. Every on/off builder takes an optional bool: `Sortable()` on, `Sortable(false)`
  off, so a condition passes straight through (`Required(isNew)`).

### App layout

```
main.go                      config, assets, user type; registers the panels
iridium/
  panels/admin_panel.go      func NewAdminPanel(mux) *panel.Panel: items, user menu, middleware (iridium init)
  panels/operator_panel.go   one file per panel
  access/access.go           Authorize checks: Can(perm), Admin, ...
  pages/<name>/              one package per page: a struct, its go:generate line, GetXxxPage()
  resources/<name>_resource/ one package per resource (iridium make:resource writes it)
  widgets/, views/           shared widgets and templ components
```

A panel file builds its item list and returns the panel:

```go
func NewAdminPanel(mux *http.ServeMux, db *gorm.DB) *panel.Panel {
	items := []pages.IPanelItem{
		overview.GetOverviewPage(),
		order_resource.New(db), // make:resource Order --driver gorm
		pages.NewPanelNavGroup("settings").NavLabel("Settings").NavIcon(icons.Settings).
			Authorize(access.Admin).NavigateToFirstChild().
			Children(general.GetGeneralSettingsPage(), mail.GetMailSettingsPage()),
	}
	return panel.New(mux).ID("admin").Path("admin").
		PanelItems(items...).
		UserMenu(userMenu()).
		StandalonePages(example.UserLoginPage()).
		Middleware(middleware.Recovery, middleware.SecurityHeaders, middleware.CSRF).
		PanelMiddleware(middleware.Compression, middleware.Spa, middleware.ErrorPages).
		AuthMiddleware(middleware.RequireUserAccount)
}
```

- **Naming:** each package exports `GetXxxPage()` (and `GetXxxForm()`, `GetXxxTable()` where other packages reuse
  them). Don't name a function after a generated type (`OrderForm`, `OrderTable`). A `make:resource` package uses
  `New`, `Driver`, `ListTable`, `RecordForm` and `Details`; every table, form and page gets its driver from
  `Driver()` (in `driver.go`: one shared slice driver, or GORM's on the `db` each function then takes; change it
  there to store the records elsewhere). Its sidebar entry opens the list, where a row opens its edit page and
  buttons (`open(ctx, page)`) lead to the others, which `NavHidden` keeps out of the sidebar. A save says so in a
  toast; a new record's goes back to the list.
- Build tables and forms in functions, never as shared package variables: an action's routes are tied to the
  table or page it is registered with, so each page gets its own definition.

### Generated aliases

Every builder is generic over the model, so `fields.NewInput[Order]("Reference")` repeats the type on every line.
The alias generator writes short, typed helpers for one struct into its package: `FormInput("Reference")`,
`TextColumn("Total")`, `SelectFilter("Status")`.

1. **One package per struct.** The helpers have plain names (`Form`, `Table`, `FormInput`, `RowAction`, ...) and
   types named after the struct (`OrderTable`, `OrderForm`, `OrderResource`), so two structs in one package collide.
2. **Add the line** at the top of a file in that package (`make:resource` writes it), then run `go generate ./...`:

   ```go
   //go:generate go run github.com/goiridium/iridium/cmd/alias -type=Order -source=models/order.go
   package orders
   ```

   - `-type`: the struct. `any` for a page with no model (a custom page, a form of loose fields).
   - `-source`: the file declaring it, relative to the module root. Leave it out when the struct is in this file.
   - `-templates=form,table`: only those helpers. The default is all of them (`form`, `table`, `filter`, `action`,
     `resource`, `page`, `widget`, `general`), which `-group=resource` also names.

   It writes `<file>_iridium.go` beside the file. Never edit that file; run `go generate` again instead.
3. **Write the code with the helpers.** Every builder has one: `Form<Field>` for fields and layouts,
   `Display<Field>`, `<Kind>Column`, `<Kind>Filter`, `RowAction`, `BulkAction`, `HeaderAction`, `GroupedActions`,
   `MenuAction`, `Action` and `RecordAction` (page headers), `TableWidget`, `StatWidget`, and the pages
   `PanelTablePage`, `PanelFormPage`, `PanelFormRecordPage`, `PanelCustomPage`, `ListPage`, `ViewPage`,
   `CreatePage`, `EditPage`. `FieldContext` and `TableCellContext` are the callbacks' contexts, `Pair` a
   `collections.Pair[string, string]`. The examples below are written in the `Order` package with them.
4. **Prune once it compiles:** `iridium prune:aliases ./...`. Go compiles every helper in every package whether it
   is used or not; a pruned file compiles several times faster and starts with `// Pruned by iridium
   prune:aliases`. If an `undefined:` error then names a helper (`FormSelect`), run `go generate` to restore them
   all, write the code, and prune again. Never write a missing helper by hand.

### Configuration

`config.New()` gives the defaults. The settings an app usually touches:

| Setting | What it does |
|---|---|
| `AppName`, `AppIcon`, `AppLocale`, `TimeZone` | Branding, language and the zone time fields show |
| `AppKey`, `AppEncryptionKey` | Required. Sign and encrypt cookies and form checkpoints. Rotating `AppKey` signs everyone out |
| `AppEnv` | `config.EnvDevelopment` or `config.EnvTest` relax the defaults; unset (`EnvProduction`) is production. `config.ParseEnv` reads development, dev, local, test, testing, staging or production (`EnvStaging` keeps the production defaults) |
| `AppHost`, `AppPort` | Where `Serve` listens. In production a busy port is an error |
| `ErrorReporter` | `func(r *http.Request, err error)`, told of each error that fails a request, or a part of a page that goes on without it, such as a widget (a panic is a `*report.Panic` with its stack: use `errors.As`), after it is logged: send it to your error tracker, without blocking |
| `Guard` | Says who a request's user is: `sessionguard.New(users)`, or your own (see Authentication) |
| `CSPMode` | Strict Content Security Policy with nonces. Needs `middleware.SecurityHeadersCSP` in place of `SecurityHeaders` |
| `RootFileStoragePath`, `RootFileTempStoragePath` | Upload storage (default `./storage/files`, `./storage/tmp`) |
| `SessionMaxAge`, `Cookie*`, `LoginThrottle`, `TrustedProxies` | Sessions, cookies and sign-in limits; list your proxies or every client shares one address |
| `NotificationPosition`, `HideConnectionNotifications` | Where toasts appear; hide the "Connection lost" toasts (for a phone's web view) |
| `BulkActionMaxSelection` | Most rows a bulk action takes, and "Select all" selects (1000) |
| `AnimationMode`, `HideLoadingBar` | How much the UI moves (full, reduced, none); hide only the bar across the top during requests (for pages that poll often) |

**Languages.** Iridium ships en, fr, es, de, pt (and pt-br), ja, ko, zh (and zh-tw) and ar. Install your own
catalogue at startup to add or drop some: `i18n.SetTranslator(i18n.NewTranslator("en", "en", i18n.Catalog{"en":
translations.En, "it": italian}))`, where a new language has every key of `translations.En`. To translate your own
labels, set `config.TranslateText = true` and add entries keyed by the text as you wrote it; callbacks and run-time
text call `i18n.Text(ctx, s)`. The catalogue is the process's; each app's default language is its `AppLocale`, so
code outside a request translates with the app's context: `i18n.T(app.Context(ctx), key)`. A user model
implementing `user.LocaleProvider` sees the panel in its own language (`middleware.Lang` asks the guard).

**Serving.** `app.Serve(mux)` binds `AppHost:AppPort` and stops gracefully on SIGINT/SIGTERM. A program that owns
its process (a desktop shell, a test, a socket from systemd) calls `app.ServeListener(ctx, mux, ln)` instead.

**Reading the config.** A config belongs to its app; nothing global holds it, so two apps can run in one process.
Each request carries its app's: read it with `config.From(r.Context())`, or `ctx.Config()` on an Iridium context.
Code outside a request (a job, a goroutine) that renders, sends notifications or reads the config takes it from
`app.Context(ctx)`. `Serve` and `ServeListener` give every request the app; a program serving the mux another way
wraps its handler in `app.Middleware`.

### Panels, pages and navigation

- **Panels:** `panel.New(mux).ID("admin").Path("admin")` serves under `/admin`; `Path("")` panics. The sidebar is
  the modern style by default (collapsed until hovered); `SidebarStyle(panel.SidebarTraditional)` keeps it beside
  the content with a top bar. While collapsed it shows only icons, so give each entry a `NavIcon`: one without shows
  its name's first letter. `NavTopTitle`, `NavTopDescription` and `ThemePath` brand it.
- **Pages** (`PanelItems(...)`, aliases in brackets):
  - a table: `PanelTablePage(name, table)`, at `<name>` beneath its parent; a resource's list is
    `ListPage(table)`, at the resource's own path (`/admin/order`);
  - a form without a record (create, settings): `PanelFormPage(name, form)`;
  - a form on one record (edit, view): `PanelFormRecordPage(name, form)`, at `{id}/<name>`;
  - your own content: `pages.NewCustomPanelPage(name, slug).Content(component)`, a templ component the panel
    wraps in its chrome. Header and footer widgets go around it (`FooterColumns` sets their grid).
- **Page options:** `Title` / `TitleFn`, `Description`, `Authorize`, `HeaderActions`, `HeaderWidgets` /
  `FooterWidgets`, `NavGroup`, `NavLabel`, `NavIcon`, `NavHidden`, `TabHidden`, `SubPages(...)` (child pages with
  tabs), `Route(pattern)` to change the generated route.
- **Navigation groups:** `pages.NewPanelNavGroup(slug).NavLabel(...).NavIcon(...).Children(...)`. Its `Authorize`
  guards every page beneath it, and `NavigateToFirstChild()` opens the first page the user may see.
  `pages.NewPanelNavLink(name, url)` adds a plain link. The sidebar follows registration order; `NavOrder(n)` /
  `TabOrder(n)` move one (lower first, 1000 by default).
- **Resources** group one model's pages: `Resource("Order").NavGroup("Sales").Pages(list, create, edit, view)`.
- **Route values:** related records (`/buildings/{building}/rooms/{room}`) use `NestedPages`, `RecordParam` and
  `ClickRecordPage` ([Nested pages](https://docs.goiridium.dev/v1/docs/pages/#nested-pages)). Read a value with
  `ctx.Param("building")` or `ctx.IntParam("building", 1, max)`, which refuses anything outside the range. Build
  links with `page.URL(r, routes.Set(...))`, never by hand. On a record page at `{id}` that shows a table (a
  `TableWidget`, say), `ctx.Param("id")` is the page's record in the table's driver and the row in a row's callbacks;
  `RecordParam("building")` gives the page's record a name to read in both.
- **Your own routes** (a download, an export): `CustomRoutes(func(mux wrapper.IMux) { mux.HandleFunc("download",
  h) })` registers them under the page with its middleware. Check the user's permission in the handler too. A file goes
  out as `h` writes it: do what can fail before the first write, and if it fails later, `panic(http.ErrAbortHandler)`
  shows the user a failed download rather than a file that ends early.
- **Header actions:** a page's `HeaderActions(Action("export")...)`; a record page's take `RecordAction`, whose
  callback gets the record. The panel's own `HeaderActions(panel.NewHeaderAction("alerts")...)` sit in the top bar
  (with `.Priority()`, above the user menu in the modern sidebar). The top bar keeps one line: on a phone, what
  doesn't fit goes into its "More" menu, the last action first and `Priority()` ones last.
- **User menu:**

  ```go
  func userMenu() *menu.MenuResolvable[*ctxpanel.PanelMenu, any] { // core/layout/menu
  	return panel.NewUserMenu().
  		LabelFn(func(ctx *ctxpanel.PanelMenu) (string, error) {
  			if u, ok := ctx.UserAs[*models.User](); ok {
  				return u.Name, nil
  			}
  			return "", nil
  		}).
  		Actions(
  			panel.NewMenuAction("settings").Label("Account settings").Icon(icons.Settings).
  				ModalTitle("Account settings").ModalForm(account.GetAccountSettingsForm()),
  			panel.NewMenuAction("logout").Label("Log out").Icon(icons.LogOut).RequiresConfirmation().
  				Callback(func(ctx *ctxpanel.PanelMenu) error { return ctx.LogoutUser() }),
  		)
  }
  ```
- **Middleware:** `Middleware`, `PanelMiddleware` and `AuthMiddleware` add to their tier, never replace it. List
  `middleware.Lang` before `middleware.Spa`. `middleware.ErrorPages` turns error responses, and panics beneath
  it, into a page linking to the panel's root; keep `middleware.Recovery` first for the rest. `StandalonePages(...)` serves pages without the panel shell (sign-in), and a page's
  `SkipAuth()` serves it without `AuthMiddleware`. The sidebar around such a page shows a guest only what else
  skips it.
- A page whose `Authorize` refuses the user leaves the sidebar and tabs; `NavShowDenied()` greys it out instead,
  unless it was denied as not found. `Authorize` called twice requires both, and group, resource and page checks
  stack.

### Authentication and access

1. The app's guard (`cfg.Guard`) says who a request's user is. For Iridium's own sign-in, set
   `cfg.Guard = sessionguard.New(models.Users{DB: db})`: `Users` is a `user.Provider` with `FindByID(ctx, id)` and
   `FindByIdentifier(ctx, identifier)`, each returning `nil, nil` for no such user (map `gorm.ErrRecordNotFound`;
   an error from `FindByID` answers 500). The user type implements `user.IUser`, whose `GetID()` is text
   (`user.FormatID(u.ID)` for an integer key, "" until saved), and `GetPasswordHash()` to sign in with a password;
   the provider's `*User` is the type `ctx.UserAs[*User]()` asks for. Give the provider
   `UpdatePasswordHash(ctx, u, hash)` to rehash old passwords at sign-in. When users sign in elsewhere (another
   framework's session, an SSO proxy), implement `guard.Guard` (`User(r)`, `LoginURL`, `Logout`) instead.
2. Serve a login page (`StandalonePages(example.UserLoginPage())`; copy `core/page/example/login.go` to
   customise) and require sign-in with `AuthMiddleware(middleware.RequireUserAccount)`. Only the page at `/login`
   is open to a guest by itself: one beneath it, such as `/login/reset`, calls `SkipAuth()`. Active users stay
   signed in: each request renews the session for `SessionMaxAge` once half has passed, up to a day after sign-in
   (`sessionguard.New(...).MaxLifetime(d)`, `RefreshWindow(d)` or `NoRefresh()` change that). What a page asks for
   by itself (a poll, a live refresh, its event stream) doesn't renew it, so for a screen nobody touches raise
   `SessionMaxAge` and `MaxLifetime`.
3. `ctx.LoginUser(identifier, password)` signs in from a form action (`ctxbase.ErrInvalidCredentials`,
   `ErrTooManyAttempts`) and `ctx.LogoutUser()` signs out, both through the guard; `sessionguard`'s
   `SignIn(w, r, u)` signs in a user the app identified itself (after sign-up). Hash passwords with
   `ctxbase.HashPassword` (bcrypt).
4. `ctx.UserAs[*User]()` gives the signed-in user as your type in every callback context (`ctx.User()` as
   `user.IUser`). A templ component, which has only the request's context, gets it with `guard.FromContext(ctx)`.
5. **Permissions:** give the user type a `Can(Permission) bool` (roles kept wherever the app keeps them), and put
   the checks pages use in one package:

   ```go
   package access

   func Can(p models.Permission) func(*ctxpanel.PanelPage) (auth.Response, error) {
   	return func(ctx *ctxpanel.PanelPage) (auth.Response, error) {
   		u, ok := ctx.UserAs[*models.User]()
   		return auth.AllowIf(ok && u.Can(p)), nil
   	}
   }

   func Admin(ctx *ctxpanel.PanelPage) (auth.Response, error) {
   	u, ok := ctx.UserAs[*models.User]()
   	return auth.AllowIf(ok && u.IsAdmin()), nil
   }
   ```

   Every page, group and resource then names its check: `Authorize(access.Can(models.PermSettings))`. An action's
   `Authorize` takes its own context type; keep the permission logic in methods on the user so both use it.
   `Authorize` takes a check that returns an `auth.Response` (`bootstrap/auth`) and an error: `auth.AllowIf(ok)`,
   `auth.Allow()`, `auth.Deny(message)` (403, the message shown to the user in place of the generic one; translate
   it), `auth.DenyAsNotFound()` (404, and left out of the sidebar even with `NavShowDenied`, for what the user
   mustn't know exists, such as another tenant's record on a record page), or `auth.DenyWithStatus(status, message)`
   for another client error. Return an error when the check itself fails (a query for the user's team): the request
   fails as any callback's error fails it, and is never allowed; the sidebar or button it decides fails the page
   rather than show. `auth.AllowWhen(check)` turns a `func(ctx) bool` that can't fail into one (true allows, false
   denies with 403).
6. **Per-record rules** (who may refund this order) go in the action's `Authorize` or callback, calling a method on the
   user. Don't use the `gate` and `policy` packages: they are unsupported during the alpha. A table's select
   column is read-only until you give it `AuthorizeUsing`.

### Drivers and data access

- **GORM:** `gormdriver.New[T](db)` builds a driver on `db`; share the one you configure. Pass the `*gorm.DB` to
  the code that builds your panels, as you pass it to your own queries and user lookups.
- **Relations that point back** (a category's `Parent *Category` and `Children []Category`, `Book.Reviews []Review`
  with `Review.Book *Book`) are fine, and a record shows and saves what it was loaded with. Forms and tables write all
  that a record holds, so one that holds itself (its own parent, or a book whose `Reviews[0].Book` is that same
  book) fails the request with an error that says where. Load one side of the two, as GORM's preloads do, or tag the
  field `form:"-" json:"-"`. A model that embeds itself, or has an interface field (a `map[string]any`, say), still
  stops the app as it starts. A map type with JSON methods of its own, such as `datatypes.JSONMap`, doesn't: a text
  area edits it as its JSON, as it does a `datatypes.JSON`.
- **Saving related records:** an edit form's save also saves its edits to them (a `Customer.Name` field, a repeater
  over `Lines`), one level deep. Calling `Update` yourself saves only the record's columns unless the context names
  the relationships: `d.Update(driver.WithRelations(ctx, "Lines"), order)`. Name only relationships the model holds as
  loaded: a named list left nil has all its rows deleted.
- **Zeros in new records:** GORM stores a column's default over any zero it's given. A form names the ones it shows;
  code of yours that creates a record does it with `d.Create(driver.WithZeros(ctx, &p.Active), p)`.
- **GORM's hooks** (`BeforeSave`, `AfterDelete`, ...) run on the record for an edit and a delete too, as with `db.Save`:
  what `BeforeSave` sets is saved, and an error from it refuses the save. An edited record holds only the
  relationships the form's fields read, so load the others in the hook.
- **Slice:** `slicedriver.New(&rows, &mu)` serves a slice the app keeps in memory or loads from files, in
  production as well as tests. Pass the mutex the rest of the app locks around the slice. Its callbacks
  (`WithGlobalQuery`, `WithFilter`, `WithSearch`, `WithSort`) run under that lock: don't lock it again in them.
- **Build the driver per request** with `DriverFn` when it depends on the user or the route. This also scopes rows
  per user or tenant, which belongs in the driver, never in filters:

  ```go
  Table().DriverFn(func(ctx *ctxdriver.TableResolve) (driver.IDriver[Channel], error) {
  	site, err := ctx.IntParam("site", 1, 999)
  	if err != nil {
  		return nil, err
  	}
  	return slicedriver.New(&store.Channels, &store.Mu).
  		WithGlobalQuery(func(get func(int) *Channel, n int) []int {
  			var keep []int
  			for i := range n {
  				if get(i).Site == site {
  					keep = append(keep, i)
  				}
  			}
  			return keep
  		}), nil
  })
  ```

  With GORM, `gormdriver.New[Order](db).WithGlobalQuery(func(q *gorm.DB) *gorm.DB { return q.Where("team_id = ?",
  teamID) })`. Give every table, form and action of the model the scoped driver. A scoped `Update`, `Delete` or
  `Upsert` refuses records outside the scope; a scoped `Create`, `Update` or `Upsert` leaves associations out unless you
  call `WithAssociations()`.
- **Filters match exactly** by default, a text filter's value without the spaces around it. For partial matching, a
  range or a relation, register the driver's own:
  `WithFilter("Name", ...)` (a `*gorm.DB` query, or a `func(*T, driver.Filter) bool` on a slice driver).
- A model's key is its field named `ID`, which a table requires. A key with another name in the database keeps it with
  a tag: ``ID string `gorm:"primaryKey;column:code"` ``. A model implementing `core.IDAware` (`GetID() string`,
  `SetID(string)`) skips reflection for its ID, and needs the field all the same.

### Tables

```go
Table(d).
	Columns(
		TextColumn("Reference").Sortable().Searchable(),
		TextColumn("Total").Sortable().Numeric(),
		BadgeColumn("Status").Options(statusOptions),
	).
	Filters(SelectFilter("Status").Options(statusOptions)).
	HeaderActions(HeaderAction("export").Label("Export").Callback(export)).
	RowActions(RowAction("refund").Label("Refund").
		Can(canRefund).RequiresConfirmation().Callback(refund)).
	BulkActions(BulkAction("archive").Label("Archive").Callback(archive)).
	PerPage(25, 50, 100)
```

- Columns: text, badge, icon, image, select (edits inline, refuses values outside its options) and custom. A
  dotted key (`"Customer.Name"`) loads the relation; a column that reads one another way names it with
  `Relationship("Customer")`.
- A text column formats like a display text field: `Date()`, `DateTime()`, `Money("USD")`, `Limit(40)`, `Prefix`,
  `Suffix`, `Placeholder`, `Numeric()`. `Numeric()` groups thousands, so leave it off years and codes (1,871).
  `Date()` and `DateTime()` write the date as the reader's language does; a layout of your own
  (`Date("Jan 2, 2006")`) has English month names in every language.
  `StateFn` computes a cell as a string; `StateFnAs` reads the value as the type its callback names.
- A field that holds a list (`Tags []string`) shows its items joined with commas in a text column, and as a badge
  each in a badge column, whose `VariantFn` and `CustomColorFn` are asked about each. `StateFn` gets the joined text,
  and the items in `ctx.Values`.
- A model's bool shows as "true" or "false" in the reader's language, in columns and display fields, unless a
  `StateFn` or `FormatFn` maps it; callbacks get `"true"` and `"false"`. For a tick, use an icon column or `DisplayIcon`.
- **Enums:** a named string type (`type Genre string`) works as a string in fields, filters and columns. A select
  takes its options as `Pair`s; give a text or badge column, or a display text or badge, the same `Options` and it
  shows the stored key's label. Its callbacks (`VariantFn`, `CustomColorFn`) still get the key.
- Filters: text, select, switch, tab, time. A **disabled** filter ignores request values; a **hidden** one still
  takes them.
- Actions: header, row, bulk and grouped (a row menu), running a `Callback` or opening a
  [modal form](#modal-forms). `Shortcut("E")` binds a key. `Authorize`, `Hidden` and `Disabled` refuse the action's
  routes, not only its button. `URL` / `URLFn` makes an action a link (`OpenInNewTab()`). An action's, button's or
  menu's `XFn` callback returns an error after its value (`HiddenFn(func(ctx *ctxaction.Action) (bool, error))`);
  one that fails, `HiddenFn` and `DisabledFn` included, fails the request, and the action's routes refuse.
- `RequiresConfirmation()` asks before an action runs, by its label ("Refund?", with a "Refund" button; a bulk action
  counts its rows). `ConfirmationTitle`, `ConfirmationMessage` and `ConfirmationButtonLabel` set the words.
- While rows are selected, a bar above them counts them and has "Select all N", which selects every row matching the
  table's filters and search, on every page. They stay selected when the filters change, and a bulk action runs on
  exactly the rows selected. With more matches than `BulkActionMaxSelection` the button is greyed, the reason beside it.
- A menu action can open a submenu: `MenuAction("status").Submenu(MenuAction("draft").Callback(...), ...)`. A
  trigger with a `Callback`, `URL` or `ModalForm` panics; its `Shortcut` opens the submenu.
- Order: `DefaultSort("CreatedAt", driver.Descending)` orders rows until the user sorts by a column; the field need
  not be a column. Without one, rows come in the driver's order (by ID).
- Behaviour: `InfiniteScroll()` (one scrolling list whose scrollbar stands for every row the driver's `Total`
  counts; only the pages near the reader stay loaded), `Live()` (refreshes over SSE; `LivePulse(false)` stops its
  indicator flashing), `Poll`, `MultiSort`, `Persist`, and what a row click does: `ClickRecordPage`,
  `ClickModalForm`, `DoubleClickModalForm`, `ClickToSelect`, `RightClickContextMenu`.
- Callbacks get typed contexts: a table's own (`TitleFn`, `EmptyMessageFn`) a `*ctxdriver.Table`, a column's or
  filter's a `*ctxdriver.Column`, a cell's (`StateFn`, `CellTooltipFn`) a `TableCellContext`. Each returns an error
  after its value (`StateFn(func(value string, ctx TableCellContext) (string, error))`), which fails the request as
  a form field callback's does. A row action's `ctx.Model` is never nil; bulk actions get `ctx.Models`; header
  actions get the table's search, filters and sort in `ctx.TableRequest`.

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
			HiddenFn(func(ctx FieldContext) (bool, error) {
				status, _ := ctx.Get("Status") // an error while Status is empty or refused
				return status != "refunded", nil
			}),
		FormTime("ShipsOn"),
	).
	Action(func(ctx *ctxform.FormSubmit[Order]) error {
		_, err := ctx.Save()
		return err
	})
```

- **Fields**: input (text, email, password, `Numeric()`, URL), text area, select (`Multiple`, `Searchable`,
  `Native`, remote search with `SearchResultsUsing` plus `OptionLabelFromValue`), radio, switch, time, file upload,
  colour, range, custom (`FormCustom`: you render its label, errors and wiring, and its input's `name` is
  `ctx.FieldPath()`: `Phones[0].Kind` in a repeater's row) and key-value (`FormKeyValue`: rows saved into a `[]Pair`,
  stored with `gorm:"serializer:json"`).
- **Layout**: `FormGrid`, `FormCard`, `FormFieldSet`, `FormTabs` with `FormTab`, `FormWizard` with `WizardStep`,
  and `FormRepeater` (`Reorderable`, `Deletable`, `Duplicable`, `FixedCount`; `MaxCount` is 100 by default).
  `SchemaColumnsFixed(n)` and `ColumnSpan...` set the grid.
- **Validation**: field builders (`Required`, `MinLength`, `Email`, `MinValue`, ...), `Rules(rules.X(...))` and
  `ValidateFn`. Every rule runs on the server. A rule reads other fields with `ctx.Get("Field")`, or typed with
  `ctxrules.Value(ctx, "Field", reflect.TypeFor[int]())` when the type is only known at run time; it never gets the
  form's model, which can't hold input that hasn't passed its rules. `ValidationMessages` words a field's messages
  itself, by the message's catalogue key; a message may keep the rule's argument (`%d`) or leave it out, and keys it
  doesn't list keep the catalogue's wording. A custom rule that builds its message with `rules.Message(ctx, key,
  args...)` can be reworded the same way.

  ```go
  FormInput("SKU").Required().MaxLength(12).ValidationMessages(map[string]string{
  	"validation.required":   "Every product needs a SKU",
  	"validation.max_length": "A SKU has at most %d characters",
  })
  ```
- **A value no other record may have** (an email, a SKU): `Unique()` on the field, and a unique index on its column.
  `Unique` asks the form's driver, leaves out the record being edited and tells the user "This value is already
  taken". The index is the guarantee: two people saving one value at the same moment both pass the check, and the one
  the index refuses sees the general error. The field must be a column of the form's model.
- **A related record** (a review's book): a select on the foreign key, with the other model's records as options
  keyed by ID as a string; the value is saved into the `uint` field.

  ```go
  FormSelect("BookID").Label("Book").Required().Searchable().
  	OptionsFn(func(FieldContext) ([]Pair, error) { return bookOptions() }) // collections.Option(id, title) per book, and the query's error
  ```

  For a table too large to list, use `SearchResultsUsing` and `OptionLabelFromValue` instead. Show the related
  name in tables and views with a dotted column (`TextColumn("Book.Title")`).
- **Callback errors**: a field's, layout's, display field's or form's `XFn` callback returns its value and an
  error (`LabelFn(func(ctx FieldContext) (string, error))`); a rule's returns its argument, whether it runs, and
  an error (`InFn(func(ctx FieldContext) (allowed []string, run bool, err error))`). An error fails the request:
  nothing is validated or saved, the user sees the generic error (a toast, the error page for a page load, or the
  widget's place on the page for a form widget), and the log names the field and setter (`Items[0].Name.LabelFn:
  ...`). Return `ctx.Halt(msg)`'s error to halt the form with a message instead.
- **Live fields**: `Live()` (with `Debounce`) or `LiveOnBlur()` re-resolves the form on change. In callbacks read
  other fields with `ctx.Get("Field")` or `ctx.GetAs[int]("Field")`, and change them from `AfterStateUpdated` with
  `ctx.Set("Field", value)`, which refuses a value the target can't hold.
- **Paths**: `Get`, `GetAs` and `Set` take a path relative to the layout the field sits in: a layout's name steps
  into it and `..` steps out (`"../Details/LastName"`). Code that knows the model's field but not the form's layout
  asks for the path with `ctx.PathOf("Items[1].Name")` (in a rule, `ctxrules.PathOf(ctx, ...)`), which skips the
  grids, sections and tabs between. When the form has no field there, the error wraps `ctxform.ErrNoField`; test it
  with `errors.Is`, never the message.
- **Typed callbacks** (`DefaultValue`, `AfterStateUpdated`, `FormatStateUsing`, `MutateStateBeforeFill`,
  `MutateStateBeforeValidation`) read the state as the field's own type (`string`, `bool` for a switch,
  `time.Time`, `float64` for a range); each has an `As` twin that reads the type its callback names. `Schema`
  panics at build time on a type the field can't hold.
- **Lifecycle**: `FillModel` (the record or starting model) → `FillState` → field `MutateStateBeforeFill` →
  `AfterFill` → field `AfterStateUpdated` (each live change) → on submit `MutateStateBeforeValidation` → validation
  → `BeforeAction` (an error aborts) → `Action` → `AfterAction`.
- **Saved values**: a form saves into the record it loaded, and fields it doesn't show keep their values.
  `Disabled`, `ReadOnly` and hidden fields refuse changes and keep their stored values. A select keeps a stored
  value that is no longer an option, shows it as "No longer available" and refuses it on save. A stored `0` shows
  as `0`, and a stored empty value stays empty: `DefaultValue` is for new records (and empty fields of a `FillModel`
  model), and doesn't come back once the user empties the field. A new record is stored as its form shows it, over a
  column's default too: under `gorm:"default:true"` a switch left off is stored as `false`, so give the field
  `DefaultValue(true)` to start it on. An input left empty gets the column's default. A text input drops the spaces
  around what was typed, before its rules run; `KeepSpaces()` keeps them, as a password and a text area do.
- **Time fields** hold a date (midnight UTC), a date and time (`ShowTime`) or a time of day
  (`ShowTime().HideCalendar()`); see [Time](https://docs.goiridium.dev/v1/docs/forms/components/fields/time).
- **Options**: `WarnOnUnsavedChanges`, `RerenderAfterSubmit`, `RequiresConfirmation`, `SubmitLabel`,
  `SuccessNotification`, `DisableSuccessNotification`. After a save, in `AfterAction`: `ctx.Redirect(url)`,
  `ctx.HardRedirect(url)`, `ctx.Reload()`, or `ctx.RefreshWidget(name)` for one widget of the page.

#### Forms without a database

A settings page edits a struct the app stores itself (a config file, an in-memory store). The form gets no driver:
`FillModel` reads the current values and `Action` writes what was submitted.

```go
type MailSettings struct {
	Host string
	Port int
	TLS  bool
}

func GetMailSettingsPage() pages.IPanelPage {
	return PanelFormPage("mail", GetMailSettingsForm()).
		Title("Mail").NavGroup("Settings").Authorize(access.Admin)
}

func GetMailSettingsForm() *MailSettingsForm {
	return Form().
		FillModel(func(ctx *ctxform.FormSubmit[MailSettings]) (*MailSettings, error) {
			return config.Mail(), nil // a copy, read under the store's lock
		}).
		Schema(
			FormInput("Host").Required(),
			FormInput("Port").Integer().MinValue(1).MaxValue(65535),
			FormSwitch("TLS"),
		).
		Action(func(ctx *ctxform.FormSubmit[MailSettings]) error {
			m, err := ctx.FormModel()
			if err != nil {
				return err
			}
			return config.SaveMail(*m) // writes the file; an error shows as a failed save
		})
}
```

`ctx.Save()` needs a driver: without one, always write the model yourself. A form of loose fields with no struct of
its own uses `-type=any`.

### Modal forms

Any action can open a form in a modal instead of running a callback: table header, row and grouped actions, a
page's `Action` and `RecordAction`, a user-menu action, and a row click (`ClickModalForm`, `DoubleClickModalForm`).

```go
RowAction("edit").Label("Edit").
	ModalTitle("Edit order").ModalSubmitLabel("Save").ModalLG().
	ModalForm(Form(d).Schema( // with a driver, the form loads the clicked row
		FormInput("Reference").Required(),
		FormSelect("Status").Options(statusOptions),
	).Action(func(ctx *ctxform.FormSubmit[Order]) error {
		_, err := ctx.Save()
		return err
	}))
```

- **Which record:** from a row, a form with a driver loads that row and saves into it. From a header or menu, it
  starts empty (or from its `FillModel`). A form for **another model** on a row ("Add comment" on a post) needs
  `Operation("create")`, or `Operation("edit")` when both structs are the same record: without either, the app
  doesn't start. A create form has no record; its callbacks read the row's ID with `ctx.Param("id")`.
- **After submit:** the modal closes and the page's tables redraw. `RerenderAfterSubmit()` keeps it open;
  `ReloadModalParentAfterSubmit()` reloads the page instead. `ctx.Halt("...")` shows a danger notification and keeps
  the modal open: use validation for what the user can fix.
- **Text and size:** `ModalTitle`, `ModalDescription`, `ModalSubmitLabel` (each with an `Fn` twin), and `ModalSize`
  or `ModalSM` to `ModalFull`. A row click has `ClickModalTitle` and the like.
- The action's `Authorize`, `Hidden` and `Disabled` also guard the form's routes. A form over another struct is built in
  that struct's package and passed in.

### Display fields

Show values with display fields, not disabled inputs. They go in a form's schema like fields, so cards, grids and
tabs lay them out. A view page is a form of display fields:

```go
details := Form(d).Schema(
	FormCard("Summary").SchemaColumnsFixed(3).Schema(
		DisplayText("Reference").Copyable(),
		DisplayBadge("Status").Options(statusOptions).
			VariantFn(func(status string, _ FieldContext) (display.BadgeVariant, error) {
				if status == "cancelled" {
					return display.BadgeDestructive, nil
				}
				return display.BadgePrimary, nil
			}),
		DisplayText("Total").Money("CAD"),
		DisplayIcon("Paid"), // a bool: check or cross
	),
	DisplayRepeater("Lines").Schema(DisplayText("Product"), DisplayText("Quantity").Numeric()),
)
view := ViewPage(details) // "{id}/view", in the view operation
```

- **Fields**: `DisplayText` (`Numeric`, `Money`, `Date` / `DateTime`, `Limit`, `Prefix` / `Suffix`, `Bulleted`,
  `URLFn`), `DisplayBadge` (`Variant` / `VariantFn`, `Color`, `Icon`), `DisplayIcon`, `DisplayImage`, `DisplayColor`,
  `DisplayKeyValue` and `DisplayRepeater`. Shared: `Label`, `Tooltip`, `Placeholder` (no value), `Copyable`,
  `ColumnSpan...`, `HiddenFn`.
- `StateFn` shows a computed value and `FormatFn` formats each value, at render only. A dotted name
  (`"Customer.Name"`) loads the relation.
- The view operation disables every field and the server refuses its submits. A forged display value is refused
  and changes nothing; display fields are still not access control, so hide what a user may not see.

### File uploads

```go
FormFileUpload("Invoice").
	Path("invoices").
	StorageMaxFileCount(1).
	MaxSizeBytes(5 << 20).
	Accept([]string{"application/pdf"}).
	AllowedExtensions([]string{".pdf"})
```

- Always set size, type and extension limits; a save checks every new upload against them again. A file can be 10 MB
  unless you say otherwise. The config's `MaxMultiPartFormSizeBytes` (32 MB by default) holds the whole request, the
  rest of the form included: raise it too for a `MaxSizeBytes` near or above it.
- A refused file names the types `Accept` lists by their extensions ("Expects .pdf or .doc");
  `AcceptLabels([]string{"PDF", "Word"})` names them your way.
- A new upload is temporary until the form saves, and a removed file is deleted only after the save. Stored files
  can be removed unless `Deletable(false)`. `Multiple()` holds several files as a list of file IDs.
- Start the janitor once at boot to delete abandoned uploads: `files.NewLocalFileUploader(cfg.
  RootFileTempStoragePath, cfg.RootFileStoragePath, false).StartJanitor(cfg.RootFileTempStoragePath)`, with the
  config you gave `NewApp`.

### Notifications

```go
notification.New("Order refunded").Success().Description("The customer has been emailed.").Send(ctx)
notification.New("Export ready").Info().SendTo(ctx, users...)
```

`Send(ctx)` reaches the current user or browser: the response carries the toast to the page that asked, whatever the
state of its event stream, and the stream takes it to the user's other pages. `SendTo(ctx, users...)` reaches
signed-in users over the stream, from anywhere: background code passes `app.Context(ctx)`, which carries the app's
settings (the default position, the key action buttons are signed with) and its broker. For a notification centre that
keeps them, give the app a store with `PersistedNotifications(...)` and call `Persist(ctx, recipients...)` with the
request's context, or `app.Context(ctx)` in a job, so the recipients' open pages show it. A user model implementing
`user.NotificationPositionProvider` chooses where that user's toasts appear.

Override `views.Notification` for a toast with markup of your own; Alpine and htmx work in it as in any view. From the
browser, dispatch a `notify` event with a `message` and `description`: its `html` is ignored, since only the server
may send markup.

### Live updates from background code

When data changes outside a request (a worker, a device, a file watcher), tell the pages that show it:

```go
Table(d).ID("orders-open").Live()      // a stable ID; Live() makes it refresh on an event
Form(d).IDPrefix("order").WarnOnRecordChange()

// after the background write:
app.Broker().UpdateByFEID("orders-open")         // refresh that table everywhere it is open
app.Broker().UpdateByFEIDPrefix("orders-")       // every table whose ID starts with the prefix
app.Broker().RecordChanged("order", orderID)     // warn open forms editing that record
```

- `app.Broker()` is the app's SSE broker, which its panels share. In a request, take it from the request:
  `sse.From(r.Context())`, or `sse.From(ctx.GetRequest().Context())` in a callback.

- `IDPrefix("orders")` gives each rendering a unique ID under one prefix, for a table shown on several pages.
- `WarnOnRecordChange()` needs a stable `ID` or `IDPrefix` on the form. It is advisory, not a lock.
- A table's `Poll(interval)` refreshes on a timer instead, when there is no event to send.

### Widgets

- `stats.New(slug)` (with `stats.NewStat`), `tablewidget.New(slug, table)`, `formwidget.New(slug, form)` and
  `chart.New[Ctx](slug)`. In a stat, `Title` is the label, `Description` the large value (counted up when it is a
  number) and `NewStat`'s name a footnote beneath it: `stats.NewStat("").Title("Books").DescriptionFn(countBooks)`,
  where `countBooks(ctx *ctxwidget.Widget) (string, error)` returns the query's error. Put them on a page with
  `HeaderWidgets(...)` or `FooterWidgets(...)`: an edit page often shows a related table in its footer. A hidden
  widget also refuses its routes.
- On a record page, a form widget for the page's model opens the page's record, and one for another model opens that
  model's record with the ID at `{id}`. A form that adds a record sets `Operation("create")`. For any other record, name
  its route value: `formwidget.New(slug, form).RecordParam("note")`.
- `ctx.RefreshWidget("books")` renders one widget again, by the slug it was built with, from a callback of its page: an
  action, or a hook of the page's form or of a form widget. The rest of the page stays as it is, with what the user has
  entered, and a table keeps its page, sort and search. `ctx.Reload()` renders the whole page and starts every form on
  it afresh: a date, a choice or a repeater row that isn't saved yet is gone. A save reloads the page by default, but
  a form whose hook calls `RefreshWidget` leaves it in place.
- A widget on a page answers for its own errors: when a callback of its fails or panics, its place shows a generic
  error under its label, `ErrorReporter` gets the cause, and the rest of the page is shown with a 200. It is left out
  instead when its `HiddenFn` or `VisibleFn` failed, or the error declares 401 or 403. Its own routes (a table's data,
  a form's submit) answer with the error. What must stop the whole page, such as a record that isn't there, is the
  page's to check: in its `Authorize` (`auth.DenyAsNotFound()`), or its driver.
- A page loads its widgets at the same time, up to eight at once, so it takes as long as its slowest. Two widgets'
  callbacks can run at the same moment: put a lock around what they share, such as a map in the request's context or
  in a variable (Go ends the process when two write to it at once), and don't give them one database transaction.
  `WidgetsOneAtATime()` on the page loads them in turn instead.
- A chart takes `ChartData(map[string]any{"categories": ..., "series": []map[string]any{{"name": ..., "data":
  ...}}})` and a `ChartType` of `area` (default), `line`, `bar`, `pie`, `donut`, `polarArea` or `radar`. One without a
  value in its series shows "No data to show" in place of the chart; give it zeros for a flat line.

### Views, assets and CSP

- [Assets](https://docs.goiridium.dev/v1/docs/customization/assets) covers CSS, JS, themes, favicons and Tailwind
  for your own views; [Security](https://docs.goiridium.dev/v1/docs/security) covers CSP mode.
- Custom templ components run under Alpine's CSP build when `CSPMode` is on: no template literals, globals, DOM calls
  such as `setAttribute` or `appendChild`, assignments to `$el`, or an htmx event's `$event.detail.ctx` in Alpine
  expressions; put that in an `Alpine.data` component. htmx runs script (`js:` values, `hx-on`, trigger filters) only
  as the server wrote it, so don't bind it with Alpine; bound URLs and JSON work. Keep the same `x-data` on an element
  in every render, since htmx morphs live updates.
- A registered script (`asset.JS`), be it plain, `Module()` or `Defer()`, runs before Alpine starts: add components
  in it on `alpine:init`. The panel is hidden until then, so a script that measures or draws in the page does it on
  `DOMContentLoaded`.
- A page open across a deploy keeps the old scripts until its next link, which loads in full, and says "A new version
  is available" after anything else. Iridium tells builds apart by its own bundle and the registered assets: a file by
  its content, `asset.JSURL` and `asset.CSSURL` by the URL. So put the file's version in such a URL, never the time the
  app started, which makes every start a new version.
- `Attributes(...)` on fields, layouts, columns, actions, filters and pages: a `class` joins the element's own, and
  other attributes win over the ones Iridium adds. Don't put `x-data` on one of Iridium's own components.
- Add markup to the page shell with `bootstrap.OverrideStaticView(hooks.RootTop, component)`. Replace one of
  Iridium's views or resolvers with `bootstrap.OverrideView`, `OverrideStaticView` or `OverrideResolver` (names in
  `bootstrap/views` and `bootstrap/resolvers`); inside one, `bootstrap.ViewFor` returns the view it replaces. Use
  the `Override...` calls: a plain `Register...` can be replaced by Iridium's own registration. A view's name knows
  the type it renders, so an `OverrideView` for another type doesn't compile; a column's or the tab filter's takes
  one model's type, such as `*columns.TextColumnInstance[Order]`, which the compiler doesn't check.
- A component of your own (builder, resolver and view) registers through `bootstrap/extend`.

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
	app, err := iridium.NewApp(cfg)
	if err != nil {
		t.Fatal(err)
	}
	app.RegisterPanels(admin).Initialize(mux)

	for _, path := range []string{"/admin/order", "/admin/order/table/data", "/admin/order/create", "/admin/order/1/edit"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s = %d", path, rec.Code)
		}
	}
}
```

- Load every page of every panel this way, over slice drivers or a test database. `AppEnv = config.EnvTest` turns
  off login throttling and secure-only cookies; never put real keys in tests. `config.New()` returns a
  `*config.IridiumConfig`.
- **Signed-in pages:** give the test's config a guard that names the user (`cfg.Guard = signedInAs{u}`), and keep
  the panel's `RequireUserAccount`:

  ```go
  type signedInAs struct{ user *models.User }

  func (g signedInAs) User(*http.Request) (user.IUser, error) { return g.user, nil }
  func (g signedInAs) LoginURL(_ *http.Request, panelPath, _ string) string { return panelPath + "/login" }
  func (g signedInAs) Logout(http.ResponseWriter, *http.Request, string) (string, error) { return "/", nil }
  ```
- Keep what a form's `Action` does (validate, write, persist) in a plain function and test it directly, and keep
  permission rules in methods on the user type with a test per role.
- For full flows in a browser, Iridium's own Playwright setup (`playwright.config.ts`, `test/e2e`) is a template.

### Things to avoid

- Commenting out `middleware.CSRF` or `SecurityHeaders`, or dropping `Recovery`.
- Returning a raw `err` from a rule or showing one in a notification: users see the text.
- Trusting filters, hidden fields or the table state a request sends to limit what a user may see or do.
- Hand-building panel URLs (`ctx.Redirect("/orders/" + id)`); use the page's `URL`.
- Reading `ctx.Request.FormValue` in a form (CRLF line breaks, unvalidated values).
- A disabled form where display fields fit, and a fake database model for data the app already holds.
- Editing `*_iridium.go` or other generated files, putting two structs' aliases in one package, or writing a helper
  a prune removed.
