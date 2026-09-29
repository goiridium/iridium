# Section 4: Widget API (owner request 3) + pages leftovers

Pair run. Implementer branch `audit/s4-widgets-pages` (off `audit/hardening` @ 39dae533). Shared files:
`audit-notes/pair/sec4/` in the scratchpad (`commits.md`, `review.md`). New finding IDs: `S4-<n>`.

## Files read
| File | Status | Note |
|---|---|---|
| core/widget/*.go (6, + new register.go) | Full | base resolvable, concrete, resolvers, unavailable |
| core/widget/chart/*.go | Full | |
| core/widget/stats/*.go | Full | |
| core/widget/table/*.go | Full | |
| core/widget/form/*.go | Full | |
| view/core/widgets/*.templ | Full | chart, chart2 (removed), stat, table, form |
| tools/generate_builders/main.go, templates/widgets.go | Full | Label/Hidden/Visible templates of fields, layouts, columns, filters, pages compared |
| tools/generate_builders/templates/pages.go | Partial | SkipPanel/SkipAuth |
| core/page/panel/panel_page_resolvable.go | Full | |
| core/page/panel/resolvers.go | Partial | resolvePageWidgets, resolveBasePanelPage |
| core/page/panel/custom_panel_page.go, panel_table_page.go, panel_form_page.go, panel_form_record_page.go | Partial | constructors, RegisterRoutes, CompileRoute, CanAccess |
| core/page/panel/panel_nav_group.go | Full | hand-written part |
| core/page/base_page.go | Full | |
| core/action/traits/actionable.go | Full | |
| core/action/actions/action_resolvable.go | Partial | Callback/ModalForm registration (`ActionRouting.SlugStr` set at registration) |
| core/panel/panel_resolvable.go | Partial | middleware builders, generateStack, register* |
| core/resource/resource.go, interfaces.go | Full | |
| network/wrapper/mux.go | Full | |
| core/table/table_resolvable.go, core/form/form_resolvable.go | Partial | SetSlug (idempotent) |
| cmd/alias/templates/widgets.go | Full | generated widget aliases (TableWidget, StatWidget, Stat): no renamed builders |
| cmd/alias/templates/pages.go | Full | page helpers (SC-10) |
| core/layout/navigation/nav_link.go, nav_link_group.go, nav_bar.go | Full | L2, L3 |
| core/routes/types.go | Partial | Resolve/resolve (escaping of filled values) |
| core/form/lifecycle.go | Partial | currentFormModel, collectionRowFields, createFieldLevelContext, resolveNodes, savedFromDraft |
| core/form/record_overlay.go | Partial | restoreRecordRows, recordRowFor, restoreRow |
| core/form/form_definition_resolvable.go | Partial | Copy, Disabled, Action |
| core/field/base_field_concrete.go | Partial | Validate |
| core/formstate/state.go | Partial | Baseline (considered for S3-6) |
| (reviewer) pages, panels, widgets, navigation and page-helper files of each commit, with their callers | Full | see pair/sec4/review.md RV-1..RV-14 |
| docs/*.md, README.md | Partial | grep for widget builders, middleware, SkipAuth: none needed changing |

## Findings
| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| OR3 | — | core/widget/**, tools/generate_builders | Owner request 3 (Widget API style). Widget builders were `SetName`/`SetNameFn`, `SetHidden`/`SetHiddenFn`, `SetLazyLoad`/`SetLazyLoadFn` (and the chart's `WidgetName`/`WidgetNameFn`) on the embedded `WidgetResolvable`, returning the base type, so a chain lost the widget's own builders (`SetHidden(true).Stats(...)` did not compile). Every widget type now has generated `Label`/`LabelFn`, `Hidden`/`HiddenFn`/`Visible`/`VisibleFn` (field style, returning the widget's own type; Fn context: the chart's `Context`, `*ctxWidget.Widget` for the others) next to `Span`. Storage `LabelStr`/`HiddenBool`, getters `GetLabel`/`IsHidden`. | FIXED 24a28d03 |
| WG1 | P3 | core/widget lazy load | Lazy loading was stored and never read. Removed with OR3 (field, getters, builders, resolver line). | FIXED 24a28d03 |
| PGS-15 | P3 | view/core/widgets/chart2.templ | Unused `MetricChart` demo (inline `x-data`, console logging, not CSP-compatible). Removed. | FIXED 7989e542 |
| S1-1 | P3 | widget/chart `RegisterRoutes` | The chart registered `"/widget/" + slug`, under a page `"/widget//reportssales"`: outside the page and not a clean path (ServeMux redirects before any handler), and nothing called it. A chart renders with its page; it now registers no route, like stats. | FIXED e840c418 |
| PGS-14 | P3 (hidden part P2, Q4) | widget `Component(w, r)` | The stats widget's `Component(w, r)` returned `templ.NopComponent` (renders nothing), and no widget type's `Component(w, r)` checked Hidden: a widget hidden from a user rendered its data for them in a page's own content. Stats now resolves and renders; all four check `HiddenFor` before resolving content. | FIXED 22d6c2f3 |
| S4-1 | P2 (security, Q4) | core/panel `Panel.Widgets` / `registerWidgets` | Panel-level widgets registered their routes on the auth tier directly: no Hidden check (a table widget hidden from guests served them its rows) and the widget's actions were never registered (row actions 404). The page's registration moved to `widget.Register` (hidden gate on every route + actions under the slug), used by pages and `Panel.Widgets`. Note: panel widgets are never rendered by the panel itself (see INPUT). | FIXED fde49954 |
| S4-2 | P2 (Q4) | page/panel `resolvePageWidgets` | A page resolved each widget's content (table `DriverFn`, form `FillModel`) and only then dropped hidden widgets: a widget hidden from a user loaded its data for them on every page view, and a hidden widget whose content failed kept its slot with the rendering error, shown to the users it is hidden from. `HiddenFor` (own settings only) is checked first. A widget whose context cannot be built now counts as hidden on the page too (logged), as on its routes. | FIXED c3072e7e |
| PGS-11 | P3 | core/panel `Middleware`/`PanelMiddleware`/`AuthMiddleware` docs; page `SkipPanel`/`SkipAuth` docs | Docs said PanelMiddleware runs after AuthMiddleware ("request already authenticated, use for permission checks"); the stack is root → panel → auth, so such a check sees no user. Docs corrected (checks that need the user: AuthMiddleware or CanAccess); SkipAuth/SkipPanel documented, including that SkipPanel alone has no effect (the auth tier wraps the panel tier). Guard test pins the order. | FIXED 75579df1 |
| PGS-12 | P3 | core/resource `RegisterRoutes`; page/panel `PanelNavGroup.RegisterRoutes`; core/panel `registerPanelItems` | Resource pages and nav-group children (nested groups too) were always registered on the auth tier, so their SkipAuth/SkipPanel were ignored (a public page in a group or resource demanded a login). New `wrapper.TieredRegisterer` (`RegisterTieredRoutes(stack)`), implemented by resources and nav groups and preferred by the panel; each page goes through `MuxFor`. A page's own sub-pages stay beneath the parent's route and checks (unchanged, intended since PGS-4). | FIXED be4eb347 |
| PGS-13 | P3 | page/panel `CompileRoute` (`Carrier.Prefix`), `RegisterWidgets` (`SetSlug`) | Registering the same resource/page in a second panel re-prefixed the carried actions and re-composed widget slugs; both panels then rendered doubled URLs the first panel never registered (its row actions and table widgets 404). The page keeps its carrier's routes and each widget's own slug from the first compile/registration and composes from them. A widget listed twice on one page is registered once (it used to get a second, doubled route set; with stable slugs it would otherwise be a duplicate-pattern boot panic). Not covered: one widget or table definition object shared by two different pages (see Left to do). | FIXED 27ad958a |
| L2 | P3 | layout/navigation `newNavLinkWithConcrete`, `newNavLinkGroupWithConcrete` | A sidebar entry whose route has parameters (a page at `/teams/{team}/members`; a resource whose first page is `{id}/profile`) linked the pattern itself, which answered 404 or looked up a record named "{id}". Links now fill route parameters from the nav's request (`routes.Resolve`, values escaped); an entry the request cannot fill is not linked (a leaf is left out: the leaf view ignores `Navigable` and would render `href=""`), and a resource links to its first page it can link. Follow-up L2-b (below). | FIXED 97397e9c |
| L2-b | P3 | core/panel `navFragment`; sidebar refresh | (RV-12) Route values come from the request the nav is built for: a full page load has them, but the nav-refresh fragment (`GET <panel>/ir/nav`) has none, so a refresh on a team page drops the team links; and HTMX navigation swaps only `#content`, so the sidebar keeps the values of the last full load (from team 5 to team 7, Members still links to team 5; arriving from /admin, it is missing). Before L2 these links were always broken. Fix sketch: in `navFragment`, match `HX-Current-URL` against the panel's mux (`ServeMux.Handler` gives the pattern) and fill the path values from it; have a navigation between different route values refresh the sidebar (a response header from pages with route parameters, or sidebar.js comparing values). Or document that a page with route parameters should be `NavigationHidden` (record pages already are by default). | FLAG |
| L3 | P3 (fatal crash, custom nav elements only) | layout/navigation `newNavLinkGroupWithConcrete` | A custom `IPanelNavElement` whose children lead back to an ancestor (or itself) recursed until `fatal error: stack overflow`, ending the process on the first page load (built-in cycles already fail at boot). The builder keeps an ancestor set keyed by (type, pointer) and leaves a repeating child out with a warning; RV-13 follow-up: an element returning new child objects on every call is stopped at a depth of 32 (`maxNavDepth`). | FIXED e3b95743, a9fb8867 |
| S4-3 | P3 | core/action/actions `Callback`/`ModalForm` (`ActionRouting.SlugStr` set at registration) | One table (or form) definition object used by two pages, e.g. a resource list page and a dashboard table widget built from the same `TableDefinition`: both pages register the row actions under their own paths, but the action object is shared and keeps the route registered last, so both pages' buttons post to it. Probe (list page "orders" + widget "recent" on "dashboard", one definition): the list page renders `/admin/dashboard/recent/actions/table/actions/1/archive`. It works while both pages allow the same users; when the dashboard is `CanAccess`-gated or the widget `HiddenFn`-hidden, the list page's row actions answer 403 for users the list page allows. No privilege gain (each route keeps its own page's checks). Fix sketch: resolve an action's URL per render from the page it renders on (the carrier prefix it was registered under) instead of storing one on the shared action; or warn at registration when an action object gets a second, different route and document "one page per table/form definition" (build definitions with a function). | FLAG |
| S4-4 | P3 (performance) | core/formstate `State.Collections` | Listing the draft's repeaters built a full view of the draft, copying every value. The form asks for them per field (which fields are saved from the draft: once per field since ac2fa263, and per field context since feea677b), so a large repeater form did work proportional to fields times values on every request. `Collections` now copies only the repeaters (same sorted result). | FIXED 5c29fae2 |
| SC-10 (sec6) | P3 | cmd/alias/templates/pages.go `ViewPage` (generated into every `*_iridium.go`) | `ViewPage(f)` called `f.Disabled()` on the caller's form; pages copy their form at construction, so every page built from `f` after `ViewPage(f)` (`EditPage(f)`, `CreatePage(f)`) was disabled: fields rendered disabled, nothing could save. (`EditPage(f)` before `ViewPage(f)` was already safe.) `ViewPage` disables `f.Copy()`; `CreatePage`/`EditPage` also copy before setting their save action (dead in practice: `NewForm` defaults the action to a save). Generated files regenerated with `go generate`. | FIXED 84fe663b |
| S3-6 | P2 (validation bypass) | core/field/base_field_concrete.go `Validate`; core/form/lifecycle.go `createFieldLevelContext` | Proven: a repeater row field refused while editable (`MaxLength(3)`, "TOOLONG") and then made disabled or read-only by a `DisabledFn`/`ReadOnlyFn` was saved from the draft without its rules (locked fields skip their rules; rows are rebuilt whole from the draft), so a user could store a value the rules forbid (for example a select option refused to them). Fix, following RV-15's precedent for hidden row fields: a field saved from the draft runs its rules even when disabled or read-only, and the save answers 422 with its message. The fuller option (b) is INPUT S4-I3. | FIXED feea677b |

## Regression verification
| ID | Test | Old-code failure (observed by reverting only the fix) |
|---|---|---|
| OR3, WG1 | core/page/panel `TestWidgetLabelAndVisibilityBuilders` (+ updated `TestHiddenWidgetsAreLeftOffThePage`, `TestHiddenWidgetRoutesRefuseTheUsersTheyAreHiddenFrom`, chart unit tests) | does not compile: "cannot call stats.NewStatsWidgetResolvable("hidden").Hidden (variable of struct type tools.Resolvable...)", "HiddenFn undefined" |
| PGS-15 | none (dead code removed; `go build ./...`) | — |
| S1-1 | core/page/panel `TestPageWidgetRoutesAreCleanPathsBeneathThePage` | widget route "/widget//reportssales" is not a clean path beneath the page |
| PGS-14 | core/page/panel `TestWidgetComponentRendersForTheUsersItIsShownTo` | stats: an admin sees "" (want "Visits today"); chart, table, form: hidden from guests but rendered their markup |
| S4-1 | core/panel `TestPanelWidgetsRefuseHiddenUsersAndServeTheirActions` | guest /admin/orders/table/data: status 200, want 403; archive route: status 404 for guest and admin |
| S4-2 | core/page/panel `TestHiddenPageWidgetsAreNotLoadedForTheUsersTheyAreHiddenFrom` | a guest's page view loaded the hidden widgets' data: map[orders:1 settings:1]; the guest's page shows "We encountered an error rendering this component." |
| PGS-11 | core/panel `TestPanelMiddlewareRunsInTheDocumentedOrder` | guard for a doc fix: passes on the old code by design |
| PGS-12 | core/panel `TestGroupedAndResourcePagesKeepTheirSkipFlags` | /admin/help/status, /admin/help/legal/terms, /admin/docs/guide: status 401, middleware ran "root,panel,auth" |
| L2 | core/layout/navigation `TestNavLinksFillRouteValuesFromTheRequest` | "Members" links to the route pattern "/admin/teams/{team}/members"; Cities links to "/admin/cities/{id}/profile" |
| L3 | core/layout/navigation `TestNavigationCycleIsCutWhereAnElementRepeats`, `TestNavigationStopsAtItsDepthLimit` (both with a 2 MB stack limit) | fatal error: stack overflow (cycle: at e3b95743's parent; depth: at e3b95743, "goroutine stack exceeds 2097152-byte limit") |
| SC-10 | core/page/example `TestPageHelpersLeaveTheFormTheyAreGivenUnchanged` | ViewPage disabled the form it was given; the create page built after ViewPage renders `<input ... name="Email" ... disabled>` |
| S3-6 | core/form `TestLockedRepeaterRowFieldDoesNotSaveARefusedDraftValue` (DisabledFn, ReadOnlyFn) | status 200, stored {ID:1 Name:n2 Items:[{ID:11 Code:TOOLONG}]}: the locked row field's refused value was saved |
| S4-4 | core/formstate `TestCollectionsDoNotCopyTheDraftValues` | listing one repeater allocated 512 times for a draft of 500 values |
| PGS-13 | core/panel `TestResourceRegisteredInTwoPanelsServesItsRenderedURLsInBoth`; core/page/panel `TestWidgetListedTwiceOnAPageRegistersItsRoutesOnce` | /admin: POST .../orders/list/orders/list/recent/actions/table/actions/1/flag 404, POST .../orders/orders/list/actions/table/actions/1/archive 404, GET .../orders/list/orders/list/recent/table/data 404. Guard: old code widget slug "/reports/reports/orders"; the fix without the dedupe panics "pattern /reports/orders/table conflicts" |

## Review
- RV-1 (24a28d03), RV-2 (notes), RV-3 (7989e542), RV-4 (e840c418), RV-5 (22d6c2f3), RV-6 (fde49954), RV-7 (c3072e7e),
  RV-8 (75579df1), RV-9 (be4eb347), RV-10 (27ad958a), RV-11 (notes), RV-14 (84fe663b): OK.
- RV-12 (97397e9c) OK with a follow-up: route values only on full loads → FLAG L2-b (options and sketch above).
- RV-13 (e3b95743) OK, optional depth cap → fixed in a9fb8867.
- RV-15 (feea677b) OK; trade-off of S4-I3(a) confirmed by probe, narrower option (a') added to S4-I3.
- RV-16 (a9fb8867), RV-17 (notes), RV-18 (5c29fae2), RV-19 (notes): OK. No SC items were raised for this scope.

## Breaking changes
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

## INPUT
- **S4-I1: show a widget's Label in the stats, table and form views?** Label is on every widget type (lead's decision) but only the chart renders it. Options: (a) leave it for custom views (current); (b) render it as the widget's heading in the default stats/table/form views when set (empty label renders nothing, so existing pages are unchanged). Recommendation: (b), otherwise `Label` on those types looks broken.
- **S4-I2: `Panel.Widgets`.** Panel-level widgets register their routes (now gated) but the panel never renders them; the only use is a widget a page's own content renders with `Component(w, r)`. Options: (a) keep and document that use; (b) remove `Panel.Widgets` before the alpha and point that use to the page's `HeaderWidgets`/`FooterWidgets` or `CustomRoutes` + `widget.Register`. Recommendation: (b), a builder named like a dashboard that shows nothing invites misuse.

- **S4-I3: what a locked repeater row field saves (S3-6 option (b)).** Today a row is saved whole from the draft, so
  disabled, read-only and hidden row fields save their draft value, and since feea677b and ac2fa263 they run their
  rules. Options: (a) keep (current): safe, but a row field the user cannot edit can refuse the save (a stored value that
  breaks a rule tightened since, or `Required` on an empty disabled field in a new row), with the message shown on that
  field; (b) save locked row fields like top-level ones: a row loaded from the record keeps its stored value for them
  (a per-row owned set in `restoreRecordRows`), a new row gets their default, and their rules are skipped. (b) changes
  what a disabled row field saves: a value a hook computes into it (a disabled "line total") would no longer be saved,
  as already for top-level disabled fields, unless the field is read-only and `Dehydrated`; (a') (reviewer, RV-15) run
  a locked row field's rules only when its draft value differs from what the save would otherwise keep (the stored
  row's value for a loaded row, the field's default for a new row): it still refuses the S3-6 value, lets an untouched
  legacy value through as a top-level locked field does, and keeps saving (and validating) values a hook computes into
  a disabled row field; the stored rows are already at hand in `recordRowFor`/`restoreRow`. The reviewer's probe
  confirmed (a)'s cost: an always-disabled row field with a stored "LEGACY" value over `MaxLength(3)` makes every edit
  of the record answer 422. Recommendation: (a'), since it removes the stuck-form case without changing what a row
  saves; (b) only if rows should follow the top-level rule exactly.

## Left to do
- L2-b (FLAG above): nav-refresh fragment and HTMX navigation keep the last full load's route values.
- S4-3 (FLAG above): one table/form definition or widget object shared by two pages renders the last page's routes on
  both. Same class for a widget object placed on two pages (its slug is set at registration).

## Checks run
- `TZ=UTC go test -count=1 -p 2 ./core/widget/... ./core/page/... ./core/panel/... ./core/resource/... ./tools/... ./view/... ./network/...` ok (27ad958a)
- `TZ=UTC go test -count=1 ./core/layout/... ./core/panel/ ./view/core/navigation/ ./core/page/example/ ./cmd/... ./test/integration/... ./core/field/... ./core/context/...` ok (a9fb8867)
- `core/form` full suite under the lock with `-p 1 -gcflags=-c=1`, `TZ=UTC`: ok (feea677b, and with core/formstate at 5c29fae2)
- `go build ./...`, `go vet ./...` (under the lock), generator `-check`: ok (a9fb8867)
- `TZ=UTC go test -count=1 -p 2` over core/widget, page, panel, resource, layout, context, field, action, table,
  routes, network, tools, cmd, view, bootstrap, test/integration: 56 packages ok (a9fb8867)
- Chromium e2e (`playwright.local.config.ts`): nav.spec 15/15, ui.spec 13/13, repeater.spec 5/5 (a9fb8867)
- Not run: `TZ=America/Toronto` (nothing time-related changed), `-race`, the full e2e suite (lead, at merge)
- `go build ./...`, `go vet` on touched packages, `go run tools/generate_builders/main.go -check` ok
