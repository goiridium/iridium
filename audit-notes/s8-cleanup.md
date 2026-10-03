# Section 8: final cleanup (Go): owner decisions Q16–Q35 and the remaining FLAGs

Branch `audit/s8-cleanup` (from `6f068de1` on `audit/hardening`, all Go sections merged, decisions Q16–Q34
recorded; Q35 and the alpha candidate's fixes came in with the merge 75bcb481). Pair: implementer (this file) and reviewer (`final/review.md` in the scratchpad pair directory: RV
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
| core/iridium/iridium.go | Full | S4 (`Serve`, listen), S8-4 (signal handling) |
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
| core/driver/interfaces.go, slicedriver/driver.go, gormdriver/driver.go, drivertest/*.go | Partial | AC5, RV-26 (lookup ownership, the GORM key column) |
| core/field/components/time_resolvable.go, time_concrete.go, time_resolvers.go; core/blocks/bfield/time_concrete.go | Full | FM46-FM49 |
| core/formstate/state.go, checkpoint_payload.go; core/form/record_overlay.go, lifecycle.go (`rebaseRecordItemIDs`), form_state_transport.go | Partial / Full (checkpoint_payload.go) | FM78, RV-40 |
| core/form/form_resolvers.go, form_state_transport.go (`recordReferencesFile`), core/context/ctxForm/form_submit.go | Partial | FM80, S8-3 (the stay-on-page rerender and `attachFormState`) |
| core/rules/strings.go, general.go, files.go; core/context/ctxRules, ctxForm; i18n/translations/*.go | Partial | RU4 |
| core/table/filter/tab_filter_resolvable.go, tab_filter_concrete.go | Full | RV-15 |
| core/context/ctxkeys/ctxkeys.go, core/context/cookie.go, network/middleware/csrf.go, every `ctxkeys` user | Full / Partial | NW11 |
| core/auth/throttle/throttle.go, core/context/login_throttle.go, config/login_throttle.go | Full | AU8 (written in this section; for the coverage ledger) |
| core/iridium/app.go (`RegisterPanels`, `ObserveRoutes`), core/panel/panel_resolvable.go (`ObserveRoutes`) | Partial | OWNER-1 follow-up |
| core/form/lifecycle.go (`currentFormModel`, `AutoBindArrays`), core/form/auto_bind_arrays_test.go | Partial / Full | OWNER-2, OWNER-4 follow-up |

## Findings

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| D16 | P2 | core/driver/gormdriver/registry.go `Get` | `Get[T]` handed every caller the same driver, so one resource's `WithGlobalQuery` (or filter, search, sort, after-save hook) applied to every other `Get[T]` user and a second `WithGlobalQuery` replaced the first: a tenant scope on one table narrowed or widened another. `Get` now builds a new driver on the `SetGlobalDB` database on every call. | FIXED d4923957 |
| T20 | P2 (security) | core/table/table_state.go `applyTableRequestLifecycle` | A disabled filter took whatever value the request (URL, the data and row routes' query, a `LoadTableStateUsing` state) gave it, so a filter disabled to keep a user to one scope was bypassed by editing the URL. Every table route now replaces a disabled filter's request values with its default (or none) before `OnTableRequest`, the driver and the query. Hidden filters unchanged (see the deviation above); `Filters`, `Hidden` and `Disabled` docs say filters are not access control. Follow-up (RV-2): the disabled filter's chip keeps its default in the client, and a `Multiple` one is seeded as a list. The Disabled/Hidden docs first went into generated code; 7f50949d moves them into the builder template. | FIXED 164fc38e, 5bf26886, 7f50949d |
| AU8 | P2 (security) | core/context/cookie.go `LoginUser`; new core/auth/throttle, core/context/login_throttle.go, config/login_throttle.go | No throttling (`ErrTooManyAttempts` declared, never returned) and every check at bcrypt cost 14 (about a CPU-second): unlimited guessing and a CPU-exhaustion lever. Now (Q27): new hashes at cost 12 with the unknown-account hash built lazily at that cost, and a user model implementing `user.PasswordHashUpdater` is rehashed on its next sign-in (SC-3: an older cost-14 hash otherwise shows by timing that the account exists; dormant accounts keep the gap until reset, documented). Outside development, failures counted in memory per identifier+address (5, cleared by a success), per identifier (50) and per address (100) in a 15-minute window, blocking for 15 minutes; a sign-in is reserved before the account lookup and charged alike for unknown and known identifiers, so the refusal shows nothing about which accounts exist; identifiers trimmed, lower-cased and hashed; the client address is the peer or, behind `config.TrustedProxies`, the forwarded client (IPv6 by /64). At most `GOMAXPROCS` password checks (dummy ones included) run at once; a sign-in waits up to 10 s, or until its client leaves. `config.LoginThrottle` changes or disables it; docs/authentication.md. The example login page's own `IPRateLimiter` is removed: one limiter. Follow-ups (RV-5, RV-7): sign-ins held open no longer pin a full table, and a failure whose entry made room for others still counts. Follow-up (compliance sweep, Q27): the cap on concurrent password checks still applied in development, where a sign-in could wait 10 s and be refused; development now has no sign-in limits at all. | FIXED 5e27c054, 67317ec0, bd8748e5, 5bc86df3, e55a9e6a |
| RU11 | P3 (security-adjacent) | core/rules/strings.go `URL`; core/field/components/input_concrete.go | `Input.URL()` only set the input type; the browser's url check accepts `javascript:` and `data:`, so a post stored a script URL. New `rules.URL(schemes...)` (http and https by default; absolute with a host, scheme compared regardless of case, an edge space or any control character refused since browsers drop them from a link), an implicit rule of every url-type input (`URL()`, `Type`, `TypeFn`). | FIXED 4dc4089c |
| A5 | P3 (performance) | network/http.go | Iridium's embedded bundle had no validator or `Cache-Control`: every full load downloaded it again. Each copy sent (plain, brotli, gzip) now has a content ETag computed once per embedded file, `Cache-Control: no-cache`, and a revalidation gets 304. | FIXED b2102e32 |
| T17 | P3 | core/action/actions/action_resolvable.go `Resolve`, `ResolveRaw` | An action whose route couldn't resolve came back as a nil `*ActionConcrete` in a non-nil interface; header and row actions were appended unchecked and the bulk check missed it, so the table panicked (page header, menu and navigation actions too). `Resolve`/`ResolveRaw` return a nil interface and every caller leaves a nil action out. Follow-up (RV-11): the panel's own header actions were still appended unchecked, so one whose route couldn't resolve panicked the navigation (every page's layout and the sidebar refresh); left out too. | FIXED 057b20fd, a248249d |
| S4 | P2 | core/iridium/iridium.go `Serve`, `listen` | A busy port moved the server to port+1..+9 in every environment, unreachable behind a firewall with no error; other listen failures were retried and reported as "no available ports". Production now fails naming host:port; development falls back only when the port is in use; the bound port is read back (port 0). | FIXED ef835029 |
| T13/T14 | P3 | core/table/table_definition.go, column/column_resolvable.go | `PerPageFn`/`PaginationStyleFn` took a row callback and `CellAttributesFn` a column callback for values resolved per table and per cell; the setter refused them (panic in development, dropped in production). Now `func(*ctxDriver.Column)` and `func(*ctxDriver.TableCell[T])`. | FIXED e072be25 |
| S8-1 | P3 (security-adjacent) | core/table/table_resolvers.go `buildDriverQuery` (SC-2) | A select or tab filter's value is sent to the driver whether or not it is among the filter's (per-request) options or disabled options, so an app that limits a filter's options per user does not limit what `filter[team]=<other>` returns. Documented on `TableDefinition.Filters` (filters are not access control; scope in the driver). Fix sketch: drop request values outside a select/tab filter's resolved options (a remote-search select filter needs its own check). | FLAG |
| FM54 | P2 | core/field/components/file_upload_concrete.go `Validate` | An upload request carrying several files for a field without `Multiple` reached the driver: the built-in local driver refuses more than one itself, but a custom driver stored them all. The field's `Validate` refuses it first (`validation.single`, 400). A submission giving a single field two references was already refused by the form state (SC-7 correction); a guard test keeps it so. | FIXED 8913c231 |
| FM56 | P2 | core/field/components/color_concrete.go; core/rules `HexColor` | A colour field saved any string (a crafted post stored `red`, markup, `javascript:`). New `rules.HexColor` (# and six hex digits, either case, no trailing newline), an implicit rule of the colour field (`NoImplicitRules` drops it for an app that gives the input `alpha`/`colorspace`). | FIXED 69c45456 |
| FM52 | P3 | select, native select, radio, tab buttons, select filter options | A nil options map panicked on render: `OptionsOrderedMap(nil)`, the concretes' `Options(nil)`, a resolver returning nil, and a nil `*OrderedMap` in the interface (the filter's nil check missed it). `collections.OrEmpty` at every entry point (SC-13). Follow-up (RV-15): a tab filter's `TabsOrderedMap(nil)` (refused by the setter's type check) and a nil `*OrderedMap` (read at render) still panicked; `OrEmpty` in both setters and the resolve. | FIXED 7ed48ce3, 191f1703 |
| S8-2 | P3 | every layout's `Attributes`/`AttributesFn` (builder template + 8 generated layouts) | (SC-15, T13/T14 class.) `Attributes(map[string]any)` and `AttributesFn(func(...) map[string]any)` stored into a `templ.Attributes` resolvable: an assert panic in development, the attributes dropped in production, for cards, field sets, grids, repeaters, tab containers, tabs, wizards and wizard steps. They take `templ.Attributes` now. | FIXED c8740c42 |
| WG12 | P3 | core/panel `Panel.Widgets` | Registered widget routes that nothing rendered. Removed (Q26); `widget.Register` docs point at `HeaderWidgets`/`FooterWidgets` (and `CustomRoutes` for a widget a page renders itself). | FIXED d1def04e |
| WG11 | P3 | view/core/widgets stat, table, form views | Only the chart showed `Label`. The three views show a non-empty label as a heading, once; none for an empty one (Q25). The `Label` docs (builder template) say so and suggest leaving it empty for a table or form with its own title (SC-22). | FIXED 2fc4cda8 |
| FM77 | P3 | core/form/decoder.go time list decoders | `[]time.Time` and `[]*time.Time` (SC-11) returned an empty list when the first value was empty, dropping the rest. An empty value keeps its place (zero time / nil); a lone empty value is still no times. | FIXED 499d1a4c |
| WG10 | P3 | core/action/actions `Callback`/`ModalForm`; core/widget `Register` | One table/form definition (or widget object) used by two pages renders the last page's routes on both. Chosen fix (of the two sketched): a warning at registration naming both routes (an action registered at a second route; a widget under a second slug), and docs on `NewTable`, `widget.Register` and the action's route saying to build one per page. A resource in two panels registers the same (panel-relative) routes and is not warned about. The table's `InlineUpdateSlug` belongs to its `TableResolvable`, which each page builds, so it is only shared through a widget (covered). Not done: resolving an action's URL per render from the page it renders on. | FIXED df47a9ec |
| AC7 | P3 | core/attributes/shortcuts | `ToJavaScript` removed (Q33); `NewShortcut` logs an unknown modifier or a missing key once per shortcut (a `sync.Map`, bounded at 256 shortcuts; `ShortcutFn` builds shortcuts per request, SC-20). | FIXED 98d0a580 |
| FM83, FM84, RU10, FM90 | P3 (docs) | docs/forms.md | Documented (Q28, Q22): a rule's error text is user-facing; a number input with a step needs a minimum; a raw `r.FormValue` sees a text area's CRLF; a locked row field with a legacy value blocks the save. | DOCS 9c18efd6 |
| D17 | P2 (docs) | docs/table-filters.md | Documented (Q17): filters match exactly (time filters need `WithFilter`), match modes are later work; disabled vs hidden filters; filters are not access control. | DOCS cd069771 |
| FM51 | P2 | core/field/components/select_resolvable.go `cloneSelectResolvable` | Confirmed (SC-9): `SearchResultsUsing` registers `search/<Name>` on the select's own actions, and `Multiple` returns a copy with a new, empty set that the form registers instead, so `SearchResultsUsing(...).Multiple()` rendered a search URL answering 404 (in a repeater's rows too). The copy registers the route again for a remote-search select; `Multiple().SearchResultsUsing(...)` already worked. | FIXED a671eef7 |
| AC5 | P3 (performance) | core/driver `IFindByIDs`; both drivers; core/action/actions bulk lookup | A bulk action ran one `FindByID` per selected row. Optional `driver.IFindByIDs` (SC-16: optional, so app drivers and test fakes keep compiling): GORM one `IN` query through the same scope and preloads as `FindByID` (shared `scopedQuery`), the slice driver one pass; the records in the order asked, each once, in scope only; the bulk action skips the missing ones with the same warning and falls back to `FindByID` per row for a driver without it. `drivertest.RunScopedSuite` checks the contract. The alpha candidate reverted it (8e4c01ee) pending RV-26; a641b2f4 brings it back. Follow-up (RV-26): a driver embedding a built-in one inherited `FindByIDs`, so a bulk action skipped a `FindByID` the wrapper overrides (a per-record check). `IFindByIDs` now names its driver (`LookupDriver`), and `driver.FindByIDsOf` takes the one query only when that is the driver in use (same type, comparable, equal), otherwise row by row; the GORM driver leaves out, before the query, an ID its key column can't hold (one such ID failed the whole `IN` on Postgres). | FIXED bcf45dcf, a641b2f4, d9816804 |
| FM49 | P3 | core/blocks/bfield/time_concrete.go `GetCustomConfig` | The picker's `minDate`/`maxDate`/`enable` used each bound's own location while the server compares a date-and-time field's instants in the field's location. Such bounds now use the field's location, or the app's when it has none (SC-23: no nil-location panic; table time filters never set one). A date-only field keeps each bound's written date, as its rule does since FM48. | FIXED 19278a57 |
| AC13 | P3 | core/action/actions action_authorization.go `refusesButton`, action_resolvers.go (button resolve); core/table/table_resolvers.go (row click, grouped), core/table/action `HasVisibleActions`; core/panel nav top | A refused action's button rendered and answered 403 when clicked: a row action allowed on some rows showed on every row, and header, page and menu actions, a row click or double-click and a group whose every action was refused did the same. Where a button renders with the context its route checks (every action but a bulk one), `Can` runs at render and a refused button is hidden (no button, menu item or shortcut); a refused row click leaves the row without click attributes; a group with nothing shown has no trigger or right-click menu; a `Can` that panics at render (it needs the posted form, say) counts as a refusal and is logged (SC-17). A bulk action's `Can` needs the selection, so its button stays and its route refuses, as the `Can` docs say (Q30). | FIXED 0651f0fc |
| FM47 | P2 | core/field/components/time_resolvable.go (`parseClockState`, `timeOnlyClock`, `pickerClock`), time_concrete.go (`clockBound`) | The picker writes a time-only value on 0001-01-01 and the field kept that date: in UTC, midnight on it is the zero time, which every layer reads as no value, so a UTC app saved 00:00 as no time and the field came back empty; other clocks sat on year 1, where a historical zone offset can move them. A time-only value now takes year 0 when it enters the state (browser, draft or crafted post, whatever date it was written with), is stored on 0000-01-01 in the field's location, and is shown to the picker on 0001-01-01 as it writes it (SC-10 a, b). `MinDate`/`MaxDate` on a time-only field are compared as clocks on that date (SC-10 c). Round trips through the slice driver and GORM on SQLite, app zones UTC and Toronto, under both TZs (Q19). docs/forms.md says what each kind of time field holds (3fab2cca). | FIXED 4a157bb1 |
| FM48 | P2 | core/field/components/time_resolvable.go (`calendarDate`, `parseDateState`, `modelDate`), time_concrete.go (`dateBound`) | A date-only field converted its value between the app's and the field's zones, so one stored date showed as different days: a date stored at midnight UTC (how a DATE column reads) showed as the day before in a field, or under a process zone, west of UTC. A date-only value is now a calendar date (Q20, SC-10 d): the picker's date is stored at midnight UTC and shown as that date whatever the app's, field's or process's zone; a stored time that isn't midnight UTC reads as its date in the field's location; `MinDate`/`MaxDate` compare written dates. Nine lifecycle subtests and one components test that checked instants on a date-only field now set `ShowTime`. Docs in 3fab2cca. | FIXED bb3e0416 |
| FM46 | P3 | core/field/components/time_resolvable.go `StateFromBrowser`, `StateFromModel`, `StateForModel` (`canonicalInstant`) | Instants entered the form state in RFC 3339, whose offsets are whole minutes, so a date and time in a zone's local mean time (Toronto before 1895, -5:17:32) lost its offset's seconds on every trip: noon was saved as 11:58:56. An instant whose offset has seconds is written in UTC at the three sites (SC-24). Date-only values are calendar dates since FM48 and no longer affected. | FIXED 9d5001cc |
| FM61 | P3 | core/blocks/bfield/constants/text.go, view/blocks/fields/text_input.templ, core/field/components/input_concrete.go | Every text input had a maximum length of 100 unless it set one: a longer address or title was refused by the server (422) and cut short by the browser's maxlength. No default now (Q21); the view renders `maxlength`/`minlength` only above 0 (SC-14: no `maxlength="0"`, table text filters share the view) and the implicit rule checks only the limits set (`MinLength` alone, `MaxLength` alone, both). | FIXED f985880e |
| FM80 | P3 | core/form/form_resolvers.go `prepareActionFileReferences` (the commit closure) | A submission that removed an upload had the file deleted after the action only if the record no longer referenced it, judged on the request's copy of the record. A custom action storing through its own code left that copy as loaded, still holding the file, so the file was kept and nothing referenced it again. The record is read again, once, before the removed files are judged (SC-21); a file the stored record still references is kept, as is every removed file when the record can't be read again or the action fails. | FIXED 9a66708e |
| RU4 | P3 | core/context/ctxRules `IFieldLabeler`, ctxForm `Field.LabelFn`/`FieldLabel`, core/form/lifecycle.go (`LabelFn`), core/rules strings.go/general.go (`fieldLabel`), files.go (`readableSize`), nine locales | `Same`/`Prohibits` named the other field by its form path ("Must match the field Password", or a row's relative path); the file and directory size limits were written in bytes in every locale. A rule context can now give a field's label (the form's field context resolves it, a repeater row's own field included) and the two rules use it, falling back to the path; size limits read in the largest unit they fill with at most one decimal, in each locale's words and decimal separator ("5 MB", "1,5 Mo", "500 octets"). `validation.file_size_max` and `validation.directory_size_max` take a size string now (`%s`) in all nine locales (SC-20). | FIXED a31cedba |
| FM78 | P3 | core/form/lifecycle.go `rebaseRecordItemIDs`, record_overlay.go, form_state_transport.go; core/formstate state.go, checkpoint_payload.go | A save gave new item IDs to the rows whose stored position changed (SC-21), so a structural command (remove, duplicate, reorder) queued while the save was in flight named an ID that no longer existed and was refused ("That change could not be applied"). Rows keep their IDs across a save. Each row loaded from the record has its origin (stored index and key fingerprint) sealed beside its ID (`formstate.RecordOrigin`, `State.SetItemOrigin`/`ItemOrigin`), set at load and after each save; added and duplicated rows have none, so they never take a stored row's key. The checkpoint payload is version 2; version 1 is still read, with origins taken from its legacy IDs; `formstate.NewRecordItemID` is deprecated. Follow-up (RV-40): an ID in two collections had its origin sealed once per collection and the checkpoint never reopened ("too large"); each origin is sealed once. | FIXED 1185fe10, 57ed548d |
| S8-3 | P2 | core/form/form_resolvers.go (the stay-on-page rerender after a save) | New; predates the audit. A form that stays on the page after saving answered with the contract sealed before the save, so a row the save's own queued change had added or duplicated was rendered but not declared, and the next save from that page was refused ("This form can no longer be continued", undeclared control). The rerendered form now seals a contract built from the fields it renders. In a browser the ordinary flow (add a row with the button, whose live request declares it, then save twice) was not affected; a Chromium test keeps that flow working. | FIXED 78f2a5b0 |
| S8-4 | P3 | core/iridium/iridium.go `Serve` | (SCOPE item 3, seen after S4.) `Serve` registered its SIGINT/SIGTERM handler only after listening and printing the banner, so a SIGTERM in that window took the default action and killed the process without a graceful shutdown (the port tests stop `Serve` as soon as it answers: "signal: terminated" once in a full run). `signal.NotifyContext` now runs before listening. | FIXED 5df3ad97 |
| NW11 | P3 | core/context/ctxkeys/ctxkeys.go; core/context/cookie.go, network/middleware/csrf.go | Request-context keys were plain strings, so a package keeping a value under "ir-user" (or any of the eight keys) read or replaced Iridium's (staticcheck SA1029). They are `ctxkeys.Key` now (SC-18). The session, cookie and session-value names (`AuthSessionID`, `AnonSessionID`, `FormBindingID`) stay strings, and the CSRF token's session and cookie get their own name, `ctxkeys.CSRFSession`, beside the `CSRF` context key. | FIXED 4d930877 |
| OWNER-1 | — (owner) | core/iridium/app.go, core/panel/panel_resolvable.go, network/wrapper | The owner's e05d47f2 (from audit/alpha-candidate, merged through audit/hardening 63c1156a): `IridiumApp.ObserveRoutes` and `Panel.ObserveRoutes` report every route pattern as mounted (general, asset and panel routes, panel path prefixed), after the mux accepts it. Follow-up (reviewer, P3): `RegisterPanels` passed the app's observer to every panel even when it had none, and a panel refuses an observer once its routes are registered, so listing such a panel panicked in an app that observes nothing; the observer is passed only when set. | OWNER e05d47f2; follow-up FIXED 2a9b21b2 |
| OWNER-2 | — (owner) | core/form/lifecycle.go `currentFormModel`, `AutoBindArrays` | The owner's aaa9895b: a save from indexed controls (`Names[0]`, `Names[1]`) prefixed a same-named layout's base value and dropped unedited positions (saved `[old a old b new a new b]`); unedited positions now come from the sealed base and the indexed controls own the collection. | OWNER aaa9895b |
| OWNER-3 | — (owner) | core/form/form_resolvers.go, form_state_transport.go | The owner's 6f1ead42: a repeater inside tabs renders its trigger under its tree path, which the sealed contract didn't know, so a live add or remove from it was refused (400). The contract seals the rendered trigger path beside the repeater (`trigger_path`), and only that path resolves to the repeater; an invented one is still refused. With S8-3 the rerender after a save carries it too. | OWNER 6f1ead42 |
| OWNER-4 | — (owner) | core/form/lifecycle.go `currentFormModel`, `AutoBindArrays` | The owner's 48bbe7c6: a save from indexed controls dropped the positions without a control, hidden or undeclared ones (`[new a, server update, new c, undeclared]` was saved as `[new a, new c]`); each submitted index now replaces only its own position, the rest come from the current record or the sealed fill model. Follow-up (reviewer, P3): `TestAutoBindArrays` still expected sparse indices compacted and failed; test and doc comment updated to the kept positions, and the doc says the existing values must come from the server. | OWNER 48bbe7c6; follow-up FIXED b142a386, 64d11fe1 |
| Q28 docs | P3 (docs) | core/rules/custom.go `Custom`; `ValidateFn` (builder template, ten generated fields, core/field/components/custom_resolvable.go) | (Compliance sweep.) docs/forms.md says a rule's error text is shown to the user, but the godoc where such a check is written said nothing; `rules.Custom` and every `ValidateFn` now say so and point at the docs, with `rules.NewValidationError` for internal failures. | DOCS aa0e1fe3 |
| Q7 test | P3 (test) | core/form | (Compliance sweep.) No test covered a stored value that is now a disabled option of a custom select. Added; Q7 holds (the untouched save is refused, another option saves), so no fix. | TEST 43e43b17 |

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
| RV-11 | core/panel `TestPanelLeavesOutHeaderActionsThatCannotResolve` | `panel_header_action_test.go:40: rendering the navigation panicked: runtime error: invalid memory address or nil pointer dereference` (GET `/admin/ir/nav`) |
| AC13 | core/table `TestRefusedActionsShowNoButton` | row: `row 2, which Can refuses, shows the archive button`; grouped: `... shows an actions menu`; row click: `row 2, which Can refuses, has the click action`; header: `a header action Can refuses shows its button`; panicking Can: `want the button on row 1 only`; bulk keeps its button on both |
| FM47 | core/form `TestTimeOnlyMidnightSurvivesSaveAndReload` (slice and GORM SQLite, 00:00 and 17:45, app zones UTC and Toronto; TZ=UTC and America/Toronto) | `time_roundtrip_test.go:140: saved 0001-01-01 00:00:00 +0000 UTC, want 00:00:00 on year 0` (all 8 subtests) |
| FM61 | core/form `TestTextInputsHaveNoDefaultMaximumLength` | `text_length_default_test.go:55: the input renders "maxlength=\"100\" mi"; want maxlength ""`; `:69: saving 150 characters: status 422, want 200` |
| FM80 | core/form `TestCustomActionStoringTheRecordFreesRemovedUploads` | `upload_removal_custom_action_test.go:71: the file the stored record no longer references was kept` |
| RU4 | core/rules `TestSizeLimitsAreReadable`, `TestSameAndProhibitsNameTheOtherFieldByItsLabel`; core/form `TestSameNamesTheOtherFieldByItsLabel` | `readable_messages_test.go:44: de, limit 5242880: ... (5242880 Bytes); want it to name "5 MB"` (every locale); `Must match the field Password` / `This field prohibits Password`; `same_label_test.go:69: no message names "Mot de passe"` |
| AC5 (restore) | core/table `TestBulkActionLoadsTheSelectionInOneQuery` | as bcf45dcf (`loading a selection of 4 rows ran 4 queries, want 1`); a641b2f4's files are identical to bcf45dcf's |
| RV-26 | core/table `TestBulkActionRunsAWrappingDriversFindByID`; core/driver/gormdriver `TestFindByIDsLeavesOutKeysTheColumnCannotHold`; drivertest `FindByIDs` (the lookup is the driver's own) | `table_bulk_action_wrapper_test.go:65: the action got rows [1 2 3], want [1 3]` and no warning; `find_by_ids_keys_test.go:44: the query was sent "not-an-id"` (and "1.5", "-1", "") |
| FM48 | core/form `TestDateOnlyFieldsKeepTheirCalendarDate` (slice and GORM SQLite; app zones UTC, Toronto, Tokyo; field zones none, Toronto, Tokyo; TZ=UTC and America/Toronto) | `time_roundtrip_test.go:170: field zone "America/Toronto": a stored 2026-03-01 shows as "2026-02-28T19:00:00.000"` (under TZ=America/Toronto also with no field zone) |
| FM46 | core/form `TestDateTimeBeforeStandardTimeKeepsItsSeconds` (slice driver; app zones UTC and Toronto; TZ=UTC and America/Toronto) | `time_lmt_test.go:32: saved 1890-01-01 11:58:56 -0517 LMT, want 1890-01-01 12:00:00 -0517 LMT` |
| FM78 | core/form `TestRepeaterRowsKeepTheirIDsAcrossASave` (and the guard `TestDuplicatedRowDoesNotTakeTheOriginalsKey`); core/formstate `TestCheckpointPayloadKeepsItemOrigins` (new API) | `repeater_stable_ids_test.go:27: save: That change could not be applied.` (removing a row by the ID it had before the save) |
| RV-40 | core/formstate `TestCheckpointPayloadSealsASharedItemsOriginOnce` | `item_origins_test.go:90: decoding: Form state is too large. Reload it to continue.` |
| S8-3 | core/form `TestRerenderedFormSavesAgainAfterRowChanges` (add, duplicate, remove, reorder, then save again from the rerendered form); e2e `repeater.spec.ts` "a form saved after adding a row with the button saves again" (Chromium; passes before and after) | `repeater_second_save_test.go:54: save: This form can no longer be continued. Reload it to continue.` (added, duplicated; removed and reordered passed already) |
| RV-15 | core/table `TestTabFilterWithNilTabsRenders` | nil: `defining the filter panicked: [ASSERT FAILED] Invalid field value type for Resolvable ...`; nil `*OrderedMap`: `rendering the table panicked: runtime error: invalid memory address or nil pointer dereference` |
| S8-4 | core/iridium `TestSigtermRightAfterListeningShutsDownGracefully` (holds the banner write on a full pipe so the signal lands in the window; -count=10 ok) | `signal: terminated`, then `FAIL github.com/iridiumgo/iridium/core/iridium` (the test binary killed) |
| OWNER-1 to OWNER-4 | the owner's tests: core/panel `route_observer_test.go`; tests/form_workflows `indexed_layout_test.go`, `tab_repeater_test.go` | verified by the reviewer (Review below) |
| OWNER-4 follow-up | core/form `TestAutoBindArrays` ("non-contiguous indices", "a position without a control keeps the existing value") | at the merge: `auto_bind_arrays_test.go:70: expected 2 values, got 3: [val0  val2]`; with the compacting code from before 48bbe7c6 the updated cases fail: `expected 3 values, got 2: [val0 val2]`, `expected [A b C d], got ["A" "C"]` |
| OWNER-1 follow-up | core/iridium `TestRegisterPanelsTakesARegisteredPanelWithoutAnObserver` | `register_panels_test.go:39: registering a panel whose routes are registered panicked: panel: route observation must be configured before registration` |
| AU8 (Q27, development) | core/context `TestConcurrentPasswordChecksAreCappedOnlyOutsideDevelopment` (development: 4 checks at once; production, cap 1: one at a time) | `login_throttle_config_test.go:290: at most 1 password checks ran at once, want 4` (development) |
| Q7 test | core/form `TestCustomSelectRefusesAStoredValueThatIsNowDisabled` (guard) | passes on the current code; with the stored value not disabled the untouched save answers 200, so it checks the disabled option |
| NW11 | core/context/ctxkeys `TestContextKeysDoNotCollideWithStringKeys` | `ctxkeys_test.go:22: the "ir-user" key read another package's value ...` and `:26: setting the "ir-user" key changed another package's value ...`, for all eight keys |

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
| RV-11 (057b20fd) | P3 fixed in a248249d (the panel's own header actions; the old code panics through the nav fragment route) |
| RV-12 (S4), RV-13 (T13/T14), RV-14 (FM56), RV-16 (S8-2), RV-17 (FM54) | OK |
| RV-15 (7ed48ce3 FM52) | P3 fixed in 191f1703 (the tab filter's `TabsOrderedMap(nil)` and a typed-nil tab map) |
| RV-18 | Breaking changes row for WG12 present |
| RV-19 to RV-25, RV-27 | OK |
| RV-22 nit | accepted: the once-set is keyed by the shortcut text |
| RV-26 (bcf45dcf) | P3 fixed in d9816804: the one-query path only through the driver's own lookup (`LookupDriver`, `driver.FindByIDsOf`), a wrapper's `FindByID` runs per row (HTTP test); unparsable keys left out before the GORM query (SQLite test on the query's vars; the drivertest contract checks the lookup is the driver's own) |
| RV-28 to RV-33 (a248249d, 0651f0fc, 4a157bb1, f985880e, 9a66708e, a31cedba) | OK. RV-33 nit (1048575 bytes reads "1024 KB") accepted: a limit just under a unit rounds up to it |
| RV-34 to RV-39 (merge 75bcb481, a641b2f4, d9816804, bb3e0416, 3fab2cca, 9d5001cc) | OK; the merge's `--remerge-diff` is empty and its static/assets are hardening's |
| RV-40 (1185fe10 FM78) | P3 fixed in 57ed548d (each origin sealed once); the reviewer's probe passes at 4d930877 |
| SC-10 | FM47 (a-c) in 4a157bb1, FM48 (d) in bb3e0416 |
| SC-14 | FM61 in f985880e |
| SC-17 | AC13 in 0651f0fc |
| SC-18 | NW11 in 4d930877 (typed keys for the context keys only; the names stay strings; `CSRFSession`) |
| SC-21 | FM78 in 1185fe10, FM80 in 9a66708e |
| SC-24 | FM46 in 9d5001cc |
| SC-25 | for the lead (test infrastructure): the core/form_test compile peaks near 11.3 GB at GOGC=25 and ran out of memory at the default GOGC on this 16 GB machine; every core/form run here used GOGC=25, one package per lock hold |
| RV-41 to RV-45 (78f2a5b0 S8-3, 57ed548d RV-40, 191f1703 RV-15, 5df3ad97 S8-4, 4d930877 NW11) | OK |
| OWNER-1 (e05d47f2) | P3: `RegisterPanels` panicked for a registered panel with no observer; fixed in 2a9b21b2 |
| OWNER-2 (aaa9895b), OWNER-3 (6f1ead42) | OK (OWNER-3 checked with S8-3: a tabbed repeater's add, save, add, save passes after the merge) |
| OWNER-4 (48bbe7c6) | P3: `TestAutoBindArrays` expected compaction; test, doc comment and breaking row in b142a386, 64d11fe1 and this notes commit |
| NW11 breaking row in AUDIT.md (reviewer) | the row is in Breaking changes below; AUDIT.md is the lead's to fold |
| RV-46 to RV-50 (7efaf784 merge of hardening 63c1156a, b142a386, 2a9b21b2, 64d11fe1, aa08b59d notes) | OK; RV-49's wording nit fixed in 8c2760e5 |
| e55a9e6a (Q27), 8c2760e5 (RV-49 nit), aa0e1fe3 (Q28 docs), 43e43b17 (Q7 test) | verdicts pending at this commit |

## Breaking changes

| Change | Migration |
|---|---|
| `gormdriver.Get[T]()` returns a new driver on every call instead of one shared driver per model (D16). | Configure the driver once (`WithGlobalQuery`, `WithFilter`, ...) and pass that driver to every resource, table and form that should share the configuration; a second `Get[T]()` no longer sees it. |
| A disabled table filter ignores the value a request, a link or a stored table state gives it and applies its default, or no value (T20). | Enable the filter where a link or stored state must set it, or set the value from `OnTableRequest`. |
| `HashPassword` makes bcrypt cost 12 hashes instead of 14 (AU8). Older hashes still verify, but checking one takes longer than an unknown account, which shows by timing that the account exists. | Implement `user.PasswordHashUpdater` on the user model so accounts are rehashed at their next sign-in, and reset dormant accounts' passwords if their existence must not show (docs/authentication.md). |
| Outside development `LoginUser` answers `ErrTooManyAttempts` past its failure limits, and runs at most `GOMAXPROCS` password checks at once (AU8; development has neither, e55a9e6a). | Set `config.LoginThrottle` to change the limits or `Disabled` to turn them off; behind a reverse proxy set `config.TrustedProxies`, or every client shares the proxy's address. Handle `ErrTooManyAttempts` on the login page. |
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
| A button whose action's `Can` refuses the request is hidden where the contexts match, and `Can` runs on every render of the button (AC13). | A `Can` that needs only the route (the posted form) should tolerate being called with the button's context, or move that check into the callback; a bulk action's button is unchanged. |
| Time-only values are stored on 0000-01-01 in the field's location instead of 0001-01-01 (FM47). | Code comparing a stored time-only value's clock, or a `MinDate`/`MaxDate` written on year 1, works unchanged (bounds are compared as clocks); a report formatting the date part of a time-only column sees year 0. |
| A date-only field (no `ShowTime`) stores the picked date at midnight UTC and shows a stored value as its calendar date whatever the zones, instead of converting between the app's and the field's zones (FM48). | Format or compare date-only values in UTC (their year, month and day in UTC); give a field that holds an instant `ShowTime`. |
| A text input has no default maximum length (FM61); `constants.TextMaxLength` is 0. | Set `MaxLength(n)` where a limit is wanted. |
| `validation.file_size_max` and `validation.directory_size_max` take a size string (RU4). | An app catalogue overriding them must use `%s`; the new `ui.size.*` and `ui.number.decimal_separator` keys are translated in the nine built-in locales. |
| `driver.IFindByIDs` has a second method, `LookupDriver() IDriver[T]` (RV-26). | A driver implementing `FindByIDs` itself returns itself from `LookupDriver`; a driver embedding a built-in driver and overriding `FindByID` is asked row by row unless it implements both. |
| The form state's checkpoint payload is version 2 (FM78); version 1 is still read. `formstate.NewRecordItemID` is deprecated. | Nothing for apps; during a rolling deploy a form opened on a newer instance asks to be reloaded on an older one. Code minting record item IDs uses `NewItemID` and `State.SetItemOrigin`. |
| The request-context keys in `ctxkeys` (`Panel`, `PanelPath`, `User`, `Locale`, `CSRF`, `NonceKey`, `FEIDOverride`, `FEIDResolved`) are `ctxkeys.Key`, not `string` (NW11). | Pass them to `context.WithValue`/`ctx.Value` as they are; a value stored under the plain text (e.g. "ir-user") no longer reaches Iridium; where a string is needed use `string(key)`; the CSRF session and cookie name is `ctxkeys.CSRFSession`. |
| `form.AutoBindArrays` and form saves keep sparse indices at their positions instead of compacting them: `x[0]` and `x[2]` give `[val0, "", val2]`, and a position without a control keeps the record's value (OWNER-4, 48bbe7c6). | Sparse indices keep their positions; an app relying on compaction compacts the slice itself. |

## INPUT

- **AU8 per-identifier limit (lockout trade-off).** `MaxFailuresPerIdentifier` (default 50 in 15 minutes) stops
  guessing one account's password from many addresses, but anyone who can send 50 failures from 10 addresses (the
  per-pair limit is 5) locks that account out everywhere for 15 minutes, its owner included. Options: (a) keep 50
  (current; within NIST 800-63B's "no more than 100 consecutive failures"); (b) raise it to 100; (c) off by default
  (per-pair and per-address limits only), leaving distributed guessing to the per-address limit. Recommendation: (a),
  documented in docs/authentication.md with how to raise or turn it off.

## Left to do

Every SCOPE item is committed and pushed, the final merge of origin/audit/hardening (63c1156a: section 7, its fold,
the owner's four fixes) is in (7efaf784), and the two follow-ups on the owner's commits are done (b142a386 and
64d11fe1 for OWNER-4, 2a9b21b2 for OWNER-1). After the merge the bulk lookup reads section 7's JSON-array IDs and
still goes through `driver.FindByIDsOf` (RV-26), with AC13's render hide beside it; no context key is used as a
string. After section 8's fold (hardening e68f7a64, fast-forwarded), the compliance sweep added e55a9e6a (Q27:
no password-check cap in development), 8c2760e5 (RV-49 wording), aa0e1fe3 (Q28 godoc) and 43e43b17 (Q7 test). Left:

1. Reviewer verdicts on e55a9e6a, 8c2760e5, aa0e1fe3 and 43e43b17 (7efaf784 to aa08b59d passed as RV-46 to RV-50).
2. For the lead: the NW11 and OWNER-4 breaking-change rows into AUDIT.md when section 8 is folded in; the three AU8
   files (Files read) into the coverage ledger; SC-25 (test memory).
3. Still open by decision: S8-1 (FLAG, option-limited filters), the Q18 hidden-filter deviation (with the owner),
   WG10's per-render action URLs (not done), the AU8 INPUT.

Gotchas: run every command whose package's tests import core/form through pair/locked.sh, one package per hold,
GOGC=25 with `-p 1 -gcflags=-c=1` (the core/form_test compile runs out of memory otherwise); the worktree harness
refuses loops and compound git commands, so run them one by one or from a scratch script.

## Checks run

- `go test ./core/driver/gormdriver/` (TZ=UTC): ok.
- `go test ./core/table/...` (under the core/form lock, `-p 1 -gcflags=-c=1`): ok.
- Round 5 (lock, TZ=UTC, at a671eef7 plus the AC5/FM49/RV-11/AC13 work): core/table (AC13's row-click subtest failed
  on a test mistake, fixed since), core/panel, core/action/..., core/layout/..., core/page/..., core/field/...,
  core/form: ok.
- `go test -race ./core/attributes/shortcuts/ ./core/driver/...` (TZ=UTC): ok (98d0a580, bcf45dcf).
- `go test ./core/blocks/bfield/` under TZ=UTC and TZ=America/Toronto: ok (19278a57).
- `go test ./tools/generate_builders/` ok (2fc4cda8).
- Every fix since: its regression test fails with only the fix reverted (the failure in Regression verification) and
  passes with it; one package per lock hold through pair/locked.sh with GOGC=25.
- Stash items (a248249d to a31cedba), round 7 under TZ=UTC: core/field/..., core/table/..., core/panel,
  core/action/..., core/page/..., core/blocks/..., core/rules, i18n, view/..., test/integration/... ok; core/form's
  full run failed on length_whitespace_test's default-limit case, replaced before f985880e by a `MinLength` case.
- Merge 75bcb481: `go build ./...` and `go vet ./...` ok; core/form and core/field/components ok under TZ=UTC and
  America/Toronto (covering the stash items); ./core/... ./i18n/... ./view/... ./network/... ./config/...
  ./test/integration/... ./tools/... ./cmd/... ok under UTC except core/iridium, killed once by the SIGTERM race
  (S8-4; passed -count=3 alone).
- RV-26 (d9816804): core/table, core/driver/..., core/action/... ok; `go test -race ./core/driver/...` ok.
- FM48 (bb3e0416): core/form and test/integration/... ok under TZ=UTC and America/Toronto; core/field/... under UTC
  and core/field/components under Toronto ok.
- FM46 (9d5001cc): core/form and core/field/components ok under TZ=UTC and America/Toronto.
- FM78 (1185fe10): core/form (TZ=UTC), core/formstate, core/field/layout/repeater ok.
- S8-3 (78f2a5b0): core/form ok (TZ=UTC); Chromium repeater.spec.ts on port 18807: the new test passes with and
  without the fix (two exploratory tests that queued the change by hand were dropped: the create page doesn't render a
  queued change, so they failed on both).
- RV-40 (57ed548d): core/formstate ok; the reviewer's probe passes at 4d930877.
- RV-15 (191f1703): core/table, core/table/filter ok.
- S8-4 (5df3ad97): core/iridium ok, -count=10 ok.
- NW11 (4d930877): `go build ./...` and `go vet ./...` clean; core/context/..., i18n, network/sse, network/middleware,
  core/notification ok.
- Merge 7efaf784 (hardening 63c1156a): `go build ./...` and `go vet ./...` clean under pair/locked.sh; core/form under
  TZ=UTC failed only `TestAutoBindArrays` (OWNER-4, fixed in b142a386); tests/form_workflows, core/action/...,
  core/panel, core/iridium, core/rules, core/table/..., network/..., core/formstate, core/context/..., core/driver/...,
  cmd/..., config/..., core/asset, core/field/..., core/layout/..., core/routes, tools/generate_builders/..., view/...
  ok (TZ=UTC, one pattern per lock hold).
- b142a386: core/form ok under TZ=UTC and America/Toronto. 2a9b21b2: core/iridium and core/panel ok. `go vet` of
  core/form and core/iridium ok at 64d11fe1.
- Compliance sweep: core/context/..., config/..., core/auth/... ok (and the throttle tests -race -count=3);
  tools/generate_builders ok; core/form, core/field/components, core/rules ok at 43e43b17 (TZ=UTC, one per lock hold).
- Lapses of the lock rule: before the one-package-per-hold rule, `go build ./core/form/` and `go test`/`go vet` of
  ./core/driver/... (the gormdriver tests import core/form) ran once each without the lock; after the final merge, one
  `go test -run` of the new core/iridium test (core/iridium imports core/form) did too, and in the compliance sweep
  one `go test ./core/context/...` (core/context/session's tests import core/form).
