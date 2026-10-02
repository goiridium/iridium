# Section 8: final cleanup (Go): owner decisions Q16–Q34 and the remaining FLAGs

Branch `audit/s8-cleanup` (from `6f068de1` on `audit/hardening`, all Go sections merged, decisions Q16–Q34
recorded). Pair: implementer (this file) and reviewer (`final/review.md` in the scratchpad pair directory: RV
verdicts and SC suspects). Existing finding IDs are kept; new ones are `S8-<n>`; the reviewer's suspects keep their
`SC-<n>` IDs.

Deviation from the decisions, agreed with the lead: **Q18 (T20)** is done for disabled filters only. A hidden table
filter is how a page field drives a table it does not show: a field with `Broadcast()` dispatches
`iridium:field-broadcast`, `table.js` (the listeners around line 282-307) sets the matching filter key and sends it as
`filter[Key]` on `/table/data`. The e2e server's infinite list uses exactly that
(`test/e2e/server/resources/city.go:271`, `NewSelectFilterResolvable[City]("Region").Hidden()`, exercised by
`test/e2e/tests/infinite_scroll.spec.ts:175`), and a link into a list pre-filtered through a hidden parameter is the
same pattern. Ignoring request values for hidden filters would stop all of that filtering. Hidden filters keep taking
request values; their docs now say a hidden filter is not access control. The lead is taking this back to the owner.

## Files read

