# Section 7: browser side (JS, views, CSP; owner requests 1 and 2)

Branch `audit/s7-browser` (from `b6c68d3a`, section 6 finished; every Go section merged). Pair: implementer (this
file) and reviewer (`review.md` in the scratchpad pair directory `browser/`: RV verdicts and SC suspects). The work
list is the reviewer's merged plan (`audit-notes/pair/browser/PLAN.md`, fix sets A to H). New finding IDs `S7-<n>`;
the plan's IDs (A1, B2, G1, JS SC-6, templ SC-1) are kept.

Owner decisions for A1, A3, E1 and H: pending (the lead adds them to the scope file).

## Files read

| File | Status | Note |
|---|---|---|
| static/js/iridium.core.js, iridium.csp.js, iridium.js | Full | entries and shared init |
| static/js/utils/htmx_alpine.js, htmx_config.js | Full | |
| static/js/components/table.js | Partial | init URL seeding, updateBrowserURL |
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

## Regression verification

| ID | Test | Old-code failure |
|---|---|---|
| G2 | e2e form.spec.ts:114 (with G1 in place) | `expect(errors).toEqual([])`: received "Failed to load resource: the server responded with a status of 404 (Not Found)" |
| G1 | e2e form.spec.ts:114; JS history_restore.test.js | heading "Cities" not found after goBack (the address bar shows /test/city, the page is still "Create City") |
| S7-1 | e2e nav.spec.ts "Back restores a table page whose search rewrote the URL"; JS table_page_size.test.js "rewriting the URL keeps the history entry state" | e2e: heading "Cities" not found after goBack; JS: replaceState received `{}` instead of the entry's state |

## Review

(none yet)

## Breaking changes

| Change | Migration |
|---|---|

## INPUT

(none yet)

## Left to do

- Fix sets B, C, D, F, E (not E1) in the scope file's order; then A, E1 and H once the owner decisions are recorded.
- G3 (a fixture failing specs on CSP violations and page errors).
- Not browser-side: Button block type (templ SC-10), dead `FooterActions` (templ SC-11), FLAG S6-6.

## Checks run

- `node --test` on the touched JS test files; Chromium e2e: form.spec.ts and nav.spec.ts in full (52 passed), form.spec.ts:114 five repeats, the new nav.spec.ts test three repeats.
