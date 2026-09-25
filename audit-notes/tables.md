# Tables audit notes (round 1)

Stopped early at the coordinator's request (budget). Six fixes committed; the rest is recorded below as FLAG,
INPUT or "Left to do".

## Files read
| File | Status | Note |
|---|---|---|
| core/table/table_definition.go | Full | |
| core/table/table_instance.go | Full | |
| core/table/table_state.go | Full | |
| core/table/table_view_hooks.go | Full | |
| core/table/interfaces.go, dynamic_resolvers.go, table_container.go | Full | |
| core/table/config/table.go | Full | |
| core/table/table.go, table_resolvable.go, table_resolvers.go, table_row.go, table_footer.go, table_pagination.go | Full | context (already Full) |
| core/table/column/*.go (column_cell, column_cell_resolvers, column_concrete, column_instance, column_resolvable, column_resolvers, dynamic_resolvers, interfaces) | Full | |
| core/table/column/components/badge_*.go, custom_*.go, icon_*.go, image_*.go, text_*.go, select_column_concrete.go, select_column_instance.go, dynamic_resolvers.go, config/badge_variant.go | Full | hand-written parts; generated builders of text column skimmed |
| core/table/column/components/select_column_resolvable.go | Partial | HandleInlineUpdate, resolveField (context) |
| core/table/filter/*.go (all hand-written parts), filter/config/positions.go | Full | generated builders skimmed |
| core/table/action/*.go | Full | |
| view/core/table/table.templ, table_row.templ, paginator.templ, table_footer.templ, columns/*.templ, filters/tab_filters.templ, actions/grouped_actions.templ | Full | not in the list; read for escaping |
| static/js/components/table.js | Full | all 2,474 lines |
| static/js/components/table_sort.js, table_row_check.js | Full | |
| static/js/components/tab_filter.js, filter_popover.js | Full | context |
| static/js/components/select.js, date_picker.js | Partial | external-clear listeners, bindPagination, dispatchChange |
| network/request/table_request.go | Full | context |

## Findings
| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| TBL-1 | P2 | column/components/badge_column_resolvers.go, badge_cell.go | Badge `Variant(Fn)`, `CustomColor(Fn)`, `PrefixIcon`, `PostfixIcon` were never resolved into the cell, so every badge rendered as the default primary badge with no colour or icon. The badge cell settings are now resolved per cell (its `Resolve` also took a form context). | FIXED f2bd2ad |
| TBL-2 | P2 | static/js/components/table.js | The footer page-size select dispatches `table-pagination:change`, which every table heard on the window: changing the page size of one table changed (and reloaded) every table on the page (dashboards, related tables). Now a root listener. | FIXED daae0c9 |
| TBL-3 | P2 | table_state.go, network/request/table_request.go, table.js | `PerPage` documents its first option as the default, but a request without `per_page` always used 10 (10 rows under a select showing a non-option). The client also omitted `per_page` when it was 10, so with options like 25,10,50 a user could not go back to 10. Added `TableRequest.PerPageSet`; the table falls back to its first option; stored state keeps its size; the client gets `defaultPerPage`, always sends `per_page`, and parses the select's string value. | FIXED 08e145b |
| TBL-4 | P2 | table.js, select.js, date_picker.js | `table-filter:clear` carried only the filter name: a same-named select filter in another table reset its display, and any date picker with that name reset, including a form's date field on the same page (saved empty afterwards). Event now carries the table id; only that table's filter controls react. | FIXED c85b1d6 |
| TBL-5 | P2 | table.go `HandleInlineTableUpdate` | The inline update route ignored the column's `Exclude`/`ExcludeFn`/`IncludeFn`: a user the column is hidden from could still update it by POSTing directly when `AuthorizeUsing` passed. Now 404. | FIXED 868003f |
| TBL-6 | P3 | table.go `HandleTable` | The `{slug}/table` route asks the resolver for a `templ.Component` but the resolver produces `*TableInstance`: every request to it is a 500 + error log. Not used by the client. Fix: use `*TableInstance[T]` as the resolved type (view is registered for it). | FLAG |
| TBL-7 | P3 | table_definition.go `PerPageFn`, `PaginationStyleFn` | Take `func(*ctxDriver.TableRow[T])` but store into a `Resolvable[*ctxDriver.Column]`: `SetFieldValue` asserts (panic in development) or silently ignores the callback (production). Fix: change the parameter to `func(*ctxDriver.Column)` (breaking, but the API never worked). | FLAG |
| TBL-8 | P3 | column/column_resolvable.go `CellAttributesFn` | Same class: takes `func(*ctxDriver.TypedColumn[T])` for a `TableCell` resolvable. Shadowed by every component column's generated builder, so only reachable via `.ColumnResolvable`. Fix: `func(*ctxDriver.TableCell[T])`. | FLAG |
| TBL-9 | P3 | view/core/table/table.templ `ActiveFilters` | Active filter chips show the raw filter key (`status_id: Active`), not the filter's (translated) label; sort chips already use column labels. Fix: send filter labels in the table config. | FLAG |
| TBL-10 | P3 | table.templ initial state, table_state.go | Filters/sorts from the URL or `LoadTableStateUsing` for filters/columns that no longer exist (renamed/removed) go into the client state as chips; the server ignores them. localStorage restore already filters them. Fix: only emit known filter keys and sortable columns in `initialState`. | FLAG |
| TBL-11 | P3 | filter/select/text/switch `Component()` | Alpine expressions are built as `filters.` + key: a key with a dot (nested `Owner.Name`, which the slice driver supports) breaks `x-model`/`:checked`. Fix: `filters['key']`. Also under Alpine's CSP build `x-model` on a member expression throws "Property assignments are prohibited" on every keystroke (filter still applies via `@input`/`@change`) — for the CSP work. | FLAG |
| TBL-12 | P3 | table_resolvers.go `ResolveBulkActions`; row/header action resolve | `resolved == nil` never catches a typed-nil `*ActionConcrete` from a failed resolve (slug resolution error), so the next line dereferences it. Rare (needs a slug that cannot resolve). Fix: check the concrete pointer. | FLAG |
| TBL-13 | — | filters: Disabled/Hidden | Request values for a disabled or hidden filter are applied like any other. See INPUT. | INPUT |
| TBL-14 | — | time filter + drivers | See INPUT. | INPUT |
| TBL-15 | P3 | column components image view | `<img src>` from data is attribute-escaped but not URL-sanitised; `javascript:` in `img src` does not execute in current browsers. | ACCEPTED |
| TBL-16 | P3 | table.js `updateBrowserURL` | Writes `{feid}_selected` into the URL but nothing ever reads it back (and it goes stale because selection changes don't update the URL). Hygiene. | FLAG |

## Regression verification
| ID | Test | Old-code failure (observed by reverting only the fix) |
|---|---|---|
| TBL-1 | core/table `TestBadgeColumnRendersConfiguredVariantColourAndIcons` | `failed badge lost its variant: <td data-col-key="Status"><span class="ir-badge-primary">failed </span>` |
| TBL-2 | test/js/table_multiple_tables.test.js | other table's perPage: expected 10, actual 50 |
| TBL-3 | core/table `TestTableUsesFirstPerPageOptionByDefault`; test/js/table_page_size.test.js | `rows = 10, want the default page size of 25` (data route and page render); JS: perPage expected 10, actual '10' |
| TBL-4 | test/js/select_filter_state.test.js, date_picker_filter_popover.test.js (cross-table / form field tests) | both new tests failed: the other table's select and the form date picker were cleared |
| TBL-5 | core/table `TestInlineUpdateOfAnExcludedColumnIsNotFound` | `status = 200, want 404 for an excluded column` |

## Breaking changes
| Change | Migration (one line) |
|---|---|
| (none) `TableRequest.PerPageSet` is an added field | Code building a `TableRequest` by hand needs no change; a stored `PerPage > 0` is honoured. |

## INPUT (owner decisions)
### TBL-13 — should disabled/hidden filters accept request values?
A filter configured `Disabled()`/`DisabledFn` (or `Hidden()` with a default) still takes whatever value the URL sends;
an app that "locks" a non-admin to their team with a disabled filter + default is bypassed by editing the URL.
Options: (a) document that filters are not access control (scope in `DriverFn`); (b) ignore request values for
disabled filters and apply their default; (c) also for hidden filters. Recommendation: (b) plus the doc note — it
matches forms, which reject values for disabled fields.

### TBL-14 — default filter semantics differ between drivers; time filters have none
The slice driver's default filter is a case-insensitive *contains* (select value `1` also matches `10`, `21`);
GORM's is an exact `IN`. Time filters send the picker's wall-clock text ("2026-09-25", "2026-09-01 to 2026-09-30")
with no timezone: the slice driver matches it as a substring of `time.Time.String()` (UTC in the container, local
elsewhere), ranges never match, and GORM compares the string exactly. Options: (a) document that select/time filters
need `WithFilter`; (b) give the drivers typed defaults (exact match for option filters, parsed date/range in the
request's location). Recommendation: (b) for select/tab (exact), (a) plus a helper for time ranges.

## Out of area
- core/tools/resolver.go `SetFieldValue` — the assert message passes `reflect.TypeFor[Context]` without `()`, printing a function address — call it.
- core/action/actions `registerConcreteResolver` — a nil `SlugResolver` would be called; returns a typed-nil concrete on slug errors that callers treat as non-nil (see TBL-12).

## Left to do (next auditor)
- Fix the FLAG rows above (TBL-6/7/8 are small and mechanical; TBL-7/8 are signature changes).
- Filter default applied again after a user cleared a non-required default filter: reload (and localStorage restore, which re-seeds `defaultFilters`) brings it back; `applyFilterDefaults`' comment claims an explicit clear is honoured, but an empty filter value can't be sent. Decide and fix.
- Sort on a column the user then hides: `buildDriverQuery` drops it (sortable set = visible columns) while the chip still shows it.
- `LoadTableStateUsing` returning a shared `*TableRequest`: `NormalizeTableRequest` writes into its slices and `applyFilterDefaults` appends to them (benign data race); copy the loaded state.
- `refresh-table` and `sync-*` window events refresh every table on the page (idempotent, extra requests only).
- Keyboard: printable keys / Backspace anywhere outside inputs on a single-table page go to the table search; check against app shortcuts.
- Not read: select.js, date_picker.js beyond the listed functions; widgets' table (other auditor).

## Checks run
- `go test -p 2 ./core/table/... ./view/core/table/... ./network/request/...` ok (also under `TZ=America/Toronto`)
- `go test -p 2 ./core/widget/... ./core/page/... ./core/action/... ./core/context/... ./network/... ./bootstrap/...` ok
- `npm run test:js` ok (364 at the TBL-3 commit; filter JS files ok after TBL-4)
- `go build ./... && go vet ./...` (final, see report)
