# Pages, panels and widgets audit notes (round 1)

Stopped early at the lead's request (budget). Every FIXED row has a regression test that was run on the old code
first and failed as recorded below. The Widget API request was not started (plan under "Left to do").

## Files read
| File | Status | Note |
|---|---|---|
| core/page/base_page.go | Full | |
| core/page/base_page_instance.go | Full | |
| core/page/page_actions.go | Full | |
| core/page/util/slug.go | Full | |
| core/page/panel/IPanel/interface.go | Full | |
| core/page/panel/custom_panel_page.go | Full | hand-written part; generated block skimmed (builder names, HeaderActions, CustomRoutes, Middleware) |
| core/page/panel/dynamic_resolvers.go | Full | |
| core/page/panel/form_page.go | Full | |
| core/page/panel/panel_form_page.go | Full | hand-written part |
| core/page/panel/panel_form_record_page.go | Full | hand-written part; generated HeaderActions/CustomRoutes read |
| core/page/panel/panel_nav_group.go | Full | |
| core/page/panel/panel_nav_link.go | Full | |
| core/page/panel/panel_page_instance.go | Full | |
| core/page/panel/panel_page_resolvable.go | Full | |
| core/page/panel/panel_table_page.go | Full | hand-written part |
| core/page/panel/resolvers.go | Full | |
| core/page/panel/table_page.go | Full | |
| core/page/panel/template/*.go (4) | Full | empty marker types |
| core/panel/constants.go | Full | |
| core/panel/defaults.go | Full | |
| core/panel/panel_concrete.go | Full | |
| core/panel/panel_crossing.go | Full | |
| core/panel/panel_nav_concrete.go | Full | |
| core/panel/panel_nav_routes.go | Full | |
| core/panel/panel_resolvable.go | Full | |
| core/panel/persisted_notifications.go | Full | re-read for access control |
| core/resource/interfaces.go | Full | |
| core/resource/resource.go | Full | |
| core/widget/base_widget.go, dynamic_resolvers.go, unavailable.go, widget_concrete.go, widget_resolvable.go, widget_resolvers.go | Full | |
| core/widget/chart/*.go (4 non-test) | Full | hand-written part |
| core/widget/stats/*.go (6 non-test) | Full | hand-written part |
| core/widget/table/*.go (4) | Full | hand-written part |
| core/widget/form/*.go (4) | Full | hand-written part |
| core/layout/navigation/nav_link.go, nav_link_group.go, nav_bar.go, nav_top_menu.go | Full | re-read for L2/L3 |
| view/root/page/panel_page.templ, base_page.templ, crud_page_wrapper.templ, curd_page.templ, errors.templ | Full | |
| view/core/widgets/chart.templ, chart2.templ, table_widget.templ, form_widget.templ, stat_widget.templ | Full | |
| network/wrapper/*.go | Full | traced for middleware order and CustomRoutes |
| core/routes/util.go | Full | traced for slugs |
| tools/generate_builders/main.go, templates/widgets.go | Full | for the Widget API plan; pages/fields/layouts/filters/columns templates: Partial (Label/Hidden/Visible builders only) |

## Findings
| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| PGS-1 | P3 | page/panel/resolvers.go page resolvers (PG5) | A visible page tab needing a route value the request lacks made the chrome resolver fail; the Must variant returned nil and panel_page.templ dereferenced it: nil-pointer panic on every request to that page. Resolvers now resolve the chrome with its error (500, logged, tab named). | FIXED 2f7bdf6 |
| PGS-2 | P3 | page/panel `CanAccess` x6 (PG1) | Denials used `http.Redirect(w, r, "/", 403)`: Location header never followed, untranslated "Forbidden" link body. Now `i18n.Error(..., "errors.forbidden", 403)` like actions/CSRF; ErrorPages still renders its forbidden page/toast. | FIXED b473259 |
| PGS-3 | P2 | page/base_page.go `AuthMiddleware`, CanAccess (PG2) | A second CanAccess replaced the first (routes and sidebar lock): a shared admin gate plus a page's own check let every user passing the second in. Checks now add up (AND) on routes and in the nav lock. | FIXED 91395ef |
| PGS-4 | P2 | page/base_page.go `GetPageMux` | Page route ran Middleware then CanAccess; every sub-route (widgets, form/table routes, actions, CustomRoutes, child pages) ran CanAccess first. A check relying on page middleware (team/tenant loader) denied all sub-routes while the page rendered. Same order everywhere now. | FIXED a50bcbd |
| PGS-5 | P3 | network/wrapper/mux_prefix.go (CustomRoutes mux) | `"POST /sync"` became `"/reportsPOST /sync"`: boot panic for any method-qualified custom route. Prefix now goes after the method. | FIXED 6a829f5 |
| PGS-6 | P2 | page/base_page.go `RegisterRoutes` | A page at the panel root registered pattern "/", a net/http catch-all: every unknown URL under the panel (typos, stale HTMX routes) rendered the dashboard with 200. Root pages register "/{$}". | FIXED 7900464 |
| PGS-7 | P2 | core/routes/util.go `Slugify` | Parameter names were lowercased and `_` turned into `-`: `Route("/teams/{teamID}")` registered `{teamid}` so `ctx.Param("teamID")` was always empty (driver 404 on every request); `RecordParam("roomID")` and `{team_id}` panicked at boot; `{path...}` lost its catch-all. Names now kept verbatim; `{$}` dropped. Existing Slugify test expectations encoded the bug and were corrected. | FIXED 4ebd5b5 |
| PGS-8 | P2 | view/core/widgets/stat_widget.templ | A stat without an icon (optional) was a nil-pointer panic mid-render: the whole page failed. Icon now skipped when nil. | FIXED 28253b3 |
| PGS-9 | P2 (security) | page/panel `RegisterWidgets`; core/widget Hidden | A widget hidden with SetHidden/SetHiddenFn is left off the page (PG4) but its routes stay reachable to anyone who can open the page. Confirmed: a hidden table widget still serves its rows at `<page>/<widget>/table/data` and `/table/row`. PG4's own example ("a widget meant only for administrators") leaks data. Fix sketch: in RegisterWidgets register each widget's routes and its actionable (execute it on the gated mux instead of the page carrier) on `mux.WithMiddleware(gate)`, where gate resolves the base WidgetResolvable concrete via `bootstrap.ResolveConcreteWithRequest[*WidgetResolvable[C], *WidgetConcrete, C]` (cheap: label/hidden/span only) and answers 404 when hidden or unresolvable. Also document Hidden accordingly. | FLAG |
| PGS-10 | P2 | view/root/page/errors.templ `UnauthorizedPage` | Passes `ErrorPageData{}` by value; the view is registered for `*ErrorPageData`, so resolution fails, and every error page then renders `@comp` even when `err != nil` (nil component): confirmed nil-pointer panic whenever ErrorPages renders a 401 for a full page load (status already written, so the response is truncated). Fix: pass `&ErrorPageData`, and `else { @comp }` in all six error pages. | FLAG |
| PGS-11 | P3 | core/panel/panel_resolvable.go `PanelMiddleware`/`AuthMiddleware` docs | Docs say PanelMiddleware "runs after AuthMiddleware, so the request is already authenticated. Use for ... permission checks or tenant scoping"; the stack actually runs root -> panel -> auth (intended: ErrorPages/Spa/Compression must wrap auth). A permission check placed there sees no user. Fix: correct both doc comments (point permission checks to CanAccess or AuthMiddleware). | FLAG |
| PGS-12 | P3 | core/resource `RegisterRoutes`; core/panel `registerPanelItems` (groups) | Resource sub-pages and nav-group children are always registered on the Auth tier, so their SkipAuth/SkipPanel are ignored (fail-closed; e.g. a public page inside a group needs auth). Fix: pass the PanelMuxStack down and use `MuxFor(page)`. | FLAG |
| PGS-13 | P3 | page/panel `CompileRoute` (`Carrier.Prefix`), `RegisterWidgets` (`SetSlug`) | Not idempotent: registering the same page/resource object twice (e.g. in two panels) prefixes carried action routes twice and doubles widget slugs, so the first panel's actions/widgets 404. Contradicts the "recompiling is safe" comment. Fix: keep local routes and compose at registration, or document one panel per page object. | FLAG |
| PGS-14 | P3 | core/widget/stats `StatsWidgetResolvable.Component(w, r)` | Returns `templ.NopComponent`: a stats widget rendered outside a page via `Component(w, r)` shows nothing. Fix: resolve through `MustResolveComponentFromResolvableWithRequest` like table/form. Also `Component(w, r)` ignores Hidden for every widget type. | FLAG |
| PGS-15 | P3 | view/core/widgets/chart2.templ `MetricChart` | Unused demo component with a large inline `x-data` object and console logging (not CSP-compatible). Remove. | FLAG |
| L2 | P3 | layout/navigation nav_link(.group).go | Not reached. Plan: in `newNavLinkWithConcrete`, resolve a non-FullURL destination containing `{` with `routes.Resolve(dest, ctx.Request)`; on error (or nil ctx) mark the link not navigable; the resource first-child URL uses the same resolution, so a `{id}/edit` first child is skipped. | FLAG (unchanged) |
| L3 | P3 | layout/navigation `newNavLinkGroupWithConcrete` | Not reached. Note: built-in SubPages/group cycles already overflow the stack at boot in `CompileRoute`/`NestUnder`; only custom `IPanelNavElement` cycles reach the nav. Plan: ancestor set keyed by pointer (reflect Pointer kinds), skip + warn. | FLAG (unchanged) |
| WG1 | P3 | core/widget lazy load | Not reached; removal planned with the Widget API change (below). | FLAG (unchanged) |

Checked, no change: every page type registers widgets, form/table routes, carried actions, children and custom routes on the page-scoped mux (CanAccess applies); persisted-notification, nav-fragment and notification-action routes are on the Auth tier; SSE authorises through the panel+auth chain; panel crossing redirect only echoes the request's own URI.

## Regression verification
| ID | Test | Old-code failure (observed by reverting only the fix) |
|---|---|---|
| PGS-1 | page/panel/page_http_test.go `TestPageTabWithUnavailableRouteValueFailsCleanly` | "rendering the page panicked: runtime error: invalid memory address or nil pointer dereference" |
| PGS-2 | page/panel/page_access_http_test.go `TestDeniedPagesAnswerWithTheForbiddenError` | all six page types: "a denial must not carry a Location header, got "/"" |
| PGS-3 | page_access_http_test.go `TestCanAccessCalledTwiceRequiresBothChecks` | editor-only request: status 200 want 403; sidebar locked = false want true |
| PGS-4 | page_access_http_test.go `TestPageSubRoutesRunPageMiddlewareBeforeTheAccessCheck` | "/team/members: status = 403, want 204" |
| PGS-5 | page/base_page_test.go `TestCustomRoutesAcceptMethodPatterns` | panic: parsing "/reportsGET /export": invalid method |
| PGS-6 | page_http_test.go `TestRootPageDoesNotCatchUnknownURLs` | "/missing: status 200", "/reports/2024: status 200", want 404 |
| PGS-7 | page_http_test.go `TestPageRoutesKeepParameterNames` (+ core/routes Slugify cases) | {teamID}: title without the value; {team_id}: panic "bad wildcard name "team-id""; {path...}: 404 |
| PGS-8 | page_http_test.go `TestStatsWidgetRendersStatsWithoutIcons` | "rendering the page panicked: ... nil pointer dereference" |

## Breaking changes
| Change | Migration (one line) |
|---|---|
| Calling `CanAccess` (or `BasePage.AuthMiddleware`) more than once now requires every check to pass instead of keeping only the last. | Remove an earlier CanAccess you meant to override, or combine the predicates yourself. |
| Page route parameter names keep their case and underscores (`{teamID}` no longer becomes `{teamid}`). | Read params with the name as written in the route; code that read the lowercased name (`Param("teamid")`) should use the declared name. |
| A page at `/` no longer answers unknown URLs beneath the panel. | Register an explicit catch-all route if one was relied on. |

## INPUT (owner decisions)
### PGS-9 — should a hidden widget's routes be refused?
Options: (a) gate the widget's routes on its Hidden flag (404 when hidden); (b) document Hidden as presentation-only, like action Hidden (use page CanAccess / action Can). Recommendation: (a). Nothing legitimate calls a hidden widget's routes, the cost is one cheap resolve per widget request, and developers reading PG4 will use Hidden for "admins only".

## Out of area
- core/table/table.go `HandleTable` — `GET <slug>/table` always answers 500 ("resolver signature mismatch"): it resolves `M = templ.Component` but the list resolver produces `*TableInstance[T]`. Fix: resolve `*TableInstance[T]` then the base view, or drop the route if unused.
- view/root/page/errors.templ `ErrorPage` — inline `style=` attribute (blocked under strict CSP). CSP work.
- cmd/iridium/templates/admin_panel.go — template calls `.Pages()`, which the panel no longer has (`StandalonePages`).

## Left to do
- **Widget API (owner request), not started.** Plan: in `tools/generate_builders/templates/widgets.go` generate, per widget type, `Label`/`LabelFn`, `Hidden`/`HiddenFn`/`Visible(con ...bool)`/`VisibleFn` (field-style, returning the concrete widget type; add an Option2 context type: `Context` for chart, `*ctxWidget.Widget` for stats/table/form, and use `[M]` as the table/form receiver type param). Remove from `widget.WidgetResolvable` the old `SetName`/`SetNameFn`/`SetHidden`/`SetHiddenFn`/`SetLazyLoad`/`SetLazyLoadFn` (they also return the base type, which breaks chaining), chart's `WidgetName`/`WidgetNameFn`, the lazy-load field/getters/resolver line (WG1) and the unused concrete setters `WidgetConcrete.SetName/SetLazyLoad/SetHidden`. Rename storage to the field convention (`LabelStr`, `HiddenBool`; concrete `GetLabel()`), update chart.templ (`u.Name` -> `u.GetLabel()`), `resolvePageWidgets` (IsHidden still works), widget_failure_test.go and chart tests. No docs/examples use the old names (grep of docs/, README, core/page/example, test/e2e/server, test/integration found none). Open question: Label is only displayed by the chart; keep it on all widgets (custom views can show it) or chart only.
- PGS-9 (hidden widget routes), PGS-10 (401 error page), PGS-11 (middleware docs), L2, L3: fix sketches above.
- Not reviewed for this round: generated builder blocks beyond those noted, `core/page/example`.

## Checks run
- `go test -p 2 ./core/page/... ./core/panel/... ./core/resource/... ./core/layout/... ./core/routes/` ok (after each fix)
- `go test -p 1 ./core/action/...` ok (Slugify caller)
- `go build ./... && go vet ./...` ok (final)
