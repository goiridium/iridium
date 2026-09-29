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

## Findings

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| D16 | P2 | core/driver/gormdriver/registry.go `Get` | `Get[T]` handed every caller the same driver, so one resource's `WithGlobalQuery` (or filter, search, sort, after-save hook) applied to every other `Get[T]` user and a second `WithGlobalQuery` replaced the first: a tenant scope on one table narrowed or widened another. `Get` now builds a new driver on the `SetGlobalDB` database on every call. | FIXED d4923957 |
| T20 | P2 (security) | core/table/table_state.go `applyTableRequestLifecycle` | A disabled filter took whatever value the request (URL, the data and row routes' query, a `LoadTableStateUsing` state) gave it, so a filter disabled to keep a user to one scope was bypassed by editing the URL. Every table route now replaces a disabled filter's request values with its default (or none) before `OnTableRequest`, the driver and the query. Hidden filters unchanged (see the deviation above); `Filters`, `Hidden` and `Disabled` docs say filters are not access control. Follow-up (RV-2): the disabled filter's chip keeps its default in the client, and a `Multiple` one is seeded as a list. | FIXED 164fc38e, 5bf26886 |
| S8-1 | P3 (security-adjacent) | core/table/table_resolvers.go `buildDriverQuery` (SC-2) | A select or tab filter's value is sent to the driver whether or not it is among the filter's (per-request) options or disabled options, so an app that limits a filter's options per user does not limit what `filter[team]=<other>` returns. Documented on `TableDefinition.Filters` (filters are not access control; scope in the driver). Fix sketch: drop request values outside a select/tab filter's resolved options (a remote-search select filter needs its own check). | FLAG |

## Regression verification

| ID | Test | Old-code failure |
|---|---|---|
| D16 | core/driver/gormdriver `TestGetGivesEachCallerItsOwnDriver` | `registry_test.go:61: the unscoped resource saw 1 rows, want 2` |
| T20 | core/table `TestDisabledFilterIgnoresRequestValues`, `TestDisabledFnFilterWithoutDefaultAppliesNoFilter`, `TestDisabledFilterIgnoresStoredState` | `rows "2", want 1: the disabled filter took the request's value instead of its default` (base, data and row routes, stored state); `rows "2", want 1,2` without a default |
| T20 (RV-2) | core/table `TestDisabledFilterIsSeededAsRequired` | `requiredFilters = map[], want Status: shipped`; `initial Status filter = "shipped", want [shipped]` |

## Review

| Item | Outcome |
|---|---|
| RV-1 (d4923957) | OK |
| RV-2 (164fc38e) | OK, two P3 notes fixed in 5bf26886 |
| SC-1 | T20 requirements a-e met by 164fc38e; the lock runs before `OnTableRequest` on purpose (app code may set a locked filter); f answered by the `Filters` docs line; g moot (hidden half dropped) |
| SC-2 | docs line on `Filters`; FLAG S8-1 |

## Breaking changes

| Change | Migration |
|---|---|
| `gormdriver.Get[T]()` returns a new driver on every call instead of one shared driver per model (D16). | Configure the driver once (`WithGlobalQuery`, `WithFilter`, ...) and pass that driver to every resource, table and form that should share the configuration; a second `Get[T]()` no longer sees it. |
| A disabled table filter ignores the value a request, a link or a stored table state gives it and applies its default, or no value (T20). | Enable the filter where a link or stored state must set it, or set the value from `OnTableRequest`. |

## INPUT

None yet.

## Left to do

Everything from AU8 on in the scope file's order.

## Checks run

- `go test ./core/driver/gormdriver/` (TZ=UTC): ok.
- `go test ./core/table/...` (under the core/form lock, `-p 1 -gcflags=-c=1`): ok.
