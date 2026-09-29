# Section 4: Widget API (owner request 3) + pages leftovers

Pair run. Implementer branch `audit/s4-widgets-pages` (off `audit/hardening` @ 39dae533). Shared files:
`audit-notes/pair/sec4/` in the scratchpad (`commits.md`, `review.md`). New finding IDs: `S4-<n>`.

## Files read
| File | Status | Note |
|---|---|---|
| core/widget/*.go (6) | Full | base resolvable, concrete, resolvers, unavailable |
| core/widget/chart/*.go | Full | |
| core/widget/stats/*.go | Full | |
| core/widget/table/*.go | Full | |
| core/widget/form/*.go | Full | |
| view/core/widgets/*.templ | Full | chart, chart2, stat, table, form |
| tools/generate_builders/main.go, templates/widgets.go | Full | Label/Hidden/Visible templates of fields, layouts, columns, filters, pages compared |
| core/page/panel/panel_page_resolvable.go | Partial | RegisterWidgets, refuseHiddenWidget, children |
| core/page/panel/resolvers.go | Partial | resolvePageWidgets, resolveBasePanelPage |
| core/page/panel/custom_panel_page.go | Partial | RegisterRoutes, CanAccess, CompileRoute |
| cmd/alias/templates/widgets.go | Full | generated widget aliases (TableWidget, StatWidget, Stat): no renamed builders |

## Findings
| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| OR3 | — | core/widget/** , tools/generate_builders | Owner request 3 (Widget API style). Widget builders were `SetName`/`SetNameFn`, `SetHidden`/`SetHiddenFn`, `SetLazyLoad`/`SetLazyLoadFn` (and the chart's `WidgetName`/`WidgetNameFn`) on the embedded `WidgetResolvable`, returning the base type, so a chain lost the widget's own builders (`SetHidden(true).Stats(...)` did not compile). Every widget type now has generated `Label`/`LabelFn`, `Hidden`/`HiddenFn`/`Visible`/`VisibleFn` (field style, returning the widget's own type; Fn context: the chart's `Context`, `*ctxWidget.Widget` for the others) next to `Span`. Storage `LabelStr`/`HiddenBool`, getters `GetLabel`/`IsHidden`. | FIXED 24a28d03 |
| WG1 | P3 | core/widget lazy load | Lazy loading was stored and never read. Removed with OR3 (field, getters, builders, resolver line). | FIXED 24a28d03 |

## Regression verification
| ID | Test | Old-code failure (observed by reverting only the fix) |
|---|---|---|
| OR3, WG1 | core/page/panel `TestWidgetLabelAndVisibilityBuilders` (+ updated `TestHiddenWidgetsAreLeftOffThePage`, `TestHiddenWidgetRoutesRefuseTheUsersTheyAreHiddenFrom`, chart unit tests) | does not compile: "cannot call stats.NewStatsWidgetResolvable("hidden").Hidden (variable of struct type tools.Resolvable...)", "HiddenFn undefined" |

## Review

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

## INPUT

## Left to do
- PGS-11 … PGS-15, L2, L3, S1-1, sec6 SC-10, S3-6 (scope file).

## Checks run
- `TZ=UTC go test -count=1 -p 2 ./core/widget/... ./core/page/... ./tools/... ./view/...` ok (24a28d03)
