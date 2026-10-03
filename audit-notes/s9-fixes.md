# Section 9: fixes after the full run (owner reports)

Branch `audit/s9-fixes`, from `origin/audit/hardening` at `e7771b3f` (section 7 merged). Pair: implementer (this file)
and the section 7 reviewer (`review.md` in the scratchpad pair directory `browser/`, verdicts S9-RV-n). New finding
IDs `S9-<n>`. Static assets are not committed; the branch needs the usual asset rebuild before release.

## Findings

| ID | Sev | Location | Finding | Status |
|---|---|---|---|---|
| S9-1 | P2 | static/js/utils/htmx_alpine.js, iridium.core.js | Owner report: in an infinite-scroll (and paged) table with selectable rows and row actions, the first row threw "Alpine Expression Error: rowSelected is not defined" and "menuRendered is not defined", then uncaught errors. A live refresh morphs the table body; when the table showed its empty row, htmx's morph matched that row (a tr, no x-data) with the first new row (x-data="tableRowActionMenu"), kept the old element and copied the new attributes onto it. Alpine had set the element up without x-data, so the row's data was never created, nor the selection box wrapper's; their children evaluated in the table's scope. Only the first row: the others had nothing to match and were inserted. Same on the alpha candidate (standard build) and on hardening (CSP build, "Undefined variable"); section 7 didn't change it. An htmx extension refuses the soft match between an element with x-data and one without, so the new element is inserted and set up from scratch. | FIXED bcb19bb1 |
| S9-2 | P3 (feature) | config/config.go, core/enum/notification.go (new), core/notification, view/core/notification/global_notifications.templ, notifications.js, sse.js, core/iridium/app.go | Owner request: a boot option for where toasts appear by default (the true default stays top-right). `IridiumConfig.NotificationPosition`; the position type moves to core/enum, which config already imports, and the notification package keeps its names as aliases. A toast without a position takes the default when it is sent; an explicit position wins. The toast container carries the default, so the toasts the browser makes (request errors, network errors, copied values, connection toasts) use it too. An unknown value means top-right, with a startup warning. | FIXED a803fb7d |
| S9-3 | P3 | view/blocks/fields/text_input.templ | (Reviewer S9-RV-1 note 1.) A text input's wrapper was x-data="{ show: false }" without a clear control and global_input with one; a live update that enabled a clearable input morphed the kept wrapper from one component to the other, which Alpine doesn't set up again: one uncaught "Undefined variable: hasValue". The wrapper is always global_input. | FIXED 15b9f948 |
| S9-4 | P3 (docs) | docs/assets.md | (Reviewer S9-RV-1 note 2.) "Alpine components in live and refreshed markup": keep the same x-data on an element in every render; an element that gains or loses x-data is replaced and loses focus and typed text, so keep x-data on both renders. | FIXED 9821adf6 |
| S9-5 | P3 | view/blocks/fields/text_input.templ | (Reviewer S9-RV-3 note.) A clearable input that held a value while disabled showed no clear control after a live update enabled it, until the user typed: the wrapper's component was set up without the control and never read the value. The control reads it when Alpine sets it up (x-init="syncValue()"). | FIXED e9f3bb0e |
| S9-6 | test | test/e2e/tests/notifications.spec.ts | (Reviewer S9-RV-2 note 1.) The e2e tests showed the browser-made toast only after a server toast had moved the stack, so they passed on the old JS. A test where the browser-made toast is the first one. | FIXED 056cd115 |

Open (not fixed, recorded): an element kept by a persistent id bypasses the soft-match refusal (htmx matches it by id), so an element with an id that gains or loses x-data still morphs; no Iridium view does that (S9-RV-1 note 1).

## Regression verification

| ID | Test | Old-code failure |
|---|---|---|
| S9-1 | e2e row_components.spec.ts "rows that arrive by a live refresh on an empty table have their own components" (infinite, paged), with the fixture tables /test/city/infinite-actions and /test/city/paged-actions and POST /e2e/city-region; JS htmx_alpine.test.js (2) | e2e: Alpine Expression Error, Undefined variable rowSelected, menuRendered, toggleRow, plus the page error; JS: the file fails to load (no registerAlpineMorphMatching) |
| S9-2 | Go core/notification TestToastsUseTheConfiguredDefaultPosition, TestTheConfigDefaultsToTopRight; view/core/notification TestTheToastContainerCarriesTheDefaultPosition; JS notifications.test.js (2); e2e notifications.spec.ts "Notifications - default position" | Go: toast position "" (want top-right, bottom, bottom-left); no data-default-position; JS: position 'top-center', expected 'bottom' |
| S9-3 | Go TestRenderTextInput (2 cases); e2e live_controls.spec.ts "a clearable input enabled by a live update clears" | x-data "{ show: false }", want global_input; page error "Undefined variable: hasValue" |
| S9-5 | Go TestRenderTextInput "Clearable renders a value-aware control" (x-init); e2e live_controls.spec.ts "a clearable input that already holds a value shows its clear control once enabled" | Go: [.ir-input-clear] Missing attribute: x-init; e2e: the clear control did not show after enabling |
| S9-6 | e2e notifications.spec.ts "a toast the browser makes first appears where the app sets it" | the toast was not at the bottom centre (the container started at top-center) |

## Review

- S9-RV-1 (bcb19bb1): OK. Old 2 failed / 2 passed, new 4/4; full Chromium 238/0. The refusal costs nothing measurable (300-row body). Notes: the text input wrapper (fixed in 15b9f948, S9-3); docs for custom views (9821adf6, S9-4); persistent ids bypass the refusal (open, above).
- S9-RV-2 (a803fb7d): OK; full Chromium 242/0; every old name still compiles. Notes: the e2e test gap (S9-6); the behaviour changes below.
- S9-RV-3 (15b9f948): OK. Note: a value already present when enabled (S9-5).
- S9-RV-4 (9821adf6): OK.
- Commits after 9821adf6 (e9f3bb0e, 056cd115 and these notes) wait for verdicts.

## Breaking changes and behaviour changes

| Change | Migration |
|---|---|
| An element that gains or loses `x-data` between renders is replaced by htmx's morph instead of morphed (S9-1) | None for Iridium's views. A custom view that adds or removes `x-data` around an input loses that input's focus and typed text on a live update: keep `x-data` on both renders (docs/assets.md) |
| `notification.New()` no longer fills `PositionStr` (it was `"top-right"`); a toast without a position takes the app's default when it is sent (S9-2) | Read `GetPosition()` for the position a toast will use |
| Toasts the browser makes (request errors, network errors, copied values, connection toasts) appear at the app's default, top-right unless set, instead of top-centre (connection toasts: top) (S9-2) | None; set `NotificationPosition` to move them |
| A toast without a position moves the stack to the default; before, the stack stayed where the last positioned toast put it (S9-2) | Give the toast a position to keep the stack elsewhere |
| `notification.NotificationPosition` is an alias of `enum.NotificationPosition` (S9-2) | None; only `%T` prints the new name |

## Checks run

- `npm run test:js`: all pass.
- Chromium e2e with the G3 guard: every spec at 15b9f948 (242 passed in the reviewer's run); live_controls.spec.ts and notifications.spec.ts at 056cd115 (32 passed).
- Go, through pair/locked.sh, one package per hold: build, vet and tests of the touched packages (config, core/enum, core/notification, view/core/notification, core/iridium, core/form, view/blocks/fields, test/integration/rendering/form/fields, test/e2e/server).