| File | Status | Note |
|---|---|---|
| core/driver/gormdriver/registry.go | Full | D16 |
| core/table/table_resolvers.go | Partial | the list resolver, `buildDriverQuery`, filter defaults |
| core/table/table_state.go | Full | request lifecycle (T20) |
| core/table/table_instance.go | Partial | filter config sent to the client |
| core/table/table.go | Full | routes, inline update |
| core/table/filter/*.go | Partial | Disabled/Hidden builders and their resolve, filter field, universal filter, tab filter |
| network/request/table_request.go | Partial | request parsing (empty filter values are dropped) |
| static/js/components/table.js, field_broadcast.js | Partial | broadcast listeners (T20 evidence) |
| core/context/cookie.go, core/page/example/login.go, ip_rate_limiter.go | Full | AU8 (sign-in path, the example's limiter) |
| core/rules/strings.go, core/field/components/input_concrete.go | Partial | RU11, FM56 (implicit rules by input type) |
| network/http.go | Full | A5 (asset serving) |
| core/iridium/iridium.go | Full | S4 (`Serve`, listen) |
| core/action/actions/action_resolvable.go, action_resolvers.go, action_authorization.go | Full | T17, WG10, AC13, AC5 (registration, button resolve, bulk lookup) |
| core/action/traits/actionable.go | Full | WG10 (how a route reaches an action's registration closure) |
| core/field/components/file_upload_concrete.go, core/files/local_file_upload.go | Partial | FM54 |
| core/field/components/color_concrete.go, view/blocks/fields/color.templ | Partial | FM56 |
| core/field/components/select_resolvable.go, select_resolvers.go, radio_*.go, core/blocks/tab_buttons_concrete.go | Partial | FM51, FM52 |
| core/collections/ordered_map.go | Full | FM52 |
| tools/generate_builders/templates/resolvable_layouts.go, widgets.go | Partial | S8-2, WG11 docs |
| core/panel/panel_resolvable.go | Partial | WG12, RV-11, AC13 (header actions, nav top) |
| core/page/panel/panel_page_resolvable.go, core/widget/register.go | Full | WG10, WG12 (widget registration) |
| view/core/widgets/*.templ | Full | WG11 |
| core/form/decoder.go | Full | FM77 |
| core/attributes/shortcuts/shortcuts.go, view/blocks/button.templ | Full / Partial | AC7 |
| core/driver/interfaces.go, slicedriver/driver.go, gormdriver/driver.go, drivertest/*.go | Partial | AC5 |
| core/field/components/time_resolvable.go, time_concrete.go, time_resolvers.go; core/blocks/bfield/time_concrete.go | Full | FM46-FM49 |
| core/formstate/state.go, checkpoint_payload.go; core/form/record_overlay.go, lifecycle.go (`rebaseRecordItemIDs`), form_state_transport.go | Partial | FM78 |
| core/form/form_resolvers.go, form_state_transport.go (`recordReferencesFile`), core/context/ctxForm/form_submit.go | Partial | FM80 |

## Findings

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| D16 | P2 | core/driver/gormdriver/registry.go `Get` | `Get[T]` handed every caller the same driver, so one resource's `WithGlobalQuery` (or filter, search, sort, after-save hook) applied to every other `Get[T]` user and a second `WithGlobalQuery` replaced the first: a tenant scope on one table narrowed or widened another. `Get` now builds a new driver on the `SetGlobalDB` database on every call. | FIXED d4923957 |
| T20 | P2 (security) | core/table/table_state.go `applyTableRequestLifecycle` | A disabled filter took whatever value the request (URL, the data and row routes' query, a `LoadTableStateUsing` state) gave it, so a filter disabled to keep a user to one scope was bypassed by editing the URL. Every table route now replaces a disabled filter's request values with its default (or none) before `OnTableRequest`, the driver and the query. Hidden filters unchanged (see the deviation above); `Filters`, `Hidden` and `Disabled` docs say filters are not access control. Follow-up (RV-2): the disabled filter's chip keeps its default in the client, and a `Multiple` one is seeded as a list. The Disabled/Hidden docs first went into generated code; 7f50949d moves them into the builder template. | FIXED 164fc38e, 5bf26886, 7f50949d |
| AU8 | P2 (security) | core/context/cookie.go `LoginUser`; new core/auth/throttle, core/context/login_throttle.go, config/login_throttle.go | No throttling (`ErrTooManyAttempts` declared, never returned) and every check at bcrypt cost 14 (about a CPU-second): unlimited guessing and a CPU-exhaustion lever. Now (Q27): new hashes at cost 12 with the unknown-account hash built lazily at that cost, and a user model implementing `user.PasswordHashUpdater` is rehashed on its next sign-in (SC-3: an older cost-14 hash otherwise shows by timing that the account exists; dormant accounts keep the gap until reset, documented). Outside development, failures counted in memory per identifier+address (5, cleared by a success), per identifier (50) and per address (100) in a 15-minute window, blocking for 15 minutes; a sign-in is reserved before the account lookup and charged alike for unknown and known identifiers, so the refusal shows nothing about which accounts exist; identifiers trimmed, lower-cased and hashed; the client address is the peer or, behind `config.TrustedProxies`, the forwarded client (IPv6 by /64). At most `GOMAXPROCS` password checks (dummy ones included) run at once; a sign-in waits up to 10 s, or until its client leaves. `config.LoginThrottle` changes or disables it; docs/authentication.md. The example login page's own `IPRateLimiter` is removed: one limiter. Follow-ups (RV-5, RV-7): sign-ins held open no longer pin a full table, and a failure whose entry made room for others still counts. | FIXED 5e27c054, 67317ec0, bd8748e5, 5bc86df3 |
| RU11 | P3 (security-adjacent) | core/rules/strings.go `URL`; core/field/components/input_concrete.go | `Input.URL()` only set the input type; the browser's url check accepts `javascript:` and `data:`, so a post stored a script URL. New `rules.URL(schemes...)` (http and https by default; absolute with a host, scheme compared regardless of case, an edge space or any control character refused since browsers drop them from a link), an implicit rule of every url-type input (`URL()`, `Type`, `TypeFn`). | FIXED 4dc4089c |
| A5 | P3 (performance) | network/http.go | Iridium's embedded bundle had no validator or `Cache-Control`: every full load downloaded it again. Each copy sent (plain, brotli, gzip) now has a content ETag computed once per embedded file, `Cache-Control: no-cache`, and a revalidation gets 304. | FIXED b2102e32 |
| T17 | P3 | core/action/actions/action_resolvable.go `Resolve`, `ResolveRaw` | An action whose route couldn't resolve came back as a nil `*ActionConcrete` in a non-nil interface; header and row actions were appended unchecked and the bulk check missed it, so the table panicked (page header, menu and navigation actions too). `Resolve`/`ResolveRaw` return a nil interface and every caller leaves a nil action out. | FIXED 057b20fd |
| S4 | P2 | core/iridium/iridium.go `Serve`, `listen` | A busy port moved the server to port+1..+9 in every environment, unreachable behind a firewall with no error; other listen failures were retried and reported as "no available ports". Production now fails naming host:port; development falls back only when the port is in use; the bound port is read back (port 0). | FIXED ef835029 |
| T13/T14 | P3 | core/table/table_definition.go, column/column_resolvable.go | `PerPageFn`/`PaginationStyleFn` took a row callback and `CellAttributesFn` a column callback for values resolved per table and per cell; the setter refused them (panic in development, dropped in production). Now `func(*ctxDriver.Column)` and `func(*ctxDriver.TableCell[T])`. | FIXED e072be25 |
| S8-1 | P3 (security-adjacent) | core/table/table_resolvers.go `buildDriverQuery` (SC-2) | A select or tab filter's value is sent to the driver whether or not it is among the filter's (per-request) options or disabled options, so an app that limits a filter's options per user does not limit what `filter[team]=<other>` returns. Documented on `TableDefinition.Filters` (filters are not access control; scope in the driver). Fix sketch: drop request values outside a select/tab filter's resolved options (a remote-search select filter needs its own check). | FLAG |
| FM54 | P2 | core/field/components/file_upload_concrete.go `Validate` | An upload request carrying several files for a field without `Multiple` reached the driver: the built-in local driver refuses more than one itself, but a custom driver stored them all. The field's `Validate` refuses it first (`validation.single`, 400). A submission giving a single field two references was already refused by the form state (SC-7 correction); a guard test keeps it so. | FIXED 8913c231 |
| FM56 | P2 | core/field/components/color_concrete.go; core/rules `HexColor` | A colour field saved any string (a crafted post stored `red`, markup, `javascript:`). New `rules.HexColor` (# and six hex digits, either case, no trailing newline), an implicit rule of the colour field (`NoImplicitRules` drops it for an app that gives the input `alpha`/`colorspace`). | FIXED 69c45456 |
| FM52 | P3 | select, native select, radio, tab buttons, select filter options | A nil options map panicked on render: `OptionsOrderedMap(nil)`, the concretes' `Options(nil)`, a resolver returning nil, and a nil `*OrderedMap` in the interface (the filter's nil check missed it). `collections.OrEmpty` at every entry point (SC-13). | FIXED 7ed48ce3 |
| S8-2 | P3 | every layout's `Attributes`/`AttributesFn` (builder template + 8 generated layouts) | (SC-15, T13/T14 class.) `Attributes(map[string]any)` and `AttributesFn(func(...) map[string]any)` stored into a `templ.Attributes` resolvable: an assert panic in development, the attributes dropped in production, for cards, field sets, grids, repeaters, tab containers, tabs, wizards and wizard steps. They take `templ.Attributes` now. | FIXED c8740c42 |
| WG12 | P3 | core/panel `Panel.Widgets` | Registered widget routes that nothing rendered. Removed (Q26); `widget.Register` docs point at `HeaderWidgets`/`FooterWidgets` (and `CustomRoutes` for a widget a page renders itself). | FIXED d1def04e |
| WG11 | P3 | view/core/widgets stat, table, form views | Only the chart showed `Label`. The three views show a non-empty label as a heading, once; none for an empty one (Q25). The `Label` docs (builder template) say so and suggest leaving it empty for a table or form with its own title (SC-22). | FIXED 2fc4cda8 |
| FM77 | P3 | core/form/decoder.go time list decoders | `[]time.Time` and `[]*time.Time` (SC-11) returned an empty list when the first value was empty, dropping the rest. An empty value keeps its place (zero time / nil); a lone empty value is still no times. | FIXED 499d1a4c |
| WG10 | P3 | core/action/actions `Callback`/`ModalForm`; core/widget `Register` | One table/form definition (or widget object) used by two pages renders the last page's routes on both. Chosen fix (of the two sketched): a warning at registration naming both routes (an action registered at a second route; a widget under a second slug), and docs on `NewTable`, `widget.Register` and the action's route saying to build one per page. A resource in two panels registers the same (panel-relative) routes and is not warned about. The table's `InlineUpdateSlug` belongs to its `TableResolvable`, which each page builds, so it is only shared through a widget (covered). Not done: resolving an action's URL per render from the page it renders on. | FIXED df47a9ec |
| AC7 | P3 | core/attributes/shortcuts | `ToJavaScript` removed (Q33); `NewShortcut` logs an unknown modifier or a missing key once per shortcut (a `sync.Map`, bounded at 256 shortcuts; `ShortcutFn` builds shortcuts per request, SC-20). | FIXED 98d0a580 |
| FM83, FM84, RU10, FM90 | P3 (docs) | docs/forms.md | Documented (Q28, Q22): a rule's error text is user-facing; a number input with a step needs a minimum; a raw `r.FormValue` sees a text area's CRLF; a locked row field with a legacy value blocks the save. | DOCS 9c18efd6 |
| D17 | P2 (docs) | docs/table-filters.md | Documented (Q17): filters match exactly (time filters need `WithFilter`), match modes are later work; disabled vs hidden filters; filters are not access control. | DOCS cd069771 |
| FM51 | P2 | core/field/components/select_resolvable.go `cloneSelectResolvable` | Confirmed (SC-9): `SearchResultsUsing` registers `search/<Name>` on the select's own actions, and `Multiple` returns a copy with a new, empty set that the form registers instead, so `SearchResultsUsing(...).Multiple()` rendered a search URL answering 404 (in a repeater's rows too). The copy registers the route again for a remote-search select; `Multiple().SearchResultsUsing(...)` already worked. | FIXED a671eef7 |
| AC5 | P3 (performance) | core/driver `IFindByIDs`; both drivers; core/action/actions bulk lookup | A bulk action ran one `FindByID` per selected row. Optional `driver.IFindByIDs` (SC-16: optional, so app drivers and test fakes keep compiling): GORM one `IN` query through the same scope and preloads as `FindByID` (shared `scopedQuery`), the slice driver one pass; the records in the order asked, each once, in scope only; the bulk action skips the missing ones with the same warning and falls back to `FindByID` per row for a driver without it. `drivertest.RunScopedSuite` checks the contract. | FIXED bcf45dcf |
| FM49 | P3 | core/blocks/bfield/time_concrete.go `GetCustomConfig` | The picker's `minDate`/`maxDate`/`enable` used each bound's own location while the server compares a date-and-time field's instants in the field's location. Such bounds now use the field's location, or the app's when it has none (SC-23: no nil-location panic; table time filters never set one). A date-only field keeps each bound's written date, as its rule does since FM48. | FIXED 19278a57 |

## Regression verification

| ID | Test | Old-code failure |
|---|---|---|
| D16 | core/driver/gormdriver `TestGetGivesEachCallerItsOwnDriver` | `registry_test.go:61: the unscoped resource saw 1 rows, want 2` |
| T20 | core/table `TestDisabledFilterIgnoresRequestValues`, `TestDisabledFnFilterWithoutDefaultAppliesNoFilter`, `TestDisabledFilterIgnoresStoredState` | `rows "2", want 1: the disabled filter took the request's value instead of its default` (base, data and row routes, stored state); `rows "2", want 1,2` without a default |
| T20 (RV-2) | core/table `TestDisabledFilterIsSeededAsRequired` | `requiredFilters = map[], want Status: shipped`; `initial Status filter = "shipped", want [shipped]` |
| AU8 (cost) | core/context `TestNewPasswordHashesUseCost12` | `login_hash_test.go:61: HashPassword made a cost 14 hash (<nil>), want 12` |
| AU8 (throttle) | core/context `TestLoginUserRefusesSignInsPastTheFailureLimit` (the knob tests in login_throttle_config_test.go and the new files set aside, they need the new API) | known identifier: `the sign-in after 5 failures: <nil>, want ErrTooManyAttempts`; unknown: `invalid credentials, want ErrTooManyAttempts` |
| AU8 (RV-5) | core/auth/throttle `TestLimiterSignInsInProgressDoNotPinAFullTable` | `a table full of sign-ins in progress left a new key uncounted: 3 failures were not blocked` |
| AU8 (RV-7) | core/auth/throttle `TestLimiterCountsAFailureWhoseEntryWasDropped` | `2 failures were lost to a flood of sign-ins held open` |
| RU11 | core/form `TestURLInputRefusesScriptURLs`; core/rules `TestURLAcceptsOnlyAbsoluteURLsInItsSchemes` | `saving a javascript: URL: status 200, stored "javascript:alert(1)"; want 422` (URL(), Type(url), TypeFn) |
| A5 | network `TestStaticAssetsCanBeRevalidated` | `production, Accept-Encoding "": status 200, ETag "", Cache-Control ""; want 200 with an ETag and no-cache` |
| T20 (docs) | tools/generate_builders `TestGeneratedBuildersAreUpToDate` (existing) | `generated builders are out of date`: select, switch, text and time filter resolvables |
| T17 | core/table `TestTableLeavesOutActionsThatCannotResolve` | header, bulk and row: `rendering the table panicked: runtime error: invalid memory address or nil pointer dereference` |
| S4 | core/iridium `TestServeRefusesATakenPortInProduction`, `TestServeMovesToTheNextPortOnlyInDevelopment` | `Serve moved to port N+1 instead of failing on the taken port N`; `... returned iridium: no available ports in range 3333–3342 ..., want the listen error for 192.0.2.1:3333` |
| T13/T14 | core/table `TestTableCallbacksTakeTheContextTheyAreResolvedWith` | does not compile against the old signatures (the signature is the fix); the old callback types reach the setter's assert |
| FM56 | core/form `TestColorFieldRefusesValuesThatAreNotHexColours`; core/rules `TestHexColor` | `color_format_test.go:20: saving "red": status 200, stored "red"; want 422` (and `#fff`, `#12345g`, a trailing newline, 7 digits, `javascript:x`, `url(x)`) |
| FM52 | core/form `TestNilOptionsRenderAsNoOptions`; core/table `TestSelectFilterWithNilOptionsRenders` | `[ASSERT FAILED] Invalid field value type ... but got <nil>` (panic); `rendering the table panicked: runtime error: invalid memory address or nil pointer dereference` |
| S8-2 | core/field/layout `TestLayoutAttributesAreKept` | all eight layouts: `defining the layout with Attributes panicked: [ASSERT FAILED] Invalid field value type for Resolvable. Expected type templ.Attributes ...` |
| FM54 | core/form `TestSingleUploadFieldRefusesSeveralFilesInOneUpload` (guard: `...OnSave`) | `upload_single_test.go:115: status 200, processed [a.pdf b.pdf]; want 400 before the driver stores anything` |
| WG12 | core/widget `TestRegisteredWidgetRefusesHiddenUsersAndServesItsActions` (moved guard) | removal (a call no longer compiles) |
| WG11 | core/page/panel `TestWidgetLabelsAreShownAsHeadings` | `the page shows the label "Quarterly figures" 0 times as a heading, want once` (stats, table, form) |
| FM77 | core/form `TestTimeListsKeepTheValuesAfterAnEmptyOne` | `Times = [], want [zero time, 2026-01-02 03:04:05 +0000 UTC]`; `Pointers = [], want [nil, ..., nil]` |
| WG10 | core/panel `TestDefinitionSharedByTwoPagesIsLogged` | `no warning names the archive action's two routes`; `no warning names the widget's two slugs; warnings: []` |
| AC7 | core/attributes/shortcuts `TestNewShortcutWarnsOnceAboutWhatItCannotUse` (8 goroutines, -race) | `the unknown modifier was warned about 0 times, want once`; `the shortcut without a key was warned about 0 times` |
| FM51 | core/page/panel `TestMultipleRemoteSearchSelectKeepsItsSearchRoute` | `searching /reports/settings/actions/search/Tags: status 404` (SearchResultsUsing then Multiple; in a repeater's rows); Multiple then SearchResultsUsing passes on the old code too |
| AC5 | core/table `TestBulkActionLoadsTheSelectionInOneQuery`; drivertest `FindByIDs` (slice, GORM SQLite) | `loading a selection of 4 rows ran 4 queries, want 1` |
| FM49 | core/blocks/bfield `TestTimeBlockBoundsUseTheFieldsLocation` | `minDate 2026-03-01, maxDate 2026-03-01, enable [2026-03-01]; want 2026-02-28` (field in Toronto; app in Toronto) |

## Review

| Item | Outcome |
|---|---|
| RV-1 (d4923957) | OK |
| RV-2 (164fc38e) | OK, two P3 notes fixed in 5bf26886 |
| SC-1 | T20 requirements a-e met by 164fc38e; the lock runs before `OnTableRequest` on purpose (app code may set a locked filter); f answered by the `Filters` docs line; g moot (hidden half dropped) |
| SC-2 | docs line on `Filters`; FLAG S8-1 |
| RV-3 (5bf26886) | OK |
| RV-4 (5e27c054) | OK; the residual timing gap for dormant accounts and apps without the updater is in docs/authentication.md and the Breaking changes row |
| SC-3 | 5e27c054 (lazy dummy at cost 12, rehash through `user.PasswordHashUpdater`); residual gap documented |
| SC-4 | 67317ec0: reserved before the lookup and charged alike on the three refusal paths; every comparison, dummy ones included, takes a slot; same error and timebox; the wait ends with the request context or 10 s, and the timebox starts before it |
| SC-5 | 67317ec0: trusted proxies in config, pair limit with identifier and address backstops, normalised hashed identifier, the example's bounded table and reservation moved into core/auth/throttle, a success clears only its pair, the example limiter removed |
| RV-5 (67317ec0) | P3 fixed in bd8748e5 (pending-only entries make room) |
| RV-6 (4dc4089c) | OK |
| RV-7 (bd8748e5) | P3 fixed in 5bc86df3 (a failure counts on the key's current entry) |
| RV-8 (b2102e32) | OK |
| RV-9 (7f50949d) | OK |
| RV-10 (5bc86df3) | OK |
| SC-6 | 4dc4089c (hostname required, schemes lower-cased, edge spaces and controls refused, implicit on the url type) |
| SC-12 | ef835029 |
| SC-19 | b2102e32 |
| SC-22 | T17 in 057b20fd; WG10 in df47a9ec (the widget object and inline route cases included); WG11 in 2fc4cda8 (the chart keeps its own title, an empty `LabelFn` renders no heading, docs on a table or form with its own title) |
| SC-7 | FM54 in 8913c231; the saved-value half was already refused (SC-7 correction) |
| SC-8 | FM56 in 69c45456 (`GenerateImplicitRules`, so copies and repeater cards carry it) |
| SC-11 | with FM77 in 499d1a4c |
| SC-13 | FM52 in 7ed48ce3 |
| SC-15 | S8-2 in c8740c42 |
| SC-20 | AC7 part in 98d0a580 |
| SC-9 | FM51 in a671eef7 (confirmed real) |
| SC-16 | AC5 in bcf45dcf (optional interface; scope, missing, duplicate, unparsable keys, order, relations; one statement) |
| SC-23 | FM49 in 19278a57 (no nil-location panic; filters use the app's location; date-only bounds keep their written date, which FM48 relies on) |
| RV-11 (057b20fd) | P3: the panel's own header actions. Fix and test in the stash (see Left to do); the old code panics through the nav fragment route |
| RV-12 (S4), RV-13 (T13/T14), RV-14 (FM56), RV-16 (S8-2), RV-17 (FM54) | OK |
| RV-15 (7ed48ce3 FM52) | P3: the tab filter's `TabsOrderedMap(nil)` and a typed-nil tab map still panic. Not fixed: script and test ready (see Left to do) |

## Breaking changes

| Change | Migration |
|---|---|
| `gormdriver.Get[T]()` returns a new driver on every call instead of one shared driver per model (D16). | Configure the driver once (`WithGlobalQuery`, `WithFilter`, ...) and pass that driver to every resource, table and form that should share the configuration; a second `Get[T]()` no longer sees it. |
| A disabled table filter ignores the value a request, a link or a stored table state gives it and applies its default, or no value (T20). | Enable the filter where a link or stored state must set it, or set the value from `OnTableRequest`. |
| `HashPassword` makes bcrypt cost 12 hashes instead of 14 (AU8). Older hashes still verify, but checking one takes longer than an unknown account, which shows by timing that the account exists. | Implement `user.PasswordHashUpdater` on the user model so accounts are rehashed at their next sign-in, and reset dormant accounts' passwords if their existence must not show (docs/authentication.md). |
| Outside development `LoginUser` answers `ErrTooManyAttempts` past its failure limits, and runs at most `GOMAXPROCS` password checks at once (AU8). | Set `config.LoginThrottle` to change the limits or `Disabled` to turn them off; behind a reverse proxy set `config.TrustedProxies`, or every client shares the proxy's address. Handle `ErrTooManyAttempts` on the login page. |
| `core/page/example`: `IPRateLimiter`, `IPRateLimiterConfig`, `DefaultConfig`, `NewIPRateLimiter`, `NewDefaultIPRateLimiter`, `Begin` and `BasicIPRateLimiter` removed; `UserLoginPage` no longer adds a middleware (AU8: one limiter). | Configure `config.LoginThrottle` (limits) and `config.TrustedProxies` (was `IPRateLimiterConfig.TrustedProxies`); a login form built on the example calls `LoginUser` and shows `errors.too_many_attempts` for `ErrTooManyAttempts`. |
| A url-type text input (`URL()`, or `Type`/`TypeFn` set to url) refuses anything but an absolute http or https URL with a host (RU11). | To allow other schemes, add `rules.URL("ftp", ...)` through `Rules` with `NoImplicitRules`. |
| Outside development, `Serve` fails when the configured port is in use instead of moving to the next free one (S4). | Free the port, or set `AppEnv` to a development value for local work where the fallback is wanted. |
| `PerPageFn` and `PaginationStyleFn` take `func(*ctxDriver.Column)`; `ColumnResolvable.CellAttributesFn` takes `func(*ctxDriver.TableCell[T])` (T13/T14). | Change the callback's parameter type (the old ones never worked). |
| Iridium's own assets are served with `Cache-Control: no-cache` and an ETag (A5). | None. |
| A colour field refuses a value that isn't `#` and six hexadecimal digits (FM56). | For another format (an input given `alpha` or `colorspace`), use `NoImplicitRules` and your own rule. |
| Every layout's `Attributes` takes `templ.Attributes` and `AttributesFn` a callback returning it (S8-2). | A map literal still compiles; declare a callback's result as `templ.Attributes` (the old types never worked). |
| `Panel.Widgets` is removed (WG12). | List the widget in a page's `HeaderWidgets` or `FooterWidgets`; for a widget a page's content renders itself, call `widget.Register` from the page's `CustomRoutes`. |
| Stats, table and form widgets show a non-empty `Label` as a heading (WG11). | Clear `Label` where a table or form already shows its own title. |
| `shortcuts.Shortcut.ToJavaScript` is removed (AC7). | Bind a shortcut with the `x-shortcut` directive (`blocks.ShortcutAttrs`), as buttons do. |

## INPUT

- **AU8 per-identifier limit (lockout trade-off).** `MaxFailuresPerIdentifier` (default 50 in 15 minutes) stops
  guessing one account's password from many addresses, but anyone who can send 50 failures from 10 addresses (the
  per-pair limit is 5) locks that account out everywhere for 15 minutes, its owner included. Options: (a) keep 50
  (current; within NIST 800-63B's "no more than 100 consecutive failures"); (b) raise it to 100; (c) off by default
  (per-pair and per-address limits only), leaving distributed guessing to the per-address limit. Recommendation: (a),
  documented in docs/authentication.md with how to raise or turn it off.

## Left to do

Stash `s8-impl-handoff` (git stash; find it with `git stash list --format='%H %gs'`, restore with `git stash apply
<sha>`) holds applied, partly verified work. Its old-code runs are in the scratchpad's `round6b.out` (FM47, FM61) and
`round6.out`/`round5.out` (RV-11, AC13); no with-fix run of the final versions yet. For each, run the with-fix test and
the touched packages under the core/form lock, then commit it alone (message files `msg_<id>.txt` in the scratchpad):

- RV-11: core/panel/panel_resolvable.go (the `HeaderActionsArr` loop only; the same file has AC13's nav-top hunk),
  core/panel/panel_header_action_test.go. Old code: `rendering the navigation panicked` (GET `/admin/ir/nav`; a plain
  panel mux never wraps pages in the layout, so a page GET doesn't render the navbar).
- AC13: action_authorization.go (`refusesButton`), action_resolvers.go (render hide), action_resolvable.go (`Can`
  docs), core/table/table_resolvers.go (row click/double click, empty group), action/row_grouped_actions_concrete.go
  (`HasVisibleActions`), panel_resolvable.go nav-top hunk; test core/table/table_refused_buttons_test.go. Old code:
  row, grouped, row click, header and panicking-Can subtests fail; bulk keeps its button.
- FM47: core/field/components/time_resolvable.go, time_concrete.go (`timeOnlyClock`, `pickerClock`, `clockBound`);
  core/form/lifecycle_test.go (two expectations moved to year 0 / the picker's 0001 date); new
  core/form/time_roundtrip_test.go (slice + GORM SQLite, 00:00 and 17:45, app zones UTC and Toronto). Old code:
  `saved 0001-01-01 00:00:00 +0000 UTC, want 00:00:00 on year 0`. Run core/form and core/field/components under
  TZ=UTC and TZ=America/Toronto; ctx.Get on a time-only field (lifecycle_test "validating Get on the same date time
  field") may now see year 0.
- FM61: constants/text.go, view/blocks/fields/text_input.templ (+ `_templ.go`, regenerated), input_concrete.go; test
  core/form/text_length_default_test.go. Old code: `maxlength="100"` rendered, 150 characters refused with 422.
- FM80: core/form/form_resolvers.go (`RefreshRecord` once in `actionPreparationCommit`); test
  core/form/upload_removal_custom_action_test.go. Not run yet.
- RU4: ctxRules `IFieldLabeler`, ctxForm `Field.LabelFn`/`FieldLabel`, core/form/lifecycle.go (`LabelFn` in
  `createFieldLevelContext`), core/rules strings.go/general.go (`fieldLabel`), files.go (`readableSize`), helpers.go,
  files_test.go, nine locale files (`%s`, `ui.size.*`, `ui.number.decimal_separator`); tests core/rules
  readable_messages_test.go (old fails, new passes: run without the lock) and core/form/same_label_test.go (not run).

Not applied (scripts and tests ready in the scratchpad):
- FM48 after FM47: `s8_fm48.py` (calendar dates: `calendarDate`, `parseDateState`, `modelDate`, `dateBound`),
  `s8_fm48_tests.py` (lifecycle subtests about instants used a field without `ShowTime`, a date-only field: they get
  `.ShowTime()`), `time_dateonly_part.txt` (append to time_roundtrip_test.go). Breaking: date-only values are stored
  at midnight UTC; an app formatting them in a local zone sees the day before west of UTC.
- FM46 after FM48: `s8_fm46.py` (`canonicalInstant` at the three `parsed.Format(time.RFC3339Nano)` sites, SC-24),
  `time_lmt_test.go.txt` (slice driver only: SQLite drops offset seconds itself).
- FM78: `s8_fm78.py` (origins beside the IDs in formstate, payload version 2 with version 1 still read, legacy IDs'
  origins read by `State.ItemOrigin`, `rebaseRecordItemIDs` keeps IDs), tests `repeater_stable_ids_test.go.txt`
  (core/form) and `item_origins_test.go.txt` (core/formstate, internal). Breaking: checkpoint payload version 2.
- RV-15: `s8_rv15.py`, `table_nil_tabs_test.go.txt` (core/table).
- NW11 last, one commit: `s8_nw11.py` (`type Key string` for Panel, PanelPath, User, Locale, CSRF, NonceKey,
  FEIDOverride, FEIDResolved; session and cookie names stay plain strings, plus a new `CSRFSession` for the CSRF
  session/cookie name, SC-18), test `ctxkeys_test.go.txt`. Then `go build ./... && go vet ./...` under the lock.

Breaking-change rows still to add when those land: FM47 (time-only values stored on year 0), FM48 (date-only at
midnight UTC), FM61 (no default max length), FM78 (payload version 2), RU4 (`validation.file_size_max` and
`validation.directory_size_max` take a size string: an app catalogue overriding them must use `%s`), NW11 (context
keys typed; `string(ctxkeys.CSRF)` as the cookie name becomes `ctxkeys.CSRFSession`), AC13 (a refused button is
hidden; `Can` runs at render). Gotchas: never run `go vet`/`go test` on a package whose tests import core/form without
the lock (core/field/components does); a waiter using `pgrep -f s8inner` matches itself.

## Checks run

- `go test ./core/driver/gormdriver/` (TZ=UTC): ok.
- `go test ./core/table/...` (under the core/form lock, `-p 1 -gcflags=-c=1`): ok.
- Round 5 (lock, TZ=UTC, at a671eef7 plus the AC5/FM49/RV-11/AC13 work): core/table (AC13's row-click subtest failed
  on a test mistake, fixed since), core/panel, core/action/..., core/layout/..., core/page/..., core/field/...,
  core/form: ok.
- `go test -race ./core/attributes/shortcuts/ ./core/driver/...` (TZ=UTC): ok (98d0a580, bcf45dcf).
- `go test ./core/blocks/bfield/` under TZ=UTC and TZ=America/Toronto: ok (19278a57).
- `go test ./tools/generate_builders/` ok (2fc4cda8).

