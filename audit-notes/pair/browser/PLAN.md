# Browser-side section: plan

Written by the reviewer at `audit/hardening` = 31a43651 (after section 5), for the section after section 6.
It merges three sources:
- `pair/js/review.md` (JS SC-1..SC-10, CSP-1..CSP-4);
- `pair/templ/review.md` (templ SC-1..SC-11, CSP-1);
- `audit-notes/pair/deferred-csp-inventory.md` (written at s1-followups).

It covers owner requests 1 (CSP in views) and 2 (HTMX 4 CSP mode) from AUDIT.md. Nothing here is fixed.

I re-checked every inventory row against 31a43651. Sections 2 to 5 changed none of them except two:
- `chart2.templ` was deleted (PGS-15).
- `SecurityHeaders`, a variant without a CSP, was added (S2-12).

"Chromium" below says how each item was confirmed:
- **yes** means a reviewer probe on a copy of the e2e server, with Chromium from /opt/pw-browsers. The server copy ran on port 18797, and a variant without the CSP middleware on 18798. The shared port 18787 was never used.
- **unit** means a Go or node probe.
- **reading** means code reading only.

Probe files are in /home/user/iridium/.claude/worktrees/agent-afb725b305e42aa55/.reviewer-scratch/, not in audit-notes. Keep them out of `audit-notes`: Tailwind scans those folders, as happened after section 5. To run one, copy it to the worktree root and run `node <file>`; it needs the e2e server copy on port 18797. `pw18797.config.ts` there runs the repository's specs against that port.

Test kinds: **JS unit** (`node --test test/js/*.test.js`), **templ render** (a Go test rendering the component),
**Go**, **e2e** (Playwright, Chromium, the e2e server runs `CSPMode = true`).

## Order of work

1. Fix set A: CSP wiring and policy. It decides whether `CSPMode` works at all, and set A1 also touches section 6's
   scaffold.
2. Fix set B: Alpine expressions the CSP build refuses. These are visible breakages today in the e2e server's own
   mode.
3. Fix set C: htmx nonce gating and sanitizing (owner request 2).
4. Fix set D: validation messages and focus. This is the P2 accessibility item.
5. Fix set E: client state and resilience. It includes the P2 SSE-per-tab item.
6. Fix set F: keyboard and screen-reader basics.
7. Fix set G: e2e reliability. Do it early if the lead wants a clean e2e baseline; it's small.
8. Fix set H: a strict style policy. Optional; needs an owner decision first.

Owner decisions to ask for up front:
- A1: auto-mount the CSP middleware when `CSPMode` is on, or refuse to start without it.
- A3: drop `'strict-dynamic'`, or strip foreign `<script>` tags from htmx responses.
- E1: how far to go on SSE connections, from docs only up to one stream shared across tabs.
- H: whether to make the style policy strict (no `style-src-attr 'unsafe-inline'`).

---

## Fix set A: CSP wiring and policy (owner request 2)

Files:
- network/middleware/headers.go;
- core/panel/panel_resolvable.go (defaults) or core/iridium (InitRoutes);
- view/root/root.templ, root_tags.templ;
- static/js/components/apex_chart_options.js;
- config/config.go (the `CSPMode` comment);
- docs/assets.md.

Fix these together: one middleware decision covers A1 and A2, and A3 to A5 change the same header string.

**A1. `CSPMode` without `SecurityHeadersMiddleware` kills every htmx interaction**
- Severity: P2. `CSPMode` is off by default, but turning it on as documented breaks the whole panel.
- Chromium: yes. The e2e server copy on 18798 has only the `SecurityHeadersMiddleware` line removed.
  - It sends no CSP header, the script nonce is "", and 0 elements carry `hx-nonce`.
  - The console shows `htmx: [hx-csp] no page nonce found, blocking all htmx`.
  - Clicking paging and a sidebar link sends 0 htmx requests. The normal copy on 18797 sends 2.
  - Probe: `zz_cspmode_no_middleware_probe.mjs`.
