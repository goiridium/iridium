# Section 5: bootstrap, config, drivers, support

Pair run. Implementer branch `audit/s5-bootstrap` (off `audit/hardening` @ 5ca63193, the section 4 finished state).
Shared files: `audit-notes/pair/sec5/` in the scratchpad (`commits.md`, `review.md`). New finding IDs: `S5-<n>`; the
reviewer's suspects keep their `SC-<n>` IDs.

GORM tests run on SQLite here; the Postgres runs (`TEST_POSTGRES_DSN`, `scripts/test-all.sh`) need Docker, which this
machine doesn't have. Where Postgres matters, the SQL GORM builds for the Postgres dialect is checked in dry-run mode
(no server), which proves the statement, not its execution.

## Files read
| File | Status | Note |
|---|---|---|
| core/driver/gormdriver/driver.go, registry.go | Full | |
| core/driver/slicedriver/driver.go | Full | filter, search, sort, pagination, CRUD |
| core/driver/drivertest/*.go | Full | suite case list and helpers |
| core/driver/interfaces.go, helpers.go, resolvable.go | Full | |
| core/table/table_resolvers.go | Partial | buildDriverQuery (which filters, searches and sorts reach a driver) |
| core/table/filter/*_concrete.go | Partial | the values each filter type sends (switch "true", time picker text) |
| network/request/table_request.go | Partial | parseTableRequest (empty filters never reach a driver) |
| config/config.go | Full | |
| bootstrap/registry.go | Full | |
| (reviewer) every file in `pair/sec5/files.txt` except bootstrap/auth and core/security/csp | Full | see review.md SEARCH line |

## Findings
| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| SC-2 | P2 (Postgres: every default filter) | core/driver/gormdriver/driver.go default filter, `DefaultSearchQuery` | The default filter and search used the table's field key (the Go field name) as the SQL column; only the sort mapped it through the schema. A multi-word field (`CountryCode`, column `country_code`) failed every filter and search with "no such column" (table 500). On Postgres every default filter failed: the filter quoted the Go name (`"Status"`), and quoted names are case-sensitive there (dry-run SQL: `WHERE "Status" = 'open'`). A relation path (`User.Name`) failed with the database's error. Fields now resolve through the schema to the table-qualified column; other plain names stay columns; a relation path is refused with an error naming the custom query to register (the queries don't join relations). The default search is a plain `Where` (it was `Or(Where(x))`, which built `x OR x`), and the search group's errors reach the caller. | FIXED 66230e8c |
| SC-7 | P2 | core/driver/slicedriver/driver.go `applyFilters`; gormdriver default filter; core/driver/drivertest | Round 1 TBL-14. The drivers disagreed on the default filter. The slice driver matched a filter value as a case-insensitive substring (a select filter `Status=active` also returned `inactive` rows; `Score=10` returned 100 and 110) and silently ignored a filter on a field it couldn't read (every row shown as if filtered). The GORM driver compared the raw text with `IN`, so a switch filter's `"true"` never matched a boolean column on SQLite (stored as 1; on MySQL it would match the false rows). Neither handled a time filter (it sends the picker's text): the slice driver matched it as a substring of `time.Time.String()`, GORM matched nothing (SQLite) or only midnight (Postgres). Contract (documented on `driver.Filter`, both `WithFilter`): a record matches when its field equals one of the values, compared in the field's type (text exactly, numbers by value, booleans in `ParseBool` forms); a value that doesn't fit matches nothing; a field the default can't compare (unknown, unexported, a time, a GORM relation) is an error; a filter without values is skipped, custom or not. Chosen from the filter types: select, tab and switch send option values, and GORM already compared exactly. Shared suite cases (`DefaultFilters`) hold both drivers to it. Left open: S5-I1 (text and time filters). | FIXED 8ffa038a |

## Regression verification
| ID | Test | Old-code failure (observed by reverting only the fix) |
|---|---|---|
| SC-2 | drivertest `QueryFields/filter/multi_word_field`, `search/multi_word_field` (GORM suite); gormdriver `TestDefaultQueriesUseTheModelColumnOnPostgres`, `TestDefaultQueriesRefuseRelationFieldsWithAClearError` | `Query: no such column: CountryCode` (slice driver passes); Postgres statement `WHERE "Status" = 'open' AND "CountryCode" = 'FR' AND (Name LIKE '%par%' OR Name LIKE '%par%' OR ...)`; relation: `no such column: User.Name` instead of the named custom query |
| SC-7 | drivertest `DefaultFilters/*` (both drivers); slicedriver `TestArrayDriver_DefaultFilter_ExactValue`, `TestArrayDriver_FilterWithoutFieldOrCallbackIsRefused`, `TestArrayDriver_CustomFilterSkippedWithoutValues`, `TestSliceDriver_UnexportedFieldIsNotQueryable` | slice: `Status=active` → rows a, b, d (want a); `Score=10` → a, b, c; `ACTIVE` → a, b, d; unknown field → all 4 rows; time field not refused; custom filter without values ran twice and removed every row. GORM (SQLite): `Active=true` → no rows (want a, c); `Active=false` → no rows; time field not refused (0 rows) |

## Review

## Breaking changes
| Change | Migration |
|---|---|
| The GORM driver's default filter, search and sort refuse a field through a relation (`User.Name`) with an error naming the custom query to register. | Register `WithFilter`/`WithSearch`/`WithSort` for that field (these failed with a database error before). |
| The slice driver's default filter matches whole values in the field's type instead of case-insensitive substrings. | Register `WithFilter` with `strings.Contains`/`EqualFold` where a partial or case-insensitive match was wanted (text filters). |
| Both drivers refuse a default filter on a field they can't compare (no such field, unexported, a time) with an error; the slice driver used to ignore it. A custom slice-driver filter no longer runs for a filter without values. | Register `WithFilter` for filters that aren't plain model fields, and for time filters. |
| The GORM driver compares a default filter's values in the field's type (a switch filter now matches a `bool` column; a value that isn't a number matches no row of a number column). | None. |

## INPUT
- **S5-I1: default matching for text and time filters (rest of round 1 TBL-14).** The driver sees only a filter's
  name and values, not its type, so SC-7 gives every default filter one rule, equality, which fits the option-valued
  filters (select, tab, switch). A text filter is compared exactly too, and a time filter is refused until it has a
  custom query. Options: (a) keep that and document it (current); (b) give `driver.Filter` a match mode the filter
  type sets (text: case-insensitive contains; time: the picker's date or range in `config.TimeZone`), implemented
  by both drivers and held by the shared suite. Recommendation: (b) after the alpha, as a feature; until then the
  errors and `driver.Filter`'s comment point to `WithFilter`.

## Left to do
- SC-6 (Q10), SC-3, SC-4, SC-8, SC-9, SC-10; AUDIT flags R1, LG1, A3, A4.

## Checks run
