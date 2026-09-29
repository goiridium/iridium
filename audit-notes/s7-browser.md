# Section 7: browser side (JS, views, CSP; owner requests 1 and 2)

Branch `audit/s7-browser` (from `b6c68d3a`, section 6 finished; every Go section merged). Pair: implementer (this
file) and reviewer (`review.md` in the scratchpad pair directory `browser/`: RV verdicts and SC suspects). The work
list is the reviewer's merged plan (`audit-notes/pair/browser/PLAN.md`, fix sets A to H). New finding IDs `S7-<n>`;
the plan's IDs (A1, B2, G1, JS SC-6, templ SC-1) are kept.

Owner decisions (scope file, Q13 to Q15): A1, keep the behaviour and document plainly that CSPMode needs SecurityHeadersMiddleware (config comment, docs/assets.md, scaffold comment), no auto-mount and no startup refusal; A2 is still fixed as a bug. A3, drop `strict-dynamic`. E1, close a hidden tab's SSE stream and reconnect when it becomes visible, and on `online` after the give-up. H: pending.

## Files read

| File | Status | Note |
|---|---|---|
| static/js/iridium.core.js, iridium.csp.js, iridium.js | Full | entries and shared init |
| static/js/utils/htmx_alpine.js, htmx_config.js | Full | |
| static/js/components/table.js | Partial | init URL seeding, updateBrowserURL, setFilter, clearFilter(s), clearAllFilters, sweepEmptyFilters, getters |
| static/js/components/table_row_action_menu.js, input.js | Full | |
| static/js/components/form.js | Partial | factory arguments, init, record-change handling |
| static/js/components/select.js | Partial | table filter hydration |
| core/table/filter/text_filter_concrete.go, select_filter_concrete.go | Partial | `Component` default bindings |
| core/security/csp/csp.go | Full | |
| view/core/form/form.templ, view/blocks/fields/color.templ, view/core/table/table_row.templ | Partial | x-data arguments, row menu |
| view/core/table/table.templ | Partial | column visibility popover |
| node_modules/@alpinejs/csp/src/parser.js | Partial | tokenizer (strings, operators), generateRuntimeFunction, dangerous-value checks |
| static/js/utils/nav.js | Partial | nav store (popstate) |
| node_modules/htmx.org/dist/htmx.js | Partial | constructor start-up timer, initialize, process, history restore, processScripts |
| node_modules/htmx.org/dist/ext/hx-csp.js | Partial | nonce gate, response nonce rewrite |
| core/asset/registry.go | Partial | Favicon, HeadTags, serveFavicon |
| test/e2e/server/main.go | Full | |
| test/e2e/tests/form.spec.ts, nav.spec.ts | Partial | back-navigation tests |
| Reviewer, in full before the section | Full (reviewer) | every file in `audit-notes/pair/js/files.txt` and `audit-notes/pair/templ/files.txt` (see those reviews' SEARCH rows) |

## Findings

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| G2 | P3 | test/e2e/server/main.go | The e2e server had no favicon: the browser's favicon request answered 404 and logged a console error on every first load, so any spec asserting "no console errors" from a first load failed (form.spec.ts:114 once G1 was fixed). The server registers a small SVG favicon. | FIXED f38355b8 |
| G1 | P3 | static/js/utils/history_restore.js (new), iridium.core.js | form.spec.ts:114 ("the known CSP failure") was a real race, not a nonce problem: htmx starts on a timer after the entry script and only then restores pages on Back. Chromium fires `load` about 50 ms earlier, so Back right after a reload changed the address bar and left the reloaded page on screen, with no restore request. Iridium now notes a traversal to an htmx history entry from the moment its entry runs until htmx has processed the body, and then reloads so the page matches the address bar. The spec passes unchanged (5 of 5 repeats). | FIXED 7ba3e4c8 |
| S7-1 | P1 | static/js/components/table.js (`updateBrowserURL`) | Found while fixing G1. The table writes its state into the URL with `replaceState({}, ...)`, which wiped the state htmx stores on the entry; htmx restores on Back only entries whose state says it wrote them. So after searching, filtering, sorting or paging any table, opening another page and pressing Back, the address bar showed the table URL while the other page stayed on screen. Every admin user hits this. The table now keeps the entry's state. | FIXED b8d2912d |
| B1 | P2 | view/core/table/table_row.templ, static/js/components/table_row_action_menu.js | The row actions menu (GroupedActions) was positioned by a `:style` template literal, which the Alpine CSP build can't parse. The plan had it reachable only through right-click; in fact both ways of opening the menu use that element, so with CSPMode on every row actions menu opened at the page's top left (confirmed in Chromium). The view binds `menuPositionStyle()`, an object applied through the CSSOM. A new e2e page, /test/city/row-menu (left out of the sidebar), has a grouped actions menu with right-click and a resizable column. | FIXED 755a4cfd |
| B2 | P3 | view/core/table/table.templ, static/js/components/table.js | The reset column widths control bound `Object.keys(columnWidths)`; `Object` isn't in the CSP build's scope, so the control never got its disabled state (an error on every render). A `hasNoColumnWidths` getter replaces it. The same commit adds the guard test test/js/csp_directives.test.js: every static Alpine directive in view/**/*.templ is parsed with the installed CSP parser, and template literals, globals and x-model on a property are refused. | FIXED e03f4814 |
| B3 | P3 | core/table/filter/text_filter_concrete.go, select_filter_concrete.go, static/js/components/input.js | A text filter's default `x-model.debounce="filters.<Key>"` assigns a property, which the CSP build refuses: every change raised "Property assignments are prohibited in the CSP build" (filtering still worked through `@input`). `setFilter` is now the only writer and the field follows the state with `:value="filters['<Key>'] or empty"`; the clearable wrapper watches that binding as it watched x-model (clear, restore from URL and clear-all checked in Chromium). The bracket form also works for keys with a dot. The single-select filter's default x-model is dropped: its hidden input never gets an input event and the select follows the table's filters itself. An x-model set through `Attributes` still wins. | FIXED 1c0956e6 |
| B4 | P3 | view/core/form/form.templ, view/blocks/fields/color.templ, core/security/csp (`AlpineJSON`) | JSON from `json.Marshal` in the form's and the colour field's x-data wrote &, < and > as unicode escapes, which the CSP parser doesn't decode: a record ID "R&D" arrived as "Ru0026D" and the form ignored change warnings for its own record. New `csp.AlpineJSON` writes JSON without HTML escaping (templ escapes the attribute) and with raw line and paragraph separators. The plan's sketch moved the JSON to data attributes; I kept it in x-data because the form's x-data text changes with every live response and, from reading Alpine's mutation handling and form.js's own comment, that change re-initialises the component today; moving the arguments out would change the form's lifecycle for a P3. Control characters other than newline, tab and carriage return are still escaped (not realistic in IDs or field names). | FIXED 865fa10d |

## Regression verification

| ID | Test | Old-code failure |
|---|---|---|
| G2 | e2e form.spec.ts:114 (with G1 in place) | `expect(errors).toEqual([])`: received "Failed to load resource: the server responded with a status of 404 (Not Found)" |
| G1 | e2e form.spec.ts:114; JS history_restore.test.js | heading "Cities" not found after goBack (the address bar shows /test/city, the page is still "Create City") |
| S7-1 | e2e nav.spec.ts "Back restores a table page whose search rewrote the URL"; JS table_page_size.test.js "rewriting the URL keeps the history entry state" | e2e: heading "Cities" not found after goBack; JS: replaceState received `{}` instead of the entry's state |
| B1 | e2e table.spec.ts "Table - row actions menu" (right-click and trigger); JS table_row_action_menu.test.js "the menu position is an object binding" | right-click: menu left off by 289 px from the pointer; trigger: menu top 0, not below the trigger |
| B2 | e2e table.spec.ts "the reset control is disabled until a column is resized"; JS csp_directives.test.js | e2e: data-disabled "" instead of "true"; guard: table.templ:771 "Object" is a global (and table_row.templ:188 parse error before B1) |
| B3 | e2e table.spec.ts "filters, clears and restores without script errors"; Go filter_test.go "the field follows the table state without x-model" and "a single select leaves its state to the select component"; JS input.test.js "hasValue follows a one-way value binding" | e2e: two page errors "Property assignments are prohibited in the CSP build"; Go: unexpected default x-model.debounce.500ms; JS: no watch on the value binding |
| B4 | Go TestFormWritesItsRecordWithoutUnicodeEscapes (view/core/form), TestColorWritesItsValueWithoutUnicodeEscapes (view/blocks/fields); csp TestAlpineJSONUsesOnlyEscapesTheCSPParserDecodes; JS csp_directives "JSON in an expression keeps its characters" | rendered x-data held the unicode escape for & (colour: for & < >) |

## Review

- RV-1 (f38355b8 G2), RV-2 (7ba3e4c8 G1), RV-3 (b8d2912d S7-1), RV-4 (notes): OK. The reviewer also ran the full Chromium suite at the notes commit: 198 passed, 0 failed.

## Breaking changes

| Change | Migration |
|---|---|

## INPUT

(none yet)

## Left to do

- Fix sets C, D, F, E (with E1 as decided); then A (A1 as documentation, A2, A3 as decided, A4 to A6); H when decided.
- G3 (a fixture failing specs on CSP violations and page errors).
- Not browser-side: Button block type (templ SC-10), dead `FooterActions` (templ SC-11), FLAG S6-6.

## Checks run

- `node --test` on the touched JS test files; Chromium e2e: form.spec.ts and nav.spec.ts in full (52 passed), form.spec.ts:114 five repeats, the new nav.spec.ts test three repeats.
