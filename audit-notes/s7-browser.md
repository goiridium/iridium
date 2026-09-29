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
| C3 | P2 | static/js/utils/safe_html.js (new), iridium.core.js; test/e2e/server/main.go | Notification toasts arrive over SSE or the notify HX-Trigger and go through x-safe-html, then htmx.process. Their action buttons were rendered by another request, so they carried that request's nonce, or none for a recipient's notification; hx-csp rewrites nonces only in htmx response bodies, so with CSPMode on it stripped hx-post from every toast button and notification actions did nothing (confirmed in Chromium: the button arrived bare). x-safe-html now gives the elements using the allowed htmx attributes (C2) this page's nonce before htmx processes the toast. Fixed together with C2 in one commit: stamping the nonce is only safe once the allowlist is in place. `/e2e/notify?action=mark` sends a toast with a registered action. | FIXED 14aae735 |
| C2 | P3 | static/js/utils/safe_html.js | The sanitizer let every hx- attribute through (and the data-hx- forms as data attributes): hx-on handlers, hx-get or hx-trigger="load", js: values. It now keeps only hx-post, hx-swap, hx-push-url, hx-target, hx-confirm, hx-confirm-title and hx-nonce, and removes data-hx- attributes. DOMPurify's URL check on attribute values (kept for hx-post) drops js: and javascript: actions, which htmx would run as script; the e2e test asserts it. | FIXED 14aae735 |
| S7-2 | P3 | static/js/utils/safe_html.js | Found testing C2 (pre-existing). DOMPurify checks every allowed attribute value as a URL and drops one whose first word is followed by a colon, so a toast action with the confirmation "Warning: this cannot be undone" (or such a title) lost hx-confirm and posted at once without asking. hx-confirm and hx-confirm-title are exempt from the check: their text is only shown by Iridium's dialog, which handles every htmx confirmation with a message. | FIXED 82c572b8 |
| C1 | P3 | core/security/csp/csp.go (`containsHTMXAttribute`) | `key[:4] == "data-hx-"` can never be true and the long Alpine form x-bind:hx- wasn't matched, so with CSPMode an attribute map using htmx 4's default data-hx- prefix or x-bind:hx-post got no nonce and hx-csp stripped it. The check strips an Alpine binding prefix and matches hx- and data-hx-. | FIXED 94701fb6 |
| C4 | P3 | static/js/components/confirm_dialog.js | A record deletion or invalidation advisory navigated to the SSE payload's URL as it came (a javascript: URL would run, an off-site URL would navigate away). Only a same-origin http(s) URL is followed; otherwise the dialog acts as if none was sent. | FIXED 068824a0 |
| C5 | P3 | static/js/utils/request_errors.js (new), iridium.core.js | Every non-validation htmx error showed its whole body as the toast description: a proxy's HTML 502 page became a wall of markup (confirmed in Chromium). Only a short text/plain body (what Iridium's i18n.Error and ErrorPages write) is shown; anything else gets the generic text. | FIXED 2d624e67 |
| C6 | P3 | static/js/components/security.js; docs | The CSRF header went with every htmx request; it now goes only to same-origin URLs (matters if an app switches htmx to cors mode). The documentation points (safeEval gated by nonce, Alpine directives in swapped HTML not nonce-gated, the CSRF header) go into the CSP docs section with A5. | FIXED 1c7dd0dc (code); docs with A5 |
| S7-3 | P3 | core/table/filter/*_concrete.go, view/core/table/table.templ | (Reviewer, RV-7.) Filter and column keys are hand-quoted into Alpine expressions (`setFilter('<Key>', ...)`, `filters['<Key>']`, `toggleColumnVisibility('<Key>')`), so a key containing a quote or a backslash breaks the expression. Keys are Go field names or developer-chosen names, so unlikely. Sketch: quote with csp.AlpineJSON and update the filter tests' expected strings. | FLAG |
| S7-2 follow-up | P2 (CSPMode) | static/js/utils/safe_html.js | (Reviewer heads-up.) Exempting hx-confirm from DOMPurify's URL check also let js: and javascript: confirmations through. htmx runs those as script when no dialog handles the confirm event (pages rendered with root.Root have no confirm dialog), and the toast button carries the page nonce, so with safeEval injected toast markup ran script on one click. Such hx-confirm and hx-confirm-title values are removed before the nonce is stamped. | FIXED 76d8cfa4 |
| D1 | P2 | view/blocks/fields/*.templ, validation_attrs.go (new); static/js/components/validation_message.js, iridium.core.js | (templ SC-1) Validation messages weren't tied to their control or announced, focus fell to the page body after a refused save, and a field's list of several messages opened only on mouse hover. Three commits: the messages' element gets the id of the field plus "-error" (several messages: a visually hidden list of all of them) and every control the field views render carries aria-invalid and names it in aria-describedby, after any id the app's attributes give (ea0f5720); after a refused save focus moves to the first shown invalid control once tabs, cards and wizard steps have opened (546b712b); the count badge opens the list on focus or click and closes on blur or Escape, with aria-expanded and a name (a9dccb25). Not covered: the file upload (FilePond's input has no id; F4). | FIXED ea0f5720, 546b712b, a9dccb25 |
| 6b SC-1 | P2 | static/assets.go | (Reviewer.) go:embed of a directory leaves out names starting with "_", so Vite's shared chunk _commonjsHelpers-<hash>.js answered 404, every flatpickr locale chunk failed to import and the date picker showed English in every locale. Embedded with all:. | FIXED e976c657 |
| 6b SC-2 | P2 | core/files/metadata.go | (Reviewer.) `ExtractMetadata` sniffed a zero-padded 512-byte buffer, so every upload shorter than 512 bytes read as binary and MIME rules for text refused small CSV, JSON, TXT or SVG files. It sniffs only the bytes read. | FIXED a3e0a4c4 |
| 6b SC-3 | P2 | core/rules/files.go (`AllowedMIMETypes`) | (Reviewer.) The upload field's Accept list goes to the browser's picker and to this rule, which compared the exact sniffed string: Accept("image/*"), "text/plain", "text/csv", "application/json" or "image/svg+xml" let the picker offer a file and then refused every upload. Types now match without parameters or case, with type/* and */*, and text formats accept sniffed plain text (XML formats sniffed XML or plain text), documented on the rule and on Accept and AllowedMIMETypes. | FIXED 97a37dbd |
| 6b SC-4 | P3 | core/notification/notification.go, persisted.go | (Reviewer.) A typed-nil recipient passed `recipient == nil` and GetID panicked in SendTo; Persist and PersistAll had the same check. SendTo skips it; Persist and PersistAll refuse it before writing. | FIXED 09e48644 |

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
| C2, C3 | e2e notifications.spec.ts "a toast action button posts its action" (C3) and "toast markup can neither run script nor send requests by itself" (C2, run with C3 in place); JS safe_html.test.js | C3: the toast's button arrived without hx-post (hx-csp stripped it); C2 (old allowlist with stamping): hx-on:click kept and given the nonce |
| S7-2 | e2e notifications.spec.ts "a toast action keeps its confirmation"; JS safe_html.test.js (config) | no dialog opened: hx-confirm was dropped |
| C1 | Go TestWithHTMXNonceStampsEveryHTMXSpelling (core/security/csp), TestRadioStampsDataPrefixedHTMXAttributesInCSPMode (view/blocks/fields) | radio: no nonce on the data-hx-post and x-bind:hx-post options; csp: data-hx-post, x-bind:hx-post, :data-hx-get got no nonce |
| C4 | JS confirm_dialog.test.js "record advisories follow only same-site page URLs" | location.href became "javascript:alert(1)" |
| C5 | e2e notifications.spec.ts "a proxy error page is not shown as the error toast"; JS request_errors.test.js | the toast description was the nginx HTML markup |
| C6 | JS security.test.js "the CSRF token is sent only to this site" | the token went to https://other.example/collect |
| S7-2 follow-up | e2e notifications.spec.ts "a toast confirmation written as script is dropped" (confirm dialog removed); JS safe_html.test.js | at 82c572b8 the stamped button kept hx-confirm with the js: value |
| D1 | Go TestValidationMessagesDescribeTheirControl (view/blocks/fields, seven cases); e2e form.spec.ts "a refused save moves focus to the first invalid field"; JS validation_message.test.js | no aria-invalid on the control (text input, several messages, select trigger, radio fieldset), the app's description only; the Name input not focused after the 422; the badge had no focus, click, blur or Escape handlers |
| 6b SC-1 | Go network TestEveryBuiltAssetIsServedFromTheEmbeddedFiles | the helper chunk answered 404 |
| 6b SC-2 | Go core/files TestExtractMetadataSniffsOnlyTheFilesBytes | small CSV, JSON and empty files read as application/octet-stream |
| 6b SC-3 | Go core/rules TestAllowedMIMETypesReadsAcceptListsAsBrowsersDo (real ExtractMetadata and rule) | seven accept lists refused their files, e.g. image/* refused a PNG |
| 6b SC-4 | Go TestNotifyDispatchSendToSkipsTypedNilRecipients, TestPersistedNotificationRequiresConfigurationAndRecipient | panic: value method GetID called using nil pointer |

## Review

- RV-1 (f38355b8 G2), RV-2 (7ba3e4c8 G1), RV-3 (b8d2912d S7-1), RV-4 (notes): OK. The reviewer also ran the full Chromium suite at the notes commit: 198 passed, 0 failed.
- RV-5 to RV-9 (B1 to B4, notes): OK; full Chromium suite at 30387e5e: 202 passed, 0 failed. RV-6 (the guard parses only literal values, not the about 25 Go-built expressions): left to G3, the page-error and CSP-violation fixture over the e2e pages. RV-7 (hand-quoted keys): FLAG S7-3. RV-8 (other control characters still escaped by AlpineJSON): the doc comment says so and limits the helper to identifiers and names (e78194b5).

## Breaking changes

| Change | Migration |
|---|---|
| `fields.ValidationMessages(errors)` takes the field id first: `ValidationMessages(fieldID, errors)` (the messages' element gets the id the control names in aria-describedby) | Pass the field's `GetID()`; only custom field views that render messages themselves call it |

## INPUT

(none yet)

## Left to do

- Fix sets F, E (with E1 as decided); then A (A1 as documentation, A2, A3 as decided, A4 to A6, with the C6 documentation); H when decided.
- G3 (a fixture failing specs on CSP violations and page errors).
- Not browser-side: Button block type (templ SC-10), dead `FooterActions` (templ SC-11), FLAG S6-6.

## Checks run

- `node --test` on the touched JS test files; Chromium e2e: form.spec.ts and nav.spec.ts in full (52 passed), form.spec.ts:114 five repeats, the new nav.spec.ts test three repeats.
