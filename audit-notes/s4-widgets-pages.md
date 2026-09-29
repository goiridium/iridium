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
| PGS-13 | core/panel `TestResourceRegisteredInTwoPanelsServesItsRenderedURLsInBoth`; core/page/panel `TestWidgetListedTwiceOnAPageRegistersItsRoutesOnce` | /admin: POST .../orders/list/orders/list/recent/actions/table/actions/1/flag 404, POST .../orders/orders/list/actions/table/actions/1/archive 404, GET .../orders/list/orders/list/recent/table/data 404. Guard: old code widget slug "/reports/reports/orders"; the fix without the dedupe panics "pattern /reports/orders/table conflicts" |

## Review
- RV-1 (24a28d03) OK · RV-2 (notes) OK · RV-3 (7989e542) OK · RV-4 (e840c418) OK · RV-5 (22d6c2f3) OK.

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

## INPUT
- **S4-I1: show a widget's Label in the stats, table and form views?** Label is on every widget type (lead's decision) but only the chart renders it. Options: (a) leave it for custom views (current); (b) render it as the widget's heading in the default stats/table/form views when set (empty label renders nothing, so existing pages are unchanged). Recommendation: (b), otherwise `Label` on those types looks broken.
- **S4-I2: `Panel.Widgets`.** Panel-level widgets register their routes (now gated) but the panel never renders them; the only use is a widget a page's own content renders with `Component(w, r)`. Options: (a) keep and document that use; (b) remove `Panel.Widgets` before the alpha and point that use to the page's `HeaderWidgets`/`FooterWidgets` or `CustomRoutes` + `widget.Register`. Recommendation: (b), a builder named like a dashboard that shows nothing invites misuse.

## Left to do
- L2, L3 (nav), sec6 SC-10 (ViewPage disables the shared form), S3-6 (locked repeater row fields save their draft value).
- FLAG candidate: one widget object or one table definition shared by two different pages renders the last page's routes on both (action `ActionRouting.SlugStr` and widget slug are set at registration, last wins). Document "one page per widget/definition object" or detect at boot.

## Checks run
- `TZ=UTC go test -count=1 -p 2 ./core/widget/... ./core/page/... ./core/panel/... ./core/resource/... ./tools/... ./view/... ./network/...` ok (27ad958a)
- `go build ./...`, `go vet` on touched packages, `go run tools/generate_builders/main.go -check` ok