- Files: headers.go:28-44; nothing in core mounts it (the inventory's first and HTMX rows).
- Section 6 note: Q12 has the scaffold mount `SecurityHeaders`, the variant without a CSP. So a scaffolded app that
  turns on `CSPMode` is still dead. Tell section 6's implementer, or handle it here.
- Fix: one middleware that sends the nonce and the CSP when `CSPMode` is on, and only the other headers when it's off.
  Then either the panel mounts it automatically when `CSPMode` is on, or `Initialize` refuses to start with `CSPMode`
  and no nonce source.
- Tests:
  - Go: a panel with `CSPMode` and no explicit middleware renders a non-empty `script[nonce]` and `hx-nonce`.
  - e2e: add a second panel to the e2e server without the explicit mount and click through it.

**A2. `SecurityHeadersMiddleware` sends the CSP even when `CSPMode` is off**
- Severity: P3.
- Chromium: reading (headers.go:38-41). The regular Alpine build needs `'unsafe-eval'`, so every component breaks
  under this header.
- Fix: part of A1.
- Test: Go, header absent when `CSPMode` is false.

**A3. `script-src 'nonce-…' 'strict-dynamic'` lets htmx load any external `<script src>` in a swapped response**
- Severity: P3, defence in depth. No Iridium view emits raw HTML.
- Chromium: reading. htmx 4 re-creates `<script>` elements in swapped content (htmx.js `#processScripts`), and
  `'strict-dynamic'` trusts scripts created by a trusted script.
- Fix (owner choice): either `script-src 'self' 'nonce-…'` without `'strict-dynamic'`, or a small htmx extension that
  removes `<script>` elements lacking the page nonce before the swap. Keep `inlineScriptNonce` unset.
- Test: e2e route returning a fragment with `<script src="//127.0.0.2:…">`; assert no request to it.

**A4. `style-src 'self'` has no nonce, so nonce'd `<style>` tags are blocked**
- Severity: P3.
- Chromium: yes (ApexCharts).
  - An Iridium chart on a CSP page reports two `style-src-elem` violations, for ApexCharts' `apexcharts-css` sheet
    (16 kB) and a second injected `<style>`.
  - The tooltip computes `position: static` instead of absolute, so tooltip and legend layout break.
  - Probe: `zz_chart_csp_probe.mjs`.
  - `RegisterCSSVariables` (core/asset/registry.go:180-186, promised in docs/assets.md:220) and `HeadFunc` styles are
    from reading.
- Fix:
  - `style-src 'self' 'nonce-%s'`.
  - Pass `chart.nonce` (read from `script[nonce]`) in apex_chart_options.js, or set `injectStyleSheet: false` and ship
    apexcharts.css.
  - Also rewrite `<style>` tags in `InjectNonces` (root_tags.templ:14-31).
- Tests:
  - e2e: add a chart widget to the e2e app (it has none today), with a `securitypolicyviolation` listener.
  - templ render: `InjectNonces` adds the nonce to a `<style>`.

**A5. Docs and comments that don't match**
- Severity: P3.
- Chromium: reading.
- Findings:
  - The `CSPMode` comment (config.go:185-197) says inline Alpine expressions "will no longer work". That's wrong for
    the CSP build Iridium ships; the inventory has the real list of what it refuses.
  - docs/assets.md:261 says "Iridium runs with a CSP", which is untrue by default (A1).
  - docs/assets.md:280 still names `CssURL`/`JsURL`; the functions are `CSSURL`/`JSURL`.
- Fix: rewrite the comment with the refused constructs, and add a "CSP mode" docs section covering the middleware,
  what the Alpine CSP build refuses, and the `safeEval` scope.
- Test: none (docs); A1's Go test covers the claim.

**A6. htmx reads the first `meta[name="htmx-config"]` at startup (hardening)**
- Severity: P3.
- Chromium: reading (htmx.js:207-210). An injected meta tag could change `mode` or `extensions` only if it comes
  first in `<head>`.
- Fix: render Iridium's own `htmx-config` meta first in root.templ, with `mode: same-origin`.
- Test: templ render, the meta is the first child of `<head>` after charset.

## Fix set B: Alpine expressions the CSP build refuses (owner request 1)

Files:
- view/core/table/table_row.templ:188, table.templ:771;
- core/table/filter/text_filter_concrete.go:283-285, select_filter_concrete.go:94-96;
- view/core/form/form.templ:80, view/blocks/fields/color.templ:30;
- static/js/components/table.js, form.js, color.js.

Fix together, and add one guard test for all of them: a node test that runs every static directive value in the
templates through `@alpinejs/csp`'s parser. The inventory's `alpine_extract.py`/`alpine_check.mjs` did this once; turn
them into `test/js/csp_directives.test.js`.

| ID | Item | Severity | Chromium | Fix sketch |
|---|---|---|---|---|
| B1 | Row context menu `:style` uses a template literal | P3 | yes (see below) | `contextMenuStyle()` returning an object (CSSOM, also fine under a strict style policy); the object form gives `left: 5px; top: 7px;` in the same probe |
| B2 | Reset-widths button `:data-disabled="Object.keys(columnWidths)…"` | P3 | yes (see below) | a getter such as `get hasNoColumnWidths()` on the table component |
| B3 | Text filter default `x-model="filters.<Key>"` | P3 | yes (see below) | drop the x-model (`setFilter` already writes); bind `:value="filters.<Key> ?? ''"`; check input.js `syncValue` and the clear button |
| B4 | JSON from `json.Marshal` inside Alpine expressions (`global_form(<json>…)`, `{ val: <json> }`) | P3 | yes (see below) | pass JSON in `data-` attributes and `JSON.parse` it, as the select does with `data-select-config` |

Chromium evidence, from `zz_csp_sweep_probe.mjs` (the shipped CSP bundle on /test/city) unless noted:
- **B1:** the context menu never gets its position; the expression throws `CSP Parser Error: Unexpected token: OPERATOR "`"`. It's only reachable with `RightClickContextMenu()`, which the e2e app doesn't enable.
- **B2:** `Undefined variable: Object`, so the button never gets its disabled state.
- **B3:** `Property assignments are prohibited in the CSP build` on every change, 500 ms after typing (JS review CSP-4, `zz_csp_error_probe.mjs`). Filtering still works through `@input`. The single-select filter's binding sits on a hidden input that never gets an `input` event (reading).
- **B4:** `"a&b"` arrives as `au0026b`. Low risk today (paths, record IDs, colours), but a record ID containing `&` would break the record-change check.

Tests:
- The node parser test above.
- e2e: a `pageerror` listener while filling and clearing the Region filter.
- e2e: enable `RightClickContextMenu()` on the e2e list and assert the menu's `left`/`top`.

## Fix set C: htmx nonce gating and sanitizing (owner request 2)

Files:
- core/security/csp/csp.go:68-81;
- static/js/iridium.core.js:150-164 (`safe-html`);
- core/notification/notify.go, notification.go;
- core/action/actions/action_resolvers.go (notification action buttons);
- view/core/notification/global_notifications.templ;
- static/js/components/confirm_dialog.js:236-259;
- static/js/iridium.core.js:231-245.

Fix C1 to C3 together: they decide how htmx attributes in toasts get a valid nonce and which ones are allowed.

**C1. `containsHTMXAttribute` never matches `data-hx-*` and doesn't match `x-bind:hx-*`**
- Severity: P3. It hits developer attribute maps; Iridium's own maps use `hx-`/`:hx-`.
- Chromium: unit. With `CSPMode` and a page nonce, `WithHTMXNonce` gives `hx-post` → nonce, `:hx-post` → nonce,
  `hx-on:click` → nonce, `data-hx-post` → no nonce, `x-bind:hx-post` → no nonce. The code compares
  `key[:4] == "data-hx-"`, which can never be true.
- Probe: `zz_reviewer_hx_prefix_test.go` (package csp).
- Fix: `strings.HasPrefix` for `hx-`, `data-hx-`, `:hx-`, `x-bind:hx-`.
- Test: Go table test in core/security/csp.

**C2. The `x-safe-html` sanitizer allows every `hx-*` attribute (JS SC-3, CSP-1)**
- Severity: P3, defence in depth.
- Chromium: yes (JS review). With DOMPurify's config as shipped, `hx-on:click="alert(1)"`,
  `hx-on::before-request` and `hx-get` + `hx-trigger="load"` survive sanitizing, and then `htmx.process` activates
  them. Probe: `zz_dompurify_probe.mjs`.
- Fix: an allowlist (`hx-post`, `hx-vals`, `hx-swap`, `hx-target`, `hx-confirm`, `hx-confirm-title`, `hx-nonce`), never
  `hx-on*` or `data-hx-*`.
- Test: JS unit on the sanitize config (the three inputs above are dropped; an allowed `hx-post` is kept).

**C3. Toast action buttons carry another request's nonce, so hx-csp strips them**
- Severity: P2 for `CSPMode` users. Notification actions would do nothing in any open tab.
- Chromium: reading (inventory). The e2e server's `/e2e/notify` can't attach actions.
- Mechanism: the button's `hx-nonce` is the nonce of the request that called `Notify`, or none for recipient
  notifications. hx-csp rewrites nonces only in htmx response bodies, not in SSE or HX-Trigger payloads inserted with
  `x-safe-html`.
- Fix: either render the actions without htmx attributes (data attributes plus a trusted Alpine handler calling
  `htmx.ajax`), or stamp the page nonce after sanitizing, inside the trusted handler, limited to C2's allowlist.
- Test: e2e. Extend `/e2e/notify` with an action (e.g. `?action=mark`); click the toast button and assert the POST.

**C4. Record advisories navigate to `detail.url` from SSE without an origin check (JS SC-8)**
- Severity: P3.
- Chromium: reading.
- Fix: accept only a same-origin http(s) URL.
- Test: JS unit, `javascript:alert(1)` and an off-site URL don't navigate.

**C5. An error response's whole body becomes the toast description (JS SC-7)**
- Severity: P3.
- Chromium: reading.
- Fix: use the body only for short `text/plain` responses; otherwise use the generic message.
- Test: JS unit, a `text/html` 502 gives the generic text.

**C6. Documentation only**
- Severity: P3. Chromium: reading.
- Cover these points in the CSP docs:
  - `safeEval` runs only on nonce'd elements;
  - Alpine directives in swapped HTML aren't nonce-gated, so escaping matters;
  - the CSRF header is sent on every htmx request, which is fine while `mode` stays `same-origin`.
- Optionally, add the CSRF header only for same-origin URLs (security.js:12-19). Test: JS unit.

## Fix set D: validation messages and focus (templ SC-1)

**D1. Validation errors are not tied to their field or announced, and focus is lost after a refused save**
- Severity: P2 (accessibility).
- Chromium: yes (`zz_templ_a11y_probe3.mjs`). A server message ("Length must be between 2 and 100…") appears with
  `aria-invalid` null, `aria-describedby` null, no live region and no toast, and `document.activeElement` is `<body>`.
- Files:
  - view/blocks/fields/field_wrapper.templ:92-164;
  - validation_message.js:9-19;
  - the field block templates that render the control (text_input, select, …).
- Fix:
  - Give each message an id (`<field id>-error`).
  - Put `aria-invalid="true"` and `aria-describedby` on the control.
  - After a refused save, move focus to the first invalid control, or use a polite live region; the
    `iridium:validation-error-visible` event already locates the first invalid field for tabs and cards.
  - Open the multi-error popover on focus and click, not only on mouse hover.
- Tests:
  - templ render: a field with a message has the attributes and a matching id.
  - e2e: after a refused submit, focus is on the Name input.

## Fix set E: client state and resilience

**E1. One EventSource per tab exhausts HTTP/1.1's 6-connection limit (JS SC-6)**
- Severity: P2 on HTTP/1.1, P3 overall.
- Chromium: yes (`zz_sse_tabs_probe.mjs`, `zz_sse_tabs_probe2.mjs`).
  - Tabs 7 and 8 never load.
  - With 6 tabs open, an HTMX fetch from tab 1 gets no response in 6 s; with 5 tabs it takes 9 ms.
- File: static/js/components/sse.js:59-127.
- Fix (owner choice):
  - document HTTP/2 as required for more than 5 tabs;
  - close the stream while the tab is hidden and reopen it on `visibilitychange`;
  - or one leader tab holds the stream and shares it via `BroadcastChannel`;
  - in every case, retry on `online` after the 7-failure give-up.
- Test: e2e with 7 pages in one context over plain http; all load.

**E2. A throwing `localStorage` stops Alpine from starting (JS SC-9)**
- Severity: P3.
- Chromium: yes (`zz_storage_blocked_probe.mjs`). With a throwing `localStorage` getter: `SecurityError`, then
  `Cannot read properties of undefined (reading 'data')`, `window.Alpine` undefined, 28 elements stay `x-cloak`, and
  nothing responds.
- Files: static/js/utils/dark_mode.js:59-66, general.js:23-27.
- Fix: guard the storage calls as theme.js does.
- Tests:
  - JS unit: `registerDarkMode` with a throwing getter doesn't throw.
  - e2e: the same init script as the probe, and the sidebar toggles.

**E3. Logout leaves the previous user's table state, and the htmx session sweep is dead code**
- Severity: P3 (privacy on shared browsers).
- Chromium: reading.
  - security.js:2-8 clears `sessionStorage` keys starting with `htmx`, which htmx 4 no longer writes.
  - `localStorage["iridium:table-state:<feid>"]` (table.js:483-523) keeps each table's search, filters and sorts
    across logout.
- Fix: the logout trigger clears `iridium:table-state:*`; drop the htmx sweep.
- Test: e2e, filter a table, log out, log in, and the filter is gone. This needs a login flow; the e2e server
  auto-signs in, so a JS unit on the handler is the practical test.

**E4. The saved `navLayout` overrides the panel's `NavStyle`, across panels and with the switcher hidden (JS SC-2)**
- Severity: P3.
- Chromium: reading.
- File: sidebar.js:219-245.
- Fix: key the stored layout by panel path, and ignore it when the switcher is hidden.
- Test: JS unit.

**E5. Charts ignore dark-mode toggles and reduced motion (JS SC-4)**
- Severity: P3.
- Chromium: reading.
- Files: apex_chart.js:15-19, apex_chart_options.js:20-26.
- Fix: watch `$store.darkMode.on`; set `animations.enabled = !motionIsDisabled()`.
- Test: JS unit on `createApexChartOptions`.

**E6. The swipe action selects its button by translated `aria-label` (JS SC-10)**
- Severity: P3.
- Chromium: reading.
- File: persisted_notifications.js:123-126.
- Fix: use data attributes.
- Test: JS unit.

**E7. Notification times use the server's timezone and a fixed format (templ SC-9)**
- Severity: P3.
- Chromium: reading.
- File: persisted.templ:183-185.
- Fix: format on the client from `datetime`.
- Test: templ render under `TZ=America/Toronto`; the text doesn't depend on the server TZ.

## Fix set F: keyboard and screen-reader basics

Fix together; one e2e accessibility sweep can guard most of them. `zz_templ_a11y_probe.mjs` is a starting point: it
checks duplicate ids, labels that resolve, controls without a name and unlabelled inputs on each e2e page.

| ID | Item | Severity | Chromium | Files | Fix sketch | Test |
|---|---|---|---|---|---|---|
| F1 | Escape anywhere toggles and saves the sidebar size, even when closing a select or inside a text field (JS SC-1) | P3 | yes (see below) | navbar.templ:21, sidebar.js:551-571 | toggle only if `!event.defaultPrevented` and focus isn't in a field or popup | e2e: open select, Escape, sidebar state unchanged |
| F2 | A shown tooltip can't be dismissed with Escape; field info tooltips can't be focused (JS SC-5 and templ SC-5 note) | P3 | yes (see below) | tooltip.js:13-26, view/blocks/tooltip.templ:10-26, 105-119 | Escape hides; `role="tooltip"`, `aria-describedby`; `tabindex="0"` on the info icon | e2e |
| F3 | Repeater rows reuse field ids; table switches `id="switch"` ×10, select-all `id="id"`, search input unlabelled (templ SC-2) | P3 | yes (see below) | core/field/base_field_resolvable.go:56, field block templates, table.templ | ids from the full form name plus the FEID; `aria-label`s on switches and search | templ render: unique ids in a two-row repeater |
| F4 | Labels pointing at a hidden input or nothing: custom select, file upload, repeater (templ SC-3) | P3 | yes (see below) | field_wrapper.templ:35/51, select.templ, file_upload.templ, repeater.templ | `aria-labelledby` on the select trigger; id on the file input; fieldset/legend for the repeater | templ render: every `label[for]` resolves to one visible control |
| F5 | Icon-only buttons without a name (templ SC-4) | P3 | yes (see below) | button.templ:48-83, static/*.templ, repeater_card.templ | `aria-label` from label or tooltip; translated labels for the repeater buttons | templ render |
| F6 | Toasts not in a live region (templ SC-5) | P3 | yes | global_notifications.templ:7-21 | `role="status" aria-live="polite"` | templ render |
| F7 | Every sidebar group uses the same `aria-labelledby` id (templ SC-6) | P3 | reading (the e2e app has one group) | navbar.templ:100-102 | per-group id | templ render with two groups |
| F8 | Every page's `<title>` is the app name, including after HTMX navigation (templ SC-7) | P3 | yes (9 pages) | root.templ:31 | page title plus app name; `<title>` in partial responses | e2e |
| F9 | The top link always has `aria-current="page"` (templ SC-8) | P3 | reading | nav_top_menu.templ:35 | drop it or compute it | templ render |

Chromium evidence (probes in `.reviewer-scratch/`):
- **F1** (`zz_escape_probe*.mjs`): Escape toggles and saves the sidebar size on the page body, in a text field, when closing the pagination select and after clicking a row.
- **F2** (`zz_tooltip_probe.mjs`): the tooltip stays shown after Escape with focus kept.
- **F3** (`zz_templ_a11y_probe.mjs`, `zz_default_button_probe.mjs`): row 3's label focuses row 1's input.
- **F4** (`zz_templ_a11y_probe*.mjs`): the select trigger is announced as "Make a selection", and clicking its label leaves focus on body.
- **F5** (`zz_templ_a11y_probe.mjs`): 3 nameless buttons per page and 12 on the repeater page.

## Fix set G: e2e reliability

**G1. `form.spec.ts:114`, the "known CSP failure", is a timing race, not a nonce problem**
- Severity: P3.
- Chromium: yes (`zz_back_probe.mjs` with `RELOAD_WAIT`). The spec reloads and immediately goes back.
  - With 0 ms between `reload()` and `goBack()`, the URL returns to /test/city but the content stays "Create City" and
    no restore request is made.
  - With 50, 200 or 900 ms, htmx restores the page (`GET /test/city` with `HX-History-Restore-Request: true`,
    `HX-Request-Type: full`).
  - With `pw18797.config.ts`, the spec fails exactly there, as on main.
- Cause: the traversal happens before htmx's `navigate` interception is registered (htmx.js `initialize`, 1231-1245).
- Fix:
  - The test waits for an init marker, e.g. a `data-iridium-ready` attribute set after `Alpine.start()`, before
    navigating.
  - Optionally, on init, if `location` differs from the page the server rendered (a `data-page-url` on `#content`),
    restore it.
- Test: the spec itself, plus a variant with no wait if the optional fix is made.

**G2. Every e2e page load logs a favicon 404 console error**
- Severity: P3.
- Chromium: yes. `/favicon.ico` and `/test/favicon.ico` answer 404, and the console shows "Failed to load resource:
  404" on the first load.
- Impact: any spec that asserts "no console errors" from a first load (form.spec.ts:114 collects them) fails once G1
  is fixed.
- Fix: the e2e server registers a favicon (`asset.Favicon`), or the spec filters resource 404s for favicon.

**G3. Add an e2e fixture that fails a spec on `securitypolicyviolation` or `pageerror`**
- A guard, not a bug.
- My sweep of 11 e2e pages found none today (`zz_csp_sweep_probe.mjs`), so it can be on by default. It keeps set A and
  set B from regressing.

## Fix set H: strict style policy (optional; owner decision)

Only if the owner wants a policy without `style-src-attr 'unsafe-inline'`. Today nothing breaks, because the shipped
header allows inline style attributes.
- Server-rendered colours:
  - badge_column.templ:26;
  - table_row.go:140 (row colours);
  - errors.templ:35 (decorative);
  - select.templ:77 (`style="display:none"`, use `hidden`).
- htmx morph copies `style` with `setAttribute`, so add `"style"` to `morphIgnore`.
- ApexCharts sets inline styles in its SVG (JS CSP-2).
- Fix: classes or CSS variables in a nonce'd sheet; `:style` objects (CSSOM).
- Test: e2e with a strict-policy variant of the e2e server and the G3 fixture.

## Not browser-side, noted for the right place

- **templ SC-10:** the Button block renders `<button>` without `type`, so a Button inside a form becomes a submit
  button. Latent: no Iridium form contains one, and my probe found each e2e form's default (Enter) button is Submit.
- **templ SC-11:** `FormConcrete.FooterActions` is dead.
- Both belong to the final cleanup or a Go section. The fixes are `type="button"` by default, and removing or
  implementing `FooterActions`.
